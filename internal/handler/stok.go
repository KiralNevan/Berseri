package handler

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
)

type StokLayanan interface {
	Daftar(ctx context.Context, q, kategori string) (model.StokHalaman, error)
}

type StokHandler struct {
	R   *Renderer
	Svc StokLayanan
	Now func() time.Time
}

type stokView struct {
	model.PageData
	Data         model.StokHalaman
	Q            string
	Kategori     string
	TanggalCetak time.Time
}

func (h *StokHandler) Tampil(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	kategori := r.URL.Query().Get("kategori")
	if kategori != "terpilah" && kategori != "campur" {
		kategori = ""
	}

	data, err := h.Svc.Daftar(r.Context(), q, kategori)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	now := time.Now
	if h.Now != nil {
		now = h.Now
	}

	h.R.Tampil(w, r, "admin/stok.html", http.StatusOK, stokView{
		PageData: model.PageData{
			Title:  "Stok Gudang",
			Active: "stok",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Data:         data,
		Q:            q,
		Kategori:     kategori,
		TanggalCetak: now(),
	})
}
