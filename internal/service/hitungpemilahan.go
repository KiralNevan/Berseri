package service

import (
	"errors"
	"fmt"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// Pesan error ini adalah aturan bisnis yang bisa diperbaiki pengguna,
// jadi handler nanti menampilkannya di form (status 422).
var (
	ErrPemilahanBukanCampur      = errors.New("Jenis yang diproses harus berkategori campur")
	ErrPemilahanBeratTidakValid  = errors.New("Berat yang diproses harus lebih dari 0")
	ErrPemilahanStokKurang       = errors.New("Stok sampah campur tidak mencukupi")
	ErrPemilahanResiduTidakValid = errors.New("Berat residu tidak boleh negatif atau melebihi berat yang diproses")
	ErrPemilahanHasilKosong      = errors.New("Minimal satu jenis hasil harus diisi")
	ErrPemilahanHasilDuplikat    = errors.New("Jenis hasil tidak boleh sama dalam satu pemilahan")
	ErrPemilahanHasilCampur      = errors.New("Jenis hasil tidak boleh berkategori campur")
	ErrPemilahanBeratHasil       = errors.New("Berat hasil harus lebih dari 0")
	ErrPemilahanTotalLebih       = errors.New("Total hasil dan residu melebihi berat yang diproses")
)

// PemilahanHasilHitung adalah hasil hitung untuk satu jenis hasil.
type PemilahanHasilHitung struct {
	JenisID      int64
	BeratKg      decimal.Decimal
	NilaiAlokasi decimal.Decimal // bagian biaya campur untuk jenis ini
	StokBaruKg   decimal.Decimal // stok jenis ini setelah pemilahan
	NilaiBaru    decimal.Decimal // nilai stok jenis ini setelah pemilahan
}

// PemilahanHitung adalah seluruh hasil hitung satu pemilahan.
type PemilahanHitung struct {
	BiayaCampur     decimal.Decimal // = nilai campur yang ikut diproses
	SusutKg         decimal.Decimal // berat yang hilang (bukan hasil, bukan residu)
	StokCampurBaru  decimal.Decimal
	NilaiCampurBaru decimal.Decimal
	Hasil           []PemilahanHasilHitung // urutan sama dengan input
}

// HitungPemilahan memvalidasi aturan bisnis BR-08/BR-09 lalu menghitung
// alokasi biaya dan stok baru. Fungsi ini tidak menyentuh database:
// semua data stok dikirim lewat parameter `stok`.
func HitungPemilahan(in model.PemilahanInput, stok map[int64]StokJenis) (PemilahanHitung, error) {
	var out PemilahanHitung

	campur, ok := stok[in.JenisCampurID]
	if !ok {
		return out, ErrJenisGudangTidakDitemukan
	}
	if campur.Kategori != "campur" {
		return out, ErrPemilahanBukanCampur
	}
	if !in.BeratCampurKg.IsPositive() {
		return out, ErrPemilahanBeratTidakValid
	}
	if in.BeratCampurKg.GreaterThan(campur.StokKg) {
		return out, ErrPemilahanStokKurang
	}
	if in.BeratResiduKg.IsNegative() || in.BeratResiduKg.GreaterThan(in.BeratCampurKg) {
		return out, ErrPemilahanResiduTidakValid
	}
	if len(in.Hasil) == 0 {
		return out, ErrPemilahanHasilKosong
	}

	sudah := make(map[int64]bool, len(in.Hasil))
	beratHasil := make([]decimal.Decimal, len(in.Hasil))
	totalHasil := decimal.Zero

	for i, h := range in.Hasil {
		if sudah[h.JenisID] {
			return out, ErrPemilahanHasilDuplikat
		}
		sudah[h.JenisID] = true

		jenis, ok := stok[h.JenisID]
		if !ok {
			return out, ErrJenisGudangTidakDitemukan
		}
		if jenis.Kategori == "campur" {
			return out, fmt.Errorf("%w: %s", ErrPemilahanHasilCampur, jenis.Nama)
		}
		if !h.BeratKg.IsPositive() {
			return out, ErrPemilahanBeratHasil
		}
		beratHasil[i] = h.BeratKg
		totalHasil = totalHasil.Add(h.BeratKg)
	}

	// BR-08: total hasil + residu tidak boleh melebihi berat yang diproses.
	if totalHasil.Add(in.BeratResiduKg).GreaterThan(in.BeratCampurKg) {
		return out, ErrPemilahanTotalLebih
	}

	// BR-09: biaya campur dibagi ke hasil sesuai proporsi berat hasil.
	out.BiayaCampur = HitungHPP(campur.NilaiStok, campur.StokKg, in.BeratCampurKg)
	alokasi := AlokasiBiaya(out.BiayaCampur, beratHasil)

	out.SusutKg = in.BeratCampurKg.Sub(totalHasil).Sub(in.BeratResiduKg)
	out.StokCampurBaru = campur.StokKg.Sub(in.BeratCampurKg)
	out.NilaiCampurBaru = campur.NilaiStok.Sub(out.BiayaCampur)

	out.Hasil = make([]PemilahanHasilHitung, len(in.Hasil))
	for i, h := range in.Hasil {
		jenis := stok[h.JenisID]
		out.Hasil[i] = PemilahanHasilHitung{
			JenisID:      h.JenisID,
			BeratKg:      h.BeratKg,
			NilaiAlokasi: alokasi[i],
			StokBaruKg:   jenis.StokKg.Add(h.BeratKg),
			NilaiBaru:    jenis.NilaiStok.Add(alokasi[i]),
		}
	}
	return out, nil
}
