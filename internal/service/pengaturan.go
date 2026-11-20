package service

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

const (
	keyIuranNominal = "iuran_nominal"
	keyMinSaldo     = "min_saldo"
	keyMinSetoranKg = "min_setoran_kg"
	keyNamaBank     = "nama_bank_sampah"
	keyAlamatBank   = "alamat_bank_sampah"
)

type PengaturanService struct {
	DB   *sql.DB
	Repo *repository.PengaturanRepo
}

func NewPengaturanService(db *sql.DB, repo *repository.PengaturanRepo) *PengaturanService {
	return &PengaturanService{DB: db, Repo: repo}
}

func (s *PengaturanService) Ambil(ctx context.Context) (model.Pengaturan, error) {
	nilai, err := s.Repo.AmbilSemua(ctx)
	if err != nil {
		return model.Pengaturan{}, err
	}
	return pengaturanDariMap(nilai)
}

func (s *PengaturanService) Simpan(ctx context.Context, in model.PengaturanInput) (model.Pengaturan, error) {
	p, err := validasiPengaturan(in)
	if err != nil {
		return model.Pengaturan{}, err
	}

	baru := map[string]string{
		keyIuranNominal: p.IuranNominal.String(),
		keyMinSaldo:     p.MinSaldo.String(),
		keyMinSetoranKg: p.MinSetoranKg.String(),
	}
	err = repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		return s.Repo.SimpanBanyak(ctx, tx, baru)
	})
	if err != nil {
		return model.Pengaturan{}, fmt.Errorf("simpan pengaturan: %w", err)
	}
	return p, nil
}

func pengaturanDariMap(nilai map[string]string) (model.Pengaturan, error) {
	var p model.Pengaturan
	var err error

	if p.IuranNominal, err = decimalPengaturan(nilai[keyIuranNominal]); err != nil {
		return p, fmt.Errorf("%s: %w", keyIuranNominal, err)
	}
	if p.MinSaldo, err = decimalPengaturan(nilai[keyMinSaldo]); err != nil {
		return p, fmt.Errorf("%s: %w", keyMinSaldo, err)
	}
	if p.MinSetoranKg, err = decimalPengaturan(nilai[keyMinSetoranKg]); err != nil {
		return p, fmt.Errorf("%s: %w", keyMinSetoranKg, err)
	}
	p.NamaBankSampah = nilai[keyNamaBank]
	p.AlamatBankSampah = nilai[keyAlamatBank]
	return p, nil
}

func decimalPengaturan(s string) (decimal.Decimal, error) {
	s = strings.TrimSpace(s)
	if s == "" {
		return decimal.Zero, nil
	}
	return decimal.NewFromString(s)
}

func validasiPengaturan(in model.PengaturanInput) (model.Pengaturan, error) {
	var p model.Pengaturan
	aturan := []struct {
		field string
		label string
		nilai string
		dst   *decimal.Decimal
	}{
		{keyIuranNominal, "Nominal iuran", in.IuranNominal, &p.IuranNominal},
		{keyMinSaldo, "Saldo minimum", in.MinSaldo, &p.MinSaldo},
		{keyMinSetoranKg, "Minimum setoran", in.MinSetoranKg, &p.MinSetoranKg},
	}

	for _, a := range aturan {
		d, err := parseNilaiPengaturan(a.field, a.label, a.nilai)
		if err != nil {
			return model.Pengaturan{}, err
		}
		*a.dst = d
	}
	return p, nil
}

func parseNilaiPengaturan(field, label, nilai string) (decimal.Decimal, error) {
	nilai = strings.TrimSpace(nilai)
	if nilai == "" {
		return decimal.Zero, &ValidasiError{Field: field, Pesan: label + " wajib diisi."}
	}
	d, err := decimal.NewFromString(nilai)
	if err != nil {
		return decimal.Zero, &ValidasiError{Field: field, Pesan: label + " harus berupa angka."}
	}
	if d.IsNegative() {
		return decimal.Zero, &ValidasiError{Field: field, Pesan: label + " tidak boleh negatif."}
	}
	if !d.Equal(d.Round(2)) {
		return decimal.Zero, &ValidasiError{Field: field, Pesan: label + " maksimal 2 angka desimal."}
	}
	return d, nil
}
