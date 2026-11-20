package repository

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/KiralNevan/Berseri/internal/model"
)

// siapkanDBTest membuka database KHUSUS TES dan mengosongkan tabel.
// DSN diambil dari env TEST_DB_DSN; jika kosong, dipakai DB_DSN (cara CI di
// TESTING.md §2). Contoh:
//
//	root:@tcp(127.0.0.1:3306)/bank_sampah_test?parseTime=true&loc=UTC
//
// Pengaman: hanya database yang namanya mengandung "_test" yang dipakai, agar data
// development (bank_sampah) tidak pernah ikut terhapus. Jika tidak ada DSN tes,
// tes yang butuh DB di-skip (go test ./... tetap lulus).
func siapkanDBTest(t *testing.T) *sql.DB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_DB_DSN"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DB_DSN"))
	}
	if !strings.Contains(dsn, "_test") {
		t.Skip("TEST_DB_DSN / DB_DSN ke database *_test belum di-set; tes database dilewati")
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("buka db tes: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		t.Fatalf("ping db tes: %v", err)
	}

	// Urutan sama dengan TESTING.md §2. FOREIGN_KEY_CHECKS dimatikan di satu
	// koneksi yang sama (db.Conn) supaya TRUNCATE tabel induk diperbolehkan.
	conn, err := db.Conn(context.Background())
	if err != nil {
		t.Fatalf("ambil koneksi: %v", err)
	}
	defer conn.Close()
	perintah := []string{
		"SET FOREIGN_KEY_CHECKS = 0",
		"TRUNCATE mutasi_saldo", "TRUNCATE setoran_detail", "TRUNCATE setoran",
		"TRUNCATE pemilahan_detail", "TRUNCATE pemilahan",
		"TRUNCATE penjualan_detail", "TRUNCATE penjualan_pengepul",
		"TRUNCATE users", "TRUNCATE nasabah", "TRUNCATE jenis_sampah", "TRUNCATE counters",
		"SET FOREIGN_KEY_CHECKS = 1",
	}
	for _, q := range perintah {
		if _, err := conn.ExecContext(context.Background(), q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	return db
}

func tambahNasabahTest(t *testing.T, db *sql.DB, noInduk, nama string) int64 {
	t.Helper()
	res, err := db.Exec(
		"INSERT INTO nasabah (no_induk, nama, saldo, tunggakan) VALUES (?, ?, 25000.50, 5000)",
		noInduk, nama)
	if err != nil {
		t.Fatalf("insert nasabah: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func TestNasabahGetForUpdate(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &NasabahRepo{DB: db}
	ctx := context.Background()

	id := tambahNasabahTest(t, db, "NSB-0001", "Budi")
	dihapus := tambahNasabahTest(t, db, "NSB-0002", "Sudah Dihapus")
	if _, err := db.Exec("UPDATE nasabah SET deleted_at = NOW(), is_active = 0 WHERE id = ?", dihapus); err != nil {
		t.Fatal(err)
	}

	err := WithTx(ctx, db, func(tx *sql.Tx) error {
		n, err := repo.GetForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		if n.NoInduk != "NSB-0001" || n.Nama != "Budi" || !n.Aktif {
			t.Errorf("data salah: %+v", n)
		}
		if n.Saldo.String() != "25000.5" || n.Tunggakan.String() != "5000" {
			t.Errorf("saldo/tunggakan salah: %s / %s", n.Saldo, n.Tunggakan)
		}
		if n.Alamat != "" || n.NoTelp != "" {
			t.Errorf("alamat/telp NULL harus jadi string kosong, dapat %q %q", n.Alamat, n.NoTelp)
		}

		if _, err := repo.GetForUpdate(ctx, tx, dihapus); !errors.Is(err, model.ErrNotFound) {
			t.Errorf("nasabah terhapus: harapkan ErrNotFound, dapat %v", err)
		}
		if _, err := repo.GetForUpdate(ctx, tx, 9999); !errors.Is(err, model.ErrNotFound) {
			t.Errorf("id tidak ada: harapkan ErrNotFound, dapat %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestNasabahGetForUpdateMengunciBaris membuktikan FOR UPDATE benar-benar mengunci:
// selama transaksi 1 belum selesai, transaksi 2 tidak bisa mengunci nasabah yang sama.
func TestNasabahGetForUpdateMengunciBaris(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &NasabahRepo{DB: db}
	ctx := context.Background()
	id := tambahNasabahTest(t, db, "NSB-0001", "Budi")

	tx1, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx1.Rollback()
	if _, err := repo.GetForUpdate(ctx, tx1, id); err != nil {
		t.Fatal(err)
	}

	tx2, err := db.BeginTx(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer tx2.Rollback()
	// Tunggu lock maksimal 1 detik saja agar tes cepat.
	if _, err := tx2.ExecContext(ctx, "SET innodb_lock_wait_timeout = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.GetForUpdate(ctx, tx2, id); err == nil {
		t.Fatal("transaksi 2 seharusnya gagal mengunci baris yang sedang dikunci transaksi 1")
	}
}

func TestNasabahCariByID(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &NasabahRepo{DB: db}
	id := tambahNasabahTest(t, db, "NSB-0001", "Budi")

	n, err := repo.CariByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if n.ID != id || n.LabelStatus() != "Aktif" {
		t.Errorf("data salah: %+v", n)
	}
	if _, err := repo.CariByID(context.Background(), 9999); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("harapkan ErrNotFound, dapat %v", err)
	}
}
