package handler

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
	"github.com/shopspring/decimal"
)

const barisDefaultSetoran = 3

// SetoranLayanan adalah kontrak yang dibutuhkan SetoranHandler dari service.SetoranService.
type SetoranLayanan interface {
	PratinjauNomor(ctx context.Context, tanggal time.Time) (string, error)
	DataForm(ctx context.Context) ([]model.Nasabah, []model.JenisSampah, []model.Setoran, error)
	Detail(ctx context.Context, id int64) (model.Setoran, error)
	CatatSetoran(ctx context.Context, in model.SetoranInput, adminID int64) (model.Setoran, error)
}

// SetoranHandler menangani /admin/setoran dan /admin/setoran/{id} (API.md §7).
type SetoranHandler struct {
	R   *Renderer
	Svc SetoranLayanan
}

type setoranFormView struct {
	model.PageData
	NoSetoran string
	Form      model.SetoranForm
	Ringkasan model.SetoranRingkasan
	Nasabah   []model.Nasabah
	Jenis     []model.JenisSampah
	Riwayat   []model.Setoran
	Error     string
	FieldErrs map[string]string
}

type setoranDetailView struct {
	model.PageData
	Setoran model.Setoran
}

// Routes mendaftarkan seluruh route setoran admin (wajib role admin).
func (h *SetoranHandler) Routes(mux *http.ServeMux) {
	admin := func(f http.HandlerFunc) http.Handler { return middleware.WajibRole(model.RoleAdmin, f) }
	mux.Handle("GET /admin/setoran", admin(h.Form))
	mux.Handle("POST /admin/setoran", admin(h.Simpan))
	mux.Handle("GET /admin/setoran/{id}", admin(h.Detail))
}

func (h *SetoranHandler) lokasi() *time.Location {
	if h.R != nil && h.R.Loc != nil {
		return h.R.Loc
	}
	return time.FixedZone("WIB", 7*60*60)
}

// Form menampilkan GET /admin/setoran dengan pratinjau nomor dan 3 baris kosong default.
func (h *SetoranHandler) Form(w http.ResponseWriter, r *http.Request) {
	sekarang := time.Now().In(h.lokasi())
	form := model.SetoranForm{
		Tanggal: sekarang.Format("2006-01-02"),
		Baris:   make([]model.SetoranBarisForm, barisDefaultSetoran),
	}
	h.renderForm(w, r, http.StatusOK, form, "", nil)
}

// Simpan memproses POST /admin/setoran (API.md §7.2).
func (h *SetoranHandler) Simpan(w http.ResponseWriter, r *http.Request) {
	form, in, parseErr := setoranDariForm(r, h.lokasi())
	if parseErr != nil {
		var ve *service.ValidasiError
		errs := map[string]string{}
		if errors.As(parseErr, &ve) {
			errs[ve.Field] = ve.Pesan
		}
		h.renderForm(w, r, http.StatusUnprocessableEntity, form, parseErr.Error(), errs)
		return
	}

	user := middleware.UserDari(r.Context())
	res, err := h.Svc.CatatSetoran(r.Context(), in, user.ID)
	if err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			h.renderForm(w, r, http.StatusUnprocessableEntity, form, ve.Pesan, map[string]string{ve.Field: ve.Pesan})
			return
		}
		var ae *service.AppError
		if errors.As(err, &ae) && ae.Status == http.StatusUnprocessableEntity {
			h.renderForm(w, r, http.StatusUnprocessableEntity, form, ae.Pesan, nil)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/admin/setoran/%d?ok=created", res.ID), http.StatusSeeOther)
}

// Detail menampilkan GET /admin/setoran/{id} (API.md §7.3).
func (h *SetoranHandler) Detail(w http.ResponseWriter, r *http.Request) {
	id, ok := idDariPath(r)
	if !ok {
		h.R.Gagal(w, r, model.ErrNotFound)
		return
	}
	s, err := h.Svc.Detail(r.Context(), id)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	h.R.Tampil(w, r, "admin/setoran/detail.html", http.StatusOK, setoranDetailView{
		PageData: model.PageData{
			Title:  "Detail Setoran " + s.NoSetoran,
			Active: "setoran",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		Setoran: s,
	})
}

func (h *SetoranHandler) renderForm(w http.ResponseWriter, r *http.Request, status int,
	form model.SetoranForm, errMsg string, fieldErrs map[string]string) {

	nasabah, jenis, riwayat, err := h.Svc.DataForm(r.Context())
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}

	loc := h.lokasi()
	tgl := time.Now().In(loc)
	if strings.TrimSpace(form.Tanggal) != "" {
		if parsed, perr := time.ParseInLocation("2006-01-02", strings.TrimSpace(form.Tanggal), loc); perr == nil {
			tgl = parsed
		}
	} else {
		form.Tanggal = tgl.Format("2006-01-02")
	}

	noSetoran, err := h.Svc.PratinjauNomor(r.Context(), tgl)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}

	for len(form.Baris) < barisDefaultSetoran {
		form.Baris = append(form.Baris, model.SetoranBarisForm{})
	}

	ring := hitungRingkasanUntukForm(form, nasabah, jenis)

	h.R.Tampil(w, r, "admin/setoran/form.html", status, setoranFormView{
		PageData: model.PageData{
			Title:  "Catat Setoran",
			Active: "setoran",
			User:   middleware.UserDari(r.Context()),
			Flash:  FlashDari(r),
		},
		NoSetoran: noSetoran,
		Form:      form,
		Ringkasan: ring,
		Nasabah:   nasabah,
		Jenis:     jenis,
		Riwayat:   riwayat,
		Error:     errMsg,
		FieldErrs: fieldErrs,
	})
}

func hitungRingkasanUntukForm(form model.SetoranForm, nasabah []model.Nasabah, jenis []model.JenisSampah) model.SetoranRingkasan {
	var saldo, tunggakan decimal.Decimal
	if nid, err := strconv.ParseInt(strings.TrimSpace(form.NasabahID), 10, 64); err == nil && nid > 0 {
		for _, n := range nasabah {
			if n.ID == nid {
				saldo, tunggakan = n.Saldo, n.Tunggakan
				break
			}
		}
	}
	harga := make(map[int64]decimal.Decimal, len(jenis))
	for _, j := range jenis {
		harga[j.ID] = j.HargaBeli
	}
	var items []model.SetoranItem
	for _, b := range form.Baris {
		jid, err1 := strconv.ParseInt(strings.TrimSpace(b.JenisID), 10, 64)
		berat, err2 := parseDesimalForm(b.BeratKg)
		if err1 == nil && jid > 0 && err2 == nil && berat.IsPositive() {
			items = append(items, model.SetoranItem{JenisSampahID: jid, BeratKg: berat})
		}
	}
	return service.HitungRingkasanSetoran(saldo, tunggakan, items, harga)
}

func ambilSliceForm(r *http.Request, nama string) []string {
	if vals := r.PostForm[nama]; len(vals) > 0 {
		return vals
	}
	return r.PostForm[nama+"[]"]
}

func parseDesimalForm(s string) (decimal.Decimal, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	if s == "" {
		return decimal.Zero, errors.New("wajib diisi")
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, errors.New("format angka tidak valid")
	}
	if !d.Round(2).Equal(d) {
		return decimal.Zero, errors.New("maksimal 2 angka di belakang koma")
	}
	return d, nil
}

func setoranDariForm(r *http.Request, loc *time.Location) (model.SetoranForm, model.SetoranInput, error) {
	var form model.SetoranForm
	var in model.SetoranInput

	if err := r.ParseForm(); err != nil {
		return form, in, &service.ValidasiError{Field: "form", Pesan: "Form tidak dapat dibaca."}
	}

	form.NasabahID = strings.TrimSpace(r.PostFormValue("nasabah_id"))
	form.Tanggal = strings.TrimSpace(r.PostFormValue("tanggal"))
	form.Catatan = strings.TrimSpace(r.PostFormValue("catatan"))

	ids := ambilSliceForm(r, "jenis_sampah_id")
	berats := ambilSliceForm(r, "berat_kg")
	maksLen := len(ids)
	if len(berats) > maksLen {
		maksLen = len(berats)
	}
	if maksLen > maksBarisGudang {
		return form, in, &service.ValidasiError{Field: "items", Pesan: fmt.Sprintf("Maksimal %d baris sampah.", maksBarisGudang)}
	}
	for i := 0; i < maksLen; i++ {
		var jid, brt string
		if i < len(ids) {
			jid = strings.TrimSpace(ids[i])
		}
		if i < len(berats) {
			brt = strings.TrimSpace(berats[i])
		}
		form.Baris = append(form.Baris, model.SetoranBarisForm{JenisID: jid, BeratKg: brt})
	}

	if len(ids) != len(berats) {
		return form, in, &service.ValidasiError{Field: "items", Pesan: "Data rincian sampah tidak lengkap."}
	}

	nid, err := strconv.ParseInt(form.NasabahID, 10, 64)
	if err != nil || nid <= 0 {
		return form, in, &service.ValidasiError{Field: "nasabah_id", Pesan: "Pilih nasabah terlebih dahulu."}
	}
	in.NasabahID = nid

	if loc == nil {
		loc = time.FixedZone("WIB", 7*60*60)
	}
	if form.Tanggal == "" {
		in.Tanggal = time.Now().UTC()
		form.Tanggal = in.Tanggal.In(loc).Format("2006-01-02")
	} else {
		parsed, err := time.ParseInLocation("2006-01-02", form.Tanggal, loc)
		if err != nil {
			return form, in, &service.ValidasiError{Field: "tanggal", Pesan: "Format tanggal harus YYYY-MM-DD."}
		}
		sekarang := time.Now().In(loc)
		in.Tanggal = time.Date(parsed.Year(), parsed.Month(), parsed.Day(),
			sekarang.Hour(), sekarang.Minute(), sekarang.Second(), 0, loc).UTC()
	}

	in.Catatan = form.Catatan

	for i, b := range form.Baris {
		if b.JenisID == "" && b.BeratKg == "" {
			continue
		}
		if b.JenisID == "" || b.BeratKg == "" {
			return form, in, &service.ValidasiError{
				Field: "items",
				Pesan: fmt.Sprintf("Baris %d belum lengkap: pilih jenis dan isi berat.", i+1),
			}
		}
		jid, err := strconv.ParseInt(b.JenisID, 10, 64)
		if err != nil || jid <= 0 {
			return form, in, &service.ValidasiError{
				Field: "jenis_sampah_id",
				Pesan: fmt.Sprintf("Baris %d: pilihan jenis sampah tidak valid.", i+1),
			}
		}
		berat, err := parseDesimalForm(b.BeratKg)
		if err != nil {
			return form, in, &service.ValidasiError{
				Field: "berat_kg",
				Pesan: fmt.Sprintf("Baris %d: %s.", i+1, err.Error()),
			}
		}
		if !berat.IsPositive() {
			return form, in, &service.ValidasiError{
				Field: "berat_kg",
				Pesan: "Berat harus lebih dari 0.",
			}
		}
		in.Items = append(in.Items, model.SetoranItem{JenisSampahID: jid, BeratKg: berat})
	}

	if len(in.Items) == 0 {
		return form, in, &service.ValidasiError{Field: "items", Pesan: "Minimal 1 jenis sampah harus diisi."}
	}

	return form, in, nil
}
