package service

import (
	"context"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

type StokService struct {
	DB    repository.DBTX
	Store GudangStore
}

func (s *StokService) Daftar(ctx context.Context, q, kategori string) (model.StokHalaman, error) {
	if kategori != "terpilah" && kategori != "campur" {
		kategori = ""
	}
	rows, err := s.Store.ListStok(ctx, s.DB, q, kategori)
	if err != nil {
		return model.StokHalaman{}, err
	}
	h := model.StokHalaman{Baris: rows, JumlahJenis: len(rows), TotalKg: decimal.Zero, TotalNilai: decimal.Zero}
	for _, r := range rows {
		h.TotalKg = h.TotalKg.Add(r.StokKg)
		h.TotalNilai = h.TotalNilai.Add(r.NilaiStok)
	}
	return h, nil
}

func (s *StokService) Pilihan(ctx context.Context) (campur, terpilah []model.StokGudang, err error) {
	rows, err := s.Store.ListStok(ctx, s.DB, "", "")
	if err != nil {
		return nil, nil, err
	}
	for _, r := range rows {
		if r.Kategori == "campur" {
			campur = append(campur, r)
		} else {
			terpilah = append(terpilah, r)
		}
	}
	return campur, terpilah, nil
}
