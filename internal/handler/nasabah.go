package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// NasabahLayanan adalah kontrak yang dibutuhkan handler dari service.NasabahService.
type NasabahLayanan interface {
	Daftar(ctx context.Context, f model.FilterNasabah) (model.HalamanNasabah, error)
	Detail(ctx context.Context, id int64) (model.Nasabah, error)
	DetailLengkap(ctx context.Context, id int64) (model.NasabahDetail, error)
	TambahDenganAkun(ctx context.Context, in model.NasabahInput, akun model.AkunNasabahInput, adminID int64) (model.Nasabah, error)
	Ubah(ctx context.Context, id int64, in model.NasabahInput, adminID int64) error
	Hapus(ctx context.Context, id int64, adminID int64) error
	Profil(ctx context.Context, u model.User) (model.NasabahDetail, error)
	UbahProfil(ctx context.Context, u model.User, in model.ProfilInput) error
}

// PengaturanPembaca cukup untuk membaca pengaturan publik di halaman layanan
// (dipenuhi service.PengaturanService milik anggota E).
type PengaturanPembaca interface {
	Ambil(ctx context.Context) (model.Pengaturan, error)
}

// ---------------------------------------------------------------- admin: kelola nasabah (T2.3)

// NasabahAdminHandler menangani /admin/nasabah/** (API.md §5.1–5.5).
type NasabahAdminHandler struct {
	R   *Renderer
	Svc NasabahLayanan
}

type nasabahListView struct {
	model.PageData
	Filter  model.FilterNasabah
	Halaman model.HalamanNasabah
	PrevURL string // "" jika sudah di halaman pertama
	NextURL string // "" jika sudah di halaman terakhir
}

// nasabahFormView dipakai bersama oleh form tambah dan form edit
// (satu template untuk dua aksi, materi CRUD bagian 2).
type nasabahFormView struct {
	model.PageData
	Judul   string
	Action  string
	Edit    bool
	ID      int64
	NoInduk string
	Input   model.NasabahInput
	Email   string // hanya di form tambah; password tidak pernah dikirim balik
	Errors  map[string]string
}

type nasabahDetailView struct {
	model.PageData
	Detail model.NasabahDetail
}

// Routes mendaftarkan route admin nasabah. Semua route wajib role admin.
// Route literal /admin/nasabah/form lebih spesifik dari /admin/nasabah/{id}
// pada ServeMux Go 1.22, jadi tidak bentrok.
func (h *NasabahAdminHandler) Routes(mux *http.ServeMux) {
	admin := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleAdmin, f) }
	mux.Handle("GET /admin/nasabah", admin(h.Daftar))
	mux.Handle("GET /admin/nasabah/form", admin(h.FormTambah))
	mux.Handle("POST /admin/nasabah", admin(h.Simpan))
	mux.Handle("GET /admin/nasabah/{id}", admin(h.Detail))
	mux.Handle("GET /admin/nasabah/{id}/edit", admin(h.FormEdit))
	mux.Handle("POST /admin/nasabah/{id}/edit", admin(h.Update))
	mux.Handle("POST /admin/nasabah/{id}/hapus", admin(h.Hapus))
}

func (h *NasabahAdminHandler) pageData(r *http.Request, judul string) model.PageData {
	return model.PageData{
		Title:  judul,
		Active: "nasabah",
		User:   middleware.UserDari(r.Context()),
		Flash:  FlashDari(r),
	}
}

// Daftar menampilkan GET /admin/nasabah?q=&status=&page=&limit=.
func (h *NasabahAdminHandler) Daftar(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := model.FilterNasabah{
		Q:      q.Get("q"),
		Status: q.Get("status"),
		Page:   angkaQuery(q.Get("page")),
		Limit:  angkaQuery(q.Get("limit")),
	}

	hal, err := h.Svc.Daftar(r.Context(), f)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}

	// Filter yang dipakai ditampilkan kembali di form pencarian.
	f.Page, f.Limit = hal.Page, hal.Limit
	data := nasabahListView{
		PageData: h.pageData(r, "Nasabah"),
		Filter:   f,
		Halaman:  hal,
	}
	if hal.Page > 1 {
		data.PrevURL = urlDaftarNasabah(f, hal.Page-1)
	}
	if hal.Page < hal.TotalHalaman() {
		data.NextURL = urlDaftarNasabah(f, hal.Page+1)
	}
	h.R.Tampil(w, r, "admin/nasabah/list.html", http.StatusOK, data)
}

// urlDaftarNasabah membuat link pagination yang tetap membawa filter pencarian.
// url.Values meng-escape nilai q, jadi aman dari karakter aneh.
func urlDaftarNasabah(f model.FilterNasabah, page int) string {
	v := url.Values{}
	if f.Q != "" {
		v.Set("q", f.Q)
	}
	if f.Status != "" {
		v.Set("status", f.Status)
	}
	if f.Limit > 0 {
		v.Set("limit", strconv.Itoa(f.Limit))
	}
	v.Set("page", strconv.Itoa(page))
	return "/admin/nasabah?" + v.Encode()
}

// FormTambah menampilkan GET /admin/nasabah/form. Status default: aktif.
func (h *NasabahAdminHandler) FormTambah(w http.ResponseWriter, r *http.Request) {
	h.tampilForm(w, r, http.StatusOK, nasabahFormView{Input: model.NasabahInput{Aktif: true}})
}

// Simpan memproses POST /admin/nasabah.
func (h *NasabahAdminHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	in := nasabahDariForm(r)
	akun := model.AkunNasabahInput{
		Email:    r.PostFormValue("email"),
		Password: r.PostFormValue("password"),
	}
	view := nasabahFormView{Input: in, Email: akun.Email}

	// Semua error ditampilkan sekaligus di bawah field masing-masing.
	errs := service.ValidasiNasabah(in)
	for field, pesan := range service.ValidasiAkunNasabah(akun) {
		errs[field] = pesan
	}
	if len(errs) > 0 {
		view.Errors = errs
		h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
		return
	}

	admin := middleware.UserDari(r.Context())
	if _, err := h.Svc.TambahDenganAkun(r.Context(), in, akun, admin.ID); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			view.Errors = map[string]string{ve.Field: ve.Pesan}
			h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, "/admin/nasabah?ok=created", http.StatusSeeOther)
}

// Detail menampilkan GET /admin/nasabah/{id}.
func (h *NasabahAdminHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	d, err := h.Svc.DetailLengkap(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.R.Tampil(w, r, "admin/nasabah/detail.html", http.StatusOK, nasabahDetailView{
		PageData: h.pageData(r, d.Nama),
		Detail:   d,
	})
}

// FormEdit menampilkan GET /admin/nasabah/{id}/edit dengan data lama (pre-fill).
func (h *NasabahAdminHandler) FormEdit(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	n, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.tampilForm(w, r, http.StatusOK, nasabahFormView{Edit: true, ID: id, NoInduk: n.NoInduk, Input: n.Input()})
}

// Update memproses POST /admin/nasabah/{id}/edit.
func (h *NasabahAdminHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	in := nasabahDariForm(r)
	view := nasabahFormView{Edit: true, ID: id, Input: in}

	if errs := service.ValidasiNasabah(in); len(errs) > 0 {
		view.Errors = errs
		h.tampilFormEdit(w, r, view)
		return
	}

	admin := middleware.UserDari(r.Context())
	if err := h.Svc.Ubah(r.Context(), id, in, admin.ID); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			view.Errors = map[string]string{ve.Field: ve.Pesan}
			h.tampilFormEdit(w, r, view)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, fmt.Sprintf("/admin/nasabah/%d?ok=updated", id), http.StatusSeeOther)
}

// tampilFormEdit me-render ulang form edit 422. Nomor rekening dibaca lagi dari
// database karena tidak ikut dikirim form (dan memang tidak boleh diubah).
func (h *NasabahAdminHandler) tampilFormEdit(w http.ResponseWriter, r *http.Request, view nasabahFormView) {
	n, err := h.Svc.Detail(r.Context(), view.ID)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	view.NoInduk = n.NoInduk
	h.tampilForm(w, r, http.StatusUnprocessableEntity, view)
}

// Hapus memproses POST /admin/nasabah/{id}/hapus (soft delete).
// Nasabah yang sudah bertransaksi → 303 kembali ke detail dengan ?err=conflict
// (API.md §5.5), supaya admin bisa langsung menonaktifkannya.
func (h *NasabahAdminHandler) Hapus(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	admin := middleware.UserDari(r.Context())
	err := h.Svc.Hapus(r.Context(), id, admin.ID)
	switch {
	case err == nil:
		http.Redirect(w, r, "/admin/nasabah?ok=deleted", http.StatusSeeOther)
	case errors.Is(err, model.ErrConflict):
		http.Redirect(w, r, fmt.Sprintf("/admin/nasabah/%d?err=conflict", id), http.StatusSeeOther)
	default:
		h.R.Gagal(w, r, err)
	}
}

func (h *NasabahAdminHandler) tampilForm(w http.ResponseWriter, r *http.Request, status int, view nasabahFormView) {
	if view.Edit {
		view.Judul = "Ubah data nasabah"
		view.Action = fmt.Sprintf("/admin/nasabah/%d/edit", view.ID)
	} else {
		view.Judul = "Tambah nasabah"
		view.Action = "/admin/nasabah"
	}
	view.PageData = h.pageData(r, view.Judul)
	h.R.Tampil(w, r, "admin/nasabah/form.html", status, view)
}

// nasabahDariForm hanya membaca field yang boleh diisi admin (API.md §5.2/5.4).
// saldo, tunggakan, dan no_induk tidak dibaca walau dikirim (mencegah mass assignment).
func nasabahDariForm(r *http.Request) model.NasabahInput {
	return model.NasabahInput{
		Nama:   r.PostFormValue("nama"),
		Alamat: r.PostFormValue("alamat"),
		NoTelp: r.PostFormValue("no_telp"),
		Aktif:  centang(r.PostFormValue("is_active")),
	}
}

// ---------------------------------------------------------------- nasabah: profil & layanan (T2.7, T2.8)

// NasabahMandiriHandler menangani halaman milik nasabah yang sedang login:
// /nasabah/profil dan /nasabah/layanan (API.md §4.2 & §4.5).
type NasabahMandiriHandler struct {
	R          *Renderer
	Svc        NasabahLayanan
	Jenis      JenisLayanan
	Pengaturan PengaturanPembaca
}

type profilView struct {
	model.PageData
	Profil model.NasabahDetail
	Input  model.ProfilInput
	Errors map[string]string
}

type layananView struct {
	model.PageData
	Jenis      []model.JenisSampah
	Pengaturan model.Pengaturan
}

// Routes mendaftarkan route profil dan layanan. Semua route wajib role nasabah.
func (h *NasabahMandiriHandler) Routes(mux *http.ServeMux) {
	nasabah := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleNasabah, f) }
	mux.Handle("GET /nasabah/profil", nasabah(h.Profil))
	mux.Handle("POST /nasabah/profil", nasabah(h.SimpanProfil))
	mux.Handle("GET /nasabah/layanan", nasabah(h.Layanan))
}

// Profil menampilkan GET /nasabah/profil. Nasabah diambil dari sesi, bukan dari URL.
func (h *NasabahMandiriHandler) Profil(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserDari(r.Context())
	p, err := h.Svc.Profil(r.Context(), u)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	in := model.ProfilInput{Nama: p.Nama, Alamat: p.Alamat, NoTelp: p.NoTelp}
	h.tampilProfil(w, r, http.StatusOK, p, in, nil)
}

// SimpanProfil memproses POST /nasabah/profil: hanya nama, alamat, no_telp.
func (h *NasabahMandiriHandler) SimpanProfil(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	u := middleware.UserDari(r.Context())
	in := model.ProfilInput{
		Nama:   r.PostFormValue("nama"),
		Alamat: r.PostFormValue("alamat"),
		NoTelp: r.PostFormValue("no_telp"),
	}

	errs := service.ValidasiNasabah(model.NasabahInput{Nama: in.Nama, Alamat: in.Alamat, NoTelp: in.NoTelp})
	if len(errs) == 0 {
		err := h.Svc.UbahProfil(r.Context(), u, in)
		if err == nil {
			http.Redirect(w, r, "/nasabah/profil?ok=profile", http.StatusSeeOther)
			return
		}
		var ve *service.ValidasiError
		if !errors.As(err, &ve) {
			h.R.Gagal(w, r, err)
			return
		}
		errs = map[string]string{ve.Field: ve.Pesan}
	}

	// Validasi gagal: tampilkan lagi form dengan nilai yang baru diketik.
	p, err := h.Svc.Profil(r.Context(), u)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.tampilProfil(w, r, http.StatusUnprocessableEntity, p, in, errs)
}

func (h *NasabahMandiriHandler) tampilProfil(w http.ResponseWriter, r *http.Request, status int,
	p model.NasabahDetail, in model.ProfilInput, errs map[string]string) {
	h.R.Tampil(w, r, "nasabah/profil.html", status, profilView{
		PageData: model.PageData{
			Title:  "Data Nasabah",
			Active: "profil",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Profil: p,
		Input:  in,
		Errors: errs,
	})
}

// Layanan menampilkan GET /nasabah/layanan: katalog harga jenis aktif dan
// aturan bank sampah. Harga jual, stok, dan nilai stok (HPP) tidak ditampilkan.
func (h *NasabahMandiriHandler) Layanan(w http.ResponseWriter, r *http.Request) {
	jenis, err := h.Jenis.DaftarAktif(r.Context())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	p, err := h.Pengaturan.Ambil(r.Context())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.R.Tampil(w, r, "nasabah/layanan.html", http.StatusOK, layananView{
		PageData: model.PageData{
			Title:  "Informasi Layanan",
			Active: "layanan",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Jenis:      jenis,
		Pengaturan: p,
	})
}

// ---------------------------------------------------------------- helper bersama nasabah & jenis

// idDariPath membaca {id} dari URL. ID bukan angka atau < 1 dianggap tidak ditemukan.
func idDariPath(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	return id, err == nil && id > 0
}

// angkaQuery membaca angka dari query string; isian yang bukan angka dianggap 0
// (service yang merapikannya menjadi nilai default).
func angkaQuery(s string) int {
	n, err := strconv.Atoi(s)
	if err != nil {
		return 0
	}
	return n
}

// centang membaca checkbox HTML: tercentang mengirim "1" (atau "on" bila tanpa value).
func centang(v string) bool {
	return v == "1" || v == "on" || v == "true"
}
