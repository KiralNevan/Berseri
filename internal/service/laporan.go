package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"html/template"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

type LaporanService struct {
	DB   *sql.DB
	Repo *repository.LaporanRepo
	Loc  *time.Location
	Now  func() time.Time
}

func NewLaporanService(db *sql.DB, repo *repository.LaporanRepo, loc *time.Location) *LaporanService {
	if loc == nil {
		loc = time.UTC
	}
	return &LaporanService{DB: db, Repo: repo, Loc: loc}
}

func (s *LaporanService) sekarang() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *LaporanService) Dashboard(ctx context.Context, sekarang time.Time) (model.DashboardView, error) {
	var v model.DashboardView
	lokal := sekarang.In(s.Loc)
	awalBulan, akhirBulan := rentangBulan(lokal.Year(), lokal.Month(), s.Loc)

	ring, err := s.Repo.RingkasanPenjualan(ctx, awalBulan.UTC(), akhirBulan.UTC())
	if err != nil {
		return v, err
	}
	totalSaldo, tunggakan, err := s.Repo.RingkasanSaldo(ctx)
	if err != nil {
		return v, err
	}
	totalStok, nilaiStok, err := s.Repo.RingkasanStok(ctx)
	if err != nil {
		return v, err
	}

	hariIni := time.Date(lokal.Year(), lokal.Month(), lokal.Day(), 0, 0, 0, 0, s.Loc)
	mulaiHari := hariIni.AddDate(0, 0, -6)
	selesaiHari := hariIni.AddDate(0, 0, 1)
	barisHarian, err := s.Repo.SetoranDalamRentang(ctx, mulaiHari.UTC(), selesaiHari.UTC())
	if err != nil {
		return v, err
	}
	seri := susunHari(barisHarian, mulaiHari, s.Loc)

	totalSetoran := decimal.Zero
	for _, titik := range seri {
		totalSetoran = totalSetoran.Add(titik.Berat)
	}

	stokTeratas, err := s.Repo.StokTeratas(ctx, 6)
	if err != nil {
		return v, err
	}
	setoranBaru, err := s.Repo.SetoranTerbaru(ctx, 5)
	if err != nil {
		return v, err
	}

	v.LabaBulan = ring.Laba
	v.Pendapatan = ring.Pendapatan
	v.Margin = hitungMargin(ring.Laba, ring.Pendapatan)
	v.TotalSaldo = totalSaldo
	v.Tunggakan = tunggakan
	v.TotalStok = totalStok
	v.NilaiStok = nilaiStok
	v.SeriSetoran = seri
	v.TotalSetoran = totalSetoran
	v.StokTeratas = stokTeratas
	v.SetoranBaru = setoranBaru
	v.ChartSetoran = grafikSetoran(seri, totalSetoran)
	v.ChartStok = grafikStok(stokTeratas)
	v.Bulan = awalBulan.Format("2006-01")
	v.PeriodeLabel = labelBulan(awalBulan.Month(), awalBulan.Year())
	v.RentangHariLabel = labelTanggalPendek(mulaiHari) + " – " + labelTanggalPendek(hariIni)
	return v, nil
}

func (s *LaporanService) Keuangan(ctx context.Context, bulan string) (model.LaporanView, error) {
	var v model.LaporanView
	lokal := s.sekarang().In(s.Loc)
	tahun, bln := lokal.Year(), lokal.Month()

	if masukan := strings.TrimSpace(bulan); masukan != "" {
		t, err := time.ParseInLocation("2006-01", masukan, s.Loc)
		if err != nil {
			v.PesanFilter = "Format bulan tidak valid. Menampilkan bulan berjalan."
		} else {
			tahun, bln = t.Year(), t.Month()
		}
	}

	awal, akhir := rentangBulan(tahun, bln, s.Loc)
	v.Bulan = fmt.Sprintf("%04d-%02d", tahun, int(bln))
	v.LabelBulan = labelBulan(bln, tahun)

	ring, err := s.Repo.RingkasanPenjualan(ctx, awal.UTC(), akhir.UTC())
	if err != nil {
		return v, err
	}
	baris, err := s.Repo.LabaPerJenis(ctx, awal.UTC(), akhir.UTC())
	if err != nil {
		return v, err
	}

	totalBerat := decimal.Zero
	totalPendapatan := decimal.Zero
	totalHPP := decimal.Zero
	totalLaba := decimal.Zero
	for i := range baris {
		baris[i].Margin = hitungMargin(baris[i].Laba, baris[i].Pendapatan)
		totalBerat = totalBerat.Add(baris[i].BeratJual)
		totalPendapatan = totalPendapatan.Add(baris[i].Pendapatan)
		totalHPP = totalHPP.Add(baris[i].HPP)
		totalLaba = totalLaba.Add(baris[i].Laba)
	}

	v.Pendapatan = ring.Pendapatan
	v.HPP = ring.HPP
	v.Laba = ring.Laba
	v.Margin = hitungMargin(ring.Laba, ring.Pendapatan)
	v.Baris = baris
	v.TotalBerat = totalBerat
	v.TotalPendapatan = totalPendapatan
	v.TotalHPP = totalHPP
	v.TotalLaba = totalLaba
	v.TotalMargin = hitungMargin(totalLaba, totalPendapatan)
	v.ChartLaba = grafikLaba(baris)
	return v, nil
}

func rentangBulan(tahun int, bulan time.Month, loc *time.Location) (time.Time, time.Time) {
	awal := time.Date(tahun, bulan, 1, 0, 0, 0, 0, loc)
	return awal, awal.AddDate(0, 1, 0)
}

func susunHari(baris []repository.SetoranHarian, mulaiLokal time.Time, loc *time.Location) []model.TitikHarian {
	perHari := make(map[string]decimal.Decimal, len(baris))
	for _, b := range baris {
		key := b.Tanggal.In(loc).Format("2006-01-02")
		perHari[key] = perHari[key].Add(b.Berat)
	}

	hasil := make([]model.TitikHarian, 0, 7)
	for i := 0; i < 7; i++ {
		t := mulaiLokal.AddDate(0, 0, i)
		berat, ada := perHari[t.Format("2006-01-02")]
		if !ada {
			berat = decimal.Zero
		}
		hasil = append(hasil, model.TitikHarian{
			Tanggal: t,
			Label:   t.Format("02/01"),
			Berat:   berat,
		})
	}
	return hasil
}

func hitungMargin(laba, pendapatan decimal.Decimal) decimal.Decimal {
	if pendapatan.IsZero() {
		return decimal.Zero
	}
	return laba.Div(pendapatan).Mul(decimal.NewFromInt(100)).Round(2)
}

type grafikData struct {
	Labels    []string `json:"labels"`
	Values    []string `json:"values"`
	Total     string   `json:"total,omitempty"`
	Highlight int      `json:"highlight"`
}

func grafikSetoran(seri []model.TitikHarian, total decimal.Decimal) template.JS {
	labels := make([]string, len(seri))
	values := make([]string, len(seri))
	for i, titik := range seri {
		labels[i] = titik.Label
		values[i] = titik.Berat.String()
	}
	return marshalGrafik(grafikData{
		Labels:    labels,
		Values:    values,
		Total:     total.String(),
		Highlight: len(seri) - 1,
	})
}

func grafikStok(baris []model.BarisStok) template.JS {
	labels := make([]string, len(baris))
	values := make([]string, len(baris))
	total := decimal.Zero
	for i, b := range baris {
		labels[i] = b.Nama
		values[i] = b.Stok.String()
		total = total.Add(b.Stok)
	}
	return marshalGrafik(grafikData{
		Labels:    labels,
		Values:    values,
		Total:     total.String(),
		Highlight: -1,
	})
}

func grafikLaba(baris []model.LabaJenis) template.JS {
	labels := make([]string, len(baris))
	values := make([]string, len(baris))
	total := decimal.Zero
	for i, b := range baris {
		labels[i] = b.Nama
		values[i] = b.Laba.String()
		total = total.Add(b.Laba)
	}
	return marshalGrafik(grafikData{
		Labels:    labels,
		Values:    values,
		Total:     total.String(),
		Highlight: -1,
	})
}

func marshalGrafik(g grafikData) template.JS {
	b, err := json.Marshal(g)
	if err != nil {
		return template.JS("")
	}
	return template.JS(b)
}

var namaBulanPanjang = [...]string{
	"Januari", "Februari", "Maret", "April", "Mei", "Juni",
	"Juli", "Agustus", "September", "Oktober", "November", "Desember",
}

func labelBulan(bulan time.Month, tahun int) string {
	return fmt.Sprintf("%s %d", namaBulanPanjang[int(bulan)-1], tahun)
}

func labelTanggalPendek(t time.Time) string {
	bulan := [...]string{"Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des"}
	return fmt.Sprintf("%02d %s", t.Day(), bulan[int(t.Month())-1])
}
