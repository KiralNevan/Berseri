package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
)

func TestBerandaBelumLogin(t *testing.T) {
	h := &Halaman{}
	rec := httptest.NewRecorder()
	h.Beranda(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login" {
		t.Fatalf("status/location = %d/%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestBerandaAdmin(t *testing.T) {
	h := &Halaman{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(middleware.DenganUser(req.Context(), model.User{ID: 1, Role: model.RoleAdmin}))
	rec := httptest.NewRecorder()

	h.Beranda(rec, req)

	if rec.Header().Get("Location") != "/admin" {
		t.Fatalf("Location = %q, mau /admin", rec.Header().Get("Location"))
	}
}

func TestBerandaNasabah(t *testing.T) {
	h := &Halaman{}
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req = req.WithContext(middleware.DenganUser(req.Context(), model.User{ID: 2, Role: model.RoleNasabah}))
	rec := httptest.NewRecorder()

	h.Beranda(rec, req)

	if rec.Header().Get("Location") != "/nasabah/beranda" {
		t.Fatalf("Location = %q, mau /nasabah/beranda", rec.Header().Get("Location"))
	}
}
