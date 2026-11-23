package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
)

const bcryptCost = 12

func main() {
	_ = godotenv.Load()

	dsn := strings.TrimSpace(os.Getenv("DB_DSN"))
	if dsn == "" {
		slog.Error("DB_DSN wajib diisi (lihat .env)")
		os.Exit(1)
	}

	db, err := sql.Open("mysql", dsn)
	if err != nil {
		slog.Error("buka koneksi database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		slog.Error("ping database gagal", "error", err)
		os.Exit(1)
	}

	if err := seedAdmin(ctx, db); err != nil {
		slog.Error("seed admin gagal", "error", err)
		os.Exit(1)
	}
	if err := seedNasabahDemo(ctx, db); err != nil {
		slog.Error("seed nasabah demo gagal", "error", err)
		os.Exit(1)
	}
	if err := seedDemo(ctx, db); err != nil {
		slog.Error("seed data demo gagal", "error", err)
		os.Exit(1)
	}

	slog.Info("seed akun demo selesai (README.md § Akun demo)",
		"admin", "admin / admin123",
		"nasabah", "budi@example.com / nasabah123",
	)
}

func seedAdmin(ctx context.Context, db *sql.DB) error {
	var ada int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE username = 'admin'`).Scan(&ada)
	if err == nil {
		slog.Info("admin demo sudah ada, dilewati")
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("cek admin: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("admin123"), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password admin: %w", err)
	}
	if _, err := db.ExecContext(ctx,
		`INSERT INTO users (username, password_hash, role) VALUES ('admin', ?, 'admin')`,
		string(hash)); err != nil {
		return fmt.Errorf("simpan admin: %w", err)
	}
	slog.Info("admin demo dibuat")
	return nil
}

// seedNasabahDemo membuat satu nasabah + user demo dalam satu transaksi
// (nama "Budi Santoso", sesuai akun demo di README.md). Nomor rekening
// dibuat lewat counter "nasabah" yang sama dengan pendaftaran mandiri
// (internal/repository/user.go) agar tidak bertabrakan.
func seedNasabahDemo(ctx context.Context, db *sql.DB) error {
	var ada int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM users WHERE email = 'budi@example.com'`).Scan(&ada)
	if err == nil {
		slog.Info("nasabah demo sudah ada, dilewati")
		return nil
	}
	if err != sql.ErrNoRows {
		return fmt.Errorf("cek nasabah demo: %w", err)
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("mulai transaksi: %w", err)
	}
	defer tx.Rollback()

	if _, err := tx.ExecContext(ctx,
		`INSERT INTO counters (name, value) VALUES ('nasabah', LAST_INSERT_ID(1))
		 ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1)`); err != nil {
		return fmt.Errorf("naikkan counter nasabah: %w", err)
	}
	var nomor int64
	if err := tx.QueryRowContext(ctx, `SELECT LAST_INSERT_ID()`).Scan(&nomor); err != nil {
		return fmt.Errorf("baca counter nasabah: %w", err)
	}
	noInduk := fmt.Sprintf("NSB-%04d", nomor)

	res, err := tx.ExecContext(ctx,
		`INSERT INTO nasabah (no_induk, nama, alamat, no_telp) VALUES (?, ?, ?, ?)`,
		noInduk, "Budi Santoso", "Sekretariat RW, Semarang", "081200000000")
	if err != nil {
		return fmt.Errorf("simpan nasabah demo: %w", err)
	}
	nasabahID, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("id nasabah demo: %w", err)
	}

	hash, err := bcrypt.GenerateFromPassword([]byte("nasabah123"), bcryptCost)
	if err != nil {
		return fmt.Errorf("hash password nasabah: %w", err)
	}
	if _, err := tx.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, nasabah_id) VALUES ('budi@example.com', ?, 'nasabah', ?)`,
		string(hash), nasabahID); err != nil {
		return fmt.Errorf("simpan user nasabah demo: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaksi: %w", err)
	}
	slog.Info("nasabah demo dibuat", "no_induk", noInduk)
	return nil
}
