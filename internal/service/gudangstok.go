package service

import (
	"errors"
	"fmt"
	"time"

	"github.com/shopspring/decimal"
)

// StokJenis adalah "foto" satu jenis sampah di gudang pada saat dihitung.
// Nantinya service mengisinya dari baris jenis_sampah yang sudah di-lock
// (GetManyForUpdate), lalu fungsi hitung di bawah memakainya tanpa
// menyentuh database sama sekali.
type StokJenis struct {
	ID        int64
	Kode      string
	Nama      string
	Kategori  string // "terpilah" atau "campur"
	StokKg    decimal.Decimal
	NilaiStok decimal.Decimal
	HargaJual decimal.Decimal // harga jual master (default penjualan)
}

// ErrJenisGudangTidakDitemukan muncul jika id jenis tidak ada di data stok.
var ErrJenisGudangTidakDitemukan = errors.New("Jenis sampah tidak ditemukan")

// lokasiWIBGudang mengembalikan zona WIB (UTC+7). Dipakai FixedZone supaya
// tidak bergantung pada database zona waktu di Windows.
func lokasiWIBGudang() *time.Location {
	return time.FixedZone("WIB", 7*60*60)
}

// FormatNomorFaktur membuat nomor faktur penjualan: INV-YYYYMMDD-NNNN.
// Tanggal memakai WIB (aturan BR-15). urut berasal dari counter di database.
func FormatNomorFaktur(tgl time.Time, urut int64) string {
	return fmt.Sprintf("INV-%s-%04d", tgl.In(lokasiWIBGudang()).Format("20060102"), urut)
}
