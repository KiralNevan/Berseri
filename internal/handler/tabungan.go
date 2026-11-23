package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
	"github.com/shopspring/decimal"
)

// TabunganLayanan adalah kontrak yang dibutuhkan TabunganHandler dari service.TabunganService.
type TabunganLayanan interface {
	Tarik(ctx context.Context, nasabahID int64, in model.TarikInput, actorID int64) (model.MutasiSaldo, error)
	BukuTabungan(ctx context.Context, nasabahID int64, f model.FilterMutasi) (model.Nasabah, model.HalamanMutasi, model.FilterMutasi, decimal.Decimal, error)
	BerandaNasabah(ctx context.Context, u model.User, tahun int) (model.NasabahBerandaView, error)
}

// TabunganHandler menangani /nasabah/beranda, /nasabah/tabungan, dan /admin/nasabah/{id}/tabungan.
type TabunganHandler struct {
	R   *Renderer
	Svc TabunganLayanan
}

type tabunganView struct {
	model.PageData
	ModeAdmin   bool
	Nasabah     model.Nasabah
	Halaman     model.HalamanMutasi
	Filter      model.FilterMutasi
	MinSaldo    decimal.Decimal
	FilterURL   string
	TarikAction string
	BackURL     string
	PrevURL     string
	NextURL     string
	Form        model.TarikForm
	Error       string
	Errors      map[string]string
}

// Routes mendaftarkan route tabungan & beranda nasabah serta buku tabungan admin.
func (h *TabunganHandler) Routes(mux *http.ServeMux) {
	nasabah := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleNasabah, f) }
	admin := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleAdmin, f) }

	mux.Handle("GET /nasabah/beranda", nasabah(h.Beranda))
	mux.Handle("GET /nasabah/tabungan", nasabah(h.TabunganNasabah))
	mux.Handle("POST /nasabah/tabungan/tarik", nasabah(h.TarikNasabah))

	mux.Handle("GET /admin/nasabah/{id}/tabungan", admin(h.TabunganAdmin))
	mux.Handle("POST /admin/nasabah/{id}/tarik", admin(h.TarikAdmin))
}

// Beranda menampilkan GET /nasabah/beranda (T3.9, DESIGN.md §6.3).
func (h *TabunganHandler) Beranda(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserDari(r.Context())
	tahun := angkaQuery(r.URL.Query().Get("tahun"))

	v, err := h.Svc.BerandaNasabah(r.Context(), u, tahun)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	v.PageData = model.PageData{
		Title:  "Beranda",
		Active: "beranda",
		User:   u,
		Flash:  FlashDari(r),
	}
	h.R.Tampil(w, r, "nasabah/beranda.html", http.StatusOK, v)
}

// TabunganNasabah menampilkan GET /nasabah/tabungan (T3.7).
func (h *TabunganHandler) TabunganNasabah(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserDari(r.Context())
	if u.NasabahID == nil {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	h.renderTabungan(w, r, false, *u.NasabahID, http.StatusOK, model.TarikForm{Metode: model.MetodeTunai}, "", nil)
}

// TarikNasabah memproses POST /nasabah/tabungan/tarik (API.md §4.4).
func (h *TabunganHandler) TarikNasabah(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserDari(r.Context())
	if u.NasabahID == nil {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	h.prosesTarik(w, r, false, *u.NasabahID, u.ID, "/nasabah/tabungan?ok=withdrawn")
}

// TabunganAdmin menampilkan GET /admin/nasabah/{id}/tabungan (T3.8).
func (h *TabunganHandler) TabunganAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	h.renderTabungan(w, r, true, id, http.StatusOK, model.TarikForm{Metode: model.MetodeTunai}, "", nil)
}

// TarikAdmin memproses POST /admin/nasabah/{id}/tarik (API.md §5.7).
func (h *TabunganHandler) TarikAdmin(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	u := middleware.UserDari(r.Context())
	h.prosesTarik(w, r, true, id, u.ID, fmt.Sprintf("/admin/nasabah/%d/tabungan?ok=withdrawn", id))
}

func (h *TabunganHandler) prosesTarik(w http.ResponseWriter, r *http.Request, modeAdmin bool, nasabahID, actorID int64, redirectOK string) {
	form, in, parseErr := tarikDariForm(r)
	if parseErr != nil {
		var ve *service.ValidasiError
		errs := map[string]string{}
		if errors.As(parseErr, &ve) {
			errs[ve.Field] = ve.Pesan
		}
		h.renderTabungan(w, r, modeAdmin, nasabahID, http.StatusUnprocessableEntity, form, parseErr.Error(), errs)
		return
	}

	if _, err := h.Svc.Tarik(r.Context(), nasabahID, in, actorID); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			h.renderTabungan(w, r, modeAdmin, nasabahID, http.StatusUnprocessableEntity, form, ve.Pesan, map[string]string{ve.Field: ve.Pesan})
			return
		}
		var ae *service.AppError
		if errors.As(err, &ae) && ae.Status == http.StatusUnprocessableEntity {
			h.renderTabungan(w, r, modeAdmin, nasabahID, http.StatusUnprocessableEntity, form, ae.Pesan, map[string]string{"nominal": ae.Pesan})
			return
		}
		h.R.Gagal(w, r, err)
		return
	}

	http.Redirect(w, r, redirectOK, http.StatusSeeOther)
}

func (h *TabunganHandler) renderTabungan(w http.ResponseWriter, r *http.Request, modeAdmin bool, nasabahID int64,
	status int, form model.TarikForm, errMsg string, errs map[string]string) {

	q := r.URL.Query()
	filter := model.FilterMutasi{
		Bulan: q.Get("bulan"),
		Tipe:  q.Get("tipe"),
		Page:  angkaQuery(q.Get("page")),
	}

	n, hal, filterRapi, minSaldo, err := h.Svc.BukuTabungan(r.Context(), nasabahID, filter)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}

	baseURL := "/nasabah/tabungan"
	tarikAction := "/nasabah/tabungan/tarik"
	backURL := "/nasabah/beranda"
	active := "tabungan"
	tpl := "nasabah/tabungan.html"
	title := "Buku Tabungan"
	if modeAdmin {
		baseURL = fmt.Sprintf("/admin/nasabah/%d/tabungan", nasabahID)
		tarikAction = fmt.Sprintf("/admin/nasabah/%d/tarik", nasabahID)
		backURL = fmt.Sprintf("/admin/nasabah/%d", nasabahID)
		active = "nasabah"
		tpl = "admin/nasabah/tabungan.html"
		title = "Tabungan " + n.Nama
	}

	var prevURL, nextURL string
	if hal.Page > 1 {
		prevURL = linkFilterMutasi(baseURL, filterRapi, hal.Page-1)
	}
	if hal.Page < hal.TotalHalaman() {
		nextURL = linkFilterMutasi(baseURL, filterRapi, hal.Page+1)
	}

	h.R.Tampil(w, r, tpl, status, tabunganView{
		PageData: model.PageData{
			Title:  title,
			Active: active,
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		ModeAdmin:   modeAdmin,
		Nasabah:     n,
		Halaman:     hal,
		Filter:      filterRapi,
		MinSaldo:    minSaldo,
		FilterURL:   baseURL,
		TarikAction: tarikAction,
		BackURL:     backURL,
		PrevURL:     prevURL,
		NextURL:     nextURL,
		Form:        form,
		Error:       errMsg,
		Errors:      errs,
	})
}

func linkFilterMutasi(base string, f model.FilterMutasi, page int) string {
	v := url.Values{}
	if f.Bulan != "" {
		v.Set("bulan", f.Bulan)
	}
	if f.Tipe != "" {
		v.Set("tipe", f.Tipe)
	}
	if page > 1 {
		v.Set("page", strconv.Itoa(page))
	}
	if enc := v.Encode(); enc != "" {
		return base + "?" + enc
	}
	return base
}

func tarikDariForm(r *http.Request) (model.TarikForm, model.TarikInput, error) {
	var form model.TarikForm
	var in model.TarikInput

	if err := r.ParseForm(); err != nil {
		return form, in, &service.ValidasiError{Field: "nominal", Pesan: "Form tidak dapat dibaca."}
	}

	form.Nominal = strings.TrimSpace(r.PostFormValue("nominal"))
	form.Metode = strings.TrimSpace(r.PostFormValue("metode"))
	form.Keterangan = strings.TrimSpace(r.PostFormValue("keterangan"))

	nom, err := parseDesimalForm(form.Nominal)
	if err != nil {
		return form, in, &service.ValidasiError{Field: "nominal", Pesan: "Nominal penarikan: " + err.Error() + "."}
	}
	in.Nominal = nom
	in.Metode = form.Metode
	in.Keterangan = form.Keterangan
	return form, in, nil
}
