package repository

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/KiralNevan/Berseri/internal/model"
)

func tambahJenisTest(t *testing.T, db *sql.DB, kode, kategori string) int64 {
	t.Helper()
	res, err := db.Exec(
		"INSERT INTO jenis_sampah (kode, nama, kategori, harga_beli, harga_jual, stok_kg, nilai_stok)"+
			" VALUES (?, ?, ?, 1300.00, 1800.00, 10.00, 13000.00)",
		kode, "Jenis "+kode, kategori)
	if err != nil {
		t.Fatalf("insert jenis: %v", err)
	}
	id, _ := res.LastInsertId()
	return id
}

func TestSampahGetManyForUpdateUrutIDNaik(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &SampahRepo{DB: db}
	ctx := context.Background()

	a := tambahJenisTest(t, db, "KRD", model.KategoriTerpilah)
	b := tambahJenisTest(t, db, "PET", model.KategoriTerpilah)
	c := tambahJenisTest(t, db, "PLC", model.KategoriCampur)

	err := WithTx(ctx, db, func(tx *sql.Tx) error {
		// Urutan acak + duplikat: hasil tetap a, b, c tanpa duplikat.
		hasil, err := repo.GetManyForUpdate(ctx, tx, []int64{c, a, b, a})
		if err != nil {
			return err
		}
		if len(hasil) != 3 {
			t.Fatalf("harapkan 3 jenis, dapat %d", len(hasil))
		}
		for i, harap := range []int64{a, b, c} {
			if hasil[i].ID != harap {
				t.Errorf("posisi %d: harapkan id %d, dapat %d", i, harap, hasil[i].ID)
			}
		}
		if hasil[0].Kode != "KRD" || hasil[0].HargaBeli.String() != "1300" || hasil[0].StokKg.String() != "10" {
			t.Errorf("data salah: %+v", hasil[0])
		}
		if !hasil[0].AvgCost().Equal(hasil[0].HargaBeli) {
			t.Errorf("AvgCost harapkan 1300, dapat %s", hasil[0].AvgCost())
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSampahGetManyForUpdateKasusKhusus(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &SampahRepo{DB: db}
	ctx := context.Background()

	a := tambahJenisTest(t, db, "KRD", model.KategoriTerpilah)
	dihapus := tambahJenisTest(t, db, "BSI", model.KategoriTerpilah)
	if _, err := db.Exec("UPDATE jenis_sampah SET deleted_at = NOW(), is_active = 0 WHERE id = ?", dihapus); err != nil {
		t.Fatal(err)
	}

	err := WithTx(ctx, db, func(tx *sql.Tx) error {
		kosong, err := repo.GetManyForUpdate(ctx, tx, nil)
		if err != nil || len(kosong) != 0 {
			t.Errorf("ids kosong: harapkan slice kosong tanpa error, dapat %v %v", kosong, err)
		}
		if _, err := repo.GetManyForUpdate(ctx, tx, []int64{a, 9999}); !errors.Is(err, model.ErrNotFound) {
			t.Errorf("id tidak ada: harapkan ErrNotFound, dapat %v", err)
		}
		if _, err := repo.GetManyForUpdate(ctx, tx, []int64{a, dihapus}); !errors.Is(err, model.ErrNotFound) {
			t.Errorf("jenis terhapus: harapkan ErrNotFound, dapat %v", err)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSampahCariByID(t *testing.T) {
	db := siapkanDBTest(t)
	repo := &SampahRepo{DB: db}
	id := tambahJenisTest(t, db, "PLC", model.KategoriCampur)

	j, err := repo.CariByID(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if j.Kode != "PLC" || j.LabelKategori() != "Campur" {
		t.Errorf("data salah: %+v", j)
	}
	if _, err := repo.CariByID(context.Background(), 9999); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("harapkan ErrNotFound, dapat %v", err)
	}
}
