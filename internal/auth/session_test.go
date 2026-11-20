package auth

import (
	"strings"
	"testing"
	"time"
)

func TestBuatDanVerifikasi(t *testing.T) {
	nilai, exp, err := Buat("rahasia-super-panjang-untuk-tes-32byte", 7, "admin", 2, time.Hour)
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if exp.Before(time.Now()) {
		t.Fatal("exp seharusnya di masa depan")
	}

	data, err := Verifikasi("rahasia-super-panjang-untuk-tes-32byte", nilai)
	if err != nil {
		t.Fatalf("Verifikasi: %v", err)
	}
	if data.UserID != 7 || data.Role != "admin" || data.SessionVersion != 2 {
		t.Fatalf("data = %+v", data)
	}
}

func TestVerifikasiNonceBerbeda(t *testing.T) {
	a, _, _ := Buat("rahasia-super-panjang-untuk-tes-32byte", 1, "nasabah", 0, time.Hour)
	b, _, _ := Buat("rahasia-super-panjang-untuk-tes-32byte", 1, "nasabah", 0, time.Hour)
	if a == b {
		t.Fatal("dua sesi dengan data sama seharusnya menghasilkan nilai cookie berbeda (nonce)")
	}
}

func TestVerifikasiTandaTanganSalah(t *testing.T) {
	nilai, _, _ := Buat("rahasia-super-panjang-untuk-tes-32byte", 1, "admin", 0, time.Hour)

	if _, err := Verifikasi("secret-lain-yang-juga-panjang-32byte", nilai); !errorsIsSignature(err) {
		t.Fatalf("err = %v, mau ErrSignature", err)
	}

	// Nilai diubah sedikit (memalsukan payload) harus ditolak juga.
	rusak := nilai[:len(nilai)-2] + "xx"
	if _, err := Verifikasi("rahasia-super-panjang-untuk-tes-32byte", rusak); err == nil {
		t.Fatal("nilai yang diubah seharusnya ditolak")
	}
}

func TestVerifikasiKedaluwarsa(t *testing.T) {
	nilai, _, err := Buat("rahasia-super-panjang-untuk-tes-32byte", 1, "admin", 0, -time.Minute)
	if err != nil {
		t.Fatalf("Buat: %v", err)
	}
	if _, err := Verifikasi("rahasia-super-panjang-untuk-tes-32byte", nilai); err != ErrExpired {
		t.Fatalf("err = %v, mau ErrExpired", err)
	}
}

func TestVerifikasiFormatSalah(t *testing.T) {
	kasus := []string{"", "tanpa-titik", "a.b.c", "a."}
	for _, k := range kasus {
		if _, err := Verifikasi("rahasia-super-panjang-untuk-tes-32byte", k); err == nil {
			t.Fatalf("Verifikasi(%q) seharusnya gagal", k)
		}
	}
}

func errorsIsSignature(err error) bool {
	return err != nil && strings.Contains(err.Error(), "tanda tangan")
}
