package service

import (
	"errors"
	"fmt"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

var (
	ErrPenjualanPengepul     = errors.New("Nama pengepul wajib diisi (maksimal 100 karakter)")
	ErrPenjualanBarisKosong  = errors.New("Minimal satu jenis sampah harus dijual")
	ErrPenjualanDuplikat     = errors.New("Jenis sampah tidak boleh sama dalam satu penjualan")
	ErrPenjualanBeratTidak   = errors.New("Berat jual harus lebih dari 0")
	ErrPenjualanHargaNegatif = errors.New("Harga jual tidak boleh negatif")
	ErrPenjualanStokKurang   = errors.New("Stok tidak mencukupi")
)

// PenjualanBarisHitung adalah hasil hitung satu baris penjualan.
// HargaBeliRata2, HPP, dan Laba nantinya disimpan sebagai snapshot.
type PenjualanBarisHitung struct {
	JenisID        int64
	BeratKg        decimal.Decimal
	HargaJualKg    decimal.Decimal
	Subtotal       decimal.Decimal
	HargaBeliRata2 decimal.Decimal // nilai_stok / stok_kg (untuk tampilan/snapshot)
	HPP            decimal.Decimal
	Laba           decimal.Decimal
	StokBaruKg     decimal.Decimal
	NilaiStokBaru  decimal.Decimal
}

// PenjualanHitung adalah seluruh hasil hitung satu penjualan.
type PenjualanHitung struct {
	Baris      []PenjualanBarisHitung // urutan sama dengan input
	TotalNilai decimal.Decimal
	TotalHPP   decimal.Decimal
	TotalLaba  decimal.Decimal // selalu = jumlah Laba tiap baris
}

// Margin = total laba / total nilai x 100 (2 desimal). 0 jika total 0.
func (p PenjualanHitung) Margin() decimal.Decimal {
	if !p.TotalNilai.IsPositive() {
		return decimal.Zero
	}
	return p.TotalLaba.Mul(decimal.NewFromInt(100)).Div(p.TotalNilai).Round(2)
}

// HitungPenjualan memvalidasi BR-10 lalu menghitung subtotal, HPP, laba,
// dan stok baru tiap baris. Tidak menyentuh database.
func HitungPenjualan(in model.PenjualanInput, stok map[int64]StokJenis) (PenjualanHitung, error) {
	var out PenjualanHitung

	n := utf8.RuneCountInString(in.NamaPengepul)
	if n < 1 || n > 100 {
		return out, ErrPenjualanPengepul
	}
	if len(in.Baris) == 0 {
		return out, ErrPenjualanBarisKosong
	}

	sudah := make(map[int64]bool, len(in.Baris))
	out.Baris = make([]PenjualanBarisHitung, len(in.Baris))

	for i, b := range in.Baris {
		if sudah[b.JenisID] {
			return PenjualanHitung{}, ErrPenjualanDuplikat
		}
		sudah[b.JenisID] = true

		jenis, ok := stok[b.JenisID]
		if !ok {
			return PenjualanHitung{}, ErrJenisGudangTidakDitemukan
		}
		if !b.BeratKg.IsPositive() {
			return PenjualanHitung{}, ErrPenjualanBeratTidak
		}
		if b.BeratKg.GreaterThan(jenis.StokKg) {
			return PenjualanHitung{}, fmt.Errorf("%w untuk %s", ErrPenjualanStokKurang, jenis.Nama)
		}

		// Harga jual: pakai isian form; kalau kosong pakai harga master.
		harga := jenis.HargaJual
		if b.HargaJualKg.Valid {
			harga = b.HargaJualKg.Decimal
		}
		if harga.IsNegative() {
			return PenjualanHitung{}, ErrPenjualanHargaNegatif
		}

		subtotal := b.BeratKg.Mul(harga).Round(2)
		hpp := HitungHPP(jenis.NilaiStok, jenis.StokKg, b.BeratKg)
		laba := subtotal.Sub(hpp)

		out.Baris[i] = PenjualanBarisHitung{
			JenisID:        b.JenisID,
			BeratKg:        b.BeratKg,
			HargaJualKg:    harga,
			Subtotal:       subtotal,
			HargaBeliRata2: jenis.NilaiStok.Div(jenis.StokKg).Round(2),
			HPP:            hpp,
			Laba:           laba,
			StokBaruKg:     jenis.StokKg.Sub(b.BeratKg),
			NilaiStokBaru:  jenis.NilaiStok.Sub(hpp),
		}
		out.TotalNilai = out.TotalNilai.Add(subtotal)
		out.TotalHPP = out.TotalHPP.Add(hpp)
		out.TotalLaba = out.TotalLaba.Add(laba)
	}
	return out, nil
}
