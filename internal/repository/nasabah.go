package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/go-sql-driver/mysql"

	"github.com/KiralNevan/Berseri/internal/model"
)

// ErrEmailDipakai dikembalikan TambahAkun bila email sudah dipakai akun lain
// (UNIQUE KEY uq_users_email). Service mengubahnya menjadi pesan di field email.
var ErrEmailDipakai = errors.New("email sudah terdaftar")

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

// Daftar mengambil satu halaman nasabah sesuai filter, plus jumlah total baris yang cocok.
// Page dan Limit harus sudah dirapikan service (Page ≥ 1, Limit 1–100).
// Nasabah yang sudah dihapus (deleted_at terisi) tidak pernah ikut.
func (r *NasabahRepo) Daftar(ctx context.Context, f model.FilterNasabah) ([]model.Nasabah, int, error) {
	// Kondisi WHERE disusun sesuai filter yang diisi. Nilai filter tetap
	// dikirim lewat placeholder ?, tidak pernah disambung ke teks SQL.
	kondisi := []string{"deleted_at IS NULL"}
	var args []any
	if f.Q != "" {
		kondisi = append(kondisi, "(nama LIKE ? OR no_induk LIKE ?)")
		pola := "%" + f.Q + "%"
		args = append(args, pola, pola)
	}
	switch f.Status {
	case model.StatusAktif:
		kondisi = append(kondisi, "is_active = 1")
	case model.StatusNonaktif:
		kondisi = append(kondisi, "is_active = 0")
	}
	where := " WHERE " + strings.Join(kondisi, " AND ")

	// Total dihitung dengan query terpisah (AGENTS.md §6.6) untuk pagination.
	var total int
	if err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM nasabah"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung nasabah: %w", err)
	}

	offset := (f.Page - 1) * f.Limit
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomNasabah+" FROM nasabah"+where+" ORDER BY id LIMIT ? OFFSET ?",
		append(args, f.Limit, offset)...)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar nasabah: %w", err)
	}
	defer rows.Close()

	var hasil []model.Nasabah
	for rows.Next() {
		n, err := scanNasabah(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan nasabah: %w", err)
		}
		hasil = append(hasil, n)
	}
	return hasil, total, rows.Err()
}

// Tambah menyimpan nasabah baru dengan saldo & tunggakan 0 (nilai default tabel).
// NoInduk sudah harus dibuat service. Dipanggil di dalam transaksi.
func (r *NasabahRepo) Tambah(ctx context.Context, db DBTX, n model.Nasabah) (int64, error) {
	res, err := db.ExecContext(ctx,
		"INSERT INTO nasabah (no_induk, nama, alamat, no_telp, is_active) VALUES (?, ?, ?, ?, ?)",
		n.NoInduk, n.Nama, nullJikaKosong(n.Alamat), nullJikaKosong(n.NoTelp), n.Aktif)
	if err != nil {
		return 0, fmt.Errorf("tambah nasabah: %w", err)
	}
	return res.LastInsertId()
}

// Ubah memperbarui data profil & status. Kolom saldo, tunggakan, dan no_induk
// sengaja TIDAK ada di query ini, jadi tidak mungkin berubah lewat form.
//
// Tidak memakai pastikanAdaBaris: MySQL menghitung 0 baris berubah bila isinya
// sama persis, padahal datanya ada. Keberadaan data dicek service lewat GetForUpdate.
func (r *NasabahRepo) Ubah(ctx context.Context, db DBTX, n model.Nasabah) error {
	_, err := db.ExecContext(ctx,
		"UPDATE nasabah SET nama = ?, alamat = ?, no_telp = ?, is_active = ?"+
			" WHERE id = ? AND deleted_at IS NULL",
		n.Nama, nullJikaKosong(n.Alamat), nullJikaKosong(n.NoTelp), n.Aktif, n.ID)
	if err != nil {
		return fmt.Errorf("ubah nasabah %d: %w", n.ID, err)
	}
	return nil
}

// UbahStatusAkun menyamakan status akun login (tabel users) dengan status nasabah.
// session_version dinaikkan agar sesi yang sedang login langsung tidak berlaku,
// sehingga nasabah nonaktif/dihapus tidak bisa terus memakai aplikasi
// (Rancangan Authorization §7, baris anggota B).
// Nasabah yang belum punya akun login tidak terpengaruh (0 baris, bukan error).
func (r *NasabahRepo) UbahStatusAkun(ctx context.Context, db DBTX, nasabahID int64, aktif bool) error {
	_, err := db.ExecContext(ctx,
		"UPDATE users SET is_active = ?, session_version = session_version + 1"+
			" WHERE nasabah_id = ? AND role = 'nasabah'",
		aktif, nasabahID)
	if err != nil {
		return fmt.Errorf("ubah status akun nasabah %d: %w", nasabahID, err)
	}
	return nil
}

// PunyaTransaksi mengecek apakah nasabah sudah pernah setoran atau punya mutasi saldo.
// Nasabah seperti ini tidak boleh dihapus, hanya boleh dinonaktifkan (FR-NAS-05).
func (r *NasabahRepo) PunyaTransaksi(ctx context.Context, db DBTX, id int64) (bool, error) {
	var ada bool
	err := db.QueryRowContext(ctx,
		"SELECT EXISTS(SELECT 1 FROM setoran WHERE nasabah_id = ?)"+
			" OR EXISTS(SELECT 1 FROM mutasi_saldo WHERE nasabah_id = ?)",
		id, id).Scan(&ada)
	if err != nil {
		return false, fmt.Errorf("cek transaksi nasabah %d: %w", id, err)
	}
	return ada, nil
}

// HapusSoft mengarsipkan nasabah (soft delete): deleted_at diisi dan status nonaktif.
// Barisnya tetap ada di database agar riwayat transaksi tetap utuh.
func (r *NasabahRepo) HapusSoft(ctx context.Context, db DBTX, id int64) error {
	res, err := db.ExecContext(ctx,
		"UPDATE nasabah SET deleted_at = NOW(), is_active = 0 WHERE id = ? AND deleted_at IS NULL", id)
	if err != nil {
		return fmt.Errorf("hapus nasabah %d: %w", id, err)
	}
	return pastikanAdaBaris(res)
}

// TambahAkun membuat akun login (tabel users) untuk nasabah yang baru dibuat admin.
// passwordHash sudah berupa hash bcrypt dari service; password asli tidak pernah
// sampai ke repository. Dipanggil di dalam transaksi yang sama dengan Tambah,
// jadi bila email dobel, data nasabahnya ikut dibatalkan.
func (r *NasabahRepo) TambahAkun(ctx context.Context, db DBTX, nasabahID int64, email, passwordHash string, aktif bool) error {
	_, err := db.ExecContext(ctx,
		"INSERT INTO users (email, password_hash, role, nasabah_id, is_active) VALUES (?, ?, 'nasabah', ?, ?)",
		email, passwordHash, nasabahID, aktif)
	if adalahDuplikat(err, "uq_users_email") {
		return ErrEmailDipakai
	}
	if err != nil {
		return fmt.Errorf("tambah akun nasabah %d: %w", nasabahID, err)
	}
	return nil
}

// EmailAkun mengambil email akun login milik nasabah; "" jika belum punya akun.
func (r *NasabahRepo) EmailAkun(ctx context.Context, nasabahID int64) (string, error) {
	var email string
	err := r.DB.QueryRowContext(ctx,
		"SELECT COALESCE(email, '') FROM users WHERE nasabah_id = ? AND role = 'nasabah'",
		nasabahID).Scan(&email)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("email akun nasabah %d: %w", nasabahID, err)
	}
	return email, nil
}

// MutasiTerakhir mengambil `batas` mutasi saldo terbaru milik nasabah untuk
// ditampilkan di halaman detail (API.md §5.3). Hanya membaca, tidak mengubah.
func (r *NasabahRepo) MutasiTerakhir(ctx context.Context, nasabahID int64, batas int) ([]model.RiwayatMutasi, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT id, tipe, nominal, saldo_akhir, COALESCE(keterangan, ''), created_at"+
			" FROM mutasi_saldo WHERE nasabah_id = ? ORDER BY created_at DESC, id DESC LIMIT ?",
		nasabahID, batas)
	if err != nil {
		return nil, fmt.Errorf("mutasi nasabah %d: %w", nasabahID, err)
	}
	defer rows.Close()

	var hasil []model.RiwayatMutasi
	for rows.Next() {
		var m model.RiwayatMutasi
		if err := rows.Scan(&m.ID, &m.Tipe, &m.Nominal, &m.SaldoAkhir, &m.Keterangan, &m.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan mutasi: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, rows.Err()
}

// adalahDuplikat mengecek apakah err adalah pelanggaran UNIQUE KEY bernama `kunci`
// (MySQL/MariaDB error 1062 "Duplicate entry ... for key ...").
func adalahDuplikat(err error, kunci string) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062 && strings.Contains(me.Message, kunci)
}

// pastikanAdaBaris mengubah "0 baris terpengaruh" menjadi ErrNotFound
// (pola dari materi kuliah pertemuan 10).
func pastikanAdaBaris(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return model.ErrNotFound
	}
	return nil
}

// nullJikaKosong menyimpan string kosong sebagai NULL (kolom alamat & no_telp boleh NULL).
func nullJikaKosong(s string) any {
	if s == "" {
		return nil
	}
	return s
}
