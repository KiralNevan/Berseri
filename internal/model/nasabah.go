package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Nasabah adalah satu anggota bank sampah (tabel `nasabah`).
// NoInduk dipakai sebagai nomor rekening, formatnya NSB-0001.
// Saldo dan Tunggakan hanya boleh berubah lewat service transaksi
// (setoran, penarikan, iuran), tidak pernah dari form.
type Nasabah struct {
	ID        int64
	NoInduk   string
	Nama      string
	Alamat    string // NULL di DB dibaca sebagai "" (COALESCE di query)
	NoTelp    string // NULL di DB dibaca sebagai "" (COALESCE di query)
	Saldo     decimal.Decimal
	Tunggakan decimal.Decimal
	Aktif     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LabelStatus dipakai template untuk badge status.
func (n Nasabah) LabelStatus() string {
	if n.Aktif {
		return "Aktif"
	}
	return "Nonaktif"
}

// NasabahInput adalah isian form tambah/ubah nasabah oleh admin.
// Sengaja TIDAK ada Saldo, Tunggakan, dan NoInduk: ketiganya tidak boleh diisi
// dari form (mencegah mass assignment).
type NasabahInput struct {
	Nama   string
	Alamat string
	NoTelp string
	Aktif  bool
}

// Nilai status pada filter daftar nasabah (query ?status=).
const (
	StatusAktif    = "aktif"
	StatusNonaktif = "nonaktif"
)

// FilterNasabah adalah parameter pencarian di halaman daftar nasabah.
type FilterNasabah struct {
	Q      string // dicari di nama dan nomor rekening
	Status string // "", StatusAktif, atau StatusNonaktif
	Page   int    // mulai dari 1
	Limit  int    // jumlah baris per halaman (maks 100)
}

// HalamanNasabah adalah hasil daftar nasabah satu halaman + info pagination.
type HalamanNasabah struct {
	Data  []Nasabah
	Total int // jumlah semua baris yang cocok filter (bukan hanya halaman ini)
	Page  int
	Limit int
}

// TotalHalaman menghitung jumlah halaman, minimal 1 agar pagination tetap tampil rapi.
func (h HalamanNasabah) TotalHalaman() int {
	if h.Limit <= 0 || h.Total == 0 {
		return 1
	}
	return (h.Total + h.Limit - 1) / h.Limit
}

// Input mengubah data nasabah menjadi isian form edit (pre-fill form, materi
// pertemuan 9). Email & Password sengaja kosong karena hanya dipakai saat tambah.
func (n Nasabah) Input() NasabahInput {
	return NasabahInput{Nama: n.Nama, Alamat: n.Alamat, NoTelp: n.NoTelp, Aktif: n.Aktif}
}

// AkunNasabahInput adalah isian opsional di form TAMBAH nasabah oleh admin.
// Jika Email diisi, akun login nasabah ikut dibuat (API.md §5.2).
// Password tidak pernah dikirim balik ke form saat validasi gagal.
type AkunNasabahInput struct {
	Email    string
	Password string
}

// ProfilInput adalah isian form profil oleh nasabah sendiri (T2.7).
// Hanya tiga field ini yang boleh diubah nasabah; status, saldo, dan nomor
// rekening tidak ada di sini (mencegah mass assignment).
type ProfilInput struct {
	Nama   string
	Alamat string
	NoTelp string
}

// RiwayatMutasi adalah ringkasan satu baris mutasi saldo untuk halaman detail
// nasabah (5 mutasi terakhir). Data mutasi sendiri dibuat oleh service anggota C.
type RiwayatMutasi struct {
	ID         int64
	Tipe       string
	Nominal    decimal.Decimal
	SaldoAkhir decimal.Decimal
	Keterangan string
	CreatedAt  time.Time
}

// LabelTipe mengubah kode tipe mutasi menjadi teks yang mudah dibaca.
func (m RiwayatMutasi) LabelTipe() string {
	switch m.Tipe {
	case "setoran":
		return "Setoran"
	case "tarik":
		return "Penarikan"
	case "iuran_bulanan":
		return "Iuran bulanan"
	case "bayar_tunggakan":
		return "Bayar tunggakan"
	}
	return m.Tipe
}

// NasabahDetail adalah data halaman detail nasabah (admin) dan profil (nasabah).
type NasabahDetail struct {
	Nasabah
	EmailAkun string          // "" jika nasabah belum punya akun login
	Mutasi    []RiwayatMutasi // 5 mutasi terakhir (kosong di halaman profil)
}
