package model

import "github.com/shopspring/decimal"

type Pengaturan struct {
	IuranNominal     decimal.Decimal
	MinSaldo         decimal.Decimal
	MinSetoranKg     decimal.Decimal
	NamaBankSampah   string
	AlamatBankSampah string
}

func (p Pengaturan) Input() PengaturanInput {
	return PengaturanInput{
		IuranNominal: p.IuranNominal.String(),
		MinSaldo:     p.MinSaldo.String(),
		MinSetoranKg: p.MinSetoranKg.String(),
	}
}

type PengaturanInput struct {
	IuranNominal string
	MinSaldo     string
	MinSetoranKg string
}
