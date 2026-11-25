package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"sync"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/KiralNevan/Berseri/internal/testutil"
	"github.com/shopspring/decimal"
)

type lingkunganDB struct {
	db  *sql.DB
	pem *PemilahanService
	pen *PenjualanService
}

func siapkanDB(t *testing.T) lingkunganDB {
	t.Helper()
	db := testutil.BukaDBUji(t)
	testutil.ResetGudang(t, db)
	repo := repository.GudangRepo{}
	tetap := func() time.Time { return time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC) }
	return lingkunganDB{
		db:  db,
		pem: &PemilahanService{Tx: TxDari(db), DB: db, Store: repo, Now: tetap},
		pen: &PenjualanService{Tx: TxDari(db), DB: db, Store: repo, Now: tetap},
	}
}

func jual(jenisID int64, berat, harga string) model.PenjualanInput {
	b := model.PenjualanBarisInput{JenisID: jenisID, BeratKg: dec(berat)}
	if harga != "" {
		b.HargaJualKg = decimal.NewNullDecimal(dec(harga))
	}
	return model.PenjualanInput{
		NamaPengepul: "CV Uji",
		Tanggal:      time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC), // 10:00 WIB
		Baris:        []model.PenjualanBarisInput{b},
	}
}

func cekStokDB(t *testing.T, db *sql.DB, id int64, kg, nilai string) {
	t.Helper()
	gotKg, gotNilai := testutil.Stok(t, db, id)
	if !dec(gotKg).Equal(dec(kg)) || !dec(gotNilai).Equal(dec(nilai)) {
		t.Errorf("stok id %d = %s kg / %s, harapan %s kg / %s", id, gotKg, gotNilai, kg, nilai)
	}
}

func TestIntegrasi_PenjualanU17(t *testing.T) {
	l := siapkanDB(t)
	pet := testutil.SetStok(t, l.db, "PET", "120", "156000")

	got, err := l.pen.Catat(context.Background(), jual(pet, "116", "1800"), 1)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if got.NoFaktur != "INV-20261118-0001" {
		t.Errorf("faktur %q", got.NoFaktur)
	}
	cekStokDB(t, l.db, pet, "4", "5200")

	// Baca ulang dari database (bukan dari hasil Catat).
	p, err := l.pen.Detail(context.Background(), got.ID)
	if err != nil {
		t.Fatal(err)
	}
	if !p.TotalNilai.Equal(dec("208800")) || !p.TotalHPP.Equal(dec("150800")) || !p.TotalLaba.Equal(dec("58000")) {
		t.Errorf("total %s / %s / %s", p.TotalNilai, p.TotalHPP, p.TotalLaba)
	}
	if len(p.Detail) != 1 || !p.Detail[0].HargaBeliRata2.Equal(dec("1300")) || p.Detail[0].JenisKode != "PET" {
		t.Errorf("detail snapshot salah: %+v", p.Detail)
	}
	if !p.Tanggal.Equal(time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC)) {
		t.Errorf("tanggal tersimpan %v, harapan 2026-11-18 03:00 UTC", p.Tanggal)
	}
	var by sql.NullInt64
	if err := l.db.QueryRow(`SELECT created_by FROM penjualan_pengepul WHERE id = ?`, got.ID).Scan(&by); err != nil || !by.Valid || by.Int64 != 1 {
		t.Errorf("created_by = %+v err=%v", by, err)
	}
	testutil.CekInvarianGudang(t, l.db)
}

func TestIntegrasi_NomorFakturBerurutanDanPerHari(t *testing.T) {
	l := siapkanDB(t)
	pet := testutil.SetStok(t, l.db, "PET", "120", "156000")
	ctx := context.Background()

	for i, want := range []string{"INV-20261118-0001", "INV-20261118-0002"} {
		got, err := l.pen.Catat(ctx, jual(pet, "1", ""), 1)
		if err != nil || got.NoFaktur != want {
			t.Fatalf("penjualan %d: %q err=%v, harapan %q", i+1, got.NoFaktur, err, want)
		}
	}
	besok := jual(pet, "1", "")
	besok.Tanggal = besok.Tanggal.Add(24 * time.Hour)
	got, err := l.pen.Catat(ctx, besok, 1)
	if err != nil || got.NoFaktur != "INV-20261119-0001" {
		t.Errorf("hari berikutnya: %q err=%v", got.NoFaktur, err)
	}
	var nilai int
	if err := l.db.QueryRow(`SELECT value FROM counters WHERE name = 'faktur:20261118'`).Scan(&nilai); err != nil || nilai != 2 {
		t.Errorf("counter faktur:20261118 = %d err=%v, harapan 2", nilai, err)
	}
}

func TestIntegrasi_StokKurangTidakMengubahDatabase(t *testing.T) {
	l := siapkanDB(t)
	pet := testutil.SetStok(t, l.db, "PET", "120", "156000")

	_, err := l.pen.Catat(context.Background(), jual(pet, "121", "1800"), 1)
	if !errors.Is(err, ErrPenjualanStokKurang) {
		t.Fatalf("harapan stok kurang, dapat %v", err)
	}
	if _, ok := PesanGudang(err); !ok {
		t.Errorf("harus dikenali sebagai error 422")
	}
	cekStokDB(t, l.db, pet, "120", "156000")
	if n := testutil.Hitung(t, l.db, `SELECT COUNT(*) FROM penjualan_pengepul`); n != 0 {
		t.Errorf("ada %d faktur, harapan 0", n)
	}
	if n := testutil.Hitung(t, l.db, `SELECT COUNT(*) FROM counters`); n != 0 {
		t.Errorf("counter ikut berubah (%d baris)", n)
	}
}

// Kegagalan di tengah transaksi (setelah counter dinaikkan) harus membatalkan
// SEMUANYA, termasuk counter. Kegagalan dipicu admin id 999 yang tidak ada
// (foreign key created_by).
func TestIntegrasi_RollbackNyataMengembalikanCounterDanStok(t *testing.T) {
	l := siapkanDB(t)
	pet := testutil.SetStok(t, l.db, "PET", "120", "156000")

	_, err := l.pen.Catat(context.Background(), jual(pet, "10", ""), 999)
	if err == nil {
		t.Fatal("harapan error foreign key")
	}
	if _, ok := PesanGudang(err); ok {
		t.Errorf("error database tidak boleh dianggap error validasi (422): %v", err)
	}
	cekStokDB(t, l.db, pet, "120", "156000")
	if n := testutil.Hitung(t, l.db, `SELECT COUNT(*) FROM counters`); n != 0 {
		t.Errorf("counter tidak ter-rollback (%d baris), nomor faktur akan bolong", n)
	}
	got, err := l.pen.Catat(context.Background(), jual(pet, "10", ""), 1)
	if err != nil || got.NoFaktur != "INV-20261118-0001" {
		t.Errorf("penjualan setelah gagal: %q err=%v, harapan INV-20261118-0001", got.NoFaktur, err)
	}
}

func TestIntegrasi_PemilahanDanKonservasiNilai(t *testing.T) {
	l := siapkanDB(t)
	plc := testutil.SetStok(t, l.db, "PLC", "100", "100000")
	pet := testutil.SetStok(t, l.db, "PET", "4", "5200")
	pp := testutil.SetStok(t, l.db, "PP", "0", "0")
	krt := testutil.SetStok(t, l.db, "KRT", "0", "0")

	in := model.PemilahanInput{
		JenisCampurID: plc, BeratCampurKg: dec("50"), BeratResiduKg: dec("5"), Keterangan: "uji",
		Hasil: []model.PemilahanHasilInput{
			{JenisID: pet, BeratKg: dec("20")},
			{JenisID: pp, BeratKg: dec("15")},
			{JenisID: krt, BeratKg: dec("10")},
		},
	}
	if _, err := l.pem.Catat(context.Background(), in, 1); err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	cekStokDB(t, l.db, plc, "50", "50000")
	cekStokDB(t, l.db, pet, "24", "27422.22")
	cekStokDB(t, l.db, pp, "15", "16666.67")
	cekStokDB(t, l.db, krt, "10", "11111.11")

	var total string
	if err := l.db.QueryRow(`SELECT SUM(nilai_stok) FROM jenis_sampah`).Scan(&total); err != nil || !dec(total).Equal(dec("105200")) {
		t.Errorf("total nilai gudang %s err=%v, harapan 105200 (hanya berpindah)", total, err)
	}

	riwayat, paging, err := l.pem.Daftar(context.Background(), 1)
	if err != nil || paging.Total != 1 || len(riwayat) != 1 {
		t.Fatalf("riwayat: %d baris paging=%+v err=%v", len(riwayat), paging, err)
	}
	r := riwayat[0]
	if r.JenisCampurKode != "PLC" || !r.NilaiCampur.Equal(dec("50000")) || len(r.Detail) != 3 {
		t.Errorf("riwayat salah: %+v", r)
	}
	if r.Keterangan != "uji" {
		t.Errorf("keterangan %q", r.Keterangan)
	}
	testutil.CekInvarianGudang(t, l.db)
}

func TestIntegrasi_PemilahanMelebihiStokDitolak(t *testing.T) {
	l := siapkanDB(t)
	plc := testutil.SetStok(t, l.db, "PLC", "100", "100000")
	pet := testutil.SetStok(t, l.db, "PET", "0", "0")

	in := model.PemilahanInput{
		JenisCampurID: plc, BeratCampurKg: dec("100.01"),
		Hasil: []model.PemilahanHasilInput{{JenisID: pet, BeratKg: dec("50")}},
	}
	_, err := l.pem.Catat(context.Background(), in, 1)
	if !errors.Is(err, ErrPemilahanStokKurang) {
		t.Fatalf("harapan stok kurang, dapat %v", err)
	}
	cekStokDB(t, l.db, plc, "100", "100000")
	if n := testutil.Hitung(t, l.db, `SELECT COUNT(*) FROM pemilahan`); n != 0 {
		t.Errorf("ada %d pemilahan tersimpan", n)
	}
}

func TestIntegrasi_PenjualanBersamaan(t *testing.T) {
	l := siapkanDB(t)
	pet := testutil.SetStok(t, l.db, "PET", "100", "130000")
	ctx := context.Background()

	const n = 8
	var wg sync.WaitGroup
	faktur := make([]string, n)
	galat := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			got, err := l.pen.Catat(ctx, jual(pet, "1", ""), 1)
			faktur[i], galat[i] = got.NoFaktur, err
		}(i)
	}
	wg.Wait()

	for i, err := range galat {
		if err != nil {
			t.Fatalf("penjualan %d gagal: %v", i, err)
		}
	}
	sort.Strings(faktur)
	for i, f := range faktur {
		want := fmt.Sprintf("INV-20261118-%04d", i+1)
		if f != want {
			t.Fatalf("faktur terurut %v: indeks %d = %s, harapan %s (tidak unik/berurutan)", faktur, i, f, want)
		}
	}
	cekStokDB(t, l.db, pet, "92", "119600") // 130000 - 8 x 1300
	testutil.CekInvarianGudang(t, l.db)
}

func TestIntegrasi_DetailTidakAda(t *testing.T) {
	l := siapkanDB(t)
	if _, err := l.pen.Detail(context.Background(), 987654); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("harapan ErrNotFound, dapat %v", err)
	}
}

func TestIntegrasi_StokServiceFilter(t *testing.T) {
	l := siapkanDB(t)
	testutil.SetStok(t, l.db, "PLC", "100", "100000")
	testutil.SetStok(t, l.db, "PET", "120", "156000")
	svc := &StokService{DB: l.db, Store: repository.GudangRepo{}}
	ctx := context.Background()

	semua, err := svc.Daftar(ctx, "", "")
	if err != nil || semua.JumlahJenis != 6 || !semua.TotalKg.Equal(dec("220")) || !semua.TotalNilai.Equal(dec("256000")) {
		t.Fatalf("semua: %d jenis %s kg %s err=%v", semua.JumlahJenis, semua.TotalKg, semua.TotalNilai, err)
	}
	campur, _ := svc.Daftar(ctx, "", "campur")
	if campur.JumlahJenis != 1 || campur.Baris[0].Kode != "PLC" {
		t.Errorf("filter campur: %+v", campur.Baris)
	}
	cari, _ := svc.Daftar(ctx, "botol", "")
	if cari.JumlahJenis != 1 || cari.Baris[0].Kode != "PET" {
		t.Errorf("cari 'botol': %+v", cari.Baris)
	}
	// karakter khusus LIKE tidak boleh dianggap wildcard
	if x, _ := svc.Daftar(ctx, "%", ""); x.JumlahJenis != 0 {
		t.Errorf("'%%' harus dicari apa adanya, dapat %d jenis", x.JumlahJenis)
	}
}
func TestIntegrasi_PenjualanJenisBerbedaBersamaan(t *testing.T) {
	l := siapkanDB(t)
	ids := []int64{
		testutil.SetStok(t, l.db, "PET", "1000", "1300000"),
		testutil.SetStok(t, l.db, "KRT", "1000", "1300000"),
		testutil.SetStok(t, l.db, "PP", "1000", "1300000"),
		testutil.SetStok(t, l.db, "BSI", "1000", "1300000"),
	}
	if _, err := l.db.Exec(`INSERT INTO counters (name, value) VALUES ('faktur:20261118', 0)`); err != nil {
		t.Fatal(err)
	}

	const n = 60
	var wg sync.WaitGroup
	galat := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, galat[i] = l.pen.Catat(context.Background(), jual(ids[i%len(ids)], "1", ""), 1)
		}(i)
	}
	wg.Wait()

	for i, err := range galat {
		if err != nil {
			t.Fatalf("penjualan %d gagal: %v", i, err)
		}
	}
	if got := testutil.Hitung(t, l.db, `SELECT COUNT(DISTINCT no_faktur) FROM penjualan_pengepul`); got != n {
		t.Errorf("faktur unik %d, harapan %d", got, n)
	}
	testutil.CekInvarianGudang(t, l.db)
}
