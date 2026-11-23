package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

func userAdmin() model.User {
	return model.User{ID: 1, Username: "admin", Role: model.RoleAdmin, Aktif: true}
}

func dashboardContoh() model.DashboardView {
	hari := time.Date(2026, 11, 18, 0, 0, 0, 0, time.FixedZone("WIB", 7*60*60))
	return model.DashboardView{
		PageData:     model.PageData{Title: "Dashboard", Active: "beranda", User: userAdmin()},
		LabaBulan:    decimal.RequireFromString("148700"),
		Pendapatan:   decimal.RequireFromString("726000"),
		Margin:       decimal.RequireFromString("20.5"),
		TotalStok:    decimal.RequireFromString("437"),
		NilaiStok:    decimal.RequireFromString("848500"),
		TotalSaldo:   decimal.RequireFromString("26150"),
		Tunggakan:    decimal.RequireFromString("15000"),
		TotalSetoran: decimal.RequireFromString("107"),
		Bulan:        "2026-11",
		PeriodeLabel: "November 2026",
		SeriSetoran: []model.TitikHarian{
			{Tanggal: hari.AddDate(0, 0, -1), Label: "17/11", Berat: decimal.RequireFromString("30")},
			{Tanggal: hari, Label: "18/11", Berat: decimal.RequireFromString("77")},
		},
		StokTeratas: []model.BarisStok{
			{ID: 1, Kode: "KRD", Nama: "Kardus", Stok: decimal.RequireFromString("120.5")},
		},
		SetoranBaru: []model.SetoranRingkas{
			{
				ID:                7,
				NoSetoran:         "STR-20261118-0001",
				Tanggal:           hari,
				NamaNasabah:       "Siti Aminah",
				TotalNilai:        decimal.RequireFromString("45000"),
				PotonganTunggakan: decimal.RequireFromString("15000"),
				SaldoMasuk:        decimal.RequireFromString("30000"),
			},
		},
		ChartSetoran: templateJS(`{"labels":["17/11","18/11"],"values":["30","77"],"total":"107","highlight":1}`),
		ChartStok:    templateJS(`{"labels":["Kardus"],"values":["120.5"],"total":"120.5","highlight":-1}`),
	}
}

func laporanContoh() model.LaporanView {
	return model.LaporanView{
		PageData:        model.PageData{Title: "Laporan Keuangan", Active: "laporan", User: userAdmin()},
		Bulan:           "2026-11",
		LabelBulan:      "November 2026",
		Pendapatan:      decimal.RequireFromString("726000"),
		HPP:             decimal.RequireFromString("577300"),
		Laba:            decimal.RequireFromString("148700"),
		Margin:          decimal.RequireFromString("20.48"),
		TotalBerat:      decimal.RequireFromString("415.5"),
		TotalPendapatan: decimal.RequireFromString("726000"),
		TotalHPP:        decimal.RequireFromString("577300"),
		TotalLaba:       decimal.RequireFromString("148700"),
		TotalMargin:     decimal.RequireFromString("20.48"),
		TanggalCetak:    time.Date(2026, 11, 30, 10, 15, 0, 0, time.FixedZone("WIB", 7*60*60)),
		Baris: []model.LabaJenis{
			{
				ID: 1, Kode: "KRD", Nama: "Kardus",
				BeratJual:  decimal.RequireFromString("300"),
				Pendapatan: decimal.RequireFromString("540000"),
				HPP:        decimal.RequireFromString("429000"),
				Laba:       decimal.RequireFromString("111000"),
				Margin:     decimal.RequireFromString("20.56"),
			},
		},
		ChartLaba: templateJS(`{"labels":["Kardus"],"values":["111000"],"total":"111000","highlight":-1}`),
	}
}

func TestRenderBeranda(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	r.Tampil(rec, req, "admin/beranda.html", http.StatusOK, dashboardContoh())

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, potongan := range []string{
		"Keuntungan bulan ini",
		"Rp 148.700",
		"20,5%",
		"437 kg",
		"Grafik Setoran",
		"Stok per Jenis",
		"Riwayat Setoran Terbaru",
		"STR-20261118-0001",
		"Setoran baru",
		`id="chart-setoran"`,
		`id="chart-stok"`,
		`"/static/vendor/chart.umd.min.js"`,
		`"/static/js/charts.js"`,
	} {
		if !strings.Contains(body, potongan) {
			t.Fatalf("body tidak memuat %q", potongan)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatal("template menyisakan kurung kurawal")
	}
}

func TestRenderBerandaKosong(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin", nil)

	v := dashboardContoh()
	v.SetoranBaru = nil
	v.StokTeratas = nil
	r.Tampil(rec, req, "admin/beranda.html", http.StatusOK, v)

	body := rec.Body.String()
	if !strings.Contains(body, "Belum ada transaksi bulan ini.") {
		t.Fatal("empty state setoran tidak tampil")
	}
	if !strings.Contains(body, "Belum ada stok tercatat.") {
		t.Fatal("empty state stok tidak tampil")
	}
}

func TestRenderLaporan(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/laporan?bulan=2026-11", nil)

	r.Tampil(rec, req, "admin/laporan.html", http.StatusOK, laporanContoh())

	body := rec.Body.String()
	for _, potongan := range []string{
		"Laporan Keuangan",
		"November 2026",
		"Total Pendapatan",
		"Rp 726.000",
		"Rp 148.700",
		"20,48%",
		"Kardus",
		"Total",
		`id="chart-laba"`,
		"Cetak Laporan",
		`name="bulan"`,
		"Bank Sampah Berseri",
		"Periode: November 2026",
		"Dicetak: 30 Nov 2026 10:15",
	} {
		if !strings.Contains(body, potongan) {
			t.Fatalf("body tidak memuat %q", potongan)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatal("template menyisakan kurung kurawal")
	}
}

func TestRenderLaporanKosong(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/laporan?bulan=2026-10", nil)

	v := laporanContoh()
	v.Baris = nil
	v.ChartLaba = templateJS(`{"labels":[],"values":[],"highlight":-1}`)
	v.Bulan = "2026-10"
	v.LabelBulan = "Oktober 2026"
	r.Tampil(rec, req, "admin/laporan.html", http.StatusOK, v)

	body := rec.Body.String()
	if !strings.Contains(body, "Belum ada penjualan pada periode ini.") {
		t.Fatal("empty state laporan tidak tampil")
	}
}

func TestRenderPengaturan(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/pengaturan", nil)

	r.Tampil(rec, req, "admin/pengaturan.html", http.StatusOK, pengaturanView{
		PageData: model.PageData{Title: "Pengaturan", Active: "pengaturan", User: userAdmin()},
		Input:    model.PengaturanInput{IuranNominal: "15000", MinSaldo: "10000", MinSetoranKg: "1"},
	})

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, potongan := range []string{
		`name="iuran_nominal"`,
		`value="15000"`,
		`name="min_saldo"`,
		`value="10000"`,
		`name="min_setoran_kg"`,
		`value="1"`,
		"Simpan pengaturan",
		"transaksi dan periode berikutnya",
	} {
		if !strings.Contains(body, potongan) {
			t.Fatalf("body tidak memuat %q", potongan)
		}
	}
	if strings.Contains(body, "{{") {
		t.Fatal("template menyisakan kurung kurawal")
	}
}

func TestRenderPengaturanErrorInline(t *testing.T) {
	r := newTestRenderer()
	rec := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/admin/pengaturan", nil)

	r.Tampil(rec, req, "admin/pengaturan.html", http.StatusUnprocessableEntity, pengaturanView{
		PageData:   model.PageData{Title: "Pengaturan", Active: "pengaturan", User: userAdmin()},
		Input:      model.PengaturanInput{IuranNominal: "15000", MinSaldo: "abc", MinSetoranKg: "1"},
		ErrorField: "min_saldo",
		Error:      "Saldo minimum harus berupa angka.",
	})

	body := rec.Body.String()
	if !strings.Contains(body, "Saldo minimum harus berupa angka.") {
		t.Fatal("pesan error tidak tampil")
	}
	if !strings.Contains(body, `id="err-min_saldo"`) {
		t.Fatal("error inline min_saldo tidak tampil")
	}
	if !strings.Contains(body, `value="abc"`) {
		t.Fatal("nilai lama tidak dipertahankan")
	}
}
