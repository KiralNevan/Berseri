package service

import (
	"errors"
	"testing"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

func TestValidasiPengaturanValid(t *testing.T) {
	p, err := validasiPengaturan(model.PengaturanInput{
		IuranNominal: "15000",
		MinSaldo:     "10000",
		MinSetoranKg: "1.5",
	})
	if err != nil {
		t.Fatalf("validasi gagal: %v", err)
	}
	if !p.IuranNominal.Equal(decimal.RequireFromString("15000")) {
		t.Fatalf("iuran = %s", p.IuranNominal)
	}
	if !p.MinSaldo.Equal(decimal.RequireFromString("10000")) {
		t.Fatalf("min saldo = %s", p.MinSaldo)
	}
	if !p.MinSetoranKg.Equal(decimal.RequireFromString("1.5")) {
		t.Fatalf("min setoran = %s", p.MinSetoranKg)
	}
}

func TestValidasiPengaturanNolDiizinkan(t *testing.T) {
	p, err := validasiPengaturan(model.PengaturanInput{
		IuranNominal: "0",
		MinSaldo:     "0",
		MinSetoranKg: "0",
	})
	if err != nil {
		t.Fatalf("validasi gagal: %v", err)
	}
	if !p.IuranNominal.IsZero() || !p.MinSaldo.IsZero() || !p.MinSetoranKg.IsZero() {
		t.Fatalf("nilai nol tidak terbaca: %+v", p)
	}
}

func TestValidasiPengaturanTidakValid(t *testing.T) {
	kasus := []struct {
		nama  string
		input model.PengaturanInput
		field string
	}{
		{
			nama:  "iuran kosong",
			input: model.PengaturanInput{IuranNominal: "", MinSaldo: "10000", MinSetoranKg: "1"},
			field: keyIuranNominal,
		},
		{
			nama:  "saldo bukan angka",
			input: model.PengaturanInput{IuranNominal: "15000", MinSaldo: "abc", MinSetoranKg: "1"},
			field: keyMinSaldo,
		},
		{
			nama:  "setoran negatif",
			input: model.PengaturanInput{IuranNominal: "15000", MinSaldo: "10000", MinSetoranKg: "-1"},
			field: keyMinSetoranKg,
		},
		{
			nama:  "iuran tiga desimal",
			input: model.PengaturanInput{IuranNominal: "15000.005", MinSaldo: "10000", MinSetoranKg: "1"},
			field: keyIuranNominal,
		},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			_, err := validasiPengaturan(k.input)
			if err == nil {
				t.Fatal("mau error, dapat nil")
			}
			var ve *ValidasiError
			if !errors.As(err, &ve) {
				t.Fatalf("tipe error = %T, mau *ValidasiError", err)
			}
			if ve.Field != k.field {
				t.Fatalf("field = %q, mau %q", ve.Field, k.field)
			}
			if ve.Pesan == "" {
				t.Fatal("pesan validasi kosong")
			}
		})
	}
}

func TestPengaturanInputDariNilai(t *testing.T) {
	p := model.Pengaturan{
		IuranNominal: decimal.RequireFromString("15000"),
		MinSaldo:     decimal.RequireFromString("10000"),
		MinSetoranKg: decimal.RequireFromString("1.50"),
	}
	in := p.Input()
	if in.IuranNominal != "15000" || in.MinSaldo != "10000" || in.MinSetoranKg != "1.5" {
		t.Fatalf("input = %+v", in)
	}
}
