package handler

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// ----------------------------------------------------------------- tiruan

type fakeStokSvc struct {
	campur, terpilah     []model.StokGudang
	data                 model.StokHalaman
	qTerakhir, kTerakhir string
}

func (f *fakeStokSvc) Pilihan(context.Context) ([]model.StokGudang, []model.StokGudang, error) {
	return f.campur, f.terpilah, nil
}
func (f *fakeStokSvc) Daftar(_ context.Context, q, kategori string) (model.StokHalaman, error) {
	f.qTerakhir, f.kTerakhir = q, kategori
	return f.data, nil
}

type fakePemilahanSvc struct {
	err       error
	masuk     model.PemilahanInput
	adminID   int64
	dipanggil bool
	riwayat   []model.Pemilahan
}

func (f *fakePemilahanSvc) Catat(_ context.Context, in model.PemilahanInput, adminID int64) (model.Pemilahan, error) {
	f.dipanggil, f.masuk, f.adminID = true, in, adminID
	return model.Pemilahan{ID: 1}, f.err
}
func (f *fakePemilahanSvc) Daftar(context.Context, int) ([]model.Pemilahan, model.Paging, error) {
	return f.riwayat, model.Paging{Halaman: 1, TotalHalaman: 1, Total: len(f.riwayat)}, nil
}

type fakePenjualanSvc struct {
	err       error
	masuk     model.PenjualanInput
	adminID   int64
	riwayat   []model.Penjualan
	detail    model.Penjualan
	detailErr error
}

func (f *fakePenjualanSvc) Catat(_ context.Context, in model.PenjualanInput, adminID int64) (model.Penjualan, error) {
	f.masuk, f.adminID = in, adminID
	return model.Penjualan{ID: 5, NoFaktur: "INV-20261118-0001"}, f.err
}
func (f *fakePenjualanSvc) Daftar(context.Context, int) ([]model.Penjualan, model.Paging, error) {
	return f.riwayat, model.Paging{Halaman: 1, TotalHalaman: 1, Total: len(f.riwayat)}, nil
}
func (f *fakePenjualanSvc) Detail(_ context.Context, id int64) (model.Penjualan, error) {
	return f.detail, f.detailErr
}

// ----------------------------------------------------------------- bantu

func stokTiruan() *fakeStokSvc {
	return &fakeStokSvc{
		campur: []model.StokGudang{
			{ID: 1, Kode: "PLC", Nama: "Plastik Campur", Kategori: "campur", StokKg: dec("100"), NilaiStok: dec("100000")},
		},
		terpilah: []model.StokGudang{
			{ID: 2, Kode: "PET", Nama: "Botol PET", Kategori: "terpilah", HargaJual: dec("1800"), StokKg: dec("120"), NilaiStok: dec("156000")},
			{ID: 3, Kode: "HDP", Nama: "HDPE", Kategori: "terpilah", HargaJual: dec("1500"), StokKg: dec("10"), NilaiStok: dec("12000")},
		},
		data: model.StokHalaman{
			Baris: []model.StokGudang{
				{ID: 2, Kode: "PET", Nama: "Botol PET", Kategori: "terpilah", StokKg: dec("120"), NilaiStok: dec("156000")},
			},
			JumlahJenis: 1, TotalKg: dec("120"), TotalNilai: dec("156000"),
		},
	}
}

func waktuHandler() time.Time { return time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC) }

type paket struct {
	h   *GudangHandlers
	pem *fakePemilahanSvc
	pen *fakePenjualanSvc
	stk *fakeStokSvc
	mux *http.ServeMux
}

// siapkan merangkai handler + route dengan middleware admin sungguhan.
// User admin disuntik lewat header X-Role agar mudah dites.
func siapkan() *paket {
	p := &paket{pem: &fakePemilahanSvc{}, pen: &fakePenjualanSvc{}, stk: stokTiruan()}
	p.h = NewGudangHandlers(newTestRenderer(), p.pem, p.pen, p.stk)
	p.h.Penjualan.Now = waktuHandler
	p.h.Stok.Now = waktuHandler

	p.mux = http.NewServeMux()
	p.h.Daftarkan(p.mux, func(h http.Handler) http.Handler {
		return middleware.WajibRole(model.RoleAdmin, h)
	})
	return p
}

func (p *paket) layani(method, target string, form url.Values, role string) *httptest.ResponseRecorder {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	if role != "" {
		req = req.WithContext(middleware.DenganUser(req.Context(), model.User{ID: 7, Username: "admin", Role: role, Aktif: true}))
	}
	rec := httptest.NewRecorder()
	p.mux.ServeHTTP(rec, req)
	return rec
}

func harusMemuat(t *testing.T, body string, potongan ...string) {
	t.Helper()
	for _, s := range potongan {
		if !strings.Contains(body, s) {
			t.Errorf("body tidak memuat %q", s)
		}
	}
}

// ----------------------------------------------------------------- route & akses

func TestGudangRoute_AksesPerPeran(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/stok", nil, "")
	if rec.Code != http.StatusSeeOther || !strings.HasPrefix(rec.Header().Get("Location"), "/login?next=") {
		t.Errorf("belum login: %d %q, harapan 303 ke /login", rec.Code, rec.Header().Get("Location"))
	}
	if rec := p.layani("GET", "/admin/stok", nil, model.RoleNasabah); rec.Code != http.StatusForbidden {
		t.Errorf("nasabah: %d, harapan 403", rec.Code)
	}
	for _, path := range []string{"/admin/pemilahan", "/admin/penjualan", "/admin/stok"} {
		if rec := p.layani("GET", path, nil, model.RoleAdmin); rec.Code != http.StatusOK {
			t.Errorf("admin GET %s: %d, harapan 200", path, rec.Code)
		}
	}
	// POST juga dijaga: nasabah tidak boleh mengubah stok.
	if rec := p.layani("POST", "/admin/pemilahan", url.Values{"x": {"1"}}, model.RoleNasabah); rec.Code != http.StatusForbidden || p.pem.dipanggil {
		t.Errorf("POST nasabah: %d dipanggil=%v", rec.Code, p.pem.dipanggil)
	}
}

// ----------------------------------------------------------------- pemilahan

func formPemilahanOK() url.Values {
	return url.Values{
		"jenis_sampah_campur_id": {"1"},
		"berat_campur_kg":        {"50"},
		"berat_residu_kg":        {"5"},
		"jenis_sampah_id":        {"2", "3"},
		"berat_hasil_kg":         {"20", "15"},
	}
}

func TestPemilahan_FormTampilDenganTigaBarisDefault(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/pemilahan", nil, model.RoleAdmin)
	body := rec.Body.String()
	harusMemuat(t, body, "Pemilahan sampah", "Plastik Campur — stok 100 kg", "Botol PET",
		"Belum ada pemilahan", "Simpan pemilahan", "Residu tidak masuk stok", "/static/js/gudang.js")
	// 3 baris default + 1 baris di <template> untuk JS = 4
	if n := strings.Count(body, `class="line-row" data-row`); n != 4 {
		t.Errorf("jumlah baris %d, harapan 4 (3 default + 1 template)", n)
	}
}

func TestPemilahan_SimpanSukses(t *testing.T) {
	p := siapkan()
	rec := p.layani("POST", "/admin/pemilahan", formPemilahanOK(), model.RoleAdmin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/pemilahan?ok=created" {
		t.Fatalf("status %d lokasi %q", rec.Code, rec.Header().Get("Location"))
	}
	if p.pem.adminID != 7 || p.pem.masuk.JenisCampurID != 1 || len(p.pem.masuk.Hasil) != 2 {
		t.Errorf("input ke service salah: id=%d %+v", p.pem.adminID, p.pem.masuk)
	}
}

func TestPemilahan_FlashSetelahRedirect(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/pemilahan?ok=created", nil, model.RoleAdmin)
	harusMemuat(t, rec.Body.String(), "Data berhasil disimpan.", "flash-success")
}

func TestPemilahan_FormatSalahRender422DanNilaiDipertahankan(t *testing.T) {
	p := siapkan()
	f := formPemilahanOK()
	f.Set("berat_campur_kg", "abc")
	rec := p.layani("POST", "/admin/pemilahan", f, model.RoleAdmin)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, harapan 422", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "Berat yang diproses: format angka tidak valid", `value="abc"`, `value="20"`)
	if p.pem.dipanggil {
		t.Errorf("service tidak boleh dipanggil saat format salah")
	}
	// jenis campur yang dipilih tetap terpilih
	harusMemuat(t, rec.Body.String(), `<option value="1" selected>`)
}

func TestPemilahan_AturanBisnisRender422(t *testing.T) {
	p := siapkan()
	p.pem.err = service.ErrPemilahanStokKurang
	rec := p.layani("POST", "/admin/pemilahan", formPemilahanOK(), model.RoleAdmin)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, harapan 422", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "Stok sampah campur tidak mencukupi", `value="50"`)
}

func TestPemilahan_ErrorServerJadi500TanpaBocor(t *testing.T) {
	p := siapkan()
	p.pem.err = errors.New("dial tcp 10.0.0.5:3306: connection refused")
	rec := p.layani("POST", "/admin/pemilahan", formPemilahanOK(), model.RoleAdmin)
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status %d, harapan 500", rec.Code)
	}
	if strings.Contains(rec.Body.String(), "10.0.0.5") {
		t.Errorf("detail internal bocor ke pengguna")
	}
}

func TestPemilahan_RiwayatDitampilkan(t *testing.T) {
	p := siapkan()
	p.pem.riwayat = []model.Pemilahan{{
		ID: 1, JenisCampurNama: "Plastik Campur", BeratCampurKg: dec("50"), BeratResiduKg: dec("5"),
		NilaiCampur: dec("50000"), Tanggal: waktuHandler(),
		Detail: []model.PemilahanDetail{{JenisNama: "Botol PET", BeratKg: dec("20")}},
	}}
	rec := p.layani("GET", "/admin/pemilahan", nil, model.RoleAdmin)
	harusMemuat(t, rec.Body.String(), "Botol PET: 20 kg", "Rp 50.000", "18 Nov 2026")
}

// ----------------------------------------------------------------- penjualan

func formPenjualanOK() url.Values {
	return url.Values{
		"nama_pengepul":   {"CV Maju Jaya"},
		"tanggal":         {"2026-11-18"},
		"jenis_sampah_id": {"2"},
		"berat_kg":        {"116"},
		"harga_jual_kg":   {"1800"},
	}
}

func TestPenjualan_FormMemuatStokDanHargaMaster(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/penjualan", nil, model.RoleAdmin)
	harusMemuat(t, rec.Body.String(), "Penjualan ke pengepul", `data-stok="120"`, `data-harga="1800"`,
		"Botol PET — stok 120 kg", `value="2026-11-18"`, "Belum ada penjualan")
}

func TestPenjualan_SimpanSuksesRedirectKeDetail(t *testing.T) {
	p := siapkan()
	rec := p.layani("POST", "/admin/penjualan", formPenjualanOK(), model.RoleAdmin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/penjualan/5?ok=created" {
		t.Fatalf("status %d lokasi %q", rec.Code, rec.Header().Get("Location"))
	}
	if p.pen.adminID != 7 || p.pen.masuk.NamaPengepul != "CV Maju Jaya" || !p.pen.masuk.Baris[0].HargaJualKg.Valid {
		t.Errorf("input ke service salah: %+v", p.pen.masuk)
	}
}

func TestPenjualan_StokKurangRender422DenganNamaJenis(t *testing.T) {
	p := siapkan()
	p.pen.err = wrapStokKurang("Botol PET")
	rec := p.layani("POST", "/admin/penjualan", formPenjualanOK(), model.RoleAdmin)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "Stok tidak mencukupi untuk Botol PET", `value="CV Maju Jaya"`, `value="116"`)
}

func wrapStokKurang(nama string) error {
	return &wrapErr{service.ErrPenjualanStokKurang, nama}
}

type wrapErr struct {
	dasar error
	nama  string
}

func (w *wrapErr) Error() string { return w.dasar.Error() + " untuk " + w.nama }
func (w *wrapErr) Unwrap() error { return w.dasar }

func TestPenjualan_DetailMenampilkanSnapshot(t *testing.T) {
	p := siapkan()
	p.pen.detail = model.Penjualan{
		ID: 5, NoFaktur: "INV-20261118-0001", Pengepul: "CV Maju Jaya", Tanggal: waktuHandler(),
		TotalNilai: dec("208800"), TotalHPP: dec("150800"), TotalLaba: dec("58000"),
		Detail: []model.PenjualanDetail{{
			JenisNama: "Botol PET", BeratKg: dec("116"), HargaJualKg: dec("1800"), Subtotal: dec("208800"),
			HargaBeliRata2: dec("1300"), HPP: dec("150800"), Laba: dec("58000"),
		}},
	}
	rec := p.layani("GET", "/admin/penjualan/5?ok=created", nil, model.RoleAdmin)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "INV-20261118-0001", "CV Maju Jaya", "Rp 208.800", "Rp 150.800",
		"Rp 58.000", "Margin 27,78%", "Rp 1.300,00", "Data berhasil disimpan.", "Penjualan baru")
}

func TestPenjualan_DetailTidakAdaJadi404(t *testing.T) {
	p := siapkan()
	p.pen.detailErr = model.ErrNotFound
	if rec := p.layani("GET", "/admin/penjualan/99", nil, model.RoleAdmin); rec.Code != http.StatusNotFound {
		t.Errorf("id tidak ada: %d, harapan 404", rec.Code)
	}
	if rec := p.layani("GET", "/admin/penjualan/abc", nil, model.RoleAdmin); rec.Code != http.StatusNotFound {
		t.Errorf("id bukan angka: %d, harapan 404", rec.Code)
	}
}

// ----------------------------------------------------------------- stok

func TestStok_TampilKPIDanTabel(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/stok", nil, model.RoleAdmin)
	harusMemuat(t, rec.Body.String(), "Stok gudang", "Botol PET", "120 kg", "Rp 156.000", "Rp 1.300,00",
		"print-header", "Dicetak: 18 Nov 2026 10:00", "Cetak stok")
}

func TestStok_FilterDiteruskanDanKategoriNgawurDiabaikan(t *testing.T) {
	p := siapkan()
	p.layani("GET", "/admin/stok?q=pet&kategori=campur", nil, model.RoleAdmin)
	if p.stk.qTerakhir != "pet" || p.stk.kTerakhir != "campur" {
		t.Errorf("filter %q/%q", p.stk.qTerakhir, p.stk.kTerakhir)
	}
	p.layani("GET", "/admin/stok?kategori=ngawur", nil, model.RoleAdmin)
	if p.stk.kTerakhir != "" {
		t.Errorf("kategori ngawur harus dikosongkan, dapat %q", p.stk.kTerakhir)
	}
}

func TestStok_KosongTampilPesan(t *testing.T) {
	p := siapkan()
	p.stk.data = model.StokHalaman{}
	rec := p.layani("GET", "/admin/stok?q=zzz", nil, model.RoleAdmin)
	harusMemuat(t, rec.Body.String(), "Tidak ada jenis sampah yang cocok", `value="zzz"`)
}

func TestStok_QueryDiEscape(t *testing.T) {
	p := siapkan()
	rec := p.layani("GET", "/admin/stok?q="+url.QueryEscape(`"><script>alert(1)</script>`), nil, model.RoleAdmin)
	if strings.Contains(rec.Body.String(), "<script>alert(1)") {
		t.Errorf("input pengguna tidak ter-escape (XSS)")
	}
}
