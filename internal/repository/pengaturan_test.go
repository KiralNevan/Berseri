package repository

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"

	_ "github.com/go-sql-driver/mysql"
)

func bukaDBTest(t *testing.T) *sql.DB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dsn == "" {
		t.Skip("DB_DSN kosong; tes DB dilewati")
	}
	if !strings.Contains(dsn, "bank_sampah_test") {
		t.Skip("DB_DSN bukan bank_sampah_test; tes DB dilewati")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("buka DB test: %v", err)
	}
	if err := db.Ping(); err != nil {
		t.Fatalf("ping DB test: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func bersihkanDB(t *testing.T, db *sql.DB) {
	t.Helper()
	tabel := []string{
		"mutasi_saldo",
		"setoran_detail",
		"setoran",
		"pemilahan_detail",
		"pemilahan",
		"penjualan_detail",
		"penjualan_pengepul",
		"users",
		"nasabah",
		"jenis_sampah",
		"counters",
		"pengaturan",
	}
	for _, nama := range tabel {
		if _, err := db.Exec("TRUNCATE TABLE " + nama); err != nil {
			t.Fatalf("truncate %s: %v", nama, err)
		}
	}
}

func TestPengaturanUpsertIdempoten(t *testing.T) {
	db := bukaDBTest(t)
	bersihkanDB(t, db)
	repo := NewPengaturanRepo(db)
	ctx := context.Background()

	if err := repo.SimpanBanyak(ctx, db, map[string]string{
		"iuran_nominal": "15000",
		"min_saldo":     "10000",
	}); err != nil {
		t.Fatalf("simpan awal: %v", err)
	}

	nilai, err := repo.AmbilSemua(ctx)
	if err != nil {
		t.Fatalf("ambil: %v", err)
	}
	if nilai["iuran_nominal"] != "15000" || nilai["min_saldo"] != "10000" {
		t.Fatalf("nilai awal = %+v", nilai)
	}

	if err := repo.SimpanBanyak(ctx, db, map[string]string{
		"iuran_nominal": "20000",
		"min_saldo":     "10000",
	}); err != nil {
		t.Fatalf("simpan ulang: %v", err)
	}

	nilai, err = repo.AmbilSemua(ctx)
	if err != nil {
		t.Fatalf("ambil ulang: %v", err)
	}
	if nilai["iuran_nominal"] != "20000" {
		t.Fatalf("nilai setelah upsert = %q", nilai["iuran_nominal"])
	}

	var jumlah int
	if err := db.QueryRow(`SELECT COUNT(*) FROM pengaturan WHERE nama = 'iuran_nominal'`).Scan(&jumlah); err != nil {
		t.Fatalf("hitung baris: %v", err)
	}
	if jumlah != 1 {
		t.Fatalf("baris iuran_nominal = %d, mau 1", jumlah)
	}
}
