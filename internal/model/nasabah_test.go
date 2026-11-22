package model

import "testing"

func TestHalamanNasabahTotalHalaman(t *testing.T) {
	kasus := []struct {
		nama     string
		total    int
		limit    int
		harapkan int
	}{
		{"tidak ada data tetap 1 halaman", 0, 20, 1},
		{"pas satu halaman", 20, 20, 1},
		{"lebih satu baris jadi 2 halaman", 21, 20, 2},
		{"limit nol dianggap 1 halaman", 5, 0, 1},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			h := HalamanNasabah{Total: k.total, Limit: k.limit}
			if got := h.TotalHalaman(); got != k.harapkan {
				t.Fatalf("TotalHalaman() = %d, harapkan %d", got, k.harapkan)
			}
		})
	}
}

func TestNasabahLabelStatus(t *testing.T) {
	if (Nasabah{Aktif: true}).LabelStatus() != "Aktif" || (Nasabah{}).LabelStatus() != "Nonaktif" {
		t.Fatal("label status salah")
	}
}
