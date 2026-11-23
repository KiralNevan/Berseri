package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

func newTestRenderer() *Renderer {
	return NewRenderer("../../templates", time.FixedZone("WIB", 7*60*60))
}

func TestFormatRupiah(t *testing.T) {
	kasus := []struct {
		nama  string
		input any
		akhir string
	}{
		{"ribuan", decimal.RequireFromString("26150"), "Rp 26.150"},
		{"jutaan", decimal.RequireFromString("148700"), "Rp 148.700"},
		{"nol", decimal.RequireFromString("0"), "Rp 0"},
		{"negatif", "-15000", "−Rp 15.000"},
		{"string desimal", "1300.5", "Rp 1.301"},
		{"tidak valid", "abc", "—"},
		{"nil", nil, "—"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			if got := formatRupiah(k.input, 0); got != k.akhir {
				t.Fatalf("formatRupiah(%v) = %q, mau %q", k.input, got, k.akhir)
			}
		})
	}
}

func TestFormatRupiahDuaDesimal(t *testing.T) {
	got := formatRupiah(decimal.RequireFromString("1300.5"), 2)
	if got != "Rp 1.300,50" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatKg(t *testing.T) {
	kasus := map[string]string{
		"12.5":  "12,5 kg",
		"12.00": "12 kg",
		"0.00":  "0 kg",
		"0.10":  "0,1 kg",
	}
	for input, akhir := range kasus {
		if got := formatKg(input); got != akhir {
			t.Fatalf("formatKg(%s) = %q, mau %q", input, got, akhir)
		}
	}
}

func TestFormatPersen(t *testing.T) {
	if got := formatPersen("20.5"); got != "20,5%" {
		t.Fatalf("got %q", got)
	}
	if got := formatPersen("0"); got != "0%" {
		t.Fatalf("got %q", got)
	}
}

func TestFormatTanggal(t *testing.T) {
	r := newTestRenderer()
	utc := time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC)

	if got := r.formatTanggal(utc); got != "02 Nov 2026" {
		t.Fatalf("tanggal = %q", got)
	}
	if got := r.formatTanggalPanjang(utc); got != "02 Nov 2026 09:15" {
		t.Fatalf("tanggal panjang = %q", got)
	}
	if got := r.formatTanggal(time.Time{}); got != "—" {
		t.Fatalf("tanggal kosong = %q", got)
	}
}

func TestTampilContoh(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)

	r.Tampil(rec, req, "contoh.html", http.StatusOK, contohView{
		PageData: model.PageData{Title: "Fondasi siap", Active: "beranda"},
		Rupiah:   "Rp 26.150",
		Berat:    "12,5 kg",
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, potongan := range []string{"Fondasi siap dipakai", "Rp 26.150", "12,5 kg", "Berseri"} {
		if !strings.Contains(body, potongan) {
			t.Fatalf("body tidak memuat %q", potongan)
		}
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Fatalf("content-type = %q", got)
	}
}

func TestGagalMemetakanStatus(t *testing.T) {
	r := newTestRenderer()

	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/hilang", nil)
	r.Gagal(rec, req, model.ErrNotFound)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, mau 404", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Tidak ditemukan") {
		t.Fatalf("halaman error tidak memuat judul status")
	}

	rec = httptest.NewRecorder()
	r.Gagal(rec, req, model.ErrConflict)
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, mau 409", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.Gagal(rec, req, &http.MaxBytesError{Limit: 1 << 20})
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, mau 413", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "1 MB") {
		t.Fatalf("halaman 413 tidak memuat batas ukuran")
	}
}
