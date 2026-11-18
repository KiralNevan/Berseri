package handler

import (
	"context"
	"net/http"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

type PemilahanLayanan interface {
	Catat(ctx context.Context, in model.PemilahanInput, adminID int64) (model.Pemilahan, error)
	Daftar(ctx context.Context, halaman int) ([]model.Pemilahan, model.Paging, error)
}

type PemilahanHandler struct {
	R    *Renderer
	Svc  PemilahanLayanan
	Stok StokPilihan
}

type pemilahanView struct {
	model.PageData
	Form        model.PemilahanForm
	Error       string
	JenisCampur []model.StokGudang
	JenisHasil  []model.StokGudang
	Riwayat     []model.Pemilahan
	Paging      model.Paging
}

// Form menampilkan form kosong + riwayat.
func (h *PemilahanHandler) Form(w http.ResponseWriter, r *http.Request) {
	h.tampil(w, r, http.StatusOK, model.PemilahanForm{}, "")
}

// Simpan memproses POST: parse -> service -> 303, atau 422 bila aturan dilanggar.
func (h *PemilahanHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	form, in, err := pemilahanDariForm(r)
	if err != nil {
		h.tampil(w, r, http.StatusUnprocessableEntity, form, kapital(err.Error()))
		return
	}

	user := middleware.UserDari(r.Context())
	if _, err := h.Svc.Catat(r.Context(), in, user.ID); err != nil {
		if pesan, ok := service.PesanGudang(err); ok {
			h.tampil(w, r, http.StatusUnprocessableEntity, form, pesan)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/pemilahan?ok=created", http.StatusSeeOther)
}

func (h *PemilahanHandler) tampil(w http.ResponseWriter, r *http.Request, status int, form model.PemilahanForm, pesan string) {
	campur, terpilah, err := h.Stok.Pilihan(r.Context())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	riwayat, paging, err := h.Svc.Daftar(r.Context(), halamanDariQuery(r))
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	for len(form.Hasil) < minBaris {
		form.Hasil = append(form.Hasil, model.PemilahanHasilForm{})
	}

	h.R.Tampil(w, r, "admin/pemilahan/form.html", status, pemilahanView{
		PageData: model.PageData{
			Title:  "Pemilahan",
			Active: "pemilahan",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Form:        form,
		Error:       pesan,
		JenisCampur: campur,
		JenisHasil:  terpilah,
		Riwayat:     riwayat,
		Paging:      paging,
	})
}
