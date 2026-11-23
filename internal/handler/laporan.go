package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
)

type LaporanSvc interface {
	Dashboard(ctx context.Context, sekarang time.Time) (model.DashboardView, error)
	Keuangan(ctx context.Context, bulan string) (model.LaporanView, error)
}

type LaporanHandler struct {
	Svc      LaporanSvc
	R        *Renderer
	Sekarang func() time.Time
}

func (h *LaporanHandler) sekarang() time.Time {
	if h.Sekarang != nil {
		return h.Sekarang()
	}
	return time.Now()
}

func (h *LaporanHandler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /admin/{$}", middleware.WajibRole(model.RoleAdmin, http.HandlerFunc(h.Dashboard)))
	mux.Handle("GET /admin/laporan", middleware.WajibRole(model.RoleAdmin, http.HandlerFunc(h.Keuangan)))
}

func (h *LaporanHandler) Dashboard(w http.ResponseWriter, r *http.Request) {
	v, err := h.Svc.Dashboard(r.Context(), h.sekarang())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	v.PageData = model.PageData{
		Title:  "Dashboard",
		Active: "beranda",
		User:   middleware.UserDari(r.Context()),
		Flash:  FlashDari(r),
	}
	h.R.Tampil(w, r, "admin/beranda.html", http.StatusOK, v)
}

func (h *LaporanHandler) Keuangan(w http.ResponseWriter, r *http.Request) {
	v, err := h.Svc.Keuangan(r.Context(), r.URL.Query().Get("bulan"))
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	v.TanggalCetak = h.sekarang()
	v.PageData = model.PageData{
		Title:  "Laporan Keuangan",
		Active: "laporan",
		User:   middleware.UserDari(r.Context()),
		Flash:  FlashDari(r),
	}
	h.R.Tampil(w, r, "admin/laporan.html", http.StatusOK, v)
}
