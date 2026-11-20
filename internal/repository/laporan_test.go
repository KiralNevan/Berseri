package repository

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/shopspring/decimal"
)

type fixtureLaporan struct {
	jenisID     int64
	nasabahID   int64
	penjualanID int64
	setoranID   int64
}

func siapkanFixture(t *testing.T, db *sql.DB) fixtureLaporan {
	t.Helper()
	ctx := context.Background()
	waktuJual := time.Date(2026, 11, 10, 3, 0, 0, 0, time.UTC)
	waktuSetor := time.Date(2026, 11, 18, 1, 30, 0, 0, time.UTC)

	res, err := db.ExecContext(ctx, `
		INSERT INTO jenis_sampah (kode, nama, kategori, harga_beli, harga_jual, stok_kg, nilai_stok)
		VALUES ('TST-E', 'Uji Laporan', 'terpilah', 1000, 1500, 10, 10000)`)
	if err != nil {
		t.Fatalf("insert jenis: %v", err)
	}
	jenisID, _ := res.LastInsertId()

	res, err = db.ExecContext(ctx, `
		INSERT INTO nasabah (no_induk, nama, saldo, tunggakan)
		VALUES ('TST-E-1', 'Nasabah Uji', 25000, 5000)`)
	if err != nil {
		t.Fatalf("insert nasabah: %v", err)
	}
	nasabahID, _ := res.LastInsertId()

	res, err = db.ExecContext(ctx, `
		INSERT INTO penjualan_pengepul (no_faktur, pengepul, total_nilai, total_hpp, total_laba, tanggal)
		VALUES ('INV-TST-E', 'Pengepul Uji', 4500, 3000, 1500, ?)`, waktuJual)
	if err != nil {
		t.Fatalf("insert penjualan: %v", err)
	}
	penjualanID, _ := res.LastInsertId()

	if _, err := db.ExecContext(ctx, `
		INSERT INTO penjualan_detail
			(penjualan_id, jenis_sampah_id, berat_kg, harga_jual_kg, subtotal, harga_beli_rata2, hpp, laba)
		VALUES (?, ?, 3, 1500, 4500, 1000, 3000, 1500)`, penjualanID, jenisID); err != nil {
		t.Fatalf("insert detail penjualan: %v", err)
	}

	res, err = db.ExecContext(ctx, `
		INSERT INTO setoran (nasabah_id, no_setoran, total_nilai, potongan_tunggakan, saldo_masuk, tanggal)
		VALUES (?, 'STR-TST-E', 5000, 5000, 0, ?)`, nasabahID, waktuSetor)
	if err != nil {
		t.Fatalf("insert setoran: %v", err)
	}
	setoranID, _ := res.LastInsertId()

	if _, err := db.ExecContext(ctx, `
		INSERT INTO setoran_detail (setoran_id, jenis_sampah_id, berat_kg, harga_per_kg, subtotal)
		VALUES (?, ?, 5, 1000, 5000)`, setoranID, jenisID); err != nil {
		t.Fatalf("insert detail setoran: %v", err)
	}

	return fixtureLaporan{jenisID: jenisID, nasabahID: nasabahID, penjualanID: penjualanID, setoranID: setoranID}
}

func TestLaporanQueryDashboard(t *testing.T) {
	db := bukaDBTest(t)
	bersihkanDB(t, db)
	siapkanFixture(t, db)
	repo := NewLaporanRepo(db)
	ctx := context.Background()

	awal := time.Date(2026, 10, 31, 17, 0, 0, 0, time.UTC)
	akhir := time.Date(2026, 11, 30, 17, 0, 0, 0, time.UTC)

	ring, err := repo.RingkasanPenjualan(ctx, awal, akhir)
	if err != nil {
		t.Fatalf("ringkasan penjualan: %v", err)
	}
	if !ring.Pendapatan.Equal(decimal.RequireFromString("4500")) ||
		!ring.HPP.Equal(decimal.RequireFromString("3000")) ||
		!ring.Laba.Equal(decimal.RequireFromString("1500")) {
		t.Fatalf("ringkasan = %+v", ring)
	}

	stok, nilai, err := repo.RingkasanStok(ctx)
	if err != nil {
		t.Fatalf("ringkasan stok: %v", err)
	}
	if !stok.Equal(decimal.RequireFromString("10")) || !nilai.Equal(decimal.RequireFromString("10000")) {
		t.Fatalf("stok = %s, nilai = %s", stok, nilai)
	}

	saldo, tunggakan, err := repo.RingkasanSaldo(ctx)
	if err != nil {
		t.Fatalf("ringkasan saldo: %v", err)
	}
	if !saldo.Equal(decimal.RequireFromString("25000")) || !tunggakan.Equal(decimal.RequireFromString("5000")) {
		t.Fatalf("saldo = %s, tunggakan = %s", saldo, tunggakan)
	}

	barisHarian, err := repo.SetoranDalamRentang(ctx,
		time.Date(2026, 11, 11, 17, 0, 0, 0, time.UTC),
		time.Date(2026, 11, 19, 17, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("setoran harian: %v", err)
	}
	if len(barisHarian) != 1 || !barisHarian[0].Berat.Equal(decimal.RequireFromString("5")) {
		t.Fatalf("setoran harian = %+v", barisHarian)
	}

	stokTeratas, err := repo.StokTeratas(ctx, 6)
	if err != nil {
		t.Fatalf("stok teratas: %v", err)
	}
	if len(stokTeratas) != 1 || stokTeratas[0].Kode != "TST-E" {
		t.Fatalf("stok teratas = %+v", stokTeratas)
	}

	terbaru, err := repo.SetoranTerbaru(ctx, 5)
	if err != nil {
		t.Fatalf("setoran terbaru: %v", err)
	}
	if len(terbaru) != 1 || terbaru[0].NamaNasabah != "Nasabah Uji" {
		t.Fatalf("setoran terbaru = %+v", terbaru)
	}
	if !terbaru[0].TotalNilai.Equal(decimal.RequireFromString("5000")) {
		t.Fatalf("total setoran = %s", terbaru[0].TotalNilai)
	}
}

func TestLaporanLabaPerJenisSamaDenganTotal(t *testing.T) {
	db := bukaDBTest(t)
	bersihkanDB(t, db)
	siapkanFixture(t, db)
	repo := NewLaporanRepo(db)
	ctx := context.Background()

	awal := time.Date(2026, 10, 31, 17, 0, 0, 0, time.UTC)
	akhir := time.Date(2026, 11, 30, 17, 0, 0, 0, time.UTC)

	ring, err := repo.RingkasanPenjualan(ctx, awal, akhir)
	if err != nil {
		t.Fatalf("ringkasan penjualan: %v", err)
	}
	baris, err := repo.LabaPerJenis(ctx, awal, akhir)
	if err != nil {
		t.Fatalf("laba per jenis: %v", err)
	}
	if len(baris) != 1 {
		t.Fatalf("baris = %d, mau 1", len(baris))
	}

	totalPendapatan := decimal.Zero
	totalHPP := decimal.Zero
	totalLaba := decimal.Zero
	for _, b := range baris {
		totalPendapatan = totalPendapatan.Add(b.Pendapatan)
		totalHPP = totalHPP.Add(b.HPP)
		totalLaba = totalLaba.Add(b.Laba)
	}
	if !totalPendapatan.Equal(ring.Pendapatan) {
		t.Fatalf("Σ pendapatan = %s, header = %s", totalPendapatan, ring.Pendapatan)
	}
	if !totalHPP.Equal(ring.HPP) {
		t.Fatalf("Σ HPP = %s, header = %s", totalHPP, ring.HPP)
	}
	if !totalLaba.Equal(ring.Laba) {
		t.Fatalf("Σ laba = %s, header = %s", totalLaba, ring.Laba)
	}
	if !baris[0].BeratJual.Equal(decimal.RequireFromString("3")) {
		t.Fatalf("berat jual = %s", baris[0].BeratJual)
	}
}
