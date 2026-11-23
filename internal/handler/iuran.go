package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// IuranLayanan adalah kontrak yang dibutuhkan handler dari service.IuranService.
type IuranLayanan interface {
	ProsesBulanan(ctx context.Context, periode string, adminID *int64) (model.IuranRingkasan, error)
}

// IuranHandler menangani pemotongan iuran manual oleh admin (POST /admin/iuran, T3.10).
type IuranHandler struct {
	R   *Renderer
	Svc IuranLayanan
}

// Routes mendaftarkan route iuran admin.
func (h *IuranHandler) Routes(mux *http.ServeMux) {
	admin := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleAdmin, f) }
	mux.Handle("POST /admin/iuran", admin(h.Jalankan))
}

func (h *IuranHandler) lokasi() *time.Location {
	if h.R != nil && h.R.Loc != nil {
		return h.R.Loc
	}
	return time.FixedZone("WIB", 7*60*60)
}

// Jalankan memproses POST /admin/iuran dan redirect 303 ke /admin?ok=iuran.
func (h *IuranHandler) Jalankan(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	periode := strings.TrimSpace(r.PostFormValue("periode"))
	if periode == "" {
		periode = time.Now().In(h.lokasi()).Format("2006-01")
	}

	user := middleware.UserDari(r.Context())
	adminID := user.ID
	if _, err := h.Svc.ProsesBulanan(r.Context(), periode, &adminID); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			http.Redirect(w, r, "/admin?err=rule", http.StatusSeeOther)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin?ok=iuran", http.StatusSeeOther)
}
