package service

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

func TestRentangBulanWIB(t *testing.T) {
	loc := time.FixedZone("WIB", 7*60*60)
	awal, akhir := rentangBulan(2026, time.November, loc)

	if got := awal.Format(time.RFC3339); got != "2026-11-01T00:00:00+07:00" {
		t.Fatalf("awal = %s", got)
	}
	if got := akhir.Format(time.RFC3339); got != "2026-12-01T00:00:00+07:00" {
		t.Fatalf("akhir = %s", got)
	}
	if got := awal.UTC().Format(time.RFC3339); got != "2026-10-31T17:00:00Z" {
		t.Fatalf("awal UTC = %s", got)
	}
}

func TestRentangBulanDesember(t *testing.T) {
	loc := time.UTC
	awal, akhir := rentangBulan(2026, time.December, loc)
	if got := akhir.Format("2006-01-02"); got != "2027-01-01" {
		t.Fatalf("akhir tahun = %s", got)
	}
	if !akhir.After(awal) {
		t.Fatal("akhir harus setelah awal")
	}
}

func TestHitungMargin(t *testing.T) {
	kasus := []struct {
		laba, pendapatan, mau string
	}{
		{"148700", "726000", "20.48"},
		{"0", "0", "0"},
		{"50000", "0", "0"},
		{"0", "100000", "0"},
		{"100000", "100000", "100"},
	}
	for _, k := range kasus {
		got := hitungMargin(decimal.RequireFromString(k.laba), decimal.RequireFromString(k.pendapatan))
		if !got.Equal(decimal.RequireFromString(k.mau)) {
			t.Fatalf("margin(%s,%s) = %s, mau %s", k.laba, k.pendapatan, got, k.mau)
		}
	}
}

func TestSusunHariMengisiHariKosong(t *testing.T) {
	loc := time.FixedZone("WIB", 7*60*60)
	mulai := time.Date(2026, 11, 12, 0, 0, 0, 0, loc)

	baris := []repository.SetoranHarian{
		{Tanggal: time.Date(2026, 11, 12, 17, 30, 0, 0, time.UTC), Berat: decimal.RequireFromString("10")},
		{Tanggal: time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC), Berat: decimal.RequireFromString("5")},
		{Tanggal: time.Date(2026, 11, 18, 4, 0, 0, 0, time.UTC), Berat: decimal.RequireFromString("2.5")},
	}

	seri := susunHari(baris, mulai, loc)
	if len(seri) != 7 {
		t.Fatalf("panjang seri = %d, mau 7", len(seri))
	}
	if seri[0].Label != "12/11" || seri[6].Label != "18/11" {
		t.Fatalf("label = %q .. %q", seri[0].Label, seri[6].Label)
	}
	if !seri[1].Berat.Equal(decimal.RequireFromString("10")) {
		t.Fatalf("13 Nov = %s, mau 10", seri[1].Berat)
	}
	if !seri[6].Berat.Equal(decimal.RequireFromString("7.5")) {
		t.Fatalf("18 Nov = %s, mau 7.5", seri[6].Berat)
	}
	for _, i := range []int{0, 2, 3, 4, 5} {
		if !seri[i].Berat.IsZero() {
			t.Fatalf("hari %d = %s, mau 0", i, seri[i].Berat)
		}
	}
}

func TestGrafikSetoranJSON(t *testing.T) {
	seri := []model.TitikHarian{
		{Label: "17/11", Berat: decimal.RequireFromString("12.5")},
		{Label: "18/11", Berat: decimal.RequireFromString("0")},
	}
	js := grafikSetoran(seri, decimal.RequireFromString("12.5"))

	var data struct {
		Labels    []string `json:"labels"`
		Values    []string `json:"values"`
		Total     string   `json:"total"`
		Highlight int      `json:"highlight"`
	}
	if err := json.Unmarshal([]byte(js), &data); err != nil {
		t.Fatalf("JSON grafik tidak valid: %v (%s)", err, js)
	}
	if len(data.Labels) != 2 || len(data.Values) != 2 {
		t.Fatalf("data grafik = %+v", data)
	}
	if data.Values[0] != "12.5" || data.Total != "12.5" {
		t.Fatalf("nilai grafik = %+v", data)
	}
	if data.Highlight != 1 {
		t.Fatalf("highlight = %d, mau 1", data.Highlight)
	}
}

func TestGrafikLabaJSON(t *testing.T) {
	baris := []model.LabaJenis{
		{Nama: "Kardus", Laba: decimal.RequireFromString("120000")},
		{Nama: "Botol PET", Laba: decimal.RequireFromString("28700")},
	}
	js := grafikLaba(baris)

	var data struct {
		Labels []string `json:"labels"`
		Values []string `json:"values"`
		Total  string   `json:"total"`
	}
	if err := json.Unmarshal([]byte(js), &data); err != nil {
		t.Fatalf("JSON grafik tidak valid: %v", err)
	}
	if data.Labels[0] != "Kardus" || data.Values[1] != "28700" || data.Total != "148700" {
		t.Fatalf("data grafik = %+v", data)
	}
}

func TestLabelBulan(t *testing.T) {
	if got := labelBulan(time.November, 2026); got != "November 2026" {
		t.Fatalf("label = %q", got)
	}
}
