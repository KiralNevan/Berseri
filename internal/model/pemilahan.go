package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// ---------------------------------------------------------------------------
// 1) FORM MENTAH — semua string.
//    Dipakai untuk menampilkan ulang form (dengan isian lama) saat validasi
//    gagal, karena kita tidak boleh kehilangan apa yang diketik pengguna.
// ---------------------------------------------------------------------------

// PemilahanForm adalah isian form pemilahan apa adanya (belum divalidasi).
type PemilahanForm struct {
	JenisCampurID string
	BeratCampurKg string
	BeratResiduKg string
	Keterangan    string
	Hasil         []PemilahanHasilForm
}

// PemilahanHasilForm adalah satu baris "jenis hasil" di form.
type PemilahanHasilForm struct {
	JenisID string
	BeratKg string
}

// ---------------------------------------------------------------------------
// 2) INPUT TERVALIDASI FORMAT — angka sudah berupa decimal.
//    Aturan bisnis (stok cukup, total, dll.) dicek di service.
// ---------------------------------------------------------------------------

// PemilahanInput adalah data pemilahan yang sudah di-parse dari form.
type PemilahanInput struct {
	JenisCampurID int64
	BeratCampurKg decimal.Decimal
	BeratResiduKg decimal.Decimal
	Keterangan    string
	Hasil         []PemilahanHasilInput
}

// PemilahanHasilInput adalah satu jenis hasil pemilahan.
type PemilahanHasilInput struct {
	JenisID int64
	BeratKg decimal.Decimal
}

// ---------------------------------------------------------------------------
// 3) ENTITAS DATABASE — cermin tabel `pemilahan` dan `pemilahan_detail`.
// ---------------------------------------------------------------------------

// Pemilahan mencerminkan satu baris tabel pemilahan.
type Pemilahan struct {
	ID              int64
	JenisCampurID   int64
	JenisCampurKode string // hasil JOIN, untuk tampilan riwayat
	JenisCampurNama string // hasil JOIN, untuk tampilan riwayat
	BeratCampurKg   decimal.Decimal
	BeratResiduKg   decimal.Decimal
	NilaiCampur     decimal.Decimal // biaya bahan campur yang dialokasikan
	Keterangan      string
	Tanggal         time.Time
	CreatedBy       *int64
	Detail          []PemilahanDetail
}

// PemilahanDetail mencerminkan satu baris tabel pemilahan_detail.
type PemilahanDetail struct {
	ID           int64
	PemilahanID  int64
	JenisID      int64
	JenisKode    string // hasil JOIN
	JenisNama    string // hasil JOIN
	BeratKg      decimal.Decimal
	NilaiAlokasi decimal.Decimal
}

// TotalHasilKg menjumlahkan berat semua jenis hasil (tanpa residu).
func (p Pemilahan) TotalHasilKg() decimal.Decimal {
	total := decimal.Zero
	for _, d := range p.Detail {
		total = total.Add(d.BeratKg)
	}
	return total
}

// SusutKg = berat campur - total hasil - residu (bobot yang "hilang").
func (p Pemilahan) SusutKg() decimal.Decimal {
	return p.BeratCampurKg.Sub(p.TotalHasilKg()).Sub(p.BeratResiduKg)
}
