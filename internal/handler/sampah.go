package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// JenisLayanan adalah kontrak yang dibutuhkan handler dari service.SampahService.
type JenisLayanan interface {
	Daftar(ctx context.Context, f model.FilterJenis) ([]model.JenisSampah, error)
	DaftarAktif(ctx context.Context) ([]model.JenisSampah, error)
	Detail(ctx context.Context, id int64) (model.JenisSampah, error)
	Tambah(ctx context.Context, in model.JenisInput, adminID int64) (model.JenisSampah, error)
	Ubah(ctx context.Context, id int64, in model.JenisInput, adminID int64) error
	Hapus(ctx context.Context, id int64, adminID int64) error
}

// SampahAdminHandler menangani /admin/jenis/** (API.md §6, T2.6).
type SampahAdminHandler struct {
	R   *Renderer
	Svc JenisLayanan
}

type jenisListView struct {
	model.PageData
	Filter model.FilterJenis
	Data   []model.JenisSampah
}

// jenisFormView dipakai bersama oleh form tambah dan form edit.
type jenisFormView struct {
	model.PageData
	Judul  string
	Action string
	Edit   bool
	ID     int64
	Input  model.JenisInput
	Errors map[string]string
}

// Routes mendaftarkan route admin jenis sampah. Semua route wajib role admin.
func (h *SampahAdminHandler) Routes(mux *http.ServeMux) {
	admin := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleAdmin, f) }
	mux.Handle("GET /admin/jenis", admin(h.Daftar))
	mux.Handle("GET /admin/jenis/form", admin(h.FormTambah))
	mux.Handle("POST /admin/jenis", admin(h.Simpan))
	mux.Handle("GET /admin/jenis/{id}/edit", admin(h.FormEdit))
	mux.Handle("POST /admin/jenis/{id}/edit", admin(h.Update))
	mux.Handle("POST /admin/jenis/{id}/hapus", admin(h.Hapus))
}

func (h *SampahAdminHandler) pageData(r *http.Request, judul string) model.PageData {
	return model.PageData{
		Title:  judul,
		Active: "jenis",
		User:   middleware.UserDari(r.Context()),
		Flash:  FlashDari(r),
	}
}

// Daftar menampilkan GET /admin/jenis?kategori=&q=&active=.
func (h *SampahAdminHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := model.FilterJenis{Kategori: q.Get("kategori"), Q: q.Get("q"), Aktif: q.Get("active")}

	data, err := h.Svc.Daftar(r.Context(), f)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.R.Tampil(w, r, "admin/jenis/list.html", http.StatusOK, jenisListView{
		PageData: h.pageData(r, "Jenis & Harga"),
		Filter:   f,
		Data:     data,
	})
}

// FormTambah menampilkan GET /admin/jenis/form. Default: terpilah, aktif.
func (h *SampahAdminHandler) FormTambah(w http.ResponseWriter, r *http.Request) {
	h.tampilForm(w, r, http.StatusOK, jenisFormView{
		Input: model.JenisInput{Kategori: model.KategoriTerpilah, Aktif: true},
	})
}

// Simpan memproses POST /admin/jenis.
func (h *SampahAdminHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	in := jenisDariForm(r)
	in.Kode = r.PostFormValue("kode")
	view := jenisFormView{Input: in}

	if errs := service.ValidasiJenis(in, true); len(errs) > 0 {
		view.Errors = errs
		h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
		return
	}

	admin := middleware.UserDari(r.Context())
	if _, err := h.Svc.Tambah(r.Context(), in, admin.ID); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			view.Errors = map[string]string{ve.Field: ve.Pesan}
			h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/jenis?ok=created", http.StatusSeeOther)
}

// FormEdit menampilkan GET /admin/jenis/{id}/edit dengan data lama.
func (h *SampahAdminHandler) FormEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	j, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.tampilForm(w, r, http.StatusOK, jenisFormView{Edit: true, ID: id, Input: j.Input()})
}

// Update memproses POST /admin/jenis/{id}/edit. Kode tidak dibaca dari form.
func (h *SampahAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	in := jenisDariForm(r)
	view := jenisFormView{Edit: true, ID: id, Input: in}

	errs := service.ValidasiJenis(in, false)
	if len(errs) == 0 {
		admin := middleware.UserDari(r.Context())
		err := h.Svc.Ubah(r.Context(), id, in, admin.ID)
		if err == nil {
			http.Redirect(w, r, "/admin/jenis?ok=updated", http.StatusSeeOther)
			return
		}
		var ve *service.ValidasiError
		if !errors.As(err, &ve) {
			h.R.Gagal(w, r, err)
			return
		}
		errs = map[string]string{ve.Field: ve.Pesan}
	}

	// Kode tidak ikut dikirim form, jadi dibaca lagi untuk ditampilkan.
	j, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	view.Input.Kode = j.Kode
	view.Errors = errs
	h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
}

// Hapus memproses POST /admin/jenis/{id}/hapus (soft delete).
// Jenis yang sudah dipakai transaksi → 303 ?err=conflict (API.md §6.4).
func (h *SampahAdminHandler) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	admin := middleware.UserDari(r.Context())
	err := h.Svc.Hapus(r.Context(), id, admin.ID)
	switch {
	case err == nil:
		http.Redirect(w, r, "/admin/jenis?ok=deleted", http.StatusSeeOther)
	case errors.Is(err, model.ErrConflict):
		http.Redirect(w, r, "/admin/jenis?err=conflict", http.StatusSeeOther)
	default:
		h.R.Gagal(w, r, err)
	}
}

func (h *SampahAdminHandler) tampilForm(w http.ResponseWriter, r *http.Request, status int, view jenisFormView) {
	if view.Edit {
		view.Judul = "Ubah jenis sampah"
		view.Action = fmt.Sprintf("/admin/jenis/%d/edit", view.ID)
	} else {
		view.Judul = "Tambah jenis sampah"
		view.Action = "/admin/jenis"
	}
	view.PageData = h.pageData(r, view.Judul)
	h.R.Tampil(w, r, "admin/jenis/form.html", status, view)
}

// jenisDariForm membaca field yang boleh diubah (API.md §6.3). stok_kg dan
// nilai_stok tidak pernah dibaca dari form.
func jenisDariForm(r *http.Request) model.JenisInput {
	return model.JenisInput{
		Nama:      r.PostFormValue("nama"),
		Kategori:  r.PostFormValue("kategori"),
		HargaBeli: r.PostFormValue("harga_beli"),
		HargaJual: r.PostFormValue("harga_jual"),
		Aktif:     centang(r.PostFormValue("is_active")),
	}
}
