package model

import (
	"testing"

	"github.com/shopspring/decimal"
)

func TestAvgCost(t *testing.T) {
	kasus := []struct {
		nama     string
		stok     string
		nilai    string
		harapkan string
	}{
		{"stok kosong tidak membagi nol", "0", "0", "0"},
		{"harga rata-rata biasa", "10", "13000", "1300"},
		{"dua harga beli berbeda", "4", "5000", "1250"},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			j := JenisSampah{
				StokKg:    decimal.RequireFromString(k.stok),
				NilaiStok: decimal.RequireFromString(k.nilai),
			}
			if got := j.AvgCost(); !got.Equal(decimal.RequireFromString(k.harapkan)) {
				t.Fatalf("AvgCost() = %s, harapkan %s", got, k.harapkan)
			}
		})
	}
}
