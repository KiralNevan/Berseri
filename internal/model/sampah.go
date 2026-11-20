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
