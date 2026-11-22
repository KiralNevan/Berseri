package service

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/shopspring/decimal"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

// SampahService berisi aturan bisnis master jenis sampah & harga (T2.5).
type SampahService struct {
	DB   *sql.DB
	Repo *repository.SampahRepo
}

// polaKode: kode jenis hanya huruf besar dan angka, misalnya KRD, PET, PP1.
var polaKode = regexp.MustCompile(`^[A-Z0-9]+$`)

// hargaMaks adalah batas kolom DECIMAL(10,2): 99.999.999,99.
var hargaMaks = decimal.RequireFromString("99999999.99")

// rapikanJenisInput membuang spasi dan membuat kode menjadi huruf besar.
func rapikanJenisInput(in model.JenisInput) model.JenisInput {
	in.Kode = strings.ToUpper(strings.TrimSpace(in.Kode))
	in.Nama = strings.TrimSpace(in.Nama)
	in.Kategori = strings.TrimSpace(in.Kategori)
	in.HargaBeli = strings.TrimSpace(in.HargaBeli)
	in.HargaJual = strings.TrimSpace(in.HargaJual)
	return in
}

// parseHarga mengubah isian harga menjadi decimal. Koma desimal diterima
// ("1300,50" sama dengan "1300.50"). Mengembalikan pesan error bila tidak valid.
func parseHarga(s, label string) (decimal.Decimal, string) {
	if s == "" {
		return decimal.Zero, label + " wajib diisi."
	}
	d, err := decimal.NewFromString(strings.ReplaceAll(s, ",", "."))
	if err != nil {
		return decimal.Zero, label + " harus berupa angka (tanpa Rp dan titik ribuan)."
	}
	switch {
	case d.IsNegative():
		return decimal.Zero, label + " tidak boleh negatif."
	case !d.Equal(d.Round(2)):
		return decimal.Zero, label + " maksimal 2 angka desimal."
	case d.GreaterThan(hargaMaks):
		return decimal.Zero, label + " terlalu besar."
	}
	return d, ""
}

// parseJenis memeriksa SEMUA field sekaligus lalu mengembalikan data yang sudah
// diubah ke tipe yang benar. Kode hanya diperiksa saat tambah (baru = true),
// karena kode tidak bisa diubah setelah dibuat.
func parseJenis(in model.JenisInput, baru bool) (model.JenisSampah, map[string]string) {
	in = rapikanJenisInput(in)
	errs := map[string]string{}

	if baru {
		panjang := utf8.RuneCountInString(in.Kode)
		switch {
		case in.Kode == "":
			errs["kode"] = "Kode wajib diisi."
		case panjang < 2 || panjang > 20:
			errs["kode"] = "Kode 2–20 karakter."
		case !polaKode.MatchString(in.Kode):
			errs["kode"] = "Kode hanya boleh huruf dan angka tanpa spasi."
		}
	}

	switch {
	case in.Nama == "":
		errs["nama"] = "Nama wajib diisi."
	case utf8.RuneCountInString(in.Nama) > 50:
		errs["nama"] = "Nama maksimal 50 karakter."
	}

	if in.Kategori != model.KategoriTerpilah && in.Kategori != model.KategoriCampur {
		errs["kategori"] = "Pilih kategori terpilah atau campur."
	}

	hargaBeli, pesan := parseHarga(in.HargaBeli, "Harga beli")
	if pesan != "" {
		errs["harga_beli"] = pesan
	}
	hargaJual, pesan := parseHarga(in.HargaJual, "Harga jual")
	if pesan != "" {
		errs["harga_jual"] = pesan
	}

	return model.JenisSampah{
		Kode:      in.Kode,
		Nama:      in.Nama,
		Kategori:  in.Kategori,
		HargaBeli: hargaBeli,
		HargaJual: hargaJual,
		Aktif:     in.Aktif,
	}, errs
}

// ValidasiJenis mengembalikan semua pesan error per field (kunci = nama field form).
// Map kosong berarti valid. Diekspor agar handler bisa menampilkan semua error
// sekaligus; service tetap memeriksa ulang sebagai pengaman.
func ValidasiJenis(in model.JenisInput, baru bool) map[string]string {
	_, errs := parseJenis(in, baru)
	return errs
}

// errorPertama mengubah map error menjadi *ValidasiError untuk field pertama
// sesuai urutan form, atau nil jika tidak ada error.
func errorPertama(errs map[string]string, urutan ...string) error {
	for _, field := range urutan {
		if pesan, ada := errs[field]; ada {
			return &ValidasiError{Field: field, Pesan: pesan}
		}
	}
	return nil
}

var urutanFieldJenis = []string{"kode", "nama", "kategori", "harga_beli", "harga_jual"}

// Daftar mengambil jenis sampah sesuai filter. Nilai filter yang tidak dikenal
// dianggap "semua" supaya URL yang diketik asal tidak membuat error.
func (s *SampahService) Daftar(ctx context.Context, f model.FilterJenis) ([]model.JenisSampah, error) {
	f.Q = strings.TrimSpace(f.Q)
	if f.Kategori != model.KategoriTerpilah && f.Kategori != model.KategoriCampur {
		f.Kategori = ""
	}
	if f.Aktif != "1" && f.Aktif != "0" {
		f.Aktif = ""
	}
	return s.Repo.Daftar(ctx, f)
}

// DaftarAktif mengambil semua jenis aktif (katalog harga & form setoran).
func (s *SampahService) DaftarAktif(ctx context.Context) ([]model.JenisSampah, error) {
	return s.Repo.DaftarAktif(ctx)
}

// Detail mengambil satu jenis; model.ErrNotFound jika tidak ada atau sudah dihapus.
func (s *SampahService) Detail(ctx context.Context, id int64) (model.JenisSampah, error) {
	return s.Repo.CariByID(ctx, id)
}

// Tambah membuat jenis sampah baru. Stok awal 0. Kode disimpan huruf besar.
func (s *SampahService) Tambah(ctx context.Context, in model.JenisInput, adminID int64) (model.JenisSampah, error) {
	j, errs := parseJenis(in, true)
	if err := errorPertama(errs, urutanFieldJenis...); err != nil {
		return model.JenisSampah{}, err
	}

	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		id, err := s.Repo.Tambah(ctx, tx, j)
		if err != nil {
			return err
		}
		j, err = s.Repo.GetForUpdate(ctx, tx, id)
		return err
	})
	if errors.Is(err, repository.ErrKodeDipakai) {
		return model.JenisSampah{}, &ValidasiError{Field: "kode", Pesan: "Kode sudah dipakai jenis lain."}
	}
	if err != nil {
		return model.JenisSampah{}, err
	}

	slog.InfoContext(ctx, "jenis sampah dibuat",
		"request_id", middleware.ReqID(ctx), "jenis_id", j.ID, "kode", j.Kode, "admin_id", adminID)
	return j, nil
}

// Ubah memperbarui nama, kategori, harga, dan status. Kode, stok, dan nilai stok
// tidak ikut berubah. Harga baru hanya berlaku untuk transaksi berikutnya karena
// transaksi lama menyimpan snapshot harga di tabel detailnya.
//
// Kategori jenis yang sudah dipakai transaksi tidak boleh diganti: pemilahan
// bergantung pada kategori campur/terpilah, jadi riwayatnya bisa jadi tidak masuk akal.
func (s *SampahService) Ubah(ctx context.Context, id int64, in model.JenisInput, adminID int64) error {
	baru, errs := parseJenis(in, false)
	if err := errorPertama(errs, urutanFieldJenis...); err != nil {
		return err
	}

	var lama model.JenisSampah
	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		var err error
		lama, err = s.Repo.GetForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if lama.Kategori != baru.Kategori {
			dipakai, err := s.Repo.DipakaiTransaksi(ctx, tx, id)
			if err != nil {
				return err
			}
			if dipakai {
				return &ValidasiError{Field: "kategori",
					Pesan: "Kategori tidak dapat diubah karena jenis ini sudah dipakai transaksi."}
			}
		}
		baru.ID = id
		return s.Repo.Ubah(ctx, tx, baru)
	})
	if err != nil {
		return err
	}

	// Perubahan harga dicatat lengkap (lama → baru) sebagai jejak audit.
	slog.InfoContext(ctx, "jenis sampah diubah",
		"request_id", middleware.ReqID(ctx), "jenis_id", id, "kode", lama.Kode, "admin_id", adminID,
		"harga_beli_lama", lama.HargaBeli.StringFixed(2), "harga_beli_baru", baru.HargaBeli.StringFixed(2),
		"harga_jual_lama", lama.HargaJual.StringFixed(2), "harga_jual_baru", baru.HargaJual.StringFixed(2),
		"aktif", baru.Aktif)
	return nil
}

// Hapus mengarsipkan jenis sampah (soft delete). Jenis yang sudah dipakai
// transaksi ditolak dengan model.ErrConflict: ia hanya boleh dinonaktifkan.
func (s *SampahService) Hapus(ctx context.Context, id int64, adminID int64) error {
	var kode string
	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		j, err := s.Repo.GetForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		kode = j.Kode
		dipakai, err := s.Repo.DipakaiTransaksi(ctx, tx, id)
		if err != nil {
			return err
		}
		if dipakai {
			return model.ErrConflict
		}
		return s.Repo.HapusSoft(ctx, tx, id)
	})
	if err != nil {
		return err
	}

	slog.InfoContext(ctx, "jenis sampah dihapus (soft delete)",
		"request_id", middleware.ReqID(ctx), "jenis_id", id, "kode", kode, "admin_id", adminID)
	return nil
}
