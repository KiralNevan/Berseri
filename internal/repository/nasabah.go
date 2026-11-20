package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/KiralNevan/Berseri/internal/model"
)

// NasabahRepo berisi semua query SQL untuk tabel `nasabah`.
// Tidak ada aturan bisnis di sini; aturan ada di service.
type NasabahRepo struct {
	DB *sql.DB
}

// kolomNasabah dipakai di semua SELECT agar urutan Scan selalu sama.
// alamat dan no_telp boleh NULL, jadi diubah ke string kosong dengan COALESCE.
const kolomNasabah = "id, no_induk, nama, COALESCE(alamat, ''), COALESCE(no_telp, ''), " +
	"saldo, tunggakan, is_active, created_at, updated_at"

// scanner mewakili *sql.Row maupun *sql.Rows, supaya satu fungsi scan bisa dipakai keduanya.
type scanner interface {
	Scan(dest ...any) error
}

func scanNasabah(s scanner) (model.Nasabah, error) {
	var n model.Nasabah
	err := s.Scan(&n.ID, &n.NoInduk, &n.Nama, &n.Alamat, &n.NoTelp,
		&n.Saldo, &n.Tunggakan, &n.Aktif, &n.CreatedAt, &n.UpdatedAt)
	return n, err
}

// CariByID mengambil satu nasabah yang belum dihapus (tanpa lock).
func (r *NasabahRepo) CariByID(ctx context.Context, id int64) (model.Nasabah, error) {
	row := r.DB.QueryRowContext(ctx,
		"SELECT "+kolomNasabah+" FROM nasabah WHERE id = ? AND deleted_at IS NULL", id)
	n, err := scanNasabah(row)
	if errors.Is(err, sql.ErrNoRows) {
		return n, model.ErrNotFound
	}
	if err != nil {
		return n, fmt.Errorf("cari nasabah %d: %w", id, err)
	}
	return n, nil
}

// GetForUpdate mengambil nasabah sekaligus MENGUNCI barisnya (SELECT ... FOR UPDATE)
// sampai transaksi selesai. Dipakai service setoran/penarikan/iuran (anggota C) agar
// dua transaksi yang bersamaan tidak membaca saldo yang sama lalu saling menimpa.
//
// Wajib dipanggil di dalam transaksi (db = tx dari repository.WithTx).
// Urutan lock di seluruh aplikasi: nasabah dulu, baru jenis_sampah (AGENTS.md §3 no. 9).
// Nasabah nonaktif tetap dikembalikan; service yang memutuskan boleh/tidaknya transaksi.
func (r *NasabahRepo) GetForUpdate(ctx context.Context, db DBTX, id int64) (model.Nasabah, error) {
	row := db.QueryRowContext(ctx,
		"SELECT "+kolomNasabah+" FROM nasabah WHERE id = ? AND deleted_at IS NULL FOR UPDATE", id)
	n, err := scanNasabah(row)
	if errors.Is(err, sql.ErrNoRows) {
		return n, model.ErrNotFound
	}
	if err != nil {
		return n, fmt.Errorf("kunci nasabah %d: %w", id, err)
	}
	return n, nil
}
