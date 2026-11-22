package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/auth"
	"github.com/KiralNevan/Berseri/internal/model"
)

type pemuatStub struct {
	user map[int64]model.User
}

func (p pemuatStub) Muat(_ context.Context, id int64) (model.User, error) {
	u, ok := p.user[id]
	if !ok {
		return model.User{}, model.ErrNotFound
	}
	return u, nil
}

func TestMuatSesiCookieValid(t *testing.T) {
	const secret = "rahasia-tes-session-32-byte-min"
	pemuat := pemuatStub{user: map[int64]model.User{
		5: {ID: 5, Role: model.RoleAdmin, SessionVersion: 1, Aktif: true},
	}}

	var dilihat model.User
	akhir := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat = UserDari(r.Context())
		w.WriteHeader(http.StatusOK)
	})

	mw := MuatSesi(SesiConfig{Secret: secret}, pemuat)(akhir)

	nilai, exp, err := auth.Buat(secret, 5, model.RoleAdmin, 1, time.Hour)
	if err != nil {
		t.Fatalf("auth.Buat: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/admin", nil)
	req.AddCookie(auth.Cookie(nilai, exp, false))
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if dilihat.ID != 5 || dilihat.Role != model.RoleAdmin {
		t.Fatalf("user di context = %+v", dilihat)
	}
}

func TestMuatSesiSessionVersionBerubah(t *testing.T) {
	const secret = "rahasia-tes-session-32-byte-min"
	pemuat := pemuatStub{user: map[int64]model.User{
		5: {ID: 5, Role: model.RoleNasabah, SessionVersion: 2, Aktif: true},
	}}

	var dilihat model.User
	akhir := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat = UserDari(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	mw := MuatSesi(SesiConfig{Secret: secret}, pemuat)(akhir)

	nilai, exp, _ := auth.Buat(secret, 5, model.RoleNasabah, 1, time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/nasabah/beranda", nil)
	req.AddCookie(auth.Cookie(nilai, exp, false))
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if dilihat.ID != 0 {
		t.Fatalf("sesi dengan session_version lama seharusnya tidak dianggap login, dapat %+v", dilihat)
	}
}

func TestMuatSesiAkunNonaktif(t *testing.T) {
	const secret = "rahasia-tes-session-32-byte-min"
	pemuat := pemuatStub{user: map[int64]model.User{
		5: {ID: 5, Role: model.RoleNasabah, SessionVersion: 1, Aktif: false},
	}}

	var dilihat model.User
	akhir := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat = UserDari(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	mw := MuatSesi(SesiConfig{Secret: secret}, pemuat)(akhir)

	nilai, exp, _ := auth.Buat(secret, 5, model.RoleNasabah, 1, time.Hour)
	req := httptest.NewRequest(http.MethodGet, "/nasabah/beranda", nil)
	req.AddCookie(auth.Cookie(nilai, exp, false))
	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, req)

	if dilihat.ID != 0 {
		t.Fatalf("akun nonaktif seharusnya tidak dianggap login, dapat %+v", dilihat)
	}
}

func TestMuatSesiTanpaCookie(t *testing.T) {
	pemuat := pemuatStub{user: map[int64]model.User{}}
	var dilihat model.User
	akhir := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		dilihat = UserDari(r.Context())
		w.WriteHeader(http.StatusOK)
	})
	mw := MuatSesi(SesiConfig{Secret: "rahasia-tes-session-32-byte-min"}, pemuat)(akhir)

	rec := httptest.NewRecorder()
	mw.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))

	if dilihat.ID != 0 {
		t.Fatalf("tanpa cookie seharusnya anonim, dapat %+v", dilihat)
	}
}
