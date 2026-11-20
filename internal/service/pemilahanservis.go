package service

import (
	"context"
	"fmt"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

type PemilahanService struct {
	Tx    TxRunner
	DB    repository.DBTX // untuk membaca (riwayat)
	Store GudangStore
	Now   func() time.Time
}

func (s *PemilahanService) sekarang() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *PemilahanService) Catat(ctx context.Context, in model.PemilahanInput, adminID int64) (model.Pemilahan, error) {
	var out model.Pemilahan

	err := s.Tx(ctx, func(db repository.DBTX) error {
		ids := []int64{in.JenisCampurID}
		for _, h := range in.Hasil {
			ids = append(ids, h.JenisID)
		}
		rows, err := s.Store.LockStok(ctx, db, idUnikUrut(ids))
		if err != nil {
			return err
		}
		stok := petaStok(rows)

		hit, err := HitungPemilahan(in, stok)
		if err != nil {
			return err
		}

		p := model.Pemilahan{
			JenisCampurID: in.JenisCampurID,
			BeratCampurKg: in.BeratCampurKg,
			BeratResiduKg: in.BeratResiduKg,
			NilaiCampur:   hit.BiayaCampur,
			Keterangan:    in.Keterangan,
			Tanggal:       s.sekarang(),
			CreatedBy:     &adminID,
		}
		id, err := s.Store.InsertPemilahan(ctx, db, p)
		if err != nil {
			return err
		}
		p.ID = id
		for _, h := range hit.Hasil {
			d := model.PemilahanDetail{
				PemilahanID: id, JenisID: h.JenisID,
				BeratKg: h.BeratKg, NilaiAlokasi: h.NilaiAlokasi,
			}
			if err := s.Store.InsertPemilahanDetail(ctx, db, d); err != nil {
				return err
			}
			p.Detail = append(p.Detail, d)
		}

		if err := s.Store.SetStok(ctx, db, in.JenisCampurID, hit.StokCampurBaru, hit.NilaiCampurBaru); err != nil {
			return err
		}
		for _, h := range hit.Hasil {
			if err := s.Store.SetStok(ctx, db, h.JenisID, h.StokBaruKg, h.NilaiBaru); err != nil {
				return err
			}
		}
		out = p
		return nil
	})
	if err != nil {
		if _, ok := PesanGudang(err); ok {
			return model.Pemilahan{}, err
		}
		return model.Pemilahan{}, fmt.Errorf("catat pemilahan: %w", err)
	}
	return out, nil
}

func (s *PemilahanService) Daftar(ctx context.Context, halaman int) ([]model.Pemilahan, model.Paging, error) {
	total, err := s.Store.CountPemilahan(ctx, s.DB)
	if err != nil {
		return nil, model.Paging{}, err
	}
	offset, paging := hitungPaging(halaman, total)
	list, err := s.Store.ListPemilahan(ctx, s.DB, ukuranHalaman, offset)
	if err != nil {
		return nil, model.Paging{}, err
	}
	return list, paging, nil
}
