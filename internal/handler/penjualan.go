package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

type PenjualanLayanan interface {
	Catat(ctx context.Context, in model.PenjualanInput, adminID int64) (model.Penjualan, error)
	Daftar(ctx context.Context, halaman int) ([]model.Penjualan, model.Paging, error)
	Detail(ctx context.Context, id int64) (model.Penjualan, error)
}

type PenjualanHandler struct {
	R    *Renderer
	Svc  PenjualanLayanan
	Stok StokPilihan
	Now  func() time.Time
}

type penjualanView struct {
	model.PageData
	Form    model.PenjualanForm
	Error   string
	Jenis   []model.StokGudang
	Riwayat []model.Penjualan
	Paging  model.Paging
}

type penjualanDetailView struct {
	model.PageData
	Penjualan model.Penjualan
}

func (h *PenjualanHandler) sekarang() time.Time {
	if h.Now != nil {
		return h.Now()
	}
	return time.Now()
}

func (h *PenjualanHandler) Form(w http.ResponseWriter, r *http.Request) {
	form := model.PenjualanForm{Tanggal: h.sekarang().In(lokasiWIBForm()).Format("2006-01-02")}
	h.tampil(w, r, http.StatusOK, form, "")
}

func (h *PenjualanHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	form, in, err := penjualanDariForm(r, h.sekarang())
	if err != nil {
		h.tampil(w, r, http.StatusUnprocessableEntity, form, kapital(err.Error()))
		return
	}

	user := middleware.UserDari(r.Context())
	hasil, err := h.Svc.Catat(r.Context(), in, user.ID)
	if err != nil {
		if pesan, ok := service.PesanGudang(err); ok {
			h.tampil(w, r, http.StatusUnprocessableEntity, form, pesan)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/penjualan/%d?ok=created", hasil.ID), http.StatusSeeOther)
}

func (h *PenjualanHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	p, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.R.Tampil(w, r, "admin/penjualan/detail.html", http.StatusOK, penjualanDetailView{
		PageData: model.PageData{
			Title:  "Faktur " + p.NoFaktur,
			Active: "penjualan",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Penjualan: p,
	})
}

func (h *PenjualanHandler) tampil(w http.ResponseWriter, r *http.Request, status int, form model.PenjualanForm, pesan string) {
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
	for len(form.Baris) < minBaris {
		form.Baris = append(form.Baris, model.PenjualanBarisForm{})
	}

	h.R.Tampil(w, r, "admin/penjualan/form.html", status, penjualanView{
		PageData: model.PageData{
			Title:  "Penjualan",
			Active: "penjualan",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Form:    form,
		Error:   pesan,
		Jenis:   append(terpilah, campur...),
		Riwayat: riwayat,
		Paging:  paging,
	})
}
