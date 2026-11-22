package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	_ "github.com/go-sql-driver/mysql"

	"github.com/KiralNevan/Berseri/internal/config"
	"github.com/KiralNevan/Berseri/internal/handler"
	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/KiralNevan/Berseri/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("konfigurasi tidak valid", "error", err)
		os.Exit(1)
	}

	db, err := openDB(cfg.DBDSN)
	if err != nil {
		slog.Error("koneksi database gagal", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	renderer := handler.NewRenderer("templates", cfg.AppTZ)

	// Dipasang supaya middleware (role guard, rate limit, recover) bisa
	// menampilkan halaman error.html yang sama dengan handler, tanpa
	// membuat import cycle middleware -> handler.
	middleware.Gagal = renderer.GagalStatus

	userRepo := &repository.UserRepo{DB: db}
	mux := buatRouter(cfg, db, renderer, userRepo)

	rantai := middleware.Recover(
		middleware.Logging(
			middleware.Keamanan(cfg.BaseURL, cfg.CookieSecure)(
				middleware.MuatSesi(middleware.SesiConfig{Secret: cfg.SessionSecret}, userRepo)(
					mux,
				),
			),
		),
	)

	slog.Info("Berseri siap menerima request", "addr", cfg.Addr)
	if err := http.ListenAndServe(cfg.Addr, rantai); err != nil {
		slog.Error("server berhenti", "error", err)
		os.Exit(1)
	}
}

func buatRouter(cfg config.Config, db *sql.DB, renderer *handler.Renderer, userRepo *repository.UserRepo) *http.ServeMux {
	gudangRepo := repository.GudangRepo{}
	laporanRepo := repository.NewLaporanRepo(db)
	pengaturanRepo := repository.NewPengaturanRepo(db)

	authSvc := &service.AuthService{Tx: service.TxDari(db), Users: userRepo}
	pemilahanSvc := &service.PemilahanService{Tx: service.TxDari(db), DB: db, Store: gudangRepo}
	penjualanSvc := &service.PenjualanService{Tx: service.TxDari(db), DB: db, Store: gudangRepo}
	stokSvc := &service.StokService{DB: db, Store: gudangRepo}
	laporanSvc := service.NewLaporanService(db, laporanRepo, cfg.AppTZ)
	pengaturanSvc := service.NewPengaturanService(db, pengaturanRepo)

	pembatasLogin := middleware.RateLimit(middleware.BuatPembatas(5, time.Minute), middleware.AlamatIP)
	pembatasRegister := middleware.RateLimit(middleware.BuatPembatas(3, time.Hour), middleware.AlamatIP)

	halaman := &handler.Halaman{DB: db, R: renderer}
	authHandler := &handler.AuthHandler{
		R: renderer, Svc: authSvc,
		Secret: cfg.SessionSecret, Secure: cfg.CookieSecure,
		PembatasLogin: pembatasLogin, PembatasRegister: pembatasRegister,
	}
	gudang := handler.NewGudangHandlers(renderer, pemilahanSvc, penjualanSvc, stokSvc)
	laporanHandler := &handler.LaporanHandler{Svc: laporanSvc, R: renderer}
	pengaturanHandler := &handler.PengaturanHandler{Svc: pengaturanSvc, R: renderer}

	// Data master (anggota B): nasabah, jenis sampah, profil & layanan nasabah.
	nasabahSvc := &service.NasabahService{DB: db, Repo: &repository.NasabahRepo{DB: db}, Nomor: gudangRepo}
	sampahSvc := &service.SampahService{DB: db, Repo: &repository.SampahRepo{DB: db}}
	nasabahAdmin := &handler.NasabahAdminHandler{R: renderer, Svc: nasabahSvc}
	sampahAdmin := &handler.SampahAdminHandler{R: renderer, Svc: sampahSvc}
	nasabahMandiri := &handler.NasabahMandiriHandler{R: renderer, Svc: nasabahSvc, Jenis: sampahSvc, Pengaturan: pengaturanSvc}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", halaman.Beranda)
	mux.HandleFunc("GET /healthz", halaman.Health)
	mux.Handle("GET /static/", http.StripPrefix("/static/", cacheStatic(http.FileServer(http.Dir("static")))))

	authHandler.Routes(mux)

	admin := func(next http.Handler) http.Handler {
		return middleware.WajibRole(model.RoleAdmin, next)
	}
	gudang.Daftarkan(mux, admin)
	laporanHandler.Routes(mux)
	pengaturanHandler.Routes(mux)
	nasabahAdmin.Routes(mux)
	sampahAdmin.Routes(mux)
	nasabahMandiri.Routes(mux)

	return mux
}

func openDB(dsn string) (*sql.DB, error) {
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return nil, fmt.Errorf("buka koneksi: %w", err)
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(5 * time.Minute)
	db.SetConnMaxIdleTime(2 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

func cacheStatic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") || r.URL.Path == "" {
			http.NotFound(w, r)
			return
		}
		if strings.HasPrefix(r.URL.Path, "vendor/") || strings.HasPrefix(r.URL.Path, "fonts/") {
			w.Header().Set("Cache-Control", "public, max-age=86400")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=3600")
		}
		next.ServeHTTP(w, r)
	})
}
