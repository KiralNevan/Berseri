package service

import "github.com/shopspring/decimal"

// AlokasiBiaya membagi totalBiaya ke tiap jenis hasil secara proporsional
// terhadap beratnya. Item terakhir mengambil sisa sehingga jumlah semua
// alokasi persis sama dengan totalBiaya (tanpa selisih pembulatan).
func AlokasiBiaya(totalBiaya decimal.Decimal, beratHasil []decimal.Decimal) []decimal.Decimal {
	hasil := make([]decimal.Decimal, len(beratHasil))
	if len(beratHasil) == 0 {
		return hasil
	}

	totalBerat := decimal.Zero
	for _, b := range beratHasil {
		totalBerat = totalBerat.Add(b)
	}
	if !totalBerat.IsPositive() {
		return hasil
	}

	terpakai := decimal.Zero
	for i, b := range beratHasil {
		if i == len(beratHasil)-1 {
			hasil[i] = totalBiaya.Sub(terpakai) // item terakhir = sisa
			break
		}
		porsi := totalBiaya.Mul(b).Div(totalBerat).Round(2)
		hasil[i] = porsi
		terpakai = terpakai.Add(porsi)
	}
	return hasil
}

// HitungHPP menghitung harga pokok penjualan:
// HPP = (nilaiStok / stokKg) x berat.
// Dikali dulu baru dibagi supaya pembulatan tidak terjadi terlalu dini.
func HitungHPP(nilaiStok, stokKg, berat decimal.Decimal) decimal.Decimal {
	if !stokKg.IsPositive() {
		return decimal.Zero
	}
	return nilaiStok.Mul(berat).Div(stokKg).Round(2)
}
