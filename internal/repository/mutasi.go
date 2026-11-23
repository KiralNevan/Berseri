package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// ErrIuranSudahAda menandakan mutasi iuran untuk (nasabah_id, periode) sudah pernah dicatat.
var ErrIuranSudahAda = errors.New("iuran periode ini sudah dicatat")

// MutasiRepo berisi query SQL untuk buku tabungan (`mutasi_saldo`),
// update saldo/tunggakan `nasabah`, dan ringkasan aktivitas beranda nasabah.
type MutasiRepo struct {
	DB *sql.DB
}

// SetoranBeratTanggal menyimpan satu item berat setoran beserta waktunya untuk grafik 12 bulan.
type SetoranBeratTanggal struct {
	Tanggal time.Time
	BeratKg decimal.Decimal
}

func scanMutasiSaldo(s scanner) (model.MutasiSaldo, error) {
	var m model.MutasiSaldo
	var nominalStr, saldoStr, tunggakanStr string
	var refID sql.NullInt64
	err := s.Scan(
		&m.ID, &m.NasabahID, &m.Tipe, &nominalStr, &saldoStr, &tunggakanStr,
		&m.Periode, &m.Metode, &m.RefType, &refID, &m.Keterangan, &m.CreatedAt,
	)
	if err != nil {
		return m, err
	}
	if refID.Valid {
		v := refID.Int64
		m.RefID = &v
	}
	if m.Nominal, err = decimal.NewFromString(nominalStr); err != nil {
		return m, fmt.Errorf("nominal mutasi: %w", err)
	}
	if m.SaldoAkhir, err = decimal.NewFromString(saldoStr); err != nil {
		return m, fmt.Errorf("saldo_akhir mutasi: %w", err)
	}
	if m.TunggakanAkhir, err = decimal.NewFromString(tunggakanStr); err != nil {
		return m, fmt.Errorf("tunggakan_akhir mutasi: %w", err)
	}
	return m, nil
}

const kolomMutasiLengkap = `id, nasabah_id, tipe, nominal, saldo_akhir, tunggakan_akhir,
	COALESCE(periode, ''), COALESCE(metode, ''), COALESCE(ref_type, ''), ref_id,
	COALESCE(keterangan, ''), created_at`

// Insert menyimpan satu baris mutasi saldo di dalam transaksi.
func (r *MutasiRepo) Insert(ctx context.Context, db DBTX, m model.MutasiSaldo) (int64, error) {
	var refID any
	if m.RefID != nil {
		refID = *m.RefID
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO mutasi_saldo
		   (nasabah_id, tipe, nominal, saldo_akhir, tunggakan_akhir,
		    periode, metode, ref_type, ref_id, keterangan, created_at)
		 VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), NULLIF(?, ''), NULLIF(?, ''), ?, NULLIF(?, ''), ?)`,
		m.NasabahID,
		m.Tipe,
		m.Nominal.StringFixed(2),
		m.SaldoAkhir.StringFixed(2),
		m.TunggakanAkhir.StringFixed(2),
		m.Periode,
		m.Metode,
		m.RefType,
		refID,
		m.Keterangan,
		m.CreatedAt.UTC(),
	)
	if adalahDuplikat(err, "uq_mutasi_iuran") {
		return 0, ErrIuranSudahAda
	}
	if err != nil {
		return 0, fmt.Errorf("insert mutasi saldo: %w", err)
	}
	return res.LastInsertId()
}

// UpdateSaldoNasabah memperbarui saldo dan tunggakan nasabah setelah lock FOR UPDATE.
func (r *MutasiRepo) UpdateSaldoNasabah(ctx context.Context, db DBTX, nasabahID int64, saldo, tunggakan decimal.Decimal) error {
	res, err := db.ExecContext(ctx,
		`UPDATE nasabah SET saldo = ?, tunggakan = ? WHERE id = ? AND deleted_at IS NULL`,
		saldo.StringFixed(2), tunggakan.StringFixed(2), nasabahID,
	)
	if err != nil {
		return fmt.Errorf("update saldo nasabah %d: %w", nasabahID, err)
	}
	return pastikanAdaBaris(res)
}

// SudahIuran memeriksa apakah nasabah sudah punya mutasi iuran pada periode YYYY-MM.
func (r *MutasiRepo) SudahIuran(ctx context.Context, db DBTX, nasabahID int64, periode string) (bool, error) {
	var ada bool
	err := db.QueryRowContext(ctx,
		`SELECT EXISTS(
		   SELECT 1 FROM mutasi_saldo
		   WHERE nasabah_id = ? AND periode = ? AND tipe = ?
		 )`,
		nasabahID, periode, model.MutasiIuranBulanan,
	).Scan(&ada)
	if err != nil {
		return false, fmt.Errorf("cek iuran nasabah %d periode %s: %w", nasabahID, periode, err)
	}
	return ada, nil
}

// DaftarNasabahAktifIDs mengambil ID seluruh nasabah aktif (tidak soft-deleted) urut id ASC.
func (r *MutasiRepo) DaftarNasabahAktifIDs(ctx context.Context, db DBTX) ([]int64, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT id FROM nasabah WHERE deleted_at IS NULL AND is_active = 1 ORDER BY id ASC`)
	if err != nil {
		return nil, fmt.Errorf("daftar nasabah aktif id: %w", err)
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scan id nasabah aktif: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// DaftarByNasabah mengambil riwayat mutasi saldo milik satu nasabah dengan filter dan pagination.
func (r *MutasiRepo) DaftarByNasabah(ctx context.Context, nasabahID int64, f model.FilterMutasi, loc *time.Location) ([]model.MutasiSaldo, int, error) {
	if loc == nil {
		loc = time.UTC
	}
	kondisi := []string{"nasabah_id = ?"}
	args := []any{nasabahID}

	if f.Bulan != "" {
		awal, err := time.ParseInLocation("2006-01", f.Bulan, loc)
		if err == nil {
			akhir := awal.AddDate(0, 1, 0)
			kondisi = append(kondisi, "created_at >= ? AND created_at < ?")
			args = append(args, awal.UTC(), akhir.UTC())
		}
	}
	if f.Tipe != "" {
		kondisi = append(kondisi, "tipe = ?")
		args = append(args, f.Tipe)
	}

	where := " WHERE " + strings.Join(kondisi, " AND ")

	var total int
	if err := r.DB.QueryRowContext(ctx, "SELECT COUNT(*) FROM mutasi_saldo"+where, args...).Scan(&total); err != nil {
		return nil, 0, fmt.Errorf("hitung mutasi nasabah %d: %w", nasabahID, err)
	}

	offset := (f.Page - 1) * f.Limit
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomMutasiLengkap+" FROM mutasi_saldo"+where+
			" ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?",
		append(args, f.Limit, offset)...,
	)
	if err != nil {
		return nil, 0, fmt.Errorf("daftar mutasi nasabah %d: %w", nasabahID, err)
	}
	defer rows.Close()

	var hasil []model.MutasiSaldo
	for rows.Next() {
		m, err := scanMutasiSaldo(rows)
		if err != nil {
			return nil, 0, fmt.Errorf("scan mutasi: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, total, rows.Err()
}

// ListByRef mengambil mutasi saldo terkait referensi transaksi tertentu (misal setoran).
func (r *MutasiRepo) ListByRef(ctx context.Context, db DBTX, refType string, refID int64) ([]model.MutasiSaldo, error) {
	rows, err := db.QueryContext(ctx,
		"SELECT "+kolomMutasiLengkap+" FROM mutasi_saldo WHERE ref_type = ? AND ref_id = ? ORDER BY id ASC",
		refType, refID,
	)
	if err != nil {
		return nil, fmt.Errorf("mutasi ref %s/%d: %w", refType, refID, err)
	}
	defer rows.Close()

	var hasil []model.MutasiSaldo
	for rows.Next() {
		m, err := scanMutasiSaldo(rows)
		if err != nil {
			return nil, fmt.Errorf("scan mutasi ref: %w", err)
		}
		hasil = append(hasil, m)
	}
	return hasil, rows.Err()
}

// TotalBeratNasabah menghitung total berat sampah (kg) yang pernah disetorkan nasabah.
func (r *MutasiRepo) TotalBeratNasabah(ctx context.Context, nasabahID int64) (decimal.Decimal, error) {
	var totalStr string
	err := r.DB.QueryRowContext(ctx,
		`SELECT COALESCE(SUM(sd.berat_kg), 0)
		 FROM setoran_detail sd
		 JOIN setoran s ON s.id = sd.setoran_id
		 WHERE s.nasabah_id = ?`,
		nasabahID,
	).Scan(&totalStr)
	if err != nil {
		return decimal.Zero, fmt.Errorf("total berat nasabah %d: %w", nasabahID, err)
	}
	total, err := decimal.NewFromString(totalStr)
	if err != nil {
		return decimal.Zero, fmt.Errorf("parse total berat: %w", err)
	}
	return total, nil
}

// SetoranNasabahRentang mengambil berat per baris detail setoran dalam rentang waktu UTC.
func (r *MutasiRepo) SetoranNasabahRentang(ctx context.Context, nasabahID int64, mulaiUTC, selesaiUTC time.Time) ([]SetoranBeratTanggal, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT s.tanggal, sd.berat_kg
		 FROM setoran s
		 JOIN setoran_detail sd ON sd.setoran_id = s.id
		 WHERE s.nasabah_id = ? AND s.tanggal >= ? AND s.tanggal < ?
		 ORDER BY s.tanggal ASC`,
		nasabahID, mulaiUTC.UTC(), selesaiUTC.UTC(),
	)
	if err != nil {
		return nil, fmt.Errorf("setoran nasabah rentang: %w", err)
	}
	defer rows.Close()

	var out []SetoranBeratTanggal
	for rows.Next() {
		var tgl time.Time
		var beratStr string
		if err := rows.Scan(&tgl, &beratStr); err != nil {
			return nil, fmt.Errorf("scan berat setoran: %w", err)
		}
		berat, err := decimal.NewFromString(beratStr)
		if err != nil {
			return nil, fmt.Errorf("parse berat setoran: %w", err)
		}
		out = append(out, SetoranBeratTanggal{Tanggal: tgl, BeratKg: berat})
	}
	return out, rows.Err()
}

// AktivitasTerakhirNasabah mengambil `limit` setoran terakhir milik nasabah beserta ringkasan jenisnya.
func (r *MutasiRepo) AktivitasTerakhirNasabah(ctx context.Context, nasabahID int64, limit int) ([]model.AktivitasSetoran, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT s.id, s.no_setoran, s.tanggal,
		        COALESCE(GROUP_CONCAT(j.nama ORDER BY sd.id SEPARATOR ', '), ''),
		        COALESCE(SUM(sd.berat_kg), 0),
		        s.total_nilai, s.potongan_tunggakan, s.saldo_masuk
		 FROM setoran s
		 LEFT JOIN setoran_detail sd ON sd.setoran_id = s.id
		 LEFT JOIN jenis_sampah j ON j.id = sd.jenis_sampah_id
		 WHERE s.nasabah_id = ?
		 GROUP BY s.id, s.no_setoran, s.tanggal, s.total_nilai, s.potongan_tunggakan, s.saldo_masuk
		 ORDER BY s.tanggal DESC, s.id DESC
		 LIMIT ?`,
		nasabahID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("aktivitas nasabah %d: %w", nasabahID, err)
	}
	defer rows.Close()

	var hasil []model.AktivitasSetoran
	for rows.Next() {
		var a model.AktivitasSetoran
		var beratStr, totalStr, potongStr, masukStr string
		if err := rows.Scan(&a.ID, &a.NoSetoran, &a.Tanggal, &a.RingkasJenis,
			&beratStr, &totalStr, &potongStr, &masukStr); err != nil {
			return nil, fmt.Errorf("scan aktivitas nasabah: %w", err)
		}
		for _, f := range []struct {
			dst *decimal.Decimal
			src string
		}{
			{&a.TotalBeratKg, beratStr},
			{&a.TotalNilai, totalStr},
			{&a.PotonganTunggakan, potongStr},
			{&a.SaldoMasuk, masukStr},
		} {
			if *f.dst, err = decimal.NewFromString(f.src); err != nil {
				return nil, fmt.Errorf("parse angka aktivitas: %w", err)
			}
		}
		hasil = append(hasil, a)
	}
	return hasil, rows.Err()
}
