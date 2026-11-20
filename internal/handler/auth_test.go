package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// authLayananStub mengimplementasikan AuthLayanan untuk tes handler tanpa
// database sungguhan.
type authLayananStub struct {
	user map[string]model.User
	pass map[string]string
}

func (s *authLayananStub) Login(_ context.Context, identifier, password string) (model.User, error) {
	u, ok := s.user[identifier]
	if !ok || s.pass[identifier] != password {
		return model.User{}, service.ErrKredensialSalah
	}
	if !u.Aktif {
		return model.User{}, service.ErrAkunNonaktif
	}
	return u, nil
}

func (s *authLayananStub) Register(_ context.Context, in model.RegisterInput) (model.User, error) {
	if _, ok := s.user[in.Email]; ok {
		return model.User{}, &service.ValidasiError{Field: "email", Pesan: "Email sudah terdaftar."}
	}
	return model.User{ID: 42, Email: in.Email, Role: model.RoleNasabah}, nil
}

func authHandlerUjiCoba() *AuthHandler {
	return &AuthHandler{
		R: newTestRenderer(),
		Svc: &authLayananStub{
			user: map[string]model.User{
				"admin":            {ID: 1, Role: model.RoleAdmin, Aktif: true},
				"budi@example.com": {ID: 2, Role: model.RoleNasabah, Aktif: true},
			},
			pass: map[string]string{"admin": "admin123", "budi@example.com": "nasabah123"},
		},
		Secret: "rahasia-tes-auth-handler-32-byte",
		Secure: false,
	}
}

func TestLoginSukses(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{"identifier": {"admin"}, "password": {"admin123"}}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, mau 303", rec.Code)
	}
	if loc := rec.Header().Get("Location"); loc != "/admin" {
		t.Fatalf("Location = %q, mau /admin", loc)
	}
	if rec.Result().Cookies() == nil || len(rec.Result().Cookies()) == 0 {
		t.Fatal("cookie sesi seharusnya terpasang")
	}
}

func TestLoginSalah(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{"identifier": {"admin"}, "password": {"salah"}}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, mau 401", rec.Code)
	}
}

func TestLoginNext(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{
		"identifier": {"admin"}, "password": {"admin123"}, "next": {"/admin/stok"},
	}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/login", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Login(rec, req)

	if loc := rec.Header().Get("Location"); loc != "/admin/stok" {
		t.Fatalf("Location = %q, mau /admin/stok", loc)
	}
}

func TestFormLoginSudahLoginRedirect(t *testing.T) {
	h := authHandlerUjiCoba()
	req := httptest.NewRequest(http.MethodGet, "/login", nil)
	req = req.WithContext(middleware.DenganUser(req.Context(), model.User{ID: 1, Role: model.RoleAdmin}))
	rec := httptest.NewRecorder()

	h.FormLogin(rec, req)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin" {
		t.Fatalf("status/location = %d/%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestLogoutHapusCookie(t *testing.T) {
	h := authHandlerUjiCoba()
	req := httptest.NewRequest(http.MethodPost, "/logout", nil)
	rec := httptest.NewRecorder()

	h.Logout(rec, req)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login?ok=logout" {
		t.Fatalf("status/location = %d/%q", rec.Code, rec.Header().Get("Location"))
	}

	cookies := rec.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge > 0 {
		t.Fatalf("cookie seharusnya dihapus (Max-Age <= 0), dapat %+v", cookies)
	}
}

func TestRegisterSukses(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{
		"email": {"baru@example.com"}, "password": {"password1"}, "password_confirm": {"password1"},
	}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/login?ok=registered" {
		t.Fatalf("status/location = %d/%q", rec.Code, rec.Header().Get("Location"))
	}
}

func TestRegisterKonfirmasiTidakSama(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{
		"email": {"baru@example.com"}, "password": {"password1"}, "password_confirm": {"lainnya"},
	}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, mau 422", rec.Code)
	}
}

func TestRegisterEmailSudahTerdaftar(t *testing.T) {
	h := authHandlerUjiCoba()
	body := strings.NewReader(url.Values{
		"email": {"budi@example.com"}, "password": {"password1"}, "password_confirm": {"password1"},
	}.Encode())
	req := httptest.NewRequest(http.MethodPost, "/register", body)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Register(rec, req)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, mau 422", rec.Code)
	}
}
