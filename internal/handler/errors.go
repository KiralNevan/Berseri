package handler

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/KiralNevan/Berseri/internal/model"
)

func (r *Renderer) Gagal(w http.ResponseWriter, req *http.Request, err error) {
	status := http.StatusInternalServerError
	pesan := "Terjadi kesalahan pada server. Coba lagi beberapa saat lagi."

	var terlaluBesar *http.MaxBytesError
	switch {
	case errors.As(err, &terlaluBesar):
		status = http.StatusRequestEntityTooLarge
		pesan = "Ukuran permintaan melebihi batas 1 MB."
	case errors.Is(err, model.ErrNotFound):
		status = http.StatusNotFound
		pesan = "Halaman atau data yang Anda cari tidak ditemukan."
	case errors.Is(err, model.ErrConflict):
		status = http.StatusConflict
		pesan = "Data tidak dapat diproses karena sudah dipakai."
	}

	if status >= http.StatusInternalServerError {
		slog.ErrorContext(req.Context(), "request gagal",
			"method", req.Method,
			"path", req.URL.Path,
			"error", err,
		)
	}

	r.Tampil(w, req, "error.html", status, model.PageData{
		Title: judulStatus(status),
		Flash: &model.Flash{Kind: model.FlashError, Pesan: pesan},
	})
}

func (r *Renderer) GagalStatus(w http.ResponseWriter, req *http.Request, status int, pesan string) {
	if status >= http.StatusInternalServerError {
		slog.ErrorContext(req.Context(), "request gagal",
			"method", req.Method,
			"path", req.URL.Path,
			"pesan", pesan,
		)
	}
	r.Tampil(w, req, "error.html", status, model.PageData{
		Title: judulStatus(status),
		Flash: &model.Flash{Kind: model.FlashError, Pesan: pesan},
	})
}

func judulStatus(status int) string {
	switch status {
	case http.StatusForbidden:
		return "Akses ditolak"
	case http.StatusNotFound:
		return "Tidak ditemukan"
	case http.StatusConflict:
		return "Konflik data"
	case http.StatusUnprocessableEntity:
		return "Data belum valid"
	case http.StatusTooManyRequests:
		return "Terlalu banyak percobaan"
	case http.StatusRequestEntityTooLarge:
		return "Permintaan terlalu besar"
	default:
		return "Terjadi kesalahan"
	}
}
