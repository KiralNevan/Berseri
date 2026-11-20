package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/KiralNevan/Berseri/internal/model"
)

// SampahRepo berisi semua query SQL untuk tabel `jenis_sampah`.
type SampahRepo struct {
	DB *sql.DB
}

const kolomJenis = "id, kode, nama, kategori, harga_beli, harga_jual, " +
	"stok_kg, nilai_stok, is_active, created_at, updated_at"

func scanJenis(s scanner) (model.JenisSampah, error) {
	var j model.JenisSampah
	err := s.Scan(&j.ID, &j.Kode, &j.Nama, &j.Kategori, &j.HargaBeli, &j.HargaJual,
		&j.StokKg, &j.NilaiStok, &j.Aktif, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

// CariByID mengambil satu jenis sampah yang belum dihapus (tanpa lock).
func (r *SampahRepo) CariByID(ctx context.Context, id int64) (model.JenisSampah, error) {
	row := r.DB.QueryRowContext(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah WHERE id = ? AND deleted_at IS NULL", id)
	j, err := scanJenis(row)
	if errors.Is(err, sql.ErrNoRows) {
		return j, model.ErrNotFound
	}
	if err != nil {
		return j, fmt.Errorf("cari jenis sampah %d: %w", id, err)
	}
	return j, nil
}

// GetManyForUpdate mengambil beberapa jenis sampah sekaligus MENGUNCI barisnya
// (SELECT ... FOR UPDATE). Dipakai service setoran/pemilahan/penjualan untuk
// mengubah stok tanpa bentrok dengan transaksi lain.
//
// Hasil SELALU urut id ASC. Semua transaksi mengunci baris dengan urutan yang sama,
// sehingga dua transaksi tidak saling menunggu selamanya (deadlock).
// Contoh: transaksi 1 butuh jenis [3, 1], transaksi 2 butuh [1, 3] → keduanya
// mengunci 1 dulu, baru 3.
//
// Aturan:
//   - id duplikat dihitung sekali;
//   - ids kosong → slice kosong tanpa query;
//   - ada id yang tidak ada / sudah dihapus → model.ErrNotFound;
//   - jenis nonaktif tetap dikembalikan; service yang menolak bila perlu.
//
// Wajib dipanggil di dalam transaksi, SETELAH NasabahRepo.GetForUpdate (bila ada).
func (r *SampahRepo) GetManyForUpdate(ctx context.Context, db DBTX, ids []int64) ([]model.JenisSampah, error) {
	unik := make([]int64, 0, len(ids))
	sudah := make(map[int64]bool, len(ids))
	for _, id := range ids {
		if !sudah[id] {
			sudah[id] = true
			unik = append(unik, id)
		}
	}
	if len(unik) == 0 {
		return []model.JenisSampah{}, nil
	}

	// Satu tanda tanya per id: "?,?,?". Nilai id tetap dikirim terpisah sebagai
	// parameter, jadi aman dari SQL injection.
	placeholder := strings.TrimSuffix(strings.Repeat("?,", len(unik)), ",")
	args := make([]any, len(unik))
	for i, id := range unik {
		args[i] = id
	}

	rows, err := db.QueryContext(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah"+
			" WHERE id IN ("+placeholder+") AND deleted_at IS NULL"+
			" ORDER BY id ASC FOR UPDATE", args...)
	if err != nil {
		return nil, fmt.Errorf("kunci jenis sampah: %w", err)
	}
	defer rows.Close()

	hasil := make([]model.JenisSampah, 0, len(unik))
	for rows.Next() {
		j, err := scanJenis(rows)
		if err != nil {
			return nil, fmt.Errorf("scan jenis sampah: %w", err)
		}
		hasil = append(hasil, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("baca jenis sampah: %w", err)
	}

	if len(hasil) != len(unik) {
		return nil, model.ErrNotFound
	}
	return hasil, nil
}
