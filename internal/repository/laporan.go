package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

type LaporanRepo struct {
	DB *sql.DB
}

func NewLaporanRepo(db *sql.DB) *LaporanRepo {
	return &LaporanRepo{DB: db}
}

type RingkasanPenjualan struct {
	Pendapatan decimal.Decimal
	HPP        decimal.Decimal
	Laba       decimal.Decimal
}

type SetoranHarian struct {
	Tanggal time.Time
	Berat   decimal.Decimal
}

func (r *LaporanRepo) RingkasanPenjualan(ctx context.Context, mulai, selesai time.Time) (RingkasanPenjualan, error) {
	var out RingkasanPenjualan
	var pendapatan, hpp, laba string
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(total_nilai), 0),
		       COALESCE(SUM(total_hpp), 0),
		       COALESCE(SUM(total_laba), 0)
		FROM penjualan_pengepul
		WHERE tanggal >= ? AND tanggal < ?`, mulai, selesai,
	).Scan(&pendapatan, &hpp, &laba)
	if err != nil {
		return out, fmt.Errorf("ringkasan penjualan: %w", err)
	}

	if out.Pendapatan, err = decimalDariString(pendapatan); err != nil {
		return out, err
	}
	if out.HPP, err = decimalDariString(hpp); err != nil {
		return out, err
	}
	if out.Laba, err = decimalDariString(laba); err != nil {
		return out, err
	}
	return out, nil
}

func (r *LaporanRepo) RingkasanStok(ctx context.Context) (decimal.Decimal, decimal.Decimal, error) {
	var stok, nilai string
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(stok_kg), 0), COALESCE(SUM(nilai_stok), 0)
		FROM jenis_sampah
		WHERE is_active = 1 AND deleted_at IS NULL`).Scan(&stok, &nilai)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("ringkasan stok: %w", err)
	}

	totalStok, err := decimalDariString(stok)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	totalNilai, err := decimalDariString(nilai)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	return totalStok, totalNilai, nil
}

func (r *LaporanRepo) RingkasanSaldo(ctx context.Context) (decimal.Decimal, decimal.Decimal, error) {
	var saldo, tunggakan string
	err := r.DB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(saldo), 0), COALESCE(SUM(tunggakan), 0)
		FROM nasabah
		WHERE is_active = 1 AND deleted_at IS NULL`).Scan(&saldo, &tunggakan)
	if err != nil {
		return decimal.Zero, decimal.Zero, fmt.Errorf("ringkasan saldo: %w", err)
	}

	totalSaldo, err := decimalDariString(saldo)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	totalTunggakan, err := decimalDariString(tunggakan)
	if err != nil {
		return decimal.Zero, decimal.Zero, err
	}
	return totalSaldo, totalTunggakan, nil
}

func (r *LaporanRepo) SetoranDalamRentang(ctx context.Context, mulai, selesai time.Time) ([]SetoranHarian, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.tanggal, sd.berat_kg
		FROM setoran s
		JOIN setoran_detail sd ON sd.setoran_id = s.id
		WHERE s.tanggal >= ? AND s.tanggal < ?
		ORDER BY s.tanggal`, mulai, selesai)
	if err != nil {
		return nil, fmt.Errorf("setoran harian: %w", err)
	}
	defer rows.Close()

	var hasil []SetoranHarian
	for rows.Next() {
		var tanggal time.Time
		var berat string
		if err := rows.Scan(&tanggal, &berat); err != nil {
			return nil, fmt.Errorf("scan setoran harian: %w", err)
		}
		d, err := decimalDariString(berat)
		if err != nil {
			return nil, err
		}
		hasil = append(hasil, SetoranHarian{Tanggal: tanggal, Berat: d})
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi setoran harian: %w", err)
	}
	return hasil, nil
}

func (r *LaporanRepo) StokTeratas(ctx context.Context, limit int) ([]model.BarisStok, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT id, kode, nama, stok_kg
		FROM jenis_sampah
		WHERE is_active = 1 AND deleted_at IS NULL AND stok_kg > 0
		ORDER BY stok_kg DESC, id ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("stok teratas: %w", err)
	}
	defer rows.Close()

	var hasil []model.BarisStok
	for rows.Next() {
		var b model.BarisStok
		var stok string
		if err := rows.Scan(&b.ID, &b.Kode, &b.Nama, &stok); err != nil {
			return nil, fmt.Errorf("scan stok teratas: %w", err)
		}
		d, err := decimalDariString(stok)
		if err != nil {
			return nil, err
		}
		b.Stok = d
		hasil = append(hasil, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi stok teratas: %w", err)
	}
	return hasil, nil
}

func (r *LaporanRepo) SetoranTerbaru(ctx context.Context, limit int) ([]model.SetoranRingkas, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT s.id, s.no_setoran, s.tanggal, n.nama,
		       s.total_nilai, s.potongan_tunggakan, s.saldo_masuk
		FROM setoran s
		JOIN nasabah n ON n.id = s.nasabah_id
		ORDER BY s.tanggal DESC, s.id DESC
		LIMIT ?`, limit)
	if err != nil {
		return nil, fmt.Errorf("setoran terbaru: %w", err)
	}
	defer rows.Close()

	var hasil []model.SetoranRingkas
	for rows.Next() {
		var s model.SetoranRingkas
		var total, potongan, masuk string
		if err := rows.Scan(&s.ID, &s.NoSetoran, &s.Tanggal, &s.NamaNasabah, &total, &potongan, &masuk); err != nil {
			return nil, fmt.Errorf("scan setoran terbaru: %w", err)
		}
		var err error
		if s.TotalNilai, err = decimalDariString(total); err != nil {
			return nil, err
		}
		if s.PotonganTunggakan, err = decimalDariString(potongan); err != nil {
			return nil, err
		}
		if s.SaldoMasuk, err = decimalDariString(masuk); err != nil {
			return nil, err
		}
		hasil = append(hasil, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi setoran terbaru: %w", err)
	}
	return hasil, nil
}

func (r *LaporanRepo) LabaPerJenis(ctx context.Context, mulai, selesai time.Time) ([]model.LabaJenis, error) {
	rows, err := r.DB.QueryContext(ctx, `
		SELECT js.id, js.kode, js.nama,
		       SUM(pd.berat_kg), SUM(pd.subtotal), SUM(pd.hpp), SUM(pd.laba)
		FROM penjualan_detail pd
		JOIN penjualan_pengepul p ON p.id = pd.penjualan_id
		JOIN jenis_sampah js ON js.id = pd.jenis_sampah_id
		WHERE p.tanggal >= ? AND p.tanggal < ?
		GROUP BY js.id, js.kode, js.nama
		ORDER BY SUM(pd.laba) DESC, js.nama ASC`, mulai, selesai)
	if err != nil {
		return nil, fmt.Errorf("laba per jenis: %w", err)
	}
	defer rows.Close()

	var hasil []model.LabaJenis
	for rows.Next() {
		var b model.LabaJenis
		var berat, pendapatan, hpp, laba string
		if err := rows.Scan(&b.ID, &b.Kode, &b.Nama, &berat, &pendapatan, &hpp, &laba); err != nil {
			return nil, fmt.Errorf("scan laba per jenis: %w", err)
		}
		var err error
		if b.BeratJual, err = decimalDariString(berat); err != nil {
			return nil, err
		}
		if b.Pendapatan, err = decimalDariString(pendapatan); err != nil {
			return nil, err
		}
		if b.HPP, err = decimalDariString(hpp); err != nil {
			return nil, err
		}
		if b.Laba, err = decimalDariString(laba); err != nil {
			return nil, err
		}
		hasil = append(hasil, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterasi laba per jenis: %w", err)
	}
	return hasil, nil
}

func decimalDariString(s string) (decimal.Decimal, error) {
	d, err := decimal.NewFromString(strings.TrimSpace(s))
	if err != nil {
		return decimal.Zero, fmt.Errorf("nilai decimal tidak valid %q: %w", s, err)
	}
	return d, nil
}
