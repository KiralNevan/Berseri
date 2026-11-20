package service

import (
	"errors"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// stokContoh menyiapkan data stok yang dipakai di banyak test.
func stokContoh() map[int64]StokJenis {
	return map[int64]StokJenis{
		1: {ID: 1, Kode: "PLC", Nama: "Plastik Campur", Kategori: "campur",
			StokKg: dec("100"), NilaiStok: dec("100000"), HargaJual: dec("0")},
		2: {ID: 2, Kode: "PET", Nama: "Botol PET", Kategori: "terpilah",
			StokKg: dec("120"), NilaiStok: dec("150000"), HargaJual: dec("1800")},
		3: {ID: 3, Kode: "HDP", Nama: "HDPE", Kategori: "terpilah",
			StokKg: dec("10"), NilaiStok: dec("12000"), HargaJual: dec("1500")},
		4: {ID: 4, Kode: "PP", Nama: "Plastik PP", Kategori: "terpilah",
			StokKg: dec("0"), NilaiStok: dec("0"), HargaJual: dec("1200")},
	}
}

// ---------------------------------------------------------------- pemilahan

func inputPemilahan() model.PemilahanInput {
	return model.PemilahanInput{
		JenisCampurID: 1,
		BeratCampurKg: dec("50"),
		BeratResiduKg: dec("5"),
		Hasil: []model.PemilahanHasilInput{
			{JenisID: 2, BeratKg: dec("20")},
			{JenisID: 3, BeratKg: dec("15")},
			{JenisID: 4, BeratKg: dec("10")},
		},
	}
}

func TestHitungPemilahan_Sukses(t *testing.T) {
	got, err := HitungPemilahan(inputPemilahan(), stokContoh())
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if !got.BiayaCampur.Equal(dec("50000")) {
		t.Errorf("biaya campur %s, harapan 50000", got.BiayaCampur)
	}
	if !got.StokCampurBaru.Equal(dec("50")) || !got.NilaiCampurBaru.Equal(dec("50000")) {
		t.Errorf("campur baru %s kg / %s", got.StokCampurBaru, got.NilaiCampurBaru)
	}
	if !got.SusutKg.IsZero() { // 50 - 45 - 5 = 0
		t.Errorf("susut %s, harapan 0", got.SusutKg)
	}

	want := []string{"22222.22", "16666.67", "11111.11"}
	total := decimal.Zero
	for i, w := range want {
		if !got.Hasil[i].NilaiAlokasi.Equal(dec(w)) {
			t.Errorf("alokasi %d: %s, harapan %s", i, got.Hasil[i].NilaiAlokasi, w)
		}
		total = total.Add(got.Hasil[i].NilaiAlokasi)
	}
	if !total.Equal(got.BiayaCampur) {
		t.Errorf("total alokasi %s != biaya %s", total, got.BiayaCampur)
	}
	// stok PET: 120 + 20 = 140; nilai: 150000 + 22222.22
	if !got.Hasil[0].StokBaruKg.Equal(dec("140")) || !got.Hasil[0].NilaiBaru.Equal(dec("172222.22")) {
		t.Errorf("stok PET baru %s / %s", got.Hasil[0].StokBaruKg, got.Hasil[0].NilaiBaru)
	}
}

func TestHitungPemilahan_Susut(t *testing.T) {
	in := inputPemilahan()
	in.BeratResiduKg = dec("2") // 50 - 45 - 2 = 3 kg susut
	got, err := HitungPemilahan(in, stokContoh())
	if err != nil {
		t.Fatal(err)
	}
	if !got.SusutKg.Equal(dec("3")) {
		t.Errorf("susut %s, harapan 3", got.SusutKg)
	}
}

func TestHitungPemilahan_Gagal(t *testing.T) {
	kasus := []struct {
		nama string
		ubah func(in *model.PemilahanInput)
		want error
	}{
		{"jenis tidak ada", func(in *model.PemilahanInput) { in.JenisCampurID = 99 }, ErrJenisGudangTidakDitemukan},
		{"bukan campur", func(in *model.PemilahanInput) { in.JenisCampurID = 2 }, ErrPemilahanBukanCampur},
		{"berat nol", func(in *model.PemilahanInput) { in.BeratCampurKg = dec("0") }, ErrPemilahanBeratTidakValid},
		{"stok kurang", func(in *model.PemilahanInput) { in.BeratCampurKg = dec("100.01") }, ErrPemilahanStokKurang},
		{"residu negatif", func(in *model.PemilahanInput) { in.BeratResiduKg = dec("-1") }, ErrPemilahanResiduTidakValid},
		{"residu lebih", func(in *model.PemilahanInput) { in.BeratResiduKg = dec("51") }, ErrPemilahanResiduTidakValid},
		{"hasil kosong", func(in *model.PemilahanInput) { in.Hasil = nil }, ErrPemilahanHasilKosong},
		{"hasil duplikat", func(in *model.PemilahanInput) {
			in.Hasil = []model.PemilahanHasilInput{{JenisID: 2, BeratKg: dec("5")}, {JenisID: 2, BeratKg: dec("5")}}
		}, ErrPemilahanHasilDuplikat},
		{"hasil campur", func(in *model.PemilahanInput) {
			in.Hasil = []model.PemilahanHasilInput{{JenisID: 1, BeratKg: dec("5")}}
		}, ErrPemilahanHasilCampur},
		{"berat hasil nol", func(in *model.PemilahanInput) {
			in.Hasil = []model.PemilahanHasilInput{{JenisID: 2, BeratKg: dec("0")}}
		}, ErrPemilahanBeratHasil},
		{"total melebihi", func(in *model.PemilahanInput) { in.BeratResiduKg = dec("6") }, ErrPemilahanTotalLebih},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			in := inputPemilahan()
			k.ubah(&in)
			_, err := HitungPemilahan(in, stokContoh())
			if !errors.Is(err, k.want) {
				t.Errorf("error %v, harapan %v", err, k.want)
			}
		})
	}
}

func TestHitungPemilahan_ProsesSemuaStok(t *testing.T) {
	in := model.PemilahanInput{
		JenisCampurID: 1, BeratCampurKg: dec("100"),
		Hasil: []model.PemilahanHasilInput{{JenisID: 2, BeratKg: dec("100")}},
	}
	got, err := HitungPemilahan(in, stokContoh())
	if err != nil {
		t.Fatal(err)
	}
	// Seluruh stok diproses -> nilai campur habis tepat 0, tanpa sisa pecahan.
	if !got.StokCampurBaru.IsZero() || !got.NilaiCampurBaru.IsZero() {
		t.Errorf("sisa campur %s kg / %s, harapan 0 / 0", got.StokCampurBaru, got.NilaiCampurBaru)
	}
}

// ---------------------------------------------------------------- penjualan

func inputPenjualan() model.PenjualanInput {
	return model.PenjualanInput{
		NamaPengepul: "CV Maju Jaya",
		Baris: []model.PenjualanBarisInput{
			{JenisID: 2, BeratKg: dec("100"), HargaJualKg: decimal.NewNullDecimal(dec("1800"))},
		},
	}
}

func TestHitungPenjualan_Sukses(t *testing.T) {
	got, err := HitungPenjualan(inputPenjualan(), stokContoh())
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	b := got.Baris[0]
	cek := map[string][2]decimal.Decimal{
		"subtotal":         {b.Subtotal, dec("180000")},
		"harga beli rata2": {b.HargaBeliRata2, dec("1250")},
		"hpp":              {b.HPP, dec("125000")},
		"laba":             {b.Laba, dec("55000")},
		"stok baru":        {b.StokBaruKg, dec("20")},
		"nilai stok baru":  {b.NilaiStokBaru, dec("25000")},
		"total laba":       {got.TotalLaba, dec("55000")},
		"margin":           {got.Margin(), dec("30.56")},
	}
	for nama, p := range cek {
		if !p[0].Equal(p[1]) {
			t.Errorf("%s: dapat %s, harapan %s", nama, p[0], p[1])
		}
	}
}

func TestHitungPenjualan_HargaKosongPakaiMaster(t *testing.T) {
	in := inputPenjualan()
	in.Baris[0].HargaJualKg = decimal.NullDecimal{} // dikosongkan
	got, err := HitungPenjualan(in, stokContoh())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Baris[0].HargaJualKg.Equal(dec("1800")) {
		t.Errorf("harga %s, harapan 1800 (harga master)", got.Baris[0].HargaJualKg)
	}
}

func TestHitungPenjualan_JualSemuaStokNilaiHabisTepat(t *testing.T) {
	in := inputPenjualan()
	in.Baris = []model.PenjualanBarisInput{{JenisID: 3, BeratKg: dec("10")}}
	got, err := HitungPenjualan(in, stokContoh())
	if err != nil {
		t.Fatal(err)
	}
	if !got.Baris[0].HPP.Equal(dec("12000")) || !got.Baris[0].NilaiStokBaru.IsZero() {
		t.Errorf("HPP %s, nilai stok baru %s; harapan 12000 dan 0",
			got.Baris[0].HPP, got.Baris[0].NilaiStokBaru)
	}
}

func TestHitungPenjualan_LabaHeaderSamaDenganJumlahDetail(t *testing.T) {
	in := model.PenjualanInput{
		NamaPengepul: "Pengepul A",
		Baris: []model.PenjualanBarisInput{
			{JenisID: 2, BeratKg: dec("33.33")},
			{JenisID: 3, BeratKg: dec("7.77")},
		},
	}
	got, err := HitungPenjualan(in, stokContoh())
	if err != nil {
		t.Fatal(err)
	}
	jumlah := decimal.Zero
	for _, b := range got.Baris {
		jumlah = jumlah.Add(b.Laba)
	}
	if !got.TotalLaba.Equal(jumlah) {
		t.Errorf("total laba %s != jumlah detail %s", got.TotalLaba, jumlah)
	}
	if !got.TotalNilai.Sub(got.TotalHPP).Equal(got.TotalLaba) {
		t.Errorf("nilai - HPP != laba")
	}
}

func TestHitungPenjualan_Gagal(t *testing.T) {
	kasus := []struct {
		nama string
		ubah func(in *model.PenjualanInput)
		want error
	}{
		{"pengepul kosong", func(in *model.PenjualanInput) { in.NamaPengepul = "" }, ErrPenjualanPengepul},
		{"baris kosong", func(in *model.PenjualanInput) { in.Baris = nil }, ErrPenjualanBarisKosong},
		{"jenis tidak ada", func(in *model.PenjualanInput) { in.Baris[0].JenisID = 99 }, ErrJenisGudangTidakDitemukan},
		{"berat nol", func(in *model.PenjualanInput) { in.Baris[0].BeratKg = dec("0") }, ErrPenjualanBeratTidak},
		{"stok kurang", func(in *model.PenjualanInput) { in.Baris[0].BeratKg = dec("120.01") }, ErrPenjualanStokKurang},
		{"stok nol", func(in *model.PenjualanInput) { in.Baris[0].JenisID = 4 }, ErrPenjualanStokKurang},
		{"harga negatif", func(in *model.PenjualanInput) {
			in.Baris[0].HargaJualKg = decimal.NewNullDecimal(dec("-1"))
		}, ErrPenjualanHargaNegatif},
		{"jenis duplikat", func(in *model.PenjualanInput) {
			in.Baris = append(in.Baris, model.PenjualanBarisInput{JenisID: 2, BeratKg: dec("1")})
		}, ErrPenjualanDuplikat},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			in := inputPenjualan()
			k.ubah(&in)
			_, err := HitungPenjualan(in, stokContoh())
			if !errors.Is(err, k.want) {
				t.Errorf("error %v, harapan %v", err, k.want)
			}
		})
	}
}

func TestHitungPenjualan_PesanStokMemuatNamaJenis(t *testing.T) {
	in := inputPenjualan()
	in.Baris[0].BeratKg = dec("999")
	_, err := HitungPenjualan(in, stokContoh())
	if err == nil || err.Error() != "Stok tidak mencukupi untuk Botol PET" {
		t.Errorf("pesan: %v", err)
	}
}

// ------------------------------------------------------------ nomor faktur

func TestFormatNomorFaktur_MemakaiTanggalWIB(t *testing.T) {
	// 17 Nov 2026 18:00 UTC = 18 Nov 2026 01:00 WIB -> tanggal WIB 18.
	tgl := time.Date(2026, 11, 17, 18, 0, 0, 0, time.UTC)
	if got := FormatNomorFaktur(tgl, 1); got != "INV-20261118-0001" {
		t.Errorf("dapat %s", got)
	}
	if got := FormatNomorFaktur(tgl, 12345); got != "INV-20261118-12345" {
		t.Errorf("dapat %s", got)
	}
}
