package model

import "github.com/shopspring/decimal"

type StokGudang struct {
	ID        int64
	Kode      string
	Nama      string
	Kategori  string // "terpilah" atau "campur"
	HargaJual decimal.Decimal
	StokKg    decimal.Decimal
	NilaiStok decimal.Decimal
}

func (s StokGudang) HargaRata2() decimal.Decimal {
	if !s.StokKg.IsPositive() {
		return decimal.Zero
	}
	return s.NilaiStok.Div(s.StokKg).Round(2)
}

type StokHalaman struct {
	Baris       []StokGudang
	JumlahJenis int
	TotalKg     decimal.Decimal
	TotalNilai  decimal.Decimal
}

type Paging struct {
	Halaman      int // halaman aktif, mulai 1
	TotalHalaman int
	Total        int // jumlah seluruh data
}

func (p Paging) AdaSebelumnya() bool { return p.Halaman > 1 }
func (p Paging) AdaBerikutnya() bool { return p.Halaman < p.TotalHalaman }
func (p Paging) Sebelumnya() int     { return p.Halaman - 1 }
func (p Paging) Berikutnya() int     { return p.Halaman + 1 }
