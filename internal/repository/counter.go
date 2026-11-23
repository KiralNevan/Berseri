package repository

import (
	"context"
	"fmt"
)

// CounterRepo mengelola tabel `counters` untuk penomoran dokumen atomik
// dan pratinjau nomor berikutnya tanpa menaikkan nilai counter (T3.1, T3.3).
type CounterRepo struct{}

// Pratinjau membaca nomor urut berikutnya untuk `nama` tanpa mengubah counter.
func (CounterRepo) Pratinjau(ctx context.Context, db DBTX, nama string) (int64, error) {
	var nilai int64
	err := db.QueryRowContext(ctx,
		`SELECT COALESCE((SELECT value FROM counters WHERE name = ?), 0) + 1`,
		nama).Scan(&nilai)
	if err != nil {
		return 0, fmt.Errorf("pratinjau counter %s: %w", nama, err)
	}
	return nilai, nil
}

// Berikutnya menaikkan counter `nama` secara atomik dan mengembalikan nilai baru.
// Wajib dipanggil di dalam transaksi yang sama dengan penyimpanan dokumen.
func (CounterRepo) Berikutnya(ctx context.Context, db DBTX, nama string) (int64, error) {
	if _, err := db.ExecContext(ctx,
		`INSERT INTO counters (name, value) VALUES (?, LAST_INSERT_ID(1))
		 ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1)`, nama); err != nil {
		return 0, fmt.Errorf("naikkan counter %s: %w", nama, err)
	}
	var nilai int64
	if err := db.QueryRowContext(ctx, `SELECT LAST_INSERT_ID()`).Scan(&nilai); err != nil {
		return 0, fmt.Errorf("baca counter %s: %w", nama, err)
	}
	return nilai, nil
}
