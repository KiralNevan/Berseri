package repository

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
)

type PengaturanRepo struct {
	DB *sql.DB
}

func NewPengaturanRepo(db *sql.DB) *PengaturanRepo {
	return &PengaturanRepo{DB: db}
}

func (r *PengaturanRepo) AmbilSemua(ctx context.Context) (map[string]string, error) {
	rows, err := r.DB.QueryContext(ctx, `SELECT nama, nilai FROM pengaturan`)
	if err != nil {
		return nil, fmt.Errorf("ambil pengaturan: %w", err)
	}
	defer rows.Close()

	hasil := make(map[string]string)
	for rows.Next() {
		var nama, nilai string
		if err := rows.Scan(&nama, &nilai); err != nil {
			return nil, fmt.Errorf("scan pengaturan: %w", err)
		}
		hasil[nama] = nilai
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi pengaturan: %w", err)
	}
	return hasil, nil
}

func (r *PengaturanRepo) SimpanBanyak(ctx context.Context, db DBTX, nilai map[string]string) error {
	nama := make([]string, 0, len(nilai))
	for k := range nilai {
		nama = append(nama, k)
	}
	sort.Strings(nama)

	const q = `INSERT INTO pengaturan (nama, nilai) VALUES (?, ?)
		ON DUPLICATE KEY UPDATE nilai = ?`

	for _, k := range nama {
		if _, err := db.ExecContext(ctx, q, k, nilai[k], nilai[k]); err != nil {
			return fmt.Errorf("simpan pengaturan %s: %w", k, err)
		}
	}
	return nil
}
