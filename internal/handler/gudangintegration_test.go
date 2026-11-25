package handler

import (
	"database/sql"
	"net/http"
	"net/url"
	"regexp"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/KiralNevan/Berseri/internal/service"
	"github.com/KiralNevan/Berseri/internal/testutil"
)

func paketDB(t *testing.T) (*paket, *sql.DB) {
	t.Helper()
	db := testutil.BukaDBUji(t)
	testutil.ResetGudang(t, db)

	repo := repository.GudangRepo{}
	tetap := func() time.Time { return time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC) }
	stok := &service.StokService{DB: db, Store: repo}
	pem := &service.PemilahanService{Tx: service.TxDari(db), DB: db, Store: repo, Now: tetap}
	pen := &service.PenjualanService{Tx: service.TxDari(db), DB: db, Store: repo, Now: tetap}

	p := &paket{userID: 1} // admin id 1 dibuat oleh testutil.ResetGudang
	p.h = NewGudangHandlers(newTestRenderer(), pem, pen, stok)
	p.h.Penjualan.Now = tetap
	p.h.Stok.Now = tetap
	p.mux = http.NewServeMux()
	p.h.Daftarkan(p.mux, func(h http.Handler) http.Handler { return middlewareAdmin(h) })
	return p, db
}

func TestIntegrasiHTTP_I09_PenjualanMelebihiStok422(t *testing.T) {
	p, db := paketDB(t)
	pet := testutil.SetStok(t, db, "PET", "10", "13000")

	rec := p.layani("POST", "/admin/penjualan", url.Values{
		"nama_pengepul":   {"CV Uji"},
		"tanggal":         {"2026-11-18"},
		"jenis_sampah_id": {itoa64(pet)},
		"berat_kg":        {"11"},
		"harga_jual_kg":   {"1800"},
	}, model.RoleAdmin)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, harapan 422", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "Stok tidak mencukupi untuk Botol PET", `value="CV Uji"`, `value="11"`)
	if n := testutil.Hitung(t, db, `SELECT COUNT(*) FROM penjualan_pengepul`); n != 0 {
		t.Errorf("ada %d faktur tersimpan", n)
	}
}

func TestIntegrasiHTTP_I08_PemilahanMelebihiStok422(t *testing.T) {
	p, db := paketDB(t)
	plc := testutil.SetStok(t, db, "PLC", "20", "20000")
	pet := testutil.SetStok(t, db, "PET", "0", "0")

	rec := p.layani("POST", "/admin/pemilahan", url.Values{
		"jenis_sampah_campur_id": {itoa64(plc)},
		"berat_campur_kg":        {"25"},
		"berat_residu_kg":        {"0"},
		"jenis_sampah_id":        {itoa64(pet)},
		"berat_hasil_kg":         {"20"},
	}, model.RoleAdmin)

	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status %d, harapan 422", rec.Code)
	}
	harusMemuat(t, rec.Body.String(), "Stok sampah campur tidak mencukupi", `value="25"`)
	if n := testutil.Hitung(t, db, `SELECT COUNT(*) FROM pemilahan`); n != 0 {
		t.Errorf("ada %d pemilahan tersimpan", n)
	}
}

func TestIntegrasiHTTP_AlurSuksesPenjualanDanPemilahan(t *testing.T) {
	p, db := paketDB(t)
	plc := testutil.SetStok(t, db, "PLC", "100", "100000")
	pet := testutil.SetStok(t, db, "PET", "120", "156000")
	pp := testutil.SetStok(t, db, "PP", "0", "0")
	krt := testutil.SetStok(t, db, "KRT", "0", "0")

	// 1. Penjualan U-17 -> 303 ke detail faktur.
	rec := p.layani("POST", "/admin/penjualan", url.Values{
		"nama_pengepul":   {"CV Uji"},
		"tanggal":         {"2026-11-18"},
		"jenis_sampah_id": {itoa64(pet)},
		"berat_kg":        {"116"},
		"harga_jual_kg":   {"1800"},
	}, model.RoleAdmin)
	lokasi := rec.Header().Get("Location")
	if rec.Code != http.StatusSeeOther || !regexp.MustCompile(`^/admin/penjualan/\d+\?ok=created$`).MatchString(lokasi) {
		t.Fatalf("status %d lokasi %q", rec.Code, lokasi)
	}

	// 2. Detail faktur menampilkan angka snapshot dari database.
	detail := p.layani("GET", lokasi, nil, model.RoleAdmin)
	if detail.Code != http.StatusOK {
		t.Fatalf("detail %d", detail.Code)
	}
	harusMemuat(t, detail.Body.String(), "INV-20261118-0001", "Rp 208.800", "Rp 150.800", "Rp 58.000", "Margin 27,78%", "Rp 1.300,00")

	// 3. Pemilahan sukses -> 303 ke daftar.
	rec = p.layani("POST", "/admin/pemilahan", url.Values{
		"jenis_sampah_campur_id": {itoa64(plc)},
		"berat_campur_kg":        {"50"},
		"berat_residu_kg":        {"5"},
		"jenis_sampah_id":        {itoa64(pet), itoa64(pp), itoa64(krt)},
		"berat_hasil_kg":         {"20", "15", "10"},
	}, model.RoleAdmin)
	if rec.Code != http.StatusSeeOther || rec.Header().Get("Location") != "/admin/pemilahan?ok=created" {
		t.Fatalf("pemilahan: status %d lokasi %q", rec.Code, rec.Header().Get("Location"))
	}

	// 4. Halaman stok memuat angka akhir; KPI total tetap Rp 105.200.
	stok := p.layani("GET", "/admin/stok", nil, model.RoleAdmin)
	harusMemuat(t, stok.Body.String(), "Rp 27.422", "Rp 16.667", "Rp 11.111", "Rp 105.200", "99 kg")

	// 5. Riwayat pemilahan tampil.
	riwayat := p.layani("GET", "/admin/pemilahan", nil, model.RoleAdmin)
	harusMemuat(t, riwayat.Body.String(), "Plastik Campur", "Botol PET: 20 kg", "Rp 50.000")

	testutil.CekInvarianGudang(t, db)
}

func TestIntegrasiHTTP_DetailTidakAdaJadi404(t *testing.T) {
	p, _ := paketDB(t)
	if rec := p.layani("GET", "/admin/penjualan/987654", nil, model.RoleAdmin); rec.Code != http.StatusNotFound {
		t.Errorf("status %d, harapan 404", rec.Code)
	}
}
