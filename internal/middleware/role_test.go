package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/KiralNevan/Berseri/internal/model"
)

func TestUserDari(t *testing.T) {
	ctx := DenganUser(context.Background(), model.User{ID: 7, Role: model.RoleAdmin})

	u := UserDari(ctx)
	if u.ID != 7 || u.Role != model.RoleAdmin {
		t.Fatalf("user = %+v", u)
	}
	if !SudahLogin(ctx) {
		t.Fatal("SudahLogin harus true")
	}
	if SudahLogin(context.Background()) {
		t.Fatal("context kosong bukan login")
	}
}

func TestPathInternal(t *testing.T) {
	kasus := map[string]string{
		"/admin":            "/admin",
		"/admin?q=budi":     "/admin?q=budi",
		"/nasabah/tabungan": "/nasabah/tabungan",
		"":                  "",
		"admin":             "",
		"//evil.com":        "",
		"https://evil.com":  "",
		"/\\evil":           "",
	}

	for input, akhir := range kasus {
		if got := PathInternal(input); got != akhir {
			t.Fatalf("PathInternal(%q) = %q, mau %q", input, got, akhir)
		}
	}
}

func TestWajibRole(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	t.Run("role cocok", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req = req.WithContext(DenganUser(req.Context(), model.User{ID: 1, Role: model.RoleAdmin}))
		rec := httptest.NewRecorder()

		WajibRole(model.RoleAdmin, ok).ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d", rec.Code)
		}
	})

	t.Run("role salah", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin", nil)
		req = req.WithContext(DenganUser(req.Context(), model.User{ID: 2, Role: model.RoleNasabah}))
		rec := httptest.NewRecorder()

		WajibRole(model.RoleAdmin, ok).ServeHTTP(rec, req)

		if rec.Code != http.StatusForbidden {
			t.Fatalf("status = %d, mau 403", rec.Code)
		}
	})

	t.Run("belum login", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/admin/nasabah?q=budi", nil)
		rec := httptest.NewRecorder()

		WajibRole(model.RoleAdmin, ok).ServeHTTP(rec, req)

		if rec.Code != http.StatusSeeOther {
			t.Fatalf("status = %d, mau 303", rec.Code)
		}
		loc := rec.Header().Get("Location")
		if !strings.HasPrefix(loc, "/login?next=") {
			t.Fatalf("Location = %q", loc)
		}
	})
}
