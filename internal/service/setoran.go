package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

var (
	ErrNasabahNonaktif = &AppError{
		Code:   "MEMBER_INACTIVE",
		Status: http.StatusUnprocessableEntity,
		Pesan:  "Nasabah nonaktif tidak dapat melakukan transaksi.",
	}
	ErrJenisNonaktif = &AppError{
		Code:   "WASTE_TYPE_INACTIVE",
		Status: http.StatusUnprocessableEntity,
		Pesan:  "Jenis sampah nonaktif tidak dapat dipilih untuk setoran.",
	}
)

// SetoranStore adalah kontrak penyimpanan transaksi setoran.
type SetoranStore interface {
	Insert(ctx context.Context, db repository.DBTX, s model.Setoran) (int64, error)
	InsertDetail(ctx context.Context, db repository.DBTX, d model.SetoranDetail) error
	TambahStok(ctx context.Context, db repository.DBTX, jenisID int64, stokKg, nilaiStok decimal.Decimal) error
	GetByID(ctx context.Context, id int64) (model.Setoran, error)
	DaftarTerbaru(ctx context.Context, limit int) ([]model.Setoran, error)
	DaftarNasabahAktif(ctx context.Context) ([]model.Nasabah, error)
	DaftarJenisAktif(ctx context.Context) ([]model.JenisSampah, error)
}

// NasabahLocker mengunci baris nasabah pada transaksi.
type NasabahLocker interface {
	GetForUpdate(ctx context.Context, db repository.DBTX, id int64) (model.Nasabah, error)
}

// SampahLocker mengunci baris jenis sampah urut id ASC pada transaksi.
type SampahLocker interface {
	GetManyForUpdate(ctx context.Context, db repository.DBTX, ids []int64) ([]model.JenisSampah, error)
}

// MutasiWriter mencatat mutasi saldo dan memperbarui saldo/tunggakan nasabah.
type MutasiWriter interface {
	Insert(ctx context.Context, db repository.DBTX, m model.MutasiSaldo) (int64, error)
	UpdateSaldoNasabah(ctx context.Context, db repository.DBTX, nasabahID int64, saldo, tunggakan decimal.Decimal) error
}

// SetoranService berisi aturan bisnis transaksi setoran sampah (T3.4).
type SetoranService struct {
	Tx      TxRunner
	DB      repository.DBTX
	Setoran SetoranStore
	Nasabah NasabahLocker
	Sampah  SampahLocker
	Mutasi  MutasiWriter
	Counter CounterReader
	Loc     *time.Location
	Now     func() time.Time
}

func (s *SetoranService) sekarang() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *SetoranService) lokasi() *time.Location {
	return lokasiOrWIB(s.Loc)
}

// PratinjauNomor membaca nomor setoran berikutnya tanpa menaikkan counter (T3.3).
func (s *SetoranService) PratinjauNomor(ctx context.Context, tanggal time.Time) (string, error) {
	if tanggal.IsZero() {
		tanggal = s.sekarang()
	}
	urut, err := s.Counter.Pratinjau(ctx, s.DB, KunciCounterSetoran(tanggal, s.lokasi()))
	if err != nil {
		return "", err
	}
	return FormatNomorSetoran(tanggal, s.lokasi(), urut), nil
}

// DataForm menyiapkan data dropdown nasabah aktif, jenis aktif, dan riwayat setoran terbaru.
func (s *SetoranService) DataForm(ctx context.Context) ([]model.Nasabah, []model.JenisSampah, []model.Setoran, error) {
	nasabah, err := s.Setoran.DaftarNasabahAktif(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	jenis, err := s.Setoran.DaftarJenisAktif(ctx)
	if err != nil {
		return nil, nil, nil, err
	}
	riwayat, err := s.Setoran.DaftarTerbaru(ctx, 10)
	if err != nil {
		return nil, nil, nil, err
	}
	return nasabah, jenis, riwayat, nil
}

// Detail mengambil satu setoran lengkap dengan detail snapshot dan mutasinya.
func (s *SetoranService) Detail(ctx context.Context, id int64) (model.Setoran, error) {
	return s.Setoran.GetByID(ctx, id)
}

// gabungItemSetoran memvalidasi dan menggabungkan baris dengan jenis_sampah_id sama (U-26).
func gabungItemSetoran(items []model.SetoranItem) ([]model.SetoranItem, error) {
	if len(items) == 0 {
		return nil, &ValidasiError{Field: "items", Pesan: "Minimal 1 jenis sampah harus diisi."}
	}
	urutan := make([]int64, 0, len(items))
	jumlah := make(map[int64]decimal.Decimal, len(items))
	for _, it := range items {
		if it.JenisSampahID <= 0 {
			return nil, &ValidasiError{Field: "jenis_sampah_id", Pesan: "Pilihan jenis sampah tidak valid."}
		}
		if !it.BeratKg.IsPositive() {
			return nil, &ValidasiError{Field: "berat_kg", Pesan: "Berat harus lebih dari 0."}
		}
		if !it.BeratKg.Round(2).Equal(it.BeratKg) {
			return nil, &ValidasiError{Field: "berat_kg", Pesan: "Berat maksimal 2 angka di belakang koma."}
		}
		if _, ada := jumlah[it.JenisSampahID]; !ada {
			urutan = append(urutan, it.JenisSampahID)
		}
		jumlah[it.JenisSampahID] = jumlah[it.JenisSampahID].Add(it.BeratKg)
	}
	hasil := make([]model.SetoranItem, 0, len(urutan))
	for _, id := range urutan {
		hasil = append(hasil, model.SetoranItem{JenisSampahID: id, BeratKg: jumlah[id]})
	}
	return hasil, nil
}

// HitungRingkasanSetoran menghitung total nilai, potongan tunggakan, dan saldo sesudah transaksi.
func HitungRingkasanSetoran(saldo, tunggakan decimal.Decimal, items []model.SetoranItem, harga map[int64]decimal.Decimal) model.SetoranRingkasan {
	var total decimal.Decimal
	for _, it := range items {
		h, ok := harga[it.JenisSampahID]
		if !ok {
			continue
		}
		sub := it.BeratKg.Mul(h).Round(2)
		total = total.Add(sub)
	}
	potongan := decimal.Min(total, tunggakan)
	saldoMasuk := total.Sub(potongan)
	return model.SetoranRingkasan{
		TotalNilai:        total,
		PotonganTunggakan: potongan,
		SaldoMasuk:        saldoMasuk,
		SaldoSebelum:      saldo,
		SaldoSesudah:      saldo.Add(saldoMasuk),
		TunggakanSebelum:  tunggakan,
		TunggakanSesudah:  tunggakan.Sub(potongan),
	}
}

// CatatSetoran memvalidasi dan menyimpan transaksi setoran, potong tunggakan otomatis,
// mutasi saldo, serta penambahan stok gudang secara atomik dalam satu transaksi DB.
func (s *SetoranService) CatatSetoran(ctx context.Context, in model.SetoranInput, adminID int64) (model.Setoran, error) {
	if in.NasabahID <= 0 {
		return model.Setoran{}, &ValidasiError{Field: "nasabah_id", Pesan: "Pilih nasabah terlebih dahulu."}
	}
	in.Catatan = strings.TrimSpace(in.Catatan)
	if utf8.RuneCountInString(in.Catatan) > 255 {
		return model.Setoran{}, &ValidasiError{Field: "catatan", Pesan: "Catatan maksimal 255 karakter."}
	}
	items, err := gabungItemSetoran(in.Items)
	if err != nil {
		return model.Setoran{}, err
	}

	tgl := in.Tanggal
	if tgl.IsZero() {
		tgl = s.sekarang()
	}
	tgl = tgl.UTC()

	idsUrut := make([]int64, 0, len(items))
	for _, it := range items {
		idsUrut = append(idsUrut, it.JenisSampahID)
	}
	sort.Slice(idsUrut, func(i, j int) bool { return idsUrut[i] < idsUrut[j] })

	var out model.Setoran
	err = s.Tx(ctx, func(db repository.DBTX) error {
		// Urutan lock wajib (AGENTS.md §3 no. 9): nasabah dulu, baru jenis_sampah urut id ASC.
		n, err := s.Nasabah.GetForUpdate(ctx, db, in.NasabahID)
		if err != nil {
			if errors.Is(err, model.ErrNotFound) {
				return &ValidasiError{Field: "nasabah_id", Pesan: "Nasabah tidak ditemukan."}
			}
			return err
		}
		if !n.Aktif {
			return ErrNasabahNonaktif
		}

		daftarJenis, err := s.Sampah.GetManyForUpdate(ctx, db, idsUrut)
		if err != nil {
			if errors.Is(err, model.ErrNotFound) {
				return &ValidasiError{Field: "jenis_sampah_id", Pesan: "Ada jenis sampah yang tidak ditemukan."}
			}
			return err
		}

		petaJenis := make(map[int64]model.JenisSampah, len(daftarJenis))
		for _, j := range daftarJenis {
			if !j.Aktif {
				return ErrJenisNonaktif
			}
			petaJenis[j.ID] = j
		}

		var totalNilai decimal.Decimal
		details := make([]model.SetoranDetail, 0, len(items))
		for _, it := range items {
			j := petaJenis[it.JenisSampahID]
			subtotal := it.BeratKg.Mul(j.HargaBeli).Round(2)
			totalNilai = totalNilai.Add(subtotal)
			details = append(details, model.SetoranDetail{
				JenisID:    j.ID,
				JenisKode:  j.Kode,
				JenisNama:  j.Nama,
				BeratKg:    it.BeratKg,
				HargaPerKg: j.HargaBeli,
				Subtotal:   subtotal,
			})
		}

		potongan := decimal.Min(totalNilai, n.Tunggakan)
		saldoMasuk := totalNilai.Sub(potongan)
		saldoSesudah := n.Saldo.Add(saldoMasuk)
		tunggakanSesudah := n.Tunggakan.Sub(potongan)

		urut, err := s.Counter.Berikutnya(ctx, db, KunciCounterSetoran(tgl, s.lokasi()))
		if err != nil {
			return err
		}
		noSetoran := FormatNomorSetoran(tgl, s.lokasi(), urut)

		var createdBy *int64
		if adminID > 0 {
			idCopy := adminID
			createdBy = &idCopy
		}

		header := model.Setoran{
			NasabahID:         n.ID,
			NasabahNoInduk:    n.NoInduk,
			NasabahNama:       n.Nama,
			NoSetoran:         noSetoran,
			TotalNilai:        totalNilai,
			PotonganTunggakan: potongan,
			SaldoMasuk:        saldoMasuk,
			SaldoSebelum:      n.Saldo,
			SaldoSesudah:      saldoSesudah,
			TunggakanSebelum:  n.Tunggakan,
			TunggakanSesudah:  tunggakanSesudah,
			Catatan:           in.Catatan,
			Tanggal:           tgl,
			CreatedBy:         createdBy,
		}
		setoranID, err := s.Setoran.Insert(ctx, db, header)
		if err != nil {
			return err
		}
		header.ID = setoranID

		for i := range details {
			details[i].SetoranID = setoranID
			if err := s.Setoran.InsertDetail(ctx, db, details[i]); err != nil {
				return err
			}
		}
		header.Detail = details

		if err := s.Mutasi.UpdateSaldoNasabah(ctx, db, n.ID, saldoSesudah, tunggakanSesudah); err != nil {
			return err
		}

		saldoSetelahSetoran := n.Saldo.Add(totalNilai)
		mSetoran := model.MutasiSaldo{
			NasabahID:      n.ID,
			Tipe:           model.MutasiSetoran,
			Nominal:        totalNilai,
			SaldoAkhir:     saldoSetelahSetoran,
			TunggakanAkhir: n.Tunggakan,
			RefType:        model.MutasiSetoran,
			RefID:          &setoranID,
			Keterangan:     "Setoran " + noSetoran,
			CreatedAt:      tgl,
		}
		if mSetoran.ID, err = s.Mutasi.Insert(ctx, db, mSetoran); err != nil {
			return err
		}
		header.Mutasi = append(header.Mutasi, mSetoran)

		if potongan.IsPositive() {
			mPotong := model.MutasiSaldo{
				NasabahID:      n.ID,
				Tipe:           model.MutasiBayarTunggakan,
				Nominal:        potongan.Neg(),
				SaldoAkhir:     saldoSesudah,
				TunggakanAkhir: tunggakanSesudah,
				RefType:        model.MutasiSetoran,
				RefID:          &setoranID,
				Keterangan:     "Potongan tunggakan " + noSetoran,
				CreatedAt:      tgl,
			}
			if mPotong.ID, err = s.Mutasi.Insert(ctx, db, mPotong); err != nil {
				return err
			}
			header.Mutasi = append(header.Mutasi, mPotong)
		}

		// Update stok dalam urutan id ASC agar deterministik.
		for _, j := range daftarJenis {
			for _, d := range details {
				if d.JenisID == j.ID {
					stokBaru := j.StokKg.Add(d.BeratKg)
					nilaiBaru := j.NilaiStok.Add(d.Subtotal)
					if err := s.Setoran.TambahStok(ctx, db, j.ID, stokBaru, nilaiBaru); err != nil {
						return err
					}
					break
				}
			}
		}

		out = header
		return nil
	})
	if err != nil {
		var ve *ValidasiError
		var ae *AppError
		if errors.As(err, &ve) || errors.As(err, &ae) {
			return model.Setoran{}, err
		}
		return model.Setoran{}, fmt.Errorf("catat setoran: %w", err)
	}

	slog.InfoContext(ctx, "setoran dicatat",
		"request_id", middleware.ReqID(ctx),
		"setoran_id", out.ID,
		"no_setoran", out.NoSetoran,
		"nasabah_id", out.NasabahID,
		"total", out.TotalNilai.StringFixed(2),
		"potongan", out.PotonganTunggakan.StringFixed(2),
		"admin_id", adminID,
	)
	return out, nil
}
