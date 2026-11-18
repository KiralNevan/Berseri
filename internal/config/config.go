package config

import (
	"fmt"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	_ "time/tzdata"

	"github.com/joho/godotenv"
)

type Config struct {
	Addr          string
	DBDSN         string
	SessionSecret string
	CronSecret    string
	AppTZ         *time.Location
	BaseURL       string
	CookieSecure  bool
}

func Load() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{
		Addr:          env("ADDR", ":8080"),
		DBDSN:         strings.TrimSpace(os.Getenv("DB_DSN")),
		SessionSecret: os.Getenv("SESSION_SECRET"),
		CronSecret:    os.Getenv("CRON_SECRET"),
		BaseURL:       env("BASE_URL", "http://localhost:8080"),
	}

	var masalah []string

	if cfg.DBDSN == "" {
		masalah = append(masalah, "DB_DSN wajib diisi")
	}
	if len(cfg.SessionSecret) < 32 {
		masalah = append(masalah, "SESSION_SECRET minimal 32 karakter")
	}
	if len(cfg.CronSecret) < 16 {
		masalah = append(masalah, "CRON_SECRET minimal 16 karakter")
	}

	loc, err := time.LoadLocation(env("APP_TZ", "Asia/Jakarta"))
	if err != nil {
		masalah = append(masalah, fmt.Sprintf("APP_TZ tidak valid: %v", err))
	}
	cfg.AppTZ = loc

	if u, err := url.Parse(cfg.BaseURL); err != nil || u.Host == "" || (u.Scheme != "http" && u.Scheme != "https") {
		masalah = append(masalah, "BASE_URL harus URL absolut http/https")
	}

	secure, err := strconv.ParseBool(env("COOKIE_SECURE", "false"))
	if err != nil {
		masalah = append(masalah, "COOKIE_SECURE harus true/false")
	}
	cfg.CookieSecure = secure

	if len(masalah) > 0 {
		return Config{}, fmt.Errorf("konfigurasi tidak valid: %s", strings.Join(masalah, "; "))
	}

	return cfg, nil
}

func env(nama, bawaan string) string {
	if v := strings.TrimSpace(os.Getenv(nama)); v != "" {
		return v
	}
	return bawaan
}
