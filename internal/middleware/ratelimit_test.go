package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPembatasIzinkan(t *testing.T) {
	p := BuatPembatas(5, time.Minute)

	for i := 0; i < 5; i++ {
		if !p.Izinkan("1.2.3.4") {
			t.Fatalf("percobaan ke-%d seharusnya masih diizinkan", i+1)
		}
	}
	if p.Izinkan("1.2.3.4") {
		t.Fatal("percobaan ke-6 seharusnya ditolak")
	}

	if !p.Izinkan("5.6.7.8") {
		t.Fatal("IP lain seharusnya tidak terkena batas IP pertama")
	}
}

func TestPembatasJendelaBerlalu(t *testing.T) {
	p := BuatPembatas(1, 20*time.Millisecond)

	if !p.Izinkan("x") {
		t.Fatal("percobaan pertama seharusnya diizinkan")
	}
	if p.Izinkan("x") {
		t.Fatal("percobaan kedua di jendela yang sama seharusnya ditolak")
	}

	time.Sleep(30 * time.Millisecond)
	if !p.Izinkan("x") {
		t.Fatal("setelah jendela berlalu, percobaan seharusnya diizinkan lagi")
	}
}

func TestRateLimitMiddleware(t *testing.T) {
	p := BuatPembatas(1, time.Minute)
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
	mw := RateLimit(p, func(r *http.Request) string { return "tetap" })(ok)

	rec1 := httptest.NewRecorder()
	mw.ServeHTTP(rec1, httptest.NewRequest(http.MethodPost, "/login", nil))
	if rec1.Code != http.StatusOK {
		t.Fatalf("percobaan pertama = %d, mau 200", rec1.Code)
	}

	rec2 := httptest.NewRecorder()
	mw.ServeHTTP(rec2, httptest.NewRequest(http.MethodPost, "/login", nil))
	if rec2.Code != http.StatusTooManyRequests {
		t.Fatalf("percobaan kedua = %d, mau 429", rec2.Code)
	}
}

func TestAlamatIP(t *testing.T) {
	kasus := map[string]string{
		"127.0.0.1:54321":             "127.0.0.1",
		"[::1]:54321":                 "::1",
		"tanpa-port-tidak-valid-ipv4": "tanpa-port-tidak-valid-ipv4",
	}
	for input, akhir := range kasus {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = input
		if got := AlamatIP(r); got != akhir {
			t.Fatalf("AlamatIP(%q) = %q, mau %q", input, got, akhir)
		}
	}
}
