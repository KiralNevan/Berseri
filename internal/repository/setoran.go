package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// SetoranRepo berisi query SQL untuk transaksi setoran (`setoran` & `setoran_detail`).
type SetoranRepo struct {
	DB *sql.DB
}

// Insert menyimpan header setoran di dalam transaksi.
func (r *SetoranRepo) Insert(ctx context.Context, db DBTX, s model.Setoran) (int64, error) {
	var createdBy any
	if s.CreatedBy != nil {
		createdBy = *s.CreatedBy
	}
	res, err := db.ExecContext(ctx,
		`INSERT INTO setoran
		   (nasabah_id, no_setoran, total_nilai, potongan_tunggakan, saldo_masuk, catatan, tanggal, created_by)
		 VALUES (?, ?, ?, ?, ?, NULLIF(?, ''), ?, ?)`,
		s.NasabahID,
		s.NoSetoran,
		s.TotalNilai.StringFixed(2),
		s.PotonganTunggakan.StringFixed(2),
		s.SaldoMasuk.StringFixed(2),
		s.Catatan,
		s.Tanggal.UTC(),
		createdBy,
	)
	if err != nil {
		return 0, fmt.Errorf("simpan setoran: %w", err)
	}
	return res.LastInsertId()
}

// InsertDetail menyimpan satu baris snapshot item setoran di dalam transaksi.
func (r *SetoranRepo) InsertDetail(ctx context.Context, db DBTX, d model.SetoranDetail) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO setoran_detail (setoran_id, jenis_sampah_id, berat_kg, harga_per_kg, subtotal)
		 VALUES (?, ?, ?, ?, ?)`,
		d.SetoranID,
		d.JenisID,
		d.BeratKg.StringFixed(2),
		d.HargaPerKg.StringFixed(2),
		d.Subtotal.StringFixed(2),
	)
	if err != nil {
		return fmt.Errorf("simpan detail setoran: %w", err)
	}
	return nil
}

// TambahStok memperbarui stok_kg dan nilai_stok jenis sampah di dalam transaksi.
func (r *SetoranRepo) TambahStok(ctx context.Context, db DBTX, jenisID int64, stokKg, nilaiStok decimal.Decimal) error {
	res, err := db.ExecContext(ctx,
		`UPDATE jenis_sampah SET stok_kg = ?, nilai_stok = ? WHERE id = ? AND deleted_at IS NULL`,
		stokKg.StringFixed(2), nilaiStok.StringFixed(2), jenisID,
	)
	if err != nil {
		return fmt.Errorf("update stok jenis %d: %w", jenisID, err)
	}
	return pastikanAdaBaris(res)
}

// GetByID mengambil satu transaksi setoran lengkap dengan detail snapshot dan mutasi terkait.
func (r *SetoranRepo) GetByID(ctx context.Context, id int64) (model.Setoran, error) {
	var s model.Setoran
	var totalStr, potongStr, masukStr string
	var createdBy sql.NullInt64

	err := r.DB.QueryRowContext(ctx,
		`SELECT st.id, st.nasabah_id, n.no_induk, n.nama, st.no_setoran,
		        st.total_nilai, st.potongan_tunggakan, st.saldo_masuk,
		        COALESCE(st.catatan, ''), st.tanggal, st.created_by
		 FROM setoran st
		 JOIN nasabah n ON n.id = st.nasabah_id
		 WHERE st.id = ?`, id,
	).Scan(
		&s.ID, &s.NasabahID, &s.NasabahNoInduk, &s.NasabahNama, &s.NoSetoran,
		&totalStr, &potongStr, &masukStr, &s.Catatan, &s.Tanggal, &createdBy,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return s, model.ErrNotFound
	}
	if err != nil {
		return s, fmt.Errorf("cari setoran %d: %w", id, err)
	}
	if createdBy.Valid {
		v := createdBy.Int64
		s.CreatedBy = &v
	}
	for _, f := range []struct {
		dst *decimal.Decimal
		src string
	}{
		{&s.TotalNilai, totalStr},
		{&s.PotonganTunggakan, potongStr},
		{&s.SaldoMasuk, masukStr},
	} {
		if *f.dst, err = decimal.NewFromString(f.src); err != nil {
			return s, fmt.Errorf("parse angka setoran: %w", err)
		}
	}

	rows, err := r.DB.QueryContext(ctx,
		`SELECT d.id, d.setoran_id, d.jenis_sampah_id, j.kode, j.nama,
		        d.berat_kg, d.harga_per_kg, d.subtotal
		 FROM setoran_detail d
		 JOIN jenis_sampah j ON j.id = d.jenis_sampah_id
		 WHERE d.setoran_id = ?
		 ORDER BY d.id ASC`, id,
	)
	if err != nil {
		return s, fmt.Errorf("detail setoran %d: %w", id, err)
	}
	defer rows.Close()

	for rows.Next() {
		var d model.SetoranDetail
		var beratStr, hargaStr, subStr string
		if err := rows.Scan(&d.ID, &d.SetoranID, &d.JenisID, &d.JenisKode, &d.JenisNama,
			&beratStr, &hargaStr, &subStr); err != nil {
			return s, fmt.Errorf("scan detail setoran: %w", err)
		}
		for _, f := range []struct {
			dst *decimal.Decimal
			src string
		}{
			{&d.BeratKg, beratStr},
			{&d.HargaPerKg, hargaStr},
			{&d.Subtotal, subStr},
		} {
			if *f.dst, err = decimal.NewFromString(f.src); err != nil {
				return s, fmt.Errorf("parse detail setoran: %w", err)
			}
		}
		s.Detail = append(s.Detail, d)
	}
	if err := rows.Err(); err != nil {
		return s, fmt.Errorf("iterasi detail setoran: %w", err)
	}

	mutasiRepo := MutasiRepo{DB: r.DB}
	s.Mutasi, err = mutasiRepo.ListByRef(ctx, r.DB, model.MutasiSetoran, s.ID)
	if err != nil {
		return s, err
	}
	return s, nil
}

// DaftarTerbaru mengambil `limit` setoran terakhir untuk riwayat di halaman setoran admin.
func (r *SetoranRepo) DaftarTerbaru(ctx context.Context, limit int) ([]model.Setoran, error) {
	rows, err := r.DB.QueryContext(ctx,
		`SELECT st.id, st.nasabah_id, n.no_induk, n.nama, st.no_setoran,
		        st.total_nilai, st.potongan_tunggakan, st.saldo_masuk, st.tanggal
		 FROM setoran st
		 JOIN nasabah n ON n.id = st.nasabah_id
		 ORDER BY st.tanggal DESC, st.id DESC
		 LIMIT ?`, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("daftar setoran terbaru: %w", err)
	}
	defer rows.Close()

	var hasil []model.Setoran
	for rows.Next() {
		var s model.Setoran
		var totalStr, potongStr, masukStr string
		var tgl time.Time
		if err := rows.Scan(&s.ID, &s.NasabahID, &s.NasabahNoInduk, &s.NasabahNama,
			&s.NoSetoran, &totalStr, &potongStr, &masukStr, &tgl); err != nil {
			return nil, fmt.Errorf("scan setoran terbaru: %w", err)
		}
		s.Tanggal = tgl
		for _, f := range []struct {
			dst *decimal.Decimal
			src string
		}{
			{&s.TotalNilai, totalStr},
			{&s.PotonganTunggakan, potongStr},
			{&s.SaldoMasuk, masukStr},
		} {
			if *f.dst, err = decimal.NewFromString(f.src); err != nil {
				return nil, fmt.Errorf("parse angka setoran terbaru: %w", err)
			}
		}
		hasil = append(hasil, s)
	}
	return hasil, rows.Err()
}

// DaftarNasabahAktif mengambil seluruh nasabah aktif (tidak dihapus) urut nama ASC untuk dropdown form setoran.
func (r *SetoranRepo) DaftarNasabahAktif(ctx context.Context) ([]model.Nasabah, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomNasabah+" FROM nasabah WHERE deleted_at IS NULL AND is_active = 1 ORDER BY nama ASC, id ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("daftar nasabah aktif: %w", err)
	}
	defer rows.Close()

	var hasil []model.Nasabah
	for rows.Next() {
		n, err := scanNasabah(rows)
		if err != nil {
			return nil, fmt.Errorf("scan nasabah aktif: %w", err)
		}
		hasil = append(hasil, n)
	}
	return hasil, rows.Err()
}

// DaftarJenisAktif mengambil seluruh jenis sampah aktif (tidak dihapus) urut nama ASC untuk dropdown form setoran.
func (r *SetoranRepo) DaftarJenisAktif(ctx context.Context) ([]model.JenisSampah, error) {
	rows, err := r.DB.QueryContext(ctx,
		"SELECT "+kolomJenis+" FROM jenis_sampah WHERE deleted_at IS NULL AND is_active = 1 ORDER BY nama ASC, id ASC",
	)
	if err != nil {
		return nil, fmt.Errorf("daftar jenis aktif: %w", err)
	}
	defer rows.Close()

	var hasil []model.JenisSampah
	for rows.Next() {
		j, err := scanJenis(rows)
		if err != nil {
			return nil, fmt.Errorf("scan jenis aktif: %w", err)
		}
		hasil = append(hasil, j)
	}
	return hasil, rows.Err()
}
