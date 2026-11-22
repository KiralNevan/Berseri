package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Kategori jenis sampah, sama dengan ENUM di tabel `jenis_sampah`.
const (
	KategoriTerpilah = "terpilah"
	KategoriCampur   = "campur"
)

// JenisSampah adalah master jenis sampah beserta harga dan stok gudang.
// StokKg dan NilaiStok hanya berubah lewat setoran, pemilahan, dan penjualan
// (tidak bisa diubah manual dari form master).
type JenisSampah struct {
	ID        int64
	Kode      string
	Nama      string
	Kategori  string
	HargaBeli decimal.Decimal // harga per kg dari nasabah
	HargaJual decimal.Decimal // harga per kg ke pengepul
	StokKg    decimal.Decimal
	NilaiStok decimal.Decimal // total biaya perolehan stok (ADR-004)
	Aktif     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// AvgCost adalah harga beli rata-rata per kg (weighted average cost, ADR-004):
// nilai_stok / stok_kg. Mengembalikan 0 jika stok kosong agar tidak membagi nol.
// Pembulatan diserahkan ke pemanggil (service penjualan/pemilahan).
func (j JenisSampah) AvgCost() decimal.Decimal {
	if j.StokKg.IsZero() {
		return decimal.Zero
	}
	return j.NilaiStok.Div(j.StokKg)
}

// LabelKategori dipakai template untuk badge kategori.
func (j JenisSampah) LabelKategori() string {
	if j.Kategori == KategoriCampur {
		return "Campur"
	}
	return "Terpilah"
}

// JenisInput adalah isian form tambah/ubah jenis sampah (API.md §6.2).
// Harga disimpan sebagai string apa adanya dari form supaya nilai lama bisa
// ditampilkan lagi saat validasi gagal; service yang mengubahnya ke decimal.
// StokKg dan NilaiStok sengaja tidak ada (tidak boleh diisi dari form).
type JenisInput struct {
	Kode      string // hanya dipakai saat tambah; tidak bisa diubah setelah dibuat
	Nama      string
	Kategori  string
	HargaBeli string
	HargaJual string
	Aktif     bool
}

// Input mengubah jenis sampah menjadi isian form edit (pre-fill).
func (j JenisSampah) Input() JenisInput {
	return JenisInput{
		Kode:      j.Kode,
		Nama:      j.Nama,
		Kategori:  j.Kategori,
		HargaBeli: j.HargaBeli.StringFixed(2),
		HargaJual: j.HargaJual.StringFixed(2),
		Aktif:     j.Aktif,
	}
}

// LabelStatus dipakai template untuk badge status.
func (j JenisSampah) LabelStatus() string {
	if j.Aktif {
		return "Aktif"
	}
	return "Nonaktif"
}

// FilterJenis adalah parameter filter di halaman daftar jenis sampah (API.md §6.1).
type FilterJenis struct {
	Kategori string // "", KategoriTerpilah, atau KategoriCampur
	Q        string // dicari di kode dan nama
	Aktif    string // "", "1" (aktif), atau "0" (nonaktif)
}
