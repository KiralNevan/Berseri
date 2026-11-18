package config

import (
	"strings"
	"testing"
)

func setValidEnv(t *testing.T) {
	t.Helper()
	t.Setenv("ADDR", ":9090")
	t.Setenv("DB_DSN", "root:pass@tcp(127.0.0.1:3306)/bank_sampah?parseTime=true&loc=UTC")
	t.Setenv("SESSION_SECRET", strings.Repeat("a", 32))
	t.Setenv("CRON_SECRET", strings.Repeat("b", 16))
	t.Setenv("APP_TZ", "Asia/Jakarta")
	t.Setenv("BASE_URL", "http://localhost:9090")
	t.Setenv("COOKIE_SECURE", "false")
}

func TestLoadValid(t *testing.T) {
	setValidEnv(t)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Addr != ":9090" {
		t.Fatalf("Addr = %q", cfg.Addr)
	}
	if cfg.AppTZ == nil || cfg.AppTZ.String() != "Asia/Jakarta" {
		t.Fatalf("AppTZ = %v", cfg.AppTZ)
	}
	if cfg.CookieSecure {
		t.Fatal("CookieSecure seharusnya false")
	}
}

func TestLoadMenolakSecretPendek(t *testing.T) {
	setValidEnv(t)
	t.Setenv("SESSION_SECRET", "pendek")
	t.Setenv("CRON_SECRET", "pendek")

	_, err := Load()
	if err == nil {
		t.Fatal("harus error")
	}
	if !strings.Contains(err.Error(), "SESSION_SECRET") || !strings.Contains(err.Error(), "CRON_SECRET") {
		t.Fatalf("pesan error tidak lengkap: %v", err)
	}
}

func TestLoadMenolakDSNKosong(t *testing.T) {
	setValidEnv(t)
	t.Setenv("DB_DSN", "")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "DB_DSN") {
		t.Fatalf("mau error DB_DSN, dapat %v", err)
	}
}

func TestLoadMenolakZonaWaktu(t *testing.T) {
	setValidEnv(t)
	t.Setenv("APP_TZ", "Mars/Olympus")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "APP_TZ") {
		t.Fatalf("mau error APP_TZ, dapat %v", err)
	}
}

func TestLoadMenolakBaseURL(t *testing.T) {
	setValidEnv(t)
	t.Setenv("BASE_URL", "localhost:8080")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "BASE_URL") {
		t.Fatalf("mau error BASE_URL, dapat %v", err)
	}
}

func TestLoadMenolakCookieSecure(t *testing.T) {
	setValidEnv(t)
	t.Setenv("COOKIE_SECURE", "kadang")

	if _, err := Load(); err == nil || !strings.Contains(err.Error(), "COOKIE_SECURE") {
		t.Fatalf("mau error COOKIE_SECURE, dapat %v", err)
	}
}
