package service

import (
	"testing"

	"github.com/shopspring/decimal"
)

func dec(s string) decimal.Decimal { return decimal.RequireFromString(s) }

func TestAlokasiBiaya_Proporsional(t *testing.T) {
	got := AlokasiBiaya(dec("50000"), []decimal.Decimal{dec("20"), dec("15"), dec("10")})
	want := []string{"22222.22", "16666.67", "11111.11"}

	total := decimal.Zero
	for i := range want {
		if !got[i].Equal(dec(want[i])) {
			t.Errorf("item %d: dapat %s, harapan %s", i, got[i], want[i])
		}
		total = total.Add(got[i])
	}
	if !total.Equal(dec("50000")) {
		t.Errorf("total alokasi %s, harapan 50000", total)
	}
}

func TestAlokasiBiaya_SatuItemMenerimaSemua(t *testing.T) {
	got := AlokasiBiaya(dec("50000"), []decimal.Decimal{dec("30")})
	if !got[0].Equal(dec("50000")) {
		t.Errorf("dapat %s, harapan 50000", got[0])
	}
}

func TestAlokasiBiaya_Kosong(t *testing.T) {
	if got := AlokasiBiaya(dec("50000"), nil); len(got) != 0 {
		t.Errorf("harapan slice kosong, dapat %v", got)
	}
}

func TestHitungHPP_DanLaba(t *testing.T) {
	hpp := HitungHPP(dec("150000"), dec("120"), dec("100"))
	if !hpp.Equal(dec("125000")) {
		t.Errorf("HPP %s, harapan 125000", hpp)
	}
	subtotal := dec("100").Mul(dec("1800"))
	if laba := subtotal.Sub(hpp); !laba.Equal(dec("55000")) {
		t.Errorf("laba %s, harapan 55000", laba)
	}
}

func TestHitungHPP_StokNolTidakPanic(t *testing.T) {
	if got := HitungHPP(dec("0"), dec("0"), dec("10")); !got.IsZero() {
		t.Errorf("harapan 0, dapat %s", got)
	}
}
