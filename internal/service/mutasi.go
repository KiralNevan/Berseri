package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

const (
	defaultMinSaldo     = 10000
	limitDefaultMutasi  = 20
	limitMaksMutasi     = 100
	jumlahAktivitasHome = 5
)

var ErrSaldoKurang = &AppError{
	Code:   "INSUFFICIENT_BALANCE",
	Status: http.StatusUnprocessableEntity,
	Pesan:  "Sisa saldo setelah penarikan minimal Rp10.000.",
}

// MutasiStore adalah kontrak pembacaan dan penulisan ledger mutasi untuk penarikan & tabungan.
type MutasiStore interface {
	MutasiWriter
	DaftarByNasabah(ctx context.Context, nasabahID int64, f model.FilterMutasi, loc *time.Location) ([]model.MutasiSaldo, int, error)
	TotalBeratNasabah(ctx context.Context, nasabahID int64) (decimal.Decimal, error)
	SetoranNasabahRentang(ctx context.Context, nasabahID int64, mulaiUTC, selesaiUTC time.Time) ([]repository.SetoranBeratTanggal, error)
	AktivitasTerakhirNasabah(ctx context.Context, nasabahID int64, limit int) ([]model.AktivitasSetoran, error)
}

// NasabahFinder mengambil dan mengunci data nasabah.
type NasabahFinder interface {
	NasabahLocker
	CariByID(ctx context.Context, id int64) (model.Nasabah, error)
}

// PengaturanFinder membaca pengaturan sistem.
type PengaturanFinder interface {
	Ambil(ctx context.Context) (model.Pengaturan, error)
}

// TabunganService mengelola penarikan saldo, buku tabungan, dan beranda nasabah (T3.2, T3.7, T3.8, T3.9).
type TabunganService struct {
	Tx         TxRunner
	Nasabah    NasabahFinder
	Mutasi     MutasiStore
	Pengaturan PengaturanFinder
	Loc        *time.Location
	Now        func() time.Time
}

func (s *TabunganService) sekarang() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *TabunganService) lokasi() *time.Location {
	return lokasiOrWIB(s.Loc)
}

func (s *TabunganService) batasMinSaldo(ctx context.Context) (decimal.Decimal, error) {
	bawaan := decimal.NewFromInt(defaultMinSaldo)
	if s.Pengaturan == nil {
		return bawaan, nil
	}
	p, err := s.Pengaturan.Ambil(ctx)
	if err != nil {
		return decimal.Zero, err
	}
	if p.MinSaldo.IsPositive() {
		return p.MinSaldo, nil
	}
	return bawaan, nil
}

func validMetodeTarik(m string) bool {
	return m == model.MetodeTunai || m == model.MetodeBank || m == model.MetodeEWallet
}

// Tarik mencairkan saldo nasabah dengan menjaga sisa saldo >= batas minimum (default Rp10.000).
func (s *TabunganService) Tarik(ctx context.Context, nasabahID int64, in model.TarikInput, actorID int64) (model.MutasiSaldo, error) {
	if nasabahID <= 0 {
		return model.MutasiSaldo{}, model.ErrNotFound
	}
	if !in.Nominal.IsPositive() {
		return model.MutasiSaldo{}, &ValidasiError{Field: "nominal", Pesan: "Nominal penarikan harus lebih dari 0."}
	}
	if !in.Nominal.Round(2).Equal(in.Nominal) {
		return model.MutasiSaldo{}, &ValidasiError{Field: "nominal", Pesan: "Nominal maksimal 2 angka di belakang koma."}
	}
	in.Metode = strings.TrimSpace(in.Metode)
	if !validMetodeTarik(in.Metode) {
		return model.MutasiSaldo{}, &ValidasiError{Field: "metode", Pesan: "Pilih metode penarikan (tunai, bank, atau e-wallet)."}
	}
	in.Keterangan = strings.TrimSpace(in.Keterangan)
	if utf8.RuneCountInString(in.Keterangan) > 255 {
		return model.MutasiSaldo{}, &ValidasiError{Field: "keterangan", Pesan: "Keterangan maksimal 255 karakter."}
	}

	minSaldo, err := s.batasMinSaldo(ctx)
	if err != nil {
		return model.MutasiSaldo{}, err
	}

	nowUTC := s.sekarang().UTC()
	var out model.MutasiSaldo

	err = s.Tx(ctx, func(db repository.DBTX) error {
		n, err := s.Nasabah.GetForUpdate(ctx, db, nasabahID)
		if err != nil {
			return err
		}
		if !n.Aktif {
			return ErrNasabahNonaktif
		}

		sisa := n.Saldo.Sub(in.Nominal)
		if sisa.LessThan(minSaldo) {
			if minSaldo.Equal(decimal.NewFromInt(defaultMinSaldo)) {
				return ErrSaldoKurang
			}
			return &AppError{
				Code:   ErrSaldoKurang.Code,
				Status: http.StatusUnprocessableEntity,
				Pesan:  fmt.Sprintf("Sisa saldo setelah penarikan minimal Rp%s.", minSaldo.StringFixed(0)),
			}
		}

		if err := s.Mutasi.UpdateSaldoNasabah(ctx, db, n.ID, sisa, n.Tunggakan); err != nil {
			return err
		}

		ket := in.Keterangan
		if ket == "" {
			ket = "Penarikan saldo (" + in.Metode + ")"
		}
		m := model.MutasiSaldo{
			NasabahID:      n.ID,
			Tipe:           model.MutasiTarik,
			Nominal:        in.Nominal.Neg(),
			SaldoAkhir:     sisa,
			TunggakanAkhir: n.Tunggakan,
			Metode:         in.Metode,
			RefType:        "penarikan",
			Keterangan:     ket,
			CreatedAt:      nowUTC,
		}
		if m.ID, err = s.Mutasi.Insert(ctx, db, m); err != nil {
			return err
		}
		out = m
		return nil
	})
	if err != nil {
		var ve *ValidasiError
		var ae *AppError
		if errors.Is(err, model.ErrNotFound) || errors.As(err, &ve) || errors.As(err, &ae) {
			return model.MutasiSaldo{}, err
		}
		return model.MutasiSaldo{}, fmt.Errorf("tarik saldo: %w", err)
	}

	slog.InfoContext(ctx, "penarikan saldo dicatat",
		"request_id", middleware.ReqID(ctx),
		"nasabah_id", nasabahID,
		"nominal", in.Nominal.StringFixed(2),
		"metode", in.Metode,
		"actor_id", actorID,
	)
	return out, nil
}

func rapikanFilterMutasi(f model.FilterMutasi, loc *time.Location) model.FilterMutasi {
	f.Bulan = strings.TrimSpace(f.Bulan)
	if f.Bulan != "" {
		if _, err := time.ParseInLocation("2006-01", f.Bulan, loc); err != nil {
			f.Bulan = ""
		}
	}
	f.Tipe = strings.TrimSpace(f.Tipe)
	switch f.Tipe {
	case model.MutasiSetoran, model.MutasiTarik, model.MutasiIuranBulanan, model.MutasiBayarTunggakan:
	default:
		f.Tipe = ""
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = limitDefaultMutasi
	}
	if f.Limit > limitMaksMutasi {
		f.Limit = limitMaksMutasi
	}
	return f
}

// BukuTabungan mengambil profil saldo nasabah + daftar mutasi terpaginasi dan terfilter.
func (s *TabunganService) BukuTabungan(ctx context.Context, nasabahID int64, f model.FilterMutasi) (model.Nasabah, model.HalamanMutasi, model.FilterMutasi, decimal.Decimal, error) {
	if nasabahID <= 0 {
		return model.Nasabah{}, model.HalamanMutasi{}, f, decimal.Zero, model.ErrNotFound
	}
	n, err := s.Nasabah.CariByID(ctx, nasabahID)
	if err != nil {
		return model.Nasabah{}, model.HalamanMutasi{}, f, decimal.Zero, err
	}
	f = rapikanFilterMutasi(f, s.lokasi())
	data, total, err := s.Mutasi.DaftarByNasabah(ctx, nasabahID, f, s.lokasi())
	if err != nil {
		return model.Nasabah{}, model.HalamanMutasi{}, f, decimal.Zero, err
	}
	minSaldo, err := s.batasMinSaldo(ctx)
	if err != nil {
		return model.Nasabah{}, model.HalamanMutasi{}, f, decimal.Zero, err
	}
	hal := model.HalamanMutasi{Data: data, Total: total, Page: f.Page, Limit: f.Limit}
	return n, hal, f, minSaldo, nil
}

var namaBulanSingkat = [...]string{
	"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

// BerandaNasabah menyiapkan 3 kartu ringkasan, grafik kontribusi 12 bulan, dan 5 aktivitas terakhir (T3.9).
func (s *TabunganService) BerandaNasabah(ctx context.Context, u model.User, tahun int) (model.NasabahBerandaView, error) {
	nasabahID, err := nasabahMilik(u)
	if err != nil {
		return model.NasabahBerandaView{}, err
	}
	n, err := s.Nasabah.CariByID(ctx, nasabahID)
	if err != nil {
		return model.NasabahBerandaView{}, err
	}

	loc := s.lokasi()
	lokal := s.sekarang().In(loc)
	tahunSekarang := lokal.Year()
	if tahun < 2020 || tahun > tahunSekarang+1 {
		tahun = tahunSekarang
	}

	totalKg, err := s.Mutasi.TotalBeratNasabah(ctx, nasabahID)
	if err != nil {
		return model.NasabahBerandaView{}, err
	}

	awalTahun := time.Date(tahun, 1, 1, 0, 0, 0, 0, loc)
	akhirTahun := awalTahun.AddDate(1, 0, 0)
	rentang, err := s.Mutasi.SetoranNasabahRentang(ctx, nasabahID, awalTahun.UTC(), akhirTahun.UTC())
	if err != nil {
		return model.NasabahBerandaView{}, err
	}

	perBulan := make([]decimal.Decimal, 13)
	for _, r := range rentang {
		bln := int(r.Tanggal.In(loc).Month())
		if bln >= 1 && bln <= 12 {
			perBulan[bln] = perBulan[bln].Add(r.BeratKg)
		}
	}

	seri := make([]model.KontribusiBulan, 0, 12)
	labels := make([]string, 0, 12)
	values := make([]float64, 0, 12)
	for m := 1; m <= 12; m++ {
		seri = append(seri, model.KontribusiBulan{
			Bulan: m,
			Label: namaBulanSingkat[m],
			Berat: perBulan[m],
		})
		labels = append(labels, namaBulanSingkat[m])
		values = append(values, perBulan[m].InexactFloat64())
	}

	payload, err := json.Marshal(struct {
		Labels []string  `json:"labels"`
		Values []float64 `json:"values"`
	}{Labels: labels, Values: values})
	if err != nil {
		return model.NasabahBerandaView{}, fmt.Errorf("marshal chart kontribusi: %w", err)
	}

	aktivitas, err := s.Mutasi.AktivitasTerakhirNasabah(ctx, nasabahID, jumlahAktivitasHome)
	if err != nil {
		return model.NasabahBerandaView{}, err
	}

	daftarTahun := make([]int, 0, 4)
	for y := tahunSekarang; y >= tahunSekarang-3; y-- {
		daftarTahun = append(daftarTahun, y)
	}

	return model.NasabahBerandaView{
		Nasabah:         n,
		TanggalHariIni:  lokal,
		TotalSampahKg:   totalKg,
		Tahun:           tahun,
		DaftarTahun:     daftarTahun,
		SeriKontribusi:  seri,
		ChartKontribusi: template.JS(payload),
		Aktivitas:       aktivitas,
	}, nil
}
