package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

type GudangRepo struct{}

func desimal(s string) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, fmt.Errorf("baca angka %q: %w", s, err)
	}
	return d, nil
}

func uang(d decimal.Decimal) string { return d.StringFixed(2) }

func sebagaiAny(p *int64) any {
	if p == nil {
		return nil
	}
	return *p
}

func placeholders(n int) string {
	return strings.TrimSuffix(strings.Repeat("?,", n), ",")
}

// ---------------------------------------------------------------- stok

const kolomStok = `id, kode, nama, kategori, harga_jual, stok_kg, nilai_stok`

func scanStok(rows *sql.Rows) (model.StokGudang, error) {
	var s model.StokGudang
	var hj, st, nv string
	if err := rows.Scan(&s.ID, &s.Kode, &s.Nama, &s.Kategori, &hj, &st, &nv); err != nil {
		return s, err
	}
	var err error
	if s.HargaJual, err = desimal(hj); err != nil {
		return s, err
	}
	if s.StokKg, err = desimal(st); err != nil {
		return s, err
	}
	if s.NilaiStok, err = desimal(nv); err != nil {
		return s, err
	}
	return s, nil
}

func (GudangRepo) LockStok(ctx context.Context, db DBTX, ids []int64) ([]model.StokGudang, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	uniq := append([]int64(nil), ids...)
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })
	args := make([]any, 0, len(uniq))
	for i, id := range uniq {
		if i > 0 && id == uniq[i-1] {
			continue
		}
		args = append(args, id)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT `+kolomStok+` FROM jenis_sampah
		 WHERE id IN (`+placeholders(len(args))+`) AND deleted_at IS NULL
		 ORDER BY id ASC
		 FOR UPDATE`, args...)
	if err != nil {
		return nil, fmt.Errorf("kunci stok: %w", err)
	}
	defer rows.Close()

	var out []model.StokGudang
	for rows.Next() {
		s, err := scanStok(rows)
		if err != nil {
			return nil, fmt.Errorf("baca stok: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (GudangRepo) ListStok(ctx context.Context, db DBTX, q, kategori string) ([]model.StokGudang, error) {
	query := `SELECT ` + kolomStok + ` FROM jenis_sampah WHERE deleted_at IS NULL`
	var args []any
	if q = strings.TrimSpace(q); q != "" {
		query += ` AND (kode LIKE ? OR nama LIKE ?)`
		like := "%" + escapeLike(q) + "%"
		args = append(args, like, like)
	}
	if kategori != "" {
		query += ` AND kategori = ?`
		args = append(args, kategori)
	}
	query += ` ORDER BY nama ASC`

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("daftar stok: %w", err)
	}
	defer rows.Close()

	var out []model.StokGudang
	for rows.Next() {
		s, err := scanStok(rows)
		if err != nil {
			return nil, fmt.Errorf("baca stok: %w", err)
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func (GudangRepo) SetStok(ctx context.Context, db DBTX, id int64, stokKg, nilaiStok decimal.Decimal) error {
	_, err := db.ExecContext(ctx,
		`UPDATE jenis_sampah SET stok_kg = ?, nilai_stok = ? WHERE id = ?`,
		uang(stokKg), uang(nilaiStok), id)
	if err != nil {
		return fmt.Errorf("ubah stok: %w", err)
	}
	return nil
}

func (GudangRepo) NomorBerikutnya(ctx context.Context, db DBTX, nama string) (int64, error) {
	if _, err := db.ExecContext(ctx,
		`INSERT IGNORE INTO counters (name, value) VALUES (?, 0)`, nama); err != nil {
		return 0, fmt.Errorf("siapkan counter: %w", err)
	}
	var nilai int64
	if err := db.QueryRowContext(ctx,
		`SELECT value FROM counters WHERE name = ? FOR UPDATE`, nama).Scan(&nilai); err != nil {
		return 0, fmt.Errorf("kunci counter: %w", err)
	}
	nilai++
	if _, err := db.ExecContext(ctx,
		`UPDATE counters SET value = ? WHERE name = ?`, nilai, nama); err != nil {
		return 0, fmt.Errorf("naikkan counter: %w", err)
	}
	return nilai, nil
}

// ---------------------------------------------------------------- pemilahan

func (GudangRepo) InsertPemilahan(ctx context.Context, db DBTX, p model.Pemilahan) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO pemilahan
		   (jenis_sampah_campur_id, berat_campur_kg, berat_residu_kg, nilai_campur,
		    keterangan, tanggal, created_by)
		 VALUES (?, ?, ?, ?, NULLIF(?, ''), ?, ?)`,
		p.JenisCampurID, uang(p.BeratCampurKg), uang(p.BeratResiduKg), uang(p.NilaiCampur),
		p.Keterangan, p.Tanggal.UTC(), sebagaiAny(p.CreatedBy))
	if err != nil {
		return 0, fmt.Errorf("simpan pemilahan: %w", err)
	}
	return res.LastInsertId()
}

func (GudangRepo) InsertPemilahanDetail(ctx context.Context, db DBTX, d model.PemilahanDetail) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO pemilahan_detail (pemilahan_id, jenis_sampah_id, berat_kg, nilai_alokasi)
		 VALUES (?, ?, ?, ?)`,
		d.PemilahanID, d.JenisID, uang(d.BeratKg), uang(d.NilaiAlokasi))
	if err != nil {
		return fmt.Errorf("simpan detail pemilahan: %w", err)
	}
	return nil
}

func (GudangRepo) CountPemilahan(ctx context.Context, db DBTX) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM pemilahan`).Scan(&n); err != nil {
		return 0, fmt.Errorf("hitung pemilahan: %w", err)
	}
	return n, nil
}

// ListPemilahan mengambil riwayat (terbaru dulu) lengkap dengan detailnya.
func (GudangRepo) ListPemilahan(ctx context.Context, db DBTX, limit, offset int) ([]model.Pemilahan, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT p.id, p.jenis_sampah_campur_id, j.kode, j.nama,
		        p.berat_campur_kg, p.berat_residu_kg, p.nilai_campur,
		        COALESCE(p.keterangan, ''), p.tanggal
		 FROM pemilahan p
		 JOIN jenis_sampah j ON j.id = p.jenis_sampah_campur_id
		 ORDER BY p.tanggal DESC, p.id DESC
		 LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("daftar pemilahan: %w", err)
	}
	defer rows.Close()

	var out []model.Pemilahan
	index := map[int64]int{}
	var ids []any
	for rows.Next() {
		var p model.Pemilahan
		var bc, br, nc string
		var tgl time.Time
		if err := rows.Scan(&p.ID, &p.JenisCampurID, &p.JenisCampurKode, &p.JenisCampurNama,
			&bc, &br, &nc, &p.Keterangan, &tgl); err != nil {
			return nil, fmt.Errorf("baca pemilahan: %w", err)
		}
		if p.BeratCampurKg, err = desimal(bc); err != nil {
			return nil, err
		}
		if p.BeratResiduKg, err = desimal(br); err != nil {
			return nil, err
		}
		if p.NilaiCampur, err = desimal(nc); err != nil {
			return nil, err
		}
		p.Tanggal = tgl
		index[p.ID] = len(out)
		ids = append(ids, p.ID)
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(ids) == 0 {
		return out, nil
	}

	det, err := db.QueryContext(ctx,
		`SELECT d.id, d.pemilahan_id, d.jenis_sampah_id, j.kode, j.nama,
		        d.berat_kg, d.nilai_alokasi
		 FROM pemilahan_detail d
		 JOIN jenis_sampah j ON j.id = d.jenis_sampah_id
		 WHERE d.pemilahan_id IN (`+placeholders(len(ids))+`)
		 ORDER BY d.id ASC`, ids...)
	if err != nil {
		return nil, fmt.Errorf("detail pemilahan: %w", err)
	}
	defer det.Close()
	for det.Next() {
		var d model.PemilahanDetail
		var bk, na string
		if err := det.Scan(&d.ID, &d.PemilahanID, &d.JenisID, &d.JenisKode, &d.JenisNama, &bk, &na); err != nil {
			return nil, fmt.Errorf("baca detail pemilahan: %w", err)
		}
		if d.BeratKg, err = desimal(bk); err != nil {
			return nil, err
		}
		if d.NilaiAlokasi, err = desimal(na); err != nil {
			return nil, err
		}
		i := index[d.PemilahanID]
		out[i].Detail = append(out[i].Detail, d)
	}
	return out, det.Err()
}

// ---------------------------------------------------------------- penjualan

func (GudangRepo) InsertPenjualan(ctx context.Context, db DBTX, p model.Penjualan) (int64, error) {
	res, err := db.ExecContext(ctx,
		`INSERT INTO penjualan_pengepul
		   (no_faktur, pengepul, total_nilai, total_hpp, total_laba, tanggal, created_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		p.NoFaktur, p.Pengepul, uang(p.TotalNilai), uang(p.TotalHPP), uang(p.TotalLaba),
		p.Tanggal.UTC(), sebagaiAny(p.CreatedBy))
	if err != nil {
		return 0, fmt.Errorf("simpan penjualan: %w", err)
	}
	return res.LastInsertId()
}

func (GudangRepo) InsertPenjualanDetail(ctx context.Context, db DBTX, d model.PenjualanDetail) error {
	_, err := db.ExecContext(ctx,
		`INSERT INTO penjualan_detail
		   (penjualan_id, jenis_sampah_id, berat_kg, harga_jual_kg, subtotal,
		    harga_beli_rata2, hpp, laba)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		d.PenjualanID, d.JenisID, uang(d.BeratKg), uang(d.HargaJualKg), uang(d.Subtotal),
		uang(d.HargaBeliRata2), uang(d.HPP), uang(d.Laba))
	if err != nil {
		return fmt.Errorf("simpan detail penjualan: %w", err)
	}
	return nil
}

func (GudangRepo) CountPenjualan(ctx context.Context, db DBTX) (int, error) {
	var n int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM penjualan_pengepul`).Scan(&n); err != nil {
		return 0, fmt.Errorf("hitung penjualan: %w", err)
	}
	return n, nil
}

func scanPenjualan(row interface{ Scan(...any) error }) (model.Penjualan, error) {
	var p model.Penjualan
	var tn, th, tl string
	var tgl time.Time
	if err := row.Scan(&p.ID, &p.NoFaktur, &p.Pengepul, &tn, &th, &tl, &tgl); err != nil {
		return p, err
	}
	var err error
	if p.TotalNilai, err = desimal(tn); err != nil {
		return p, err
	}
	if p.TotalHPP, err = desimal(th); err != nil {
		return p, err
	}
	if p.TotalLaba, err = desimal(tl); err != nil {
		return p, err
	}
	p.Tanggal = tgl
	return p, nil
}

const kolomPenjualan = `id, no_faktur, pengepul, total_nilai, total_hpp, total_laba, tanggal`

// ListPenjualan mengambil riwayat faktur (terbaru dulu), tanpa detail.
func (GudangRepo) ListPenjualan(ctx context.Context, db DBTX, limit, offset int) ([]model.Penjualan, error) {
	rows, err := db.QueryContext(ctx,
		`SELECT `+kolomPenjualan+` FROM penjualan_pengepul
		 ORDER BY tanggal DESC, id DESC LIMIT ? OFFSET ?`, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("daftar penjualan: %w", err)
	}
	defer rows.Close()

	var out []model.Penjualan
	for rows.Next() {
		p, err := scanPenjualan(rows)
		if err != nil {
			return nil, fmt.Errorf("baca penjualan: %w", err)
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// GetPenjualan mengambil satu faktur lengkap dengan detail SNAPSHOT-nya.
// Mengembalikan model.ErrNotFound bila tidak ada.
func (GudangRepo) GetPenjualan(ctx context.Context, db DBTX, id int64) (model.Penjualan, error) {
	p, err := scanPenjualan(db.QueryRowContext(ctx,
		`SELECT `+kolomPenjualan+` FROM penjualan_pengepul WHERE id = ?`, id))
	if errors.Is(err, sql.ErrNoRows) {
		return p, model.ErrNotFound
	}
	if err != nil {
		return p, fmt.Errorf("baca penjualan: %w", err)
	}

	rows, err := db.QueryContext(ctx,
		`SELECT d.id, d.penjualan_id, d.jenis_sampah_id, j.kode, j.nama,
		        d.berat_kg, d.harga_jual_kg, d.subtotal, d.harga_beli_rata2, d.hpp, d.laba
		 FROM penjualan_detail d
		 JOIN jenis_sampah j ON j.id = d.jenis_sampah_id
		 WHERE d.penjualan_id = ?
		 ORDER BY d.id ASC`, id)
	if err != nil {
		return p, fmt.Errorf("detail penjualan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var d model.PenjualanDetail
		var bk, hj, sb, hb, hp, lb string
		if err := rows.Scan(&d.ID, &d.PenjualanID, &d.JenisID, &d.JenisKode, &d.JenisNama,
			&bk, &hj, &sb, &hb, &hp, &lb); err != nil {
			return p, fmt.Errorf("baca detail penjualan: %w", err)
		}
		for _, f := range []struct {
			dst *decimal.Decimal
			src string
		}{{&d.BeratKg, bk}, {&d.HargaJualKg, hj}, {&d.Subtotal, sb},
			{&d.HargaBeliRata2, hb}, {&d.HPP, hp}, {&d.Laba, lb}} {
			if *f.dst, err = desimal(f.src); err != nil {
				return p, err
			}
		}
		p.Detail = append(p.Detail, d)
	}
	return p, rows.Err()
}
