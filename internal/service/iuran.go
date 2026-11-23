package service

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

const defaultIuranNominal = 15000

// IuranStore menyediakan pembacaan & penulisan mutasi iuran bulanan.
type IuranStore interface {
	MutasiWriter
	SudahIuran(ctx context.Context, db repository.DBTX, nasabahID int64, periode string) (bool, error)
	DaftarNasabahAktifIDs(ctx context.Context, db repository.DBTX) ([]int64, error)
}

// IuranService menjalankan pemotongan iuran bulanan secara idempoten (T3.6, T3.10).
type IuranService struct {
	Tx         TxRunner
	DB         repository.DBTX
	Nasabah    NasabahLocker
	Iuran      IuranStore
	Pengaturan PengaturanFinder
	Now        func() time.Time
}

func (s *IuranService) sekarang() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *IuranService) nominalIuran(ctx context.Context) (decimal.Decimal, error) {
	bawaan := decimal.NewFromInt(defaultIuranNominal)
	if s.Pengaturan == nil {
		return bawaan, nil
	}
	p, err := s.Pengaturan.Ambil(ctx)
	if err != nil {
		return decimal.Zero, err
	}
	if p.IuranNominal.IsPositive() {
		return p.IuranNominal, nil
	}
	return bawaan, nil
}

func validPeriode(p string) bool {
	if len(p) != 7 || p[4] != '-' {
		return false
	}
	_, err := time.Parse("2006-01", p)
	return err == nil
}

// ProsesBulanan memproses iuran bulanan untuk seluruh nasabah aktif pada periode YYYY-MM.
// Operasi bersifat idempoten per (nasabah_id, periode): menjalankan ulang tidak memotong dua kali.
func (s *IuranService) ProsesBulanan(ctx context.Context, periode string, adminID *int64) (model.IuranRingkasan, error) {
	periode = strings.TrimSpace(periode)
	if !validPeriode(periode) {
		return model.IuranRingkasan{}, &ValidasiError{Field: "periode", Pesan: "Format periode harus YYYY-MM."}
	}

	nominal, err := s.nominalIuran(ctx)
	if err != nil {
		return model.IuranRingkasan{}, err
	}

	ids, err := s.Iuran.DaftarNasabahAktifIDs(ctx, s.DB)
	if err != nil {
		return model.IuranRingkasan{}, err
	}

	ring := model.IuranRingkasan{
		Periode:            periode,
		TotalDipotong:      decimal.Zero,
		TotalTunggakanBaru: decimal.Zero,
	}
	nowUTC := s.sekarang().UTC()

	for _, nasabahID := range ids {
		var sudah bool
		var skip bool
		var potong, tunggakanTambah decimal.Decimal

		err := s.Tx(ctx, func(db repository.DBTX) error {
			n, err := s.Nasabah.GetForUpdate(ctx, db, nasabahID)
			if err != nil {
				if errors.Is(err, model.ErrNotFound) {
					skip = true
					return nil
				}
				return err
			}
			if !n.Aktif {
				skip = true
				return nil
			}

			ada, err := s.Iuran.SudahIuran(ctx, db, n.ID, periode)
			if err != nil {
				return err
			}
			if ada {
				sudah = true
				return nil
			}

			potong = decimal.Min(n.Saldo, nominal)
			tunggakanTambah = nominal.Sub(potong)
			saldoBaru := n.Saldo.Sub(potong)
			tunggakanBaru := n.Tunggakan.Add(tunggakanTambah)

			m := model.MutasiSaldo{
				NasabahID:      n.ID,
				Tipe:           model.MutasiIuranBulanan,
				Nominal:        potong.Neg(),
				SaldoAkhir:     saldoBaru,
				TunggakanAkhir: tunggakanBaru,
				Periode:        periode,
				RefType:        "iuran",
				Keterangan:     "Iuran bulanan " + periode,
				CreatedAt:      nowUTC,
			}
			if _, err := s.Iuran.Insert(ctx, db, m); err != nil {
				if errors.Is(err, repository.ErrIuranSudahAda) {
					sudah = true
					return nil
				}
				return err
			}
			if err := s.Iuran.UpdateSaldoNasabah(ctx, db, n.ID, saldoBaru, tunggakanBaru); err != nil {
				return err
			}
			return nil
		})
		if err != nil {
			return model.IuranRingkasan{}, fmt.Errorf("proses iuran nasabah %d: %w", nasabahID, err)
		}
		if skip {
			continue
		}

		ring.TotalNasabah++
		if sudah {
			ring.SudahDiprosesSebelumnya++
			continue
		}
		if tunggakanTambah.IsZero() {
			ring.LunasPotongSaldo++
		} else {
			ring.MasukTunggakan++
		}
		ring.TotalDipotong = ring.TotalDipotong.Add(potong)
		ring.TotalTunggakanBaru = ring.TotalTunggakanBaru.Add(tunggakanTambah)
	}

	slog.InfoContext(ctx, "iuran bulanan diproses",
		"request_id", middleware.ReqID(ctx),
		"periode", ring.Periode,
		"total_nasabah", ring.TotalNasabah,
		"lunas_potong_saldo", ring.LunasPotongSaldo,
		"masuk_tunggakan", ring.MasukTunggakan,
		"sudah_diproses", ring.SudahDiprosesSebelumnya,
		"admin_id", adminID,
	)
	return ring, nil
}
