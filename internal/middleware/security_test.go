package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func okHandler() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(http.StatusOK) })
}

func TestKeamananHeaderDasar(t *testing.T) {
	mw := Keamanan("http://localhost:8080", false)(okHandler())

	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	for header, mau := range map[string]string{
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "same-origin",
	} {
		if got := rec.Header().Get(header); got != mau {
			t.Fatalf("header %s = %q, mau %q", header, got, mau)
		}
	}
	if rec.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("CSP seharusnya terpasang")
	}
	if rec.Header().Get("Strict-Transport-Security") != "" {
		t.Fatal("HSTS tidak seharusnya terpasang saat cookieSecure=false")
	}
}

func TestKeamananHSTSSaatSecure(t *testing.T) {
	mw := Keamanan("https://berseri.example", true)(okHandler())
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Header().Get("Strict-Transport-Security") == "" {
		t.Fatal("HSTS seharusnya terpasang saat cookieSecure=true")
	}
}

func TestKeamananOriginCocok(t *testing.T) {
	mw := Keamanan("http://localhost:8080", false)(okHandler())

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.Header.Set("Origin", "http://localhost:8080")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, mau 200", rec.Code)
	}
}

func TestKeamananOriginAsing(t *testing.T) {
	mw := Keamanan("http://localhost:8080", false)(okHandler())

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusForbidden {
		t.Fatalf("status = %d, mau 403", rec.Code)
	}
}

func TestKeamananTanpaOriginDiteruskan(t *testing.T) {
	mw := Keamanan("http://localhost:8080", false)(okHandler())

	req := httptest.NewRequest(http.MethodPost, "/login", nil)
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, mau 200 (tanpa Origin/Referer tetap diteruskan)", rec.Code)
	}
}

func TestKeamananCronDilewati(t *testing.T) {
	mw := Keamanan("http://localhost:8080", false)(okHandler())

	req := httptest.NewRequest(http.MethodPost, "/cron/iuran-bulanan", nil)
	req.Header.Set("Origin", "https://evil.example")
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, mau 200 (/cron/* dikecualikan dari cek Origin)", rec.Code)
	}
}
