package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// 1) FORM MENTAH (string) — untuk menampilkan ulang isian saat gagal validasi.
// ---------------------------------------------------------------------------

// PenjualanForm adalah isian form penjualan apa adanya.
type PenjualanForm struct {
	NamaPengepul string
	Tanggal      string // YYYY-MM-DD, boleh kosong
	Baris        []PenjualanBarisForm
}

// PenjualanBarisForm adalah satu baris jenis yang dijual.
type PenjualanBarisForm struct {
	JenisID     string
	BeratKg     string
	HargaJualKg string // boleh kosong = pakai harga master
}

// ---------------------------------------------------------------------------
// 2) INPUT TERPARSE
// ---------------------------------------------------------------------------

// PenjualanInput adalah data penjualan yang sudah di-parse dari form.
type PenjualanInput struct {
	NamaPengepul string
	Tanggal      time.Time
	Baris        []PenjualanBarisInput
}

// PenjualanBarisInput adalah satu baris penjualan.
// HargaJualKg.Valid == false berarti kolom dikosongkan -> pakai harga master.
type PenjualanBarisInput struct {
	JenisID     int64
	BeratKg     decimal.Decimal
	HargaJualKg decimal.NullDecimal
}

// ---------------------------------------------------------------------------
// 3) ENTITAS DATABASE — cermin `penjualan_pengepul` dan `penjualan_detail`.
// ---------------------------------------------------------------------------

// Penjualan mencerminkan satu baris tabel penjualan_pengepul.
type Penjualan struct {
	ID         int64
	NoFaktur   string
	Pengepul   string
	TotalNilai decimal.Decimal
	TotalHPP   decimal.Decimal
	TotalLaba  decimal.Decimal
	Tanggal    time.Time
	CreatedBy  *int64
	Detail     []PenjualanDetail
}

// PenjualanDetail mencerminkan satu baris tabel penjualan_detail.
// Semua angka adalah SNAPSHOT saat transaksi; jangan dihitung ulang dari master.
type PenjualanDetail struct {
	ID             int64
	PenjualanID    int64
	JenisID        int64
	JenisKode      string // hasil JOIN
	JenisNama      string // hasil JOIN
	BeratKg        decimal.Decimal
	HargaJualKg    decimal.Decimal
	Subtotal       decimal.Decimal
	HargaBeliRata2 decimal.Decimal
	HPP            decimal.Decimal
	Laba           decimal.Decimal
}

// Margin = laba / total nilai x 100, dibulatkan 2 desimal. 0 jika total 0.
func (p Penjualan) Margin() decimal.Decimal {
	if !p.TotalNilai.IsPositive() {
		return decimal.Zero
	}
	return p.TotalLaba.Mul(decimal.NewFromInt(100)).Div(p.TotalNilai).Round(2)
}
