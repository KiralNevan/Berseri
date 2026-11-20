package handler

import (
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
	"github.com/shopspring/decimal"
)

func templateJS(s string) template.JS { return template.JS(s) }

type fakePengaturanSvc struct {
	pengaturan model.Pengaturan
	terakhir   model.PengaturanInput
	err        error
}

func (f *fakePengaturanSvc) Ambil(ctx context.Context) (model.Pengaturan, error) {
	if f.err != nil {
		return model.Pengaturan{}, f.err
	}
	return f.pengaturan, nil
}

func (f *fakePengaturanSvc) Simpan(ctx context.Context, in model.PengaturanInput) (model.Pengaturan, error) {
	f.terakhir = in
	if f.err != nil {
		return model.Pengaturan{}, f.err
	}
	return f.pengaturan, nil
}

func newPengaturanHandler(svc PengaturanSvc) *PengaturanHandler {
	return &PengaturanHandler{Svc: svc, R: newTestRenderer()}
}

func denganAdmin(req *http.Request) *http.Request {
	ctx := middleware.DenganUser(req.Context(), userAdmin())
	return req.WithContext(ctx)
}

func TestPengaturanGETMenampilkanNilai(t *testing.T) {
	svc := &fakePengaturanSvc{pengaturan: model.Pengaturan{
		IuranNominal: decimal.RequireFromString("15000"),
		MinSaldo:     decimal.RequireFromString("10000"),
		MinSetoranKg: decimal.RequireFromString("1"),
	}}
	h := newPengaturanHandler(svc)

	rec := httptest.NewRecorder()
	h.Tampil(rec, denganAdmin(httptest.NewRequest(http.MethodGet, "/admin/pengaturan", nil)))

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), `value="15000"`) {
		t.Fatal("nilai iuran tidak tampil")
	}
}

func TestPengaturanPOSTSuksesRedirect(t *testing.T) {
	svc := &fakePengaturanSvc{}
	h := newPengaturanHandler(svc)

	form := url.Values{
		"iuran_nominal":  {"15000"},
		"min_saldo":      {"10000"},
		"min_setoran_kg": {"1.5"},
	}
	req := httptest.NewRequest(http.MethodPost, "/admin/pengaturan", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Simpan(rec, denganAdmin(req))

	if rec.Code != http.StatusSeeOther {
		t.Fatalf("status = %d, mau 303", rec.Code)
	}
	if got := rec.Header().Get("Location"); got != "/admin/pengaturan?ok=updated" {
		t.Fatalf("location = %q", got)
	}
	if svc.terakhir.IuranNominal != "15000" || svc.terakhir.MinSetoranKg != "1.5" {
		t.Fatalf("input service = %+v", svc.terakhir)
	}
}

func TestPengaturanPOSTValidasiGagal(t *testing.T) {
	svc := &fakePengaturanSvc{err: &service.ValidasiError{
		Field: "min_saldo",
		Pesan: "Saldo minimum harus berupa angka.",
	}}
	h := newPengaturanHandler(svc)

	form := url.Values{
		"iuran_nominal":  {"15000"},
		"min_saldo":      {"abc"},
		"min_setoran_kg": {"1"},
	}
	req := httptest.NewRequest(http.MethodPost, "/admin/pengaturan", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Simpan(rec, denganAdmin(req))

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, mau 422", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Saldo minimum harus berupa angka.") {
		t.Fatal("pesan validasi tidak tampil")
	}
	if !strings.Contains(body, `value="abc"`) {
		t.Fatal("nilai lama min_saldo tidak dipertahankan")
	}
	if !strings.Contains(body, `value="15000"`) {
		t.Fatal("nilai field lain tidak dipertahankan")
	}
}

func TestPengaturanPOSTErrorInternal(t *testing.T) {
	svc := &fakePengaturanSvc{err: context.DeadlineExceeded}
	h := newPengaturanHandler(svc)

	form := url.Values{
		"iuran_nominal":  {"15000"},
		"min_saldo":      {"10000"},
		"min_setoran_kg": {"1"},
	}
	req := httptest.NewRequest(http.MethodPost, "/admin/pengaturan", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	rec := httptest.NewRecorder()

	h.Simpan(rec, denganAdmin(req))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, mau 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "deadline") {
		t.Fatal("detail internal bocor ke pengguna")
	}
}
