// Package testutil berisi pembantu untuk integration test dengan MySQL asli.
// Hanya dipakai dari file *_test.go.
package testutil

import (
	"context"
	"database/sql"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
)

func BukaDBUji(t *testing.T) *sql.DB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_DB_DSN"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DB_DSN"))
	}
	if dsn == "" {
		t.Skip("TEST_DB_DSN / DB_DSN kosong: integration test database dilewati")
	}
	cfg, err := mysql.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("TEST_DB_DSN tidak valid: %v", err)
	}
	if !strings.HasSuffix(cfg.DBName, "_test") {
		t.Fatalf("database %q ditolak: nama harus berakhiran _test (perlindungan data)", cfg.DBName)
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("buka database: %v", err)
	}
	t.Cleanup(func() { _ = db.Close() })

	ctx, batal := context.WithTimeout(context.Background(), 5*time.Second)
	defer batal()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping database uji gagal: %v", err)
	}
	return db
}

func ResetGudang(t *testing.T, db *sql.DB) {
	t.Helper()
	ctx := context.Background()
	pernyataan := []string{
		`DELETE FROM penjualan_detail`,
		`DELETE FROM penjualan_pengepul`,
		`DELETE FROM pemilahan_detail`,
		`DELETE FROM pemilahan`,
		`DELETE FROM counters`,
		// Tes lain (mis. repository nasabah) boleh mengosongkan jenis_sampah dan
		// users; pulihkan data minimum yang dibutuhkan tes gudang.
		`INSERT IGNORE INTO jenis_sampah (kode, nama, kategori, harga_beli, harga_jual) VALUES
			('KRD', 'Kardus',         'terpilah', 1300.00, 1800.00),
			('KRT', 'Kertas',         'terpilah', 1300.00, 1900.00),
			('PET', 'Botol PET',      'terpilah', 3500.00, 4500.00),
			('PP',  'Plastik PP',     'terpilah', 2500.00, 3500.00),
			('BSI', 'Besi',           'terpilah', 2800.00, 3200.00),
			('PLC', 'Plastik Campur', 'campur',   1000.00,    0.00)`,
		`UPDATE jenis_sampah SET deleted_at = NULL, stok_kg = 0, nilai_stok = 0`,
		`INSERT IGNORE INTO users (id, username, password_hash, role) VALUES (1, 'admin-uji', 'x', 'admin')`,
	}
	for _, q := range pernyataan {
		if _, err := db.ExecContext(ctx, q); err != nil {
			t.Fatalf("reset %q: %v", q, err)
		}
	}
}

func SetStok(t *testing.T, db *sql.DB, kode, stokKg, nilaiStok string) int64 {
	t.Helper()
	if _, err := db.Exec(`UPDATE jenis_sampah SET stok_kg = ?, nilai_stok = ? WHERE kode = ?`, stokKg, nilaiStok, kode); err != nil {
		t.Fatalf("set stok %s: %v", kode, err)
	}
	var id int64
	if err := db.QueryRow(`SELECT id FROM jenis_sampah WHERE kode = ?`, kode).Scan(&id); err != nil {
		t.Fatalf("cari jenis %s: %v", kode, err)
	}
	return id
}

func Stok(t *testing.T, db *sql.DB, id int64) (stokKg, nilai string) {
	t.Helper()
	if err := db.QueryRow(`SELECT stok_kg, nilai_stok FROM jenis_sampah WHERE id = ?`, id).Scan(&stokKg, &nilai); err != nil {
		t.Fatalf("baca stok id %d: %v", id, err)
	}
	return stokKg, nilai
}

func Hitung(t *testing.T, db *sql.DB, query string, args ...any) int {
	t.Helper()
	var n int
	if err := db.QueryRow(query, args...).Scan(&n); err != nil {
		t.Fatalf("hitung %q: %v", query, err)
	}
	return n
}

func CekInvarianGudang(t *testing.T, db *sql.DB) {
	t.Helper()
	kasus := map[string]string{
		"stok/nilai tidak negatif": `SELECT COUNT(*) FROM jenis_sampah WHERE stok_kg < 0 OR nilai_stok < 0`,
		"laba header = jumlah detail": `SELECT COUNT(*) FROM (
			SELECT p.id FROM penjualan_pengepul p
			JOIN penjualan_detail d ON d.penjualan_id = p.id
			GROUP BY p.id, p.total_laba
			HAVING ABS(p.total_laba - SUM(d.laba)) > 0.009) x`,
		"nilai campur = jumlah alokasi": `SELECT COUNT(*) FROM (
			SELECT p.id FROM pemilahan p
			JOIN pemilahan_detail d ON d.pemilahan_id = p.id
			GROUP BY p.id, p.nilai_campur
			HAVING ABS(p.nilai_campur - SUM(d.nilai_alokasi)) > 0.009) x`,
	}
	for nama, q := range kasus {
		if n := Hitung(t, db, q); n != 0 {
			t.Errorf("invarian gagal (%s): %d baris melanggar", nama, n)
		}
	}
}
