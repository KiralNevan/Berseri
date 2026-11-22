package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/KiralNevan/Berseri/internal/model"
)

// ErrKodeDipakai dikembalikan Tambah bila kode jenis sudah ada (UNIQUE KEY uq_jenis_kode).
// Kode milik jenis yang sudah dihapus (soft delete) juga tetap terpakai.
var ErrKodeDipakai = errors.New("kode jenis sudah dipakai")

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

// Daftar mengambil jenis sampah sesuai filter (tanpa pagination: jumlah jenis sedikit).
// Filter harus sudah dirapikan service. Jenis yang sudah dihapus tidak pernah ikut.
func (r *SampahRepo) Daftar(ctx context.Context, f model.FilterJenis) ([]model.JenisSampah, error) {
	kondisi := []string{"deleted_at IS NULL"}
	var args []any
	if f.Kategori != "" {
		kondisi = append(kondisi, "kategori = ?")
		args = append(args, f.Kategori)
	}
	if f.Q != "" {
		kondisi = append(kondisi, "(kode LIKE ? OR nama LIKE ?)")
		pola := "%" + f.Q + "%"
		args = append(args, pola, pola)
	}
	switch f.Aktif {
	case "1":
		kondisi = append(kondisi, "is_active = 1")
	case "0":
		kondisi = append(kondisi, "is_active = 0")
	}

	return r.ambilBanyak(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah WHERE "+strings.Join(kondisi, " AND ")+
			" ORDER BY kategori DESC, kode", args...)
}

// DaftarAktif mengambil semua jenis aktif. Dipakai katalog harga nasabah (T2.8)
// dan pilihan jenis di form setoran (anggota C).
func (r *SampahRepo) DaftarAktif(ctx context.Context) ([]model.JenisSampah, error) {
	return r.ambilBanyak(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah WHERE deleted_at IS NULL AND is_active = 1"+
			" ORDER BY kategori DESC, kode")
}

// ambilBanyak menjalankan SELECT banyak baris lalu men-scan semuanya.
func (r *SampahRepo) ambilBanyak(ctx context.Context, query string, args ...any) ([]model.JenisSampah, error) {
	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar jenis sampah: %w", err)
	}
	defer rows.Close()

	var hasil []model.JenisSampah
	for rows.Next() {
		j, err := scanJenis(rows)
		if err != nil {
			return nil, fmt.Errorf("scan jenis sampah: %w", err)
		}
		hasil = append(hasil, j)
	}
	return hasil, rows.Err()
}

// GetForUpdate mengambil satu jenis sampah sekaligus mengunci barisnya.
// Dipakai service saat mengubah/menghapus master jenis.
func (r *SampahRepo) GetForUpdate(ctx context.Context, db DBTX, id int64) (model.JenisSampah, error) {
	row := db.QueryRowContext(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah WHERE id = ? AND deleted_at IS NULL FOR UPDATE", id)
	j, err := scanJenis(row)
	if errors.Is(err, sql.ErrNoRows) {
		return j, model.ErrNotFound
	}
	if err != nil {
		return j, fmt.Errorf("kunci jenis sampah %d: %w", id, err)
	}
	return j, nil
}

// Tambah menyimpan jenis baru. Stok dan nilai stok selalu mulai dari 0
// (nilai default tabel), jadi sengaja tidak ada di INSERT.
func (r *SampahRepo) Tambah(ctx context.Context, db DBTX, j model.JenisSampah) (int64, error) {
	res, err := db.ExecContext(ctx,
		"INSERT INTO jenis_sampah (kode, nama, kategori, harga_beli, harga_jual, is_active)"+
			" VALUES (?, ?, ?, ?, ?, ?)",
		j.Kode, j.Nama, j.Kategori, j.HargaBeli.StringFixed(2), j.HargaJual.StringFixed(2), j.Aktif)
	if adalahDuplikat(err, "uq_jenis_kode") {
		return 0, ErrKodeDipakai
	}
	if err != nil {
		return 0, fmt.Errorf("tambah jenis sampah: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui nama, kategori, harga, dan status. Kode, stok_kg, dan
// nilai_stok sengaja TIDAK ada di query ini. Transaksi lama tidak terpengaruh
// karena harganya disimpan sebagai snapshot di tabel detail masing-masing.
func (r *SampahRepo) Ubah(ctx context.Context, db DBTX, j model.JenisSampah) error {
	_, err := db.ExecContext(ctx,
		"UPDATE jenis_sampah SET nama = ?, kategori = ?, harga_beli = ?, harga_jual = ?, is_active = ?"+
			" WHERE id = ? AND deleted_at IS NULL",
		j.Nama, j.Kategori, j.HargaBeli.StringFixed(2), j.HargaJual.StringFixed(2), j.Aktif, j.ID)
	if err != nil {
		return fmt.Errorf("ubah jenis sampah %d: %w", j.ID, err)
	}
	return nil
}

// DipakaiTransaksi mengecek apakah jenis sudah muncul di setoran, pemilahan
// (sebagai bahan campur maupun hasil), atau penjualan. Jenis seperti ini tidak
// boleh dihapus, hanya boleh dinonaktifkan.
func (r *SampahRepo) DipakaiTransaksi(ctx context.Context, db DBTX, id int64) (bool, error) {
	var dipakai bool
	err := db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM setoran_detail WHERE jenis_sampah_id = ?)"+
			" OR EXISTS(SELECT 1 FROM pemilahan WHERE jenis_sampah_campur_id = ?)"+
			" OR EXISTS(SELECT 1 FROM pemilahan_detail WHERE jenis_sampah_id = ?)"+
			" OR EXISTS(SELECT 1 FROM penjualan_detail WHERE jenis_sampah_id = ?)",
		id, id, id, id).Scan(&dipakai)
	if err != nil {
		return false, fmt.Errorf("cek pemakaian jenis %d: %w", id, err)
	}
	return dipakai, nil
}

// HapusSoft mengarsipkan jenis sampah: deleted_at diisi dan status nonaktif.
func (r *SampahRepo) HapusSoft(ctx context.Context, db DBTX, id int64) error {
	res, err := db.ExecContext(ctx,
		"UPDATE jenis_sampah SET deleted_at = NOW(), is_active = 0 WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus jenis sampah %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}
