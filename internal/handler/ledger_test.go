package handler

import (
	"context"
	"encoding/json"
	"html/template"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
	"github.com/shopspring/decimal"
)

type fakeSetoranSvc struct {
	errCatat error
	catatIn  model.SetoranInput
}

func (f *fakeSetoranSvc) PratinjauNomor(_ context.Context, _ time.Time) (string, error) {
	return "STR-20261102-0001", nil
}

func (f *fakeSetoranSvc) DataForm(_ context.Context) ([]model.Nasabah, []model.JenisSampah, []model.Setoran, error) {
	return []model.Nasabah{nasabahContoh()}, jenisContoh(), []model.Setoran{{
		ID: 1, NasabahID: 7, NasabahNoInduk: "NSB-0007", NasabahNama: "Budi",
		NoSetoran: "STR-20261102-0001", TotalNilai: dec("21150"),
		PotonganTunggakan: dec("10000"), SaldoMasuk: dec("11150"),
		Tanggal: time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
	}}, nil
}

func (f *fakeSetoranSvc) Detail(_ context.Context, id int64) (model.Setoran, error) {
	if id != 1 {
		return model.Setoran{}, model.ErrNotFound
	}
	return model.Setoran{
		ID: 1, NasabahID: 7, NasabahNoInduk: "NSB-0007", NasabahNama: "Budi <script>",
		NoSetoran: "STR-20261102-0001", TotalNilai: dec("21150"),
		PotonganTunggakan: dec("10000"), SaldoMasuk: dec("11150"),
		Tanggal: time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
		Detail: []model.SetoranDetail{{
			ID: 1, SetoranID: 1, JenisID: 1, JenisKode: "KRD", JenisNama: "Kardus",
			BeratKg: dec("5.5"), HargaPerKg: dec("1300"), Subtotal: dec("7150"),
		}},
		Mutasi: []model.MutasiSaldo{{
			ID: 1, NasabahID: 7, Tipe: model.MutasiSetoran,
			Nominal: dec("21150"), SaldoAkhir: dec("36150"), TunggakanAkhir: dec("10000"),
			CreatedAt: time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
		}},
	}, nil
}

func (f *fakeSetoranSvc) CatatSetoran(_ context.Context, in model.SetoranInput, _ int64) (model.Setoran, error) {
	f.catatIn = in
	if f.errCatat != nil {
		return model.Setoran{}, f.errCatat
	}
	return model.Setoran{ID: 1, NoSetoran: "STR-20261102-0001"}, nil
}

type fakeTabunganSvc struct {
	errTarik error
	tarikIn  model.TarikInput
}

func (f *fakeTabunganSvc) Tarik(_ context.Context, _ int64, in model.TarikInput, _ int64) (model.MutasiSaldo, error) {
	f.tarikIn = in
	if f.errTarik != nil {
		return model.MutasiSaldo{}, f.errTarik
	}
	return model.MutasiSaldo{ID: 10, Tipe: model.MutasiTarik, Nominal: in.Nominal.Neg()}, nil
}

func (f *fakeTabunganSvc) BukuTabungan(_ context.Context, nasabahID int64, fl model.FilterMutasi) (model.Nasabah, model.HalamanMutasi, model.FilterMutasi, decimal.Decimal, error) {
	if nasabahID != 7 {
		return model.Nasabah{}, model.HalamanMutasi{}, fl, decimal.Zero, model.ErrNotFound
	}
	n := nasabahContoh()
	hal := model.HalamanMutasi{
		Data: []model.MutasiSaldo{{
			ID: 1, NasabahID: 7, Tipe: model.MutasiSetoran,
			Nominal: dec("21150"), SaldoAkhir: dec("26150"), TunggakanAkhir: dec("0"),
			Keterangan: "Setoran STR-20261102-0001",
			CreatedAt:  time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
		}},
		Total: 1, Page: 1, Limit: 20,
	}
	return n, hal, fl, dec("10000"), nil
}

func (f *fakeTabunganSvc) BerandaNasabah(_ context.Context, _ model.User, tahun int) (model.NasabahBerandaView, error) {
	if tahun == 0 {
		tahun = 2026
	}
	return model.NasabahBerandaView{
		Nasabah:         nasabahContoh(),
		TanggalHariIni:  time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
		TotalSampahKg:   dec("12.5"),
		Tahun:           tahun,
		DaftarTahun:     []int{2026, 2025},
		SeriKontribusi:  []model.KontribusiBulan{{Bulan: 1, Label: "Jan", Berat: dec("5")}, {Bulan: 11, Label: "Nov", Berat: dec("7.5")}},
		ChartKontribusi: template.JS(`{"labels":["Jan","Nov"],"values":[5,7.5]}`),
		Aktivitas: []model.AktivitasSetoran{{
			ID: 1, NoSetoran: "STR-20261102-0001",
			Tanggal:      time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
			RingkasJenis: "Kardus", TotalBeratKg: dec("5.5"), TotalNilai: dec("7150"),
		}},
	}, nil
}

type fakeIuranSvc struct {
	calls int
	last  string
}

func (f *fakeIuranSvc) ProsesBulanan(_ context.Context, periode string, _ *int64) (model.IuranRingkasan, error) {
	if len(periode) != 7 {
		return model.IuranRingkasan{}, &service.ValidasiError{Field: "periode", Pesan: "Format periode harus YYYY-MM."}
	}
	f.calls++
	f.last = periode
	sudah := 0
	lunas := 10
	if f.calls > 1 {
		sudah = 10
		lunas = 0
	}
	return model.IuranRingkasan{
		Periode:                 periode,
		TotalNasabah:            10,
		LunasPotongSaldo:        lunas,
		SudahDiprosesSebelumnya: sudah,
		TotalDipotong:           dec("150000"),
		TotalTunggakanBaru:      decimal.Zero,
	}, nil
}

func userAdminContoh() model.User {
	return model.User{ID: 1, Username: "admin", Role: model.RoleAdmin, Aktif: true}
}

func reqDenganUser(method, target, body string, u model.User) *http.Request {
	var r *http.Request
	if body != "" {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		r = httptest.NewRequest(method, target, nil)
	}
	return r.WithContext(middleware.DenganUser(r.Context(), u))
}

func TestRenderTemplateLedger(t *testing.T) {
	r := newTestRenderer()
	setSvc := &fakeSetoranSvc{}
	tabSvc := &fakeTabunganSvc{}

	setH := &SetoranHandler{R: r, Svc: setSvc}
	tabH := &TabunganHandler{R: r, Svc: tabSvc}

	mux := http.NewServeMux()
	setH.Routes(mux)
	tabH.Routes(mux)

	kasus := []struct {
		target string
		user   model.User
		cek    []string
	}{
		{"/admin/setoran", userAdminContoh(), []string{"STR-20261102-0001", "Catat setoran", "Ringkasan setoran"}},
		{"/admin/setoran/1", userAdminContoh(), []string{"STR-20261102-0001", "Budi &lt;script&gt;", "Rp 21.150"}},
		{"/admin/nasabah/7/tabungan", userAdminContoh(), []string{"Buku tabungan", "NSB-0007", "Rp 26.150"}},
		{"/nasabah/tabungan", userNasabah(), []string{"Kartu Tabungan Digital", "Rp 26.150", "Tarik saldo"}},
		{"/nasabah/beranda", userNasabah(), []string{"Selamat datang, Budi &lt;script&gt;!", "12,5 kg", "Kontribusi Anda"}},
	}

	for _, k := range kasus {
		t.Run(k.target, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, reqDenganUser(http.MethodGet, k.target, "", k.user))
			if rec.Code != http.StatusOK {
				t.Fatalf("status %s = %d, want 200", k.target, rec.Code)
			}
			body := rec.Body.String()
			if strings.Contains(body, "{{") {
				t.Fatalf("template literal {{ bocor di %s", k.target)
			}
			for _, sub := range k.cek {
				if !strings.Contains(body, sub) {
					t.Fatalf("body %s tidak memuat %q", k.target, sub)
				}
			}
		})
	}
}

func TestSetoranEndpoint_I06_I07_I14(t *testing.T) {
	r := newTestRenderer()
	svc := &fakeSetoranSvc{}
	h := &SetoranHandler{R: r, Svc: svc}
	mux := http.NewServeMux()
	h.Routes(mux)

	// I-06 valid POST -> 303 /admin/setoran/1?ok=created
	form := url.Values{}
	form.Set("nasabah_id", "7")
	form.Set("tanggal", "2026-11-02")
	form.Add("jenis_sampah_id", "1")
	form.Add("berat_kg", "5.5")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqDenganUser(http.MethodPost, "/admin/setoran", form.Encode(), userAdminContoh()))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/setoran/1?ok=created" {
		t.Fatalf("I-06 status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}

	// I-07 tanpa item -> 422
	formKosong := url.Values{}
	formKosong.Set("nasabah_id", "7")
	formKosong.Set("tanggal", "2026-11-02")
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, reqDenganUser(http.MethodPost, "/admin/setoran", formKosong.Encode(), userAdminContoh()))
	if rec2.Code != http.StatusUnprocessableEntity {
		t.Fatalf("I-07 status=%d, want 422", rec2.Code)
	}

	// I-14 berat_kg=abc -> 422 dan nilai lama dipertahankan
	formAbc := url.Values{}
	formAbc.Set("nasabah_id", "7")
	formAbc.Set("tanggal", "2026-11-02")
	formAbc.Add("jenis_sampah_id", "1")
	formAbc.Add("berat_kg", "abc")
	rec3 := httptest.NewRecorder()
	mux.ServeHTTP(rec3, reqDenganUser(http.MethodPost, "/admin/setoran", formAbc.Encode(), userAdminContoh()))
	if rec3.Code != http.StatusUnprocessableEntity {
		t.Fatalf("I-14 status=%d, want 422", rec3.Code)
	}
	if !strings.Contains(rec3.Body.String(), `value="abc"`) {
		t.Fatalf("I-14 nilai lama tidak dipertahankan")
	}
}

func TestTarikEndpoint_SuksesDan422(t *testing.T) {
	r := newTestRenderer()
	svc := &fakeTabunganSvc{}
	h := &TabunganHandler{R: r, Svc: svc}
	mux := http.NewServeMux()
	h.Routes(mux)

	// Sukses tarik nasabah -> 303 ?ok=withdrawn
	form := url.Values{"nominal": {"15000"}, "metode": {"tunai"}}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, reqDenganUser(http.MethodPost, "/nasabah/tabungan/tarik", form.Encode(), userNasabah()))
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/nasabah/tabungan?ok=withdrawn" {
		t.Fatalf("tarik sukses status=%d loc=%q", rec.Code, rec.Header().Get("Location"))
	}

	// Gagal saldo kurang -> 422 re-render dengan pesan dan nilai lama
	svc.errTarik = service.ErrSaldoKurang
	form2 := url.Values{"nominal": {"25000"}, "metode": {"e-wallet"}}
	rec2 := httptest.NewRecorder()
	mux.ServeHTTP(rec2, reqDenganUser(http.MethodPost, "/nasabah/tabungan/tarik", form2.Encode(), userNasabah()))
	if rec2.Code != http.StatusUnprocessableEntity {
		t.Fatalf("tarik gagal status=%d, want 422", rec2.Code)
	}
	if !strings.Contains(rec2.Body.String(), `value="25000"`) || !strings.Contains(rec2.Body.String(), "minimal Rp10.000") {
		t.Fatalf("tarik 422 tidak mempertahankan nilai/pesan")
	}
}

func TestCronDanAdminIuran_I10_I11(t *testing.T) {
	r := newTestRenderer()
	svc := &fakeIuranSvc{}
	cronH := &CronHandler{Svc: svc, Secret: "secret-cron-16-byte"}
	iuranH := &IuranHandler{R: r, Svc: svc}

	mux := http.NewServeMux()
	cronH.Routes(mux)
	iuranH.Routes(mux)

	// I-10 tanpa secret -> 401
	reqNoAuth := httptest.NewRequest(http.MethodPost, "/cron/iuran-bulanan", strings.NewReader(`{"periode":"2026-11"}`))
	recNoAuth := httptest.NewRecorder()
	mux.ServeHTTP(recNoAuth, reqNoAuth)
	if recNoAuth.Code != http.StatusUnauthorized {
		t.Fatalf("I-10 status=%d, want 401", recNoAuth.Code)
	}

	// I-11 dengan secret valid 2x -> 200 JSON
	for i := 1; i <= 2; i++ {
		req := httptest.NewRequest(http.MethodPost, "/cron/iuran-bulanan", strings.NewReader(`{"periode":"2026-11"}`))
		req.Header.Set("X-Cron-Secret", "secret-cron-16-byte")
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			t.Fatalf("I-11 run %d status=%d, want 200", i, rec.Code)
		}
		var body map[string]any
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || body["status"] != "success" {
			t.Fatalf("I-11 run %d json=%s err=%v", i, rec.Body.String(), err)
		}
	}

	// Admin manual POST /admin/iuran -> 303 /admin?ok=iuran
	form := url.Values{"periode": {"2026-11"}}
	recAdmin := httptest.NewRecorder()
	mux.ServeHTTP(recAdmin, reqDenganUser(http.MethodPost, "/admin/iuran", form.Encode(), userAdminContoh()))
	if recAdmin.Code != http.StatusSeeOther || recAdmin.Header().Get("Location") != "/admin?ok=iuran" {
		t.Fatalf("admin iuran status=%d loc=%q", recAdmin.Code, recAdmin.Header().Get("Location"))
	}
}
