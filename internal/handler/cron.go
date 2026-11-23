package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/service"
)

// CronHandler menangani endpoint cron terproteksi X-Cron-Secret (API.md §11.1, T3.6).
type CronHandler struct {
	Svc    IuranLayanan
	Secret string
	Loc    *time.Location
}

// Routes mendaftarkan route cron.
func (h *CronHandler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("POST /cron/iuran-bulanan", h.IuranBulanan)
}

type cronIuranReq struct {
	Periode string `json:"periode"`
}

func tulisJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// IuranBulanan memproses POST /cron/iuran-bulanan dengan otorisasi X-Cron-Secret constant-time.
func (h *CronHandler) IuranBulanan(w http.ResponseWriter, r *http.Request) {
	diberikan := r.Header.Get("X-Cron-Secret")
	if h.Secret == "" || subtle.ConstantTimeCompare([]byte(diberikan), []byte(h.Secret)) != 1 {
		tulisJSON(w, http.StatusUnauthorized, map[string]string{
			"status": "error",
			"error":  "unauthorized",
		})
		return
	}

	var req cronIuranReq
	if r.Body != nil {
		dec := json.NewDecoder(r.Body)
		err := dec.Decode(&req)
		if err != nil && !errors.Is(err, io.EOF) {
			tulisJSON(w, http.StatusUnprocessableEntity, map[string]string{
				"status": "error",
				"error":  "format JSON tidak valid",
			})
			return
		}
	}

	periode := strings.TrimSpace(req.Periode)
	if periode == "" {
		loc := h.Loc
		if loc == nil {
			loc = time.FixedZone("WIB", 7*60*60)
		}
		periode = time.Now().In(loc).Format("2006-01")
	}

	ring, err := h.Svc.ProsesBulanan(r.Context(), periode, nil)
	if err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			tulisJSON(w, http.StatusUnprocessableEntity, map[string]string{
				"status": "error",
				"error":  ve.Pesan,
			})
			return
		}
		slog.ErrorContext(r.Context(), "cron iuran bulanan gagal",
			"request_id", middleware.ReqID(r.Context()),
			"error", err,
		)
		tulisJSON(w, http.StatusInternalServerError, map[string]string{
			"status": "error",
			"error":  "terjadi kesalahan pada server",
		})
		return
	}

	tulisJSON(w, http.StatusOK, map[string]any{
		"status": "success",
		"data":   ring,
	})
}
