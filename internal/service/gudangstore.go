package service

import (
	"context"
	"database/sql"
	"errors"
	"sort"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

type GudangStore interface {
	LockStok(ctx context.Context, db repository.DBTX, ids []int64) ([]model.StokGudang, error)
	ListStok(ctx context.Context, db repository.DBTX, q, kategori string) ([]model.StokGudang, error)
	SetStok(ctx context.Context, db repository.DBTX, id int64, stokKg, nilaiStok decimal.Decimal) error
	NomorBerikutnya(ctx context.Context, db repository.DBTX, nama string) (int64, error)

	InsertPemilahan(ctx context.Context, db repository.DBTX, p model.Pemilahan) (int64, error)
	InsertPemilahanDetail(ctx context.Context, db repository.DBTX, d model.PemilahanDetail) error
	CountPemilahan(ctx context.Context, db repository.DBTX) (int, error)
	ListPemilahan(ctx context.Context, db repository.DBTX, limit, offset int) ([]model.Pemilahan, error)

	InsertPenjualan(ctx context.Context, db repository.DBTX, p model.Penjualan) (int64, error)
	InsertPenjualanDetail(ctx context.Context, db repository.DBTX, d model.PenjualanDetail) error
	CountPenjualan(ctx context.Context, db repository.DBTX) (int, error)
	ListPenjualan(ctx context.Context, db repository.DBTX, limit, offset int) ([]model.Penjualan, error)
	GetPenjualan(ctx context.Context, db repository.DBTX, id int64) (model.Penjualan, error)
}

var _ GudangStore = repository.GudangRepo{}

type TxRunner func(ctx context.Context, fn func(db repository.DBTX) error) error

func TxDari(db *sql.DB) TxRunner {
	return func(ctx context.Context, fn func(db repository.DBTX) error) error {
		return repository.WithTx(ctx, db, func(tx *sql.Tx) error { return fn(tx) })
	}
}

const ukuranHalaman = 10

func hitungPaging(halaman, total int) (offset int, p model.Paging) {
	if halaman < 1 {
		halaman = 1
	}
	totalHal := (total + ukuranHalaman - 1) / ukuranHalaman
	if totalHal < 1 {
		totalHal = 1
	}
	if halaman > totalHal {
		halaman = totalHal
	}
	return (halaman - 1) * ukuranHalaman, model.Paging{Halaman: halaman, TotalHalaman: totalHal, Total: total}
}

func petaStok(rows []model.StokGudang) map[int64]StokJenis {
	m := make(map[int64]StokJenis, len(rows))
	for _, r := range rows {
		m[r.ID] = StokJenis{
			ID: r.ID, Kode: r.Kode, Nama: r.Nama, Kategori: r.Kategori,
			StokKg: r.StokKg, NilaiStok: r.NilaiStok, HargaJual: r.HargaJual,
		}
	}
	return m
}

func idUnikUrut(ids []int64) []int64 {
	seen := make(map[int64]bool, len(ids))
	out := make([]int64, 0, len(ids))
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// ---------------------------------------------------------------- error

func PesanGudang(err error) (string, bool) {
	if err == nil {
		return "", false
	}
	for _, e := range errAturanGudang {
		if errors.Is(err, e) {
			return err.Error(), true
		}
	}
	return "", false
}

var errAturanGudang = []error{
	ErrJenisGudangTidakDitemukan,
	ErrPemilahanBukanCampur, ErrPemilahanBeratTidakValid, ErrPemilahanStokKurang,
	ErrPemilahanResiduTidakValid, ErrPemilahanHasilKosong, ErrPemilahanHasilDuplikat,
	ErrPemilahanHasilCampur, ErrPemilahanBeratHasil, ErrPemilahanTotalLebih,
	ErrPenjualanPengepul, ErrPenjualanBarisKosong, ErrPenjualanDuplikat,
	ErrPenjualanBeratTidak, ErrPenjualanHargaNegatif, ErrPenjualanStokKurang,
}
