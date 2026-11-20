package handler

import (
	"context"
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

type Halaman struct {
	DB *sql.DB
	R  *Renderer
}

type contohView struct {
	model.PageData
	Rupiah         string
	Rupiah2        string
	Berat          string
	Tanggal        string
	TanggalPanjang string
	Persen         string
}

func (h *Halaman) Contoh(w http.ResponseWriter, r *http.Request) {
	data := contohView{
		PageData: model.PageData{
			Title:  "Fondasi siap",
			Active: "beranda",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Rupiah:         formatRupiah(decimal.RequireFromString("26150"), 0),
		Rupiah2:        formatRupiah(decimal.RequireFromString("1300.5"), 2),
		Berat:          formatKg(decimal.RequireFromString("12.5")),
		Tanggal:        "02 Nov 2026",
		TanggalPanjang: "02 Nov 2026 09:15",
		Persen:         formatPersen(decimal.RequireFromString("20.5")),
	}
	h.R.Tampil(w, r, "contoh.html", http.StatusOK, data)
}

func (h *Halaman) Beranda(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserDari(r.Context())
	if u.ID == 0 {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	http.Redirect(w, r, tujuanBeranda(u), http.StatusSeeOther)
}

func (h *Halaman) Health(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	resp := map[string]string{
		"status": "ok",
		"db":     "ok",
		"time":   time.Now().UTC().Format(time.RFC3339),
	}
	status := http.StatusOK

	if err := h.DB.PingContext(ctx); err != nil {
		resp["status"] = "degraded"
		resp["db"] = "error"
		status = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(resp)
}
