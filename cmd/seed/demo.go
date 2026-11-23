package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/shopspring/decimal"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/KiralNevan/Berseri/internal/service"
)

// seedDemo mengisi data contoh lintas bulan (setoran, penjualan, stok) supaya
// dashboard dan laporan keuangan tidak kosong saat demo. Semua perubahan saldo
// dan stok lewat service domain, sehingga invariant ledger & stok tetap terjaga.
//
// Aman diulang: bila tabel setoran sudah berisi data, fungsi ini melewati
// seluruh proses.
func seedDemo(ctx context.Context, db *sql.DB) error {
	var jumlahSetoran int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(*) FROM setoran`).Scan(&jumlahSetoran); err != nil {
		return fmt.Errorf("cek setoran demo: %w", err)
	}
	if jumlahSetoran > 0 {
		slog.Info("data transaksi demo sudah ada, dilewati", "setoran", jumlahSetoran)
		return nil
	}

	adminID, err := seedAdminID(ctx, db)
	if err != nil {
		return err
	}

	loc := seedLokasi()

	nasabahRepo := &repository.NasabahRepo{DB: db}
	sampahRepo := &repository.SampahRepo{DB: db}
	setoranRepo := &repository.SetoranRepo{DB: db}
	mutasiRepo := &repository.MutasiRepo{DB: db}

	nasabahSvc := &service.NasabahService{DB: db, Repo: nasabahRepo, Nomor: repository.GudangRepo{}}
	sampahSvc := &service.SampahService{DB: db, Repo: sampahRepo}
	setoranSvc := &service.SetoranService{
		Tx: service.TxDari(db), DB: db,
		Setoran: setoranRepo, Nasabah: nasabahRepo, Sampah: sampahRepo,
		Mutasi: mutasiRepo, Counter: repository.CounterRepo{}, Loc: loc,
	}
	penjualanSvc := &service.PenjualanService{Tx: service.TxDari(db), DB: db, Store: repository.GudangRepo{}}

	daftarNasabah, err := nasabahSvc.Daftar(ctx, model.FilterNasabah{Status: model.StatusAktif, Limit: 100})
	if err != nil {
		return fmt.Errorf("ambil nasabah demo: %w", err)
	}
	nasabah := daftarNasabah.Data
	for _, nama := range []string{"Siti Aminah", "Agus Pratama"} {
		if len(nasabah) >= 3 {
			break
		}
		if adaNasabah(nasabah, nama) {
			continue
		}
		n, err := nasabahSvc.Tambah(ctx, model.NasabahInput{
			Nama:   nama,
			Alamat: "RT 02 / RW 05, Semarang",
			NoTelp: "081200000001",
			Aktif:  true,
		}, adminID)
		if err != nil {
			return fmt.Errorf("tambah nasabah demo %s: %w", nama, err)
		}
		nasabah = append(nasabah, n)
	}
	if len(nasabah) == 0 {
		return fmt.Errorf("tidak ada nasabah aktif untuk data demo")
	}

	daftarJenis, err := sampahSvc.DaftarAktif(ctx)
	if err != nil {
		return fmt.Errorf("ambil jenis sampah demo: %w", err)
	}
	petaJenis := make(map[string]model.JenisSampah, len(daftarJenis))
	for _, j := range daftarJenis {
		petaJenis[j.Kode] = j
	}
	if len(petaJenis) == 0 {
		return fmt.Errorf("jenis_sampah kosong; jalankan db/seed.sql lebih dulu")
	}

	now := time.Now().In(loc)
	awalBulan := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	hariIni := time.Date(now.Year(), now.Month(), now.Day(), 9, 0, 0, 0, loc)
	bulanLalu := awalBulan.AddDate(0, -1, 0)
	duaBulanLalu := awalBulan.AddDate(0, -2, 0)
	kurangHari := func(n int) time.Time { return hariIni.AddDate(0, 0, -n) }
	padaHari := func(bulan time.Time, hari int) time.Time {
		return time.Date(bulan.Year(), bulan.Month(), hari, 10, 0, 0, 0, loc)
	}

	type barisDemo struct {
		kode  string
		berat string
	}
	type setoranDemo struct {
		tanggal time.Time
		items   []barisDemo
	}

	spesifikasi := []setoranDemo{
		{kurangHari(1), []barisDemo{{"KRD", "12.5"}, {"KRT", "8"}, {"PET", "4.5"}}},
		{kurangHari(2), []barisDemo{{"PET", "9.5"}, {"PP", "6"}, {"BSI", "7.5"}}},
		{kurangHari(4), []barisDemo{{"KRD", "18"}, {"BSI", "11"}}},
		{kurangHari(6), []barisDemo{{"KRT", "14"}, {"PP", "8.5"}}},
		{padaHari(bulanLalu, 9), []barisDemo{{"KRD", "22"}, {"KRT", "16"}, {"PET", "10"}}},
		{padaHari(bulanLalu, 18), []barisDemo{{"PET", "13"}, {"PP", "9"}, {"BSI", "12.5"}}},
		{padaHari(duaBulanLalu, 14), []barisDemo{{"KRD", "30"}, {"PET", "15.5"}}},
	}

	jumlahSetoranBaru := 0
	for i, sp := range spesifikasi {
		items := make([]model.SetoranItem, 0, len(sp.items))
		for _, b := range sp.items {
			j, ada := petaJenis[b.kode]
			if !ada || !j.Aktif {
				continue
			}
			items = append(items, model.SetoranItem{
				JenisSampahID: j.ID,
				BeratKg:       decimal.RequireFromString(b.berat),
			})
		}
		if len(items) == 0 {
			continue
		}
		n := nasabah[i%len(nasabah)]
		if _, err := setoranSvc.CatatSetoran(ctx, model.SetoranInput{
			NasabahID: n.ID,
			Tanggal:   sp.tanggal.UTC(),
			Items:     items,
			Catatan:   "Data demo",
		}, adminID); err != nil {
			return fmt.Errorf("seed setoran demo #%d: %w", i+1, err)
		}
		jumlahSetoranBaru++
	}

	// Penjualan bulan lalu dan bulan berjalan supaya laporan punya baris
	// per jenis dan dashboard punya laba/margin bulan ini.
	jumlahPenjualan := 0
	if baris := barisJual(ctx, sampahSvc, []string{"KRD", "KRT", "PET"}, decimal.RequireFromString("0.25")); len(baris) > 0 {
		if _, err := penjualanSvc.Catat(ctx, model.PenjualanInput{
			NamaPengepul: "UD Mitra Jaya",
			Tanggal:      padaHari(bulanLalu, 20).UTC(),
			Baris:        baris,
		}, adminID); err != nil {
			return fmt.Errorf("seed penjualan bulan lalu: %w", err)
		}
		jumlahPenjualan++
	}
	tanggalJualKini := padaHari(awalBulan, 2)
	if tanggalJualKini.After(now) {
		tanggalJualKini = now.Add(-time.Minute)
	}
	if baris := barisJual(ctx, sampahSvc, []string{"KRD", "PET", "BSI"}, decimal.RequireFromString("0.4")); len(baris) > 0 {
		if _, err := penjualanSvc.Catat(ctx, model.PenjualanInput{
			NamaPengepul: "CV Berkah Plastik",
			Tanggal:      tanggalJualKini.UTC(),
			Baris:        baris,
		}, adminID); err != nil {
			return fmt.Errorf("seed penjualan bulan ini: %w", err)
		}
		jumlahPenjualan++
	}

	slog.Info("data demo dibuat",
		"nasabah", len(nasabah),
		"jenis", len(petaJenis),
		"setoran", jumlahSetoranBaru,
		"penjualan", jumlahPenjualan,
	)
	return nil
}

func seedAdminID(ctx context.Context, db *sql.DB) (int64, error) {
	var id int64
	err := db.QueryRowContext(ctx, `SELECT id FROM users WHERE username = 'admin'`).Scan(&id)
	if err == sql.ErrNoRows {
		return 0, fmt.Errorf("akun admin belum ada; jalankan seed akun lebih dulu")
	}
	if err != nil {
		return 0, fmt.Errorf("cari akun admin: %w", err)
	}
	return id, nil
}

func seedLokasi() *time.Location {
	nama := strings.TrimSpace(os.Getenv("APP_TZ"))
	if nama == "" {
		nama = "Asia/Jakarta"
	}
	loc, err := time.LoadLocation(nama)
	if err != nil {
		return time.FixedZone("WIB", 7*60*60)
	}
	return loc
}

func adaNasabah(daftar []model.Nasabah, nama string) bool {
	for _, n := range daftar {
		if n.Nama == nama {
			return true
		}
	}
	return false
}

// barisJual memilih sebagian stok tiap kode untuk dijual. Stok diambil ulang
// dari database agar nilai yang dipakai adalah stok terbaru setelah setoran.
func barisJual(ctx context.Context, svc *service.SampahService, kode []string, fraksi decimal.Decimal) []model.PenjualanBarisInput {
	segar, err := svc.DaftarAktif(ctx)
	if err != nil {
		return nil
	}
	terbaru := make(map[string]model.JenisSampah, len(segar))
	for _, j := range segar {
		terbaru[j.Kode] = j
	}

	hasil := make([]model.PenjualanBarisInput, 0, len(kode))
	for _, k := range kode {
		j, ada := terbaru[k]
		if !ada || !j.HargaJual.IsPositive() || !j.StokKg.IsPositive() {
			continue
		}
		berat := j.StokKg.Mul(fraksi).Round(2)
		if !berat.IsPositive() {
			continue
		}
		hasil = append(hasil, model.PenjualanBarisInput{
			JenisID:     j.ID,
			BeratKg:     berat,
			HargaJualKg: decimal.NullDecimal{Decimal: j.HargaJual, Valid: true},
		})
	}
	return hasil
}
