package model

import (
	"html/template"
	"time"

	"github.com/shopspring/decimal"
)

type TitikHarian struct {
	Tanggal time.Time
	Label   string
	Berat   decimal.Decimal
}

type BarisStok struct {
	ID   int64
	Kode string
	Nama string
	Stok decimal.Decimal
}

type SetoranRingkas struct {
	ID                int64
	NoSetoran         string
	Tanggal           time.Time
	NamaNasabah       string
	TotalNilai        decimal.Decimal
	PotonganTunggakan decimal.Decimal
	SaldoMasuk        decimal.Decimal
}

type LabaJenis struct {
	ID         int64
	Kode       string
	Nama       string
	BeratJual  decimal.Decimal
	Pendapatan decimal.Decimal
	HPP        decimal.Decimal
	Laba       decimal.Decimal
	Margin     decimal.Decimal
}

type DashboardView struct {
	PageData
	LabaBulan        decimal.Decimal
	Pendapatan       decimal.Decimal
	Margin           decimal.Decimal
	TotalStok        decimal.Decimal
	NilaiStok        decimal.Decimal
	TotalSaldo       decimal.Decimal
	Tunggakan        decimal.Decimal
	SeriSetoran      []TitikHarian
	TotalSetoran     decimal.Decimal
	StokTeratas      []BarisStok
	SetoranBaru      []SetoranRingkas
	ChartSetoran     template.JS
	ChartStok        template.JS
	Bulan            string
	PeriodeLabel     string
	RentangHariLabel string
}

type LaporanView struct {
	PageData
	Bulan           string
	LabelBulan      string
	PesanFilter     string
	Pendapatan      decimal.Decimal
	HPP             decimal.Decimal
	Laba            decimal.Decimal
	Margin          decimal.Decimal
	Baris           []LabaJenis
	TotalBerat      decimal.Decimal
	TotalPendapatan decimal.Decimal
	TotalHPP        decimal.Decimal
	TotalLaba       decimal.Decimal
	TotalMargin     decimal.Decimal
	TanggalCetak    time.Time
	ChartLaba       template.JS
}

func (v LaporanView) Kosong() bool {
	return len(v.Baris) == 0
}
