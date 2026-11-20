package handler

import (
	"context"
	"errors"
	"net/http"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

type PengaturanSvc interface {
	Ambil(ctx context.Context) (model.Pengaturan, error)
	Simpan(ctx context.Context, in model.PengaturanInput) (model.Pengaturan, error)
}

type PengaturanHandler struct {
	Svc PengaturanSvc
	R   *Renderer
}

type pengaturanView struct {
	model.PageData
	Input      model.PengaturanInput
	ErrorField string
	Error      string
}

func (h *PengaturanHandler) Routes(mux *http.ServeMux) {
	mux.Handle("GET /admin/pengaturan", middleware.WajibRole(model.RoleAdmin, http.HandlerFunc(h.Tampil)))
	mux.Handle("POST /admin/pengaturan", middleware.WajibRole(model.RoleAdmin, http.HandlerFunc(h.Simpan)))
}

func (h *PengaturanHandler) Tampil(w http.ResponseWriter, r *http.Request) {
	p, err := h.Svc.Ambil(r.Context())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.tampilForm(w, r, http.StatusOK, p.Input(), "", "")
}

func (h *PengaturanHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}

	in := model.PengaturanInput{
		IuranNominal: r.PostFormValue("iuran_nominal"),
		MinSaldo:     r.PostFormValue("min_saldo"),
		MinSetoranKg: r.PostFormValue("min_setoran_kg"),
	}

	if _, err := h.Svc.Simpan(r.Context(), in); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			h.tampilForm(w, r, http.StatusUnprocessableEntity, in, ve.Field, ve.Pesan)
			return
		}
		var ae *service.AppError
		if errors.As(err, &ae) && ae.Status == http.StatusUnprocessableEntity {
			h.tampilForm(w, r, http.StatusUnprocessableEntity, in, "", ae.Pesan)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}

	http.Redirect(w, r, "/admin/pengaturan?ok=updated", http.StatusSeeOther)
}

func (h *PengaturanHandler) tampilForm(w http.ResponseWriter, r *http.Request, status int, in model.PengaturanInput, field, pesan string) {
	data := pengaturanView{
		PageData: model.PageData{
			Title:  "Pengaturan",
			Active: "pengaturan",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Input:      in,
		ErrorField: field,
		Error:      pesan,
	}
	h.R.Tampil(w, r, "admin/pengaturan.html", status, data)
}
