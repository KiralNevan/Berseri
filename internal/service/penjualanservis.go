package service

import (
	"context"
	"fmt"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

type PenjualanService struct {
	Tx    TxRunner
	DB    repository.DBTX
	Store GudangStore
	Now   func() time.Time
}

func (s *PenjualanService) Catat(ctx context.Context, in model.PenjualanInput, adminID int64) (model.Penjualan, error) {
	var out model.Penjualan

	err := s.Tx(ctx, func(db repository.DBTX) error {
		ids := make([]int64, 0, len(in.Baris))
		for _, b := range in.Baris {
			ids = append(ids, b.JenisID)
		}
		rows, err := s.Store.LockStok(ctx, db, idUnikUrut(ids))
		if err != nil {
			return err
		}

		hit, err := HitungPenjualan(in, petaStok(rows))
		if err != nil {
			return err
		}

		hari := in.Tanggal.In(lokasiWIBGudang()).Format("20060102")
		urut, err := s.Store.NomorBerikutnya(ctx, db, "faktur: "+hari)
		if err != nil {
			return err
		}

		p := model.Penjualan{
			NoFaktur:   FormatNomorFaktur(in.Tanggal, urut),
			Pengepul:   in.NamaPengepul,
			TotalNilai: hit.TotalNilai,
			TotalHPP:   hit.TotalHPP,
			TotalLaba:  hit.TotalLaba,
			Tanggal:    in.Tanggal,
			CreatedBy:  &adminID,
		}
		id, err := s.Store.InsertPenjualan(ctx, db, p)
		if err != nil {
			return err
		}
		p.ID = id
		for _, b := range hit.Baris {
			d := model.PenjualanDetail{
				PenjualanID: id, JenisID: b.JenisID, BeratKg: b.BeratKg,
				HargaJualKg: b.HargaJualKg, Subtotal: b.Subtotal,
				HargaBeliRata2: b.HargaBeliRata2, HPP: b.HPP, Laba: b.Laba,
			}
			if err := s.Store.InsertPenjualanDetail(ctx, db, d); err != nil {
				return err
			}
			p.Detail = append(p.Detail, d)
		}

		for _, b := range hit.Baris {
			if err := s.Store.SetStok(ctx, db, b.JenisID, b.StokBaruKg, b.NilaiStokBaru); err != nil {
				return err
			}
		}
		out = p
		return nil
	})
	if err != nil {
		if _, ok := PesanGudang(err); ok {
			return model.Penjualan{}, err
		}
		return model.Penjualan{}, fmt.Errorf("catat penjualan: %w", err)
	}
	return out, nil
}

func (s *PenjualanService) Detail(ctx context.Context, id int64) (model.Penjualan, error) {
	return s.Store.GetPenjualan(ctx, s.DB, id)
}

func (s *PenjualanService) Daftar(ctx context.Context, halaman int) ([]model.Penjualan, model.Paging, error) {
	total, err := s.Store.CountPenjualan(ctx, s.DB)
	if err != nil {
		return nil, model.Paging{}, err
	}
	offset, paging := hitungPaging(halaman, total)
	list, err := s.Store.ListPenjualan(ctx, s.DB, ukuranHalaman, offset)
	if err != nil {
		return nil, model.Paging{}, err
	}
	return list, paging, nil
}
