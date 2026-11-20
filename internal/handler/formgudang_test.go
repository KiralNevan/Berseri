package handler

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

// postForm membuat request POST berisi form urlencoded, seperti browser.
func postForm(v url.Values) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(v.Encode()))
	r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	return r
}

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

// ---------------------------------------------------------------- pemilahan

func formPemilahanValid() url.Values {
	return url.Values{
		"jenis_sampah_campur_id": {"1"},
		"berat_campur_kg":        {"50"},
		"berat_residu_kg":        {"5"},
		"keterangan":             {"  Pilah rutin  "},
		"jenis_sampah_id":        {"2", "3", ""},
		"berat_hasil_kg":         {"20,5", "15", ""}, // baris ke-3 kosong
	}
}

func TestPemilahanDariForm_Sukses(t *testing.T) {
	form, in, err := pemilahanDariForm(postForm(formPemilahanValid()))
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if in.JenisCampurID != 1 || !in.BeratCampurKg.Equal(dec("50")) || !in.BeratResiduKg.Equal(dec("5")) {
		t.Errorf("input salah: %+v", in)
	}
	if in.Keterangan != "Pilah rutin" {
		t.Errorf("keterangan %q harus di-trim", in.Keterangan)
	}
	if len(in.Hasil) != 2 { // baris kosong dilewati
		t.Fatalf("jumlah hasil %d, harapan 2", len(in.Hasil))
	}
	if !in.Hasil[0].BeratKg.Equal(dec("20.5")) {
		t.Errorf("koma desimal gagal: %s", in.Hasil[0].BeratKg)
	}
	if len(form.Hasil) != 3 {
		t.Errorf("form mentah harus menyimpan 3 baris, dapat %d", len(form.Hasil))
	}
}

func TestPemilahanDariForm_ResidukosongSamaDenganNol(t *testing.T) {
	v := formPemilahanValid()
	v.Set("berat_residu_kg", "")
	_, in, err := pemilahanDariForm(postForm(v))
	if err != nil || !in.BeratResiduKg.IsZero() {
		t.Errorf("err=%v residu=%s", err, in.BeratResiduKg)
	}
}

func TestPemilahanDariForm_Gagal(t *testing.T) {
	kasus := []struct {
		nama  string
		ubah  func(v url.Values)
		pesan string
	}{
		{"campur kosong", func(v url.Values) { v.Set("jenis_sampah_campur_id", "") }, "pilih jenis sampah campur"},
		{"berat bukan angka", func(v url.Values) { v.Set("berat_campur_kg", "abc") }, "format angka"},
		{"tiga desimal", func(v url.Values) { v.Set("berat_campur_kg", "1.234") }, "2 angka"},
		{"panjang tidak sama", func(v url.Values) { v["berat_hasil_kg"] = []string{"1"} }, "tidak lengkap"},
		{"baris setengah", func(v url.Values) {
			v["jenis_sampah_id"] = []string{"2"}
			v["berat_hasil_kg"] = []string{""}
		}, "belum lengkap"},
		{"keterangan panjang", func(v url.Values) { v.Set("keterangan", strings.Repeat("a", 256)) }, "255"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			v := formPemilahanValid()
			k.ubah(v)
			form, _, err := pemilahanDariForm(postForm(v))
			if err == nil || !strings.Contains(err.Error(), k.pesan) {
				t.Errorf("error %v, harus memuat %q", err, k.pesan)
			}
			// Form mentah harus tetap terisi supaya bisa ditampilkan ulang.
			if k.nama != "campur kosong" && form.JenisCampurID != "1" {
				t.Errorf("form mentah harus menyimpan isian lama, dapat %+v", form)
			}
		})
	}
}

// ---------------------------------------------------------------- penjualan

var sekarang = time.Date(2026, 11, 18, 3, 30, 0, 0, time.UTC) // 10:30 WIB

func formPenjualanValid() url.Values {
	return url.Values{
		"nama_pengepul":   {"CV Maju Jaya"},
		"tanggal":         {"2026-11-17"},
		"jenis_sampah_id": {"2", "3"},
		"berat_kg":        {"100", "7,5"},
		"harga_jual_kg":   {"1800", ""}, // baris 2 pakai harga master
	}
}

func TestPenjualanDariForm_Sukses(t *testing.T) {
	_, in, err := penjualanDariForm(postForm(formPenjualanValid()), sekarang)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if in.NamaPengepul != "CV Maju Jaya" || len(in.Baris) != 2 {
		t.Fatalf("input salah: %+v", in)
	}
	if !in.Baris[0].HargaJualKg.Valid || !in.Baris[0].HargaJualKg.Decimal.Equal(dec("1800")) {
		t.Errorf("harga baris 1 salah: %+v", in.Baris[0].HargaJualKg)
	}
	if in.Baris[1].HargaJualKg.Valid {
		t.Errorf("harga baris 2 kosong -> Valid harus false")
	}
	if !in.Baris[1].BeratKg.Equal(dec("7.5")) {
		t.Errorf("berat %s", in.Baris[1].BeratKg)
	}
	// Tanggal 17 Nov dengan jam sekarang WIB (10:30).
	if y, m, d := in.Tanggal.Date(); y != 2026 || m != time.November || d != 17 || in.Tanggal.Hour() != 10 {
		t.Errorf("tanggal %v", in.Tanggal)
	}
}

func TestPenjualanDariForm_TanggalKosongPakaiSekarang(t *testing.T) {
	v := formPenjualanValid()
	v.Set("tanggal", "")
	_, in, err := penjualanDariForm(postForm(v), sekarang)
	if err != nil || !in.Tanggal.Equal(sekarang) {
		t.Errorf("err=%v tanggal=%v", err, in.Tanggal)
	}
}

func TestPenjualanDariForm_TanpaKolomHarga(t *testing.T) {
	v := formPenjualanValid()
	v.Del("harga_jual_kg")
	_, in, err := penjualanDariForm(postForm(v), sekarang)
	if err != nil || in.Baris[0].HargaJualKg.Valid {
		t.Errorf("err=%v baris=%+v", err, in.Baris[0])
	}
}

func TestPenjualanDariForm_Gagal(t *testing.T) {
	kasus := []struct {
		nama  string
		ubah  func(v url.Values)
		pesan string
	}{
		{"pengepul kosong", func(v url.Values) { v.Set("nama_pengepul", "  ") }, "pengepul"},
		{"pengepul panjang", func(v url.Values) { v.Set("nama_pengepul", strings.Repeat("x", 101)) }, "pengepul"},
		{"tanggal salah format", func(v url.Values) { v.Set("tanggal", "17/11/2026") }, "YYYY-MM-DD"},
		{"tanggal terlalu maju", func(v url.Values) { v.Set("tanggal", "2026-12-01") }, "7 hari"},
		{"berat bukan angka", func(v url.Values) { v["berat_kg"] = []string{"x", "1"} }, "baris 1 berat"},
		{"harga tiga desimal ditolak", func(v url.Values) {
			v["harga_jual_kg"] = []string{"1.234", ""}
		}, "harga jual"},
		{"panjang harga tidak sama", func(v url.Values) { v["harga_jual_kg"] = []string{"1"} }, "tidak lengkap"},
		{"baris setengah", func(v url.Values) {
			v["jenis_sampah_id"] = []string{"2", ""}
			v["berat_kg"] = []string{"1", "5"}
		}, "belum lengkap"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			v := formPenjualanValid()
			k.ubah(v)
			_, _, err := penjualanDariForm(postForm(v), sekarang)
			if err == nil || !strings.Contains(err.Error(), k.pesan) {
				t.Errorf("error %v, harus memuat %q", err, k.pesan)
			}
		})
	}
}
