package service

import (
	"testing"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// Kasus U-13 di TESTING.md: pemilahan valid.
// campur 20 kg; hasil 10,5 + 7; residu 2,5 -> total 20; hasil +17,5.
func TestTestingMD_U13_PemilahanValid(t *testing.T) {
	stok := map[int64]StokJenis{
		1: {ID: 1, Nama: "Plastik Campur", Kategori: "campur", StokKg: dec("20"), NilaiStok: dec("20000")},
		2: {ID: 2, Nama: "PET", Kategori: "terpilah", StokKg: dec("0"), NilaiStok: dec("0")},
		3: {ID: 3, Nama: "HDPE", Kategori: "terpilah", StokKg: dec("0"), NilaiStok: dec("0")},
	}
	in := model.PemilahanInput{
		JenisCampurID: 1,
		BeratCampurKg: dec("20"),
		BeratResiduKg: dec("2.5"),
		Hasil: []model.PemilahanHasilInput{
			{JenisID: 2, BeratKg: dec("10.5")},
			{JenisID: 3, BeratKg: dec("7")},
		},
	}
	got, err := HitungPemilahan(in, stok)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if !got.StokCampurBaru.IsZero() {
		t.Errorf("stok campur baru %s, harapan 0 (turun 20)", got.StokCampurBaru)
	}
	tambah := decimal.Zero
	for _, h := range got.Hasil {
		tambah = tambah.Add(h.BeratKg)
	}
	if !tambah.Equal(dec("17.5")) {
		t.Errorf("stok hasil bertambah %s, harapan 17.5", tambah)
	}
	// Seluruh nilai campur (20000) habis dialokasikan ke hasil, tanpa sisa.
	alokasi := decimal.Zero
	for _, h := range got.Hasil {
		alokasi = alokasi.Add(h.NilaiAlokasi)
	}
	if !alokasi.Equal(dec("20000")) {
		t.Errorf("total alokasi %s, harapan 20000", alokasi)
	}
}

// Kasus U-17 di TESTING.md: penjualan valid.
// stok 120; jual 116; avg 1.300; harga 1.800 -> HPP 150.800; laba 58.000; stok 4.
func TestTestingMD_U17_PenjualanValid(t *testing.T) {
	stok := map[int64]StokJenis{
		1: {ID: 1, Nama: "PET", Kategori: "terpilah", StokKg: dec("120"), NilaiStok: dec("156000")},
	}
	in := model.PenjualanInput{
		NamaPengepul: "CV Contoh",
		Baris: []model.PenjualanBarisInput{
			{JenisID: 1, BeratKg: dec("116"), HargaJualKg: decimal.NewNullDecimal(dec("1800"))},
		},
	}
	got, err := HitungPenjualan(in, stok)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	b := got.Baris[0]
	cek := map[string][2]decimal.Decimal{
		"avg":        {b.HargaBeliRata2, dec("1300")},
		"HPP":        {b.HPP, dec("150800")},
		"laba":       {b.Laba, dec("58000")},
		"stok baru":  {b.StokBaruKg, dec("4")},
		"nilai baru": {b.NilaiStokBaru, dec("5200")}, // sesuai TESTING.md §3.4
	}
	for nama, p := range cek {
		if !p[0].Equal(p[1]) {
			t.Errorf("%s: dapat %s, harapan %s", nama, p[0], p[1])
		}
	}
}
