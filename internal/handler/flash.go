package handler

import (
	"net/http"

	"github.com/KiralNevan/Berseri/internal/model"
)

var pesanSukses = map[string]string{
	"created":    "Data berhasil disimpan.",
	"updated":    "Perubahan berhasil disimpan.",
	"deleted":    "Data berhasil dihapus.",
	"withdrawn":  "Penarikan berhasil dicatat.",
	"profile":    "Profil berhasil diperbarui.",
	"registered": "Akun berhasil dibuat. Silakan login.",
	"logout":     "Anda telah keluar.",
	"iuran":      "Pemotongan iuran selesai.",
}

var pesanGagal = map[string]string{
	"conflict": "Data tidak dapat diproses karena sudah dipakai.",
	"notfound": "Data tidak ditemukan.",
	"stock":    "Stok tidak mencukupi.",
	"balance":  "Sisa saldo tidak mencukupi.",
	"rule":     "Aturan bisnis tidak terpenuhi.",
}

func FlashDari(r *http.Request) *model.Flash {
	q := r.URL.Query()

	if kode := q.Get("ok"); kode != "" {
		if pesan, ada := pesanSukses[kode]; ada {
			return &model.Flash{Kind: model.FlashSukses, Pesan: pesan}
		}
	}
	if kode := q.Get("err"); kode != "" {
		if pesan, ada := pesanGagal[kode]; ada {
			return &model.Flash{Kind: model.FlashError, Pesan: pesan}
		}
	}
	return nil
}
