package model

import (
	"time"

	"github.com/shopspring/decimal"
)

// Nasabah adalah satu anggota bank sampah (tabel `nasabah`).
// NoInduk dipakai sebagai nomor rekening, formatnya NSB-0001.
// Saldo dan Tunggakan hanya boleh berubah lewat service transaksi
// (setoran, penarikan, iuran), tidak pernah dari form.
type Nasabah struct {
	ID        int64
	NoInduk   string
	Nama      string
	Alamat    string // NULL di DB dibaca sebagai "" (COALESCE di query)
	NoTelp    string // NULL di DB dibaca sebagai "" (COALESCE di query)
	Saldo     decimal.Decimal
	Tunggakan decimal.Decimal
	Aktif     bool
	CreatedAt time.Time
	UpdatedAt time.Time
}

// LabelStatus dipakai template untuk badge status.
func (n Nasabah) LabelStatus() string {
	if n.Aktif {
		return "Aktif"
	}
	return "Nonaktif"
}
