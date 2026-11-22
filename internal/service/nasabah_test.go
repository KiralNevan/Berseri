package service

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

// ---------------------------------------------------------------- tanpa database

func TestValidasiNasabah(t *testing.T) {
	kasus := []struct {
		nama       string
		in         model.NasabahInput
		fieldSalah []string
	}{
		{"valid lengkap", model.NasabahInput{Nama: "Budi", Alamat: "RT 01", NoTelp: "+62 812-3456"}, nil},
		{"valid tanpa telp & alamat", model.NasabahInput{Nama: "Budi"}, nil},
		{"nama kosong (hanya spasi)", model.NasabahInput{Nama: "   "}, []string{"nama"}},
		{"nama 101 huruf", model.NasabahInput{Nama: strings.Repeat("é", 101)}, []string{"nama"}},
		{"nama 100 huruf multibyte tetap valid", model.NasabahInput{Nama: strings.Repeat("é", 100)}, nil},
		{"telp terlalu pendek", model.NasabahInput{Nama: "Budi", NoTelp: "123"}, []string{"no_telp"}},
		{"telp ada huruf", model.NasabahInput{Nama: "Budi", NoTelp: "0812abc99"}, []string{"no_telp"}},
		{"semua error dikumpulkan sekaligus",
			model.NasabahInput{Nama: "", Alamat: strings.Repeat("a", 501), NoTelp: "12"},
			[]string{"nama", "alamat", "no_telp"}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			errs := ValidasiNasabah(k.in)
			if len(errs) != len(k.fieldSalah) {
				t.Fatalf("harapkan error di %v, dapat %v", k.fieldSalah, errs)
			}
			for _, f := range k.fieldSalah {
				if errs[f] == "" {
					t.Errorf("harapkan error di field %q, dapat %v", f, errs)
				}
			}
		})
	}
}

func TestFormatNoRekening(t *testing.T) {
	if got := FormatNoRekening(1); got != "NSB-0001" {
		t.Fatalf("dapat %s", got)
	}
	if got := FormatNoRekening(12345); got != "NSB-12345" {
		t.Fatalf("dapat %s", got)
	}
}

// ---------------------------------------------------------------- dengan database

// siapkanDBTestNasabah membuka database KHUSUS TES (TEST_DB_DSN, atau DB_DSN yang
// namanya mengandung "_test") lalu mengosongkan tabel. Tanpa DSN tes → skip.
func siapkanDBTestNasabah(t *testing.T) *sql.DB {
	t.Helper()
	dsn := strings.TrimSpace(os.Getenv("TEST_DB_DSN"))
	if dsn == "" {
		dsn = strings.TrimSpace(os.Getenv("DB_DSN"))
	}
	if !strings.Contains(dsn, "_test") {
		t.Skip("TEST_DB_DSN / DB_DSN ke database *_test belum di-set; tes database dilewati")
	}
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("buka db tes: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatalf("koneksi db tes: %v", err)
	}
	defer conn.Close()
	for _, q := range []string{
		"SET FOREIGN_KEY_CHECKS = 0",
		"TRUNCATE mutasi_saldo", "TRUNCATE setoran_detail", "TRUNCATE setoran",
		"TRUNCATE users", "TRUNCATE nasabah", "TRUNCATE counters",
		"SET FOREIGN_KEY_CHECKS = 1",
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	return db
}

func layananNasabahTes(db *sql.DB) *NasabahService {
	return &NasabahService{DB: db, Repo: &repository.NasabahRepo{DB: db}, Nomor: repository.GudangRepo{}}
}

func TestNasabahService_TambahNomorRekeningBerurutan(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n1, err := svc.Tambah(ctx, model.NasabahInput{Nama: "  Budi  ", Alamat: "RT 01", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	n2, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Siti", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}

	if n1.NoInduk != "NSB-0001" || n2.NoInduk != "NSB-0002" {
		t.Fatalf("nomor rekening salah: %s, %s", n1.NoInduk, n2.NoInduk)
	}
	if n1.Nama != "Budi" || n1.Alamat != "RT 01" || !n1.Aktif {
		t.Errorf("data tersimpan salah: %+v", n1)
	}
	if !n1.Saldo.IsZero() || !n1.Tunggakan.IsZero() {
		t.Errorf("saldo/tunggakan awal harus 0, dapat %s / %s", n1.Saldo, n1.Tunggakan)
	}
}

// Dua admin menyimpan bersamaan tidak boleh mendapat nomor rekening yang sama.
func TestNasabahService_TambahBersamaanTidakDobel(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)

	const jumlah = 8
	var wg sync.WaitGroup
	hasil := make(chan string, jumlah)
	gagal := make(chan error, jumlah)
	for i := 0; i < jumlah; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			n, err := svc.Tambah(context.Background(), model.NasabahInput{Nama: "Warga", Aktif: true}, 1)
			if err != nil {
				gagal <- err
				return
			}
			hasil <- n.NoInduk
		}()
	}
	wg.Wait()
	close(hasil)
	close(gagal)
	for err := range gagal {
		t.Fatalf("tambah bersamaan gagal: %v", err)
	}

	sudah := map[string]bool{}
	for no := range hasil {
		if sudah[no] {
			t.Fatalf("nomor rekening dobel: %s", no)
		}
		sudah[no] = true
	}
	if len(sudah) != jumlah {
		t.Fatalf("harapkan %d nomor unik, dapat %d", jumlah, len(sudah))
	}
}

func TestNasabahService_TambahTidakValidTidakMemakaiNomor(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	_, err := svc.Tambah(ctx, model.NasabahInput{Nama: ""}, 1)
	var ve *ValidasiError
	if !errors.As(err, &ve) || ve.Field != "nama" {
		t.Fatalf("harapkan ValidasiError field nama, dapat %v", err)
	}

	// Nomor rekening tidak terpakai oleh input yang gagal: berikutnya tetap NSB-0001.
	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n.NoInduk != "NSB-0001" {
		t.Fatalf("harapkan NSB-0001, dapat %s", n.NoInduk)
	}
}

func TestNasabahService_UbahTidakMenyentuhSaldo(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE nasabah SET saldo = 50000, tunggakan = 15000 WHERE id = ?", n.ID); err != nil {
		t.Fatal(err)
	}

	err = svc.Ubah(ctx, n.ID, model.NasabahInput{Nama: "Budi Santoso", NoTelp: "08123456789", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	// Mengirim data yang sama persis lagi juga harus sukses (bukan "tidak ditemukan").
	if err := svc.Ubah(ctx, n.ID, model.NasabahInput{Nama: "Budi Santoso", NoTelp: "08123456789", Aktif: true}, 1); err != nil {
		t.Fatalf("ubah tanpa perubahan harus sukses, dapat %v", err)
	}

	sesudah, err := svc.Detail(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sesudah.Nama != "Budi Santoso" || sesudah.NoTelp != "08123456789" {
		t.Errorf("perubahan tidak tersimpan: %+v", sesudah)
	}
	if sesudah.NoInduk != n.NoInduk || sesudah.Saldo.String() != "50000" || sesudah.Tunggakan.String() != "15000" {
		t.Errorf("no rekening/saldo/tunggakan tidak boleh berubah: %+v", sesudah)
	}

	if err := svc.Ubah(ctx, 9999, model.NasabahInput{Nama: "X"}, 1); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("ubah id tidak ada: harapkan ErrNotFound, dapat %v", err)
	}
}

func TestNasabahService_NonaktifkanMematikanAkunLogin(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		"INSERT INTO users (email, password_hash, role, nasabah_id) VALUES ('budi@example.com', 'x', 'nasabah', ?)",
		n.ID); err != nil {
		t.Fatal(err)
	}

	cekAkun := func(harapAktif bool, harapVersi int) {
		t.Helper()
		var aktif bool
		var versi int
		if err := db.QueryRow("SELECT is_active, session_version FROM users WHERE nasabah_id = ?", n.ID).
			Scan(&aktif, &versi); err != nil {
			t.Fatal(err)
		}
		if aktif != harapAktif || versi != harapVersi {
			t.Fatalf("akun: aktif=%v versi=%d, harapkan aktif=%v versi=%d", aktif, versi, harapAktif, harapVersi)
		}
	}

	if err := svc.Ubah(ctx, n.ID, model.NasabahInput{Nama: "Budi", Aktif: false}, 1); err != nil {
		t.Fatal(err)
	}
	cekAkun(false, 1) // nonaktif + sesi lama tidak berlaku

	if err := svc.Ubah(ctx, n.ID, model.NasabahInput{Nama: "Budi", Aktif: true}, 1); err != nil {
		t.Fatal(err)
	}
	cekAkun(true, 2)

	// Ubah tanpa mengganti status tidak menyentuh akun.
	if err := svc.Ubah(ctx, n.ID, model.NasabahInput{Nama: "Budi S", Aktif: true}, 1); err != nil {
		t.Fatal(err)
	}
	cekAkun(true, 2)
}

// U-25: hapus nasabah tanpa transaksi → deleted_at terisi dan tidak muncul di daftar.
func TestNasabahService_HapusTanpaTransaksi(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := svc.Hapus(ctx, n.ID, 1); err != nil {
		t.Fatal(err)
	}

	var dihapus sql.NullTime
	var aktif bool
	if err := db.QueryRow("SELECT deleted_at, is_active FROM nasabah WHERE id = ?", n.ID).Scan(&dihapus, &aktif); err != nil {
		t.Fatal(err)
	}
	if !dihapus.Valid || aktif {
		t.Errorf("harapkan deleted_at terisi & nonaktif, dapat %v %v", dihapus, aktif)
	}

	hal, err := svc.Daftar(ctx, model.FilterNasabah{})
	if err != nil {
		t.Fatal(err)
	}
	if hal.Total != 0 || len(hal.Data) != 0 {
		t.Errorf("nasabah terhapus tidak boleh muncul di daftar: %+v", hal)
	}
	if _, err := svc.Detail(ctx, n.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("detail nasabah terhapus: harapkan ErrNotFound, dapat %v", err)
	}
	if err := svc.Hapus(ctx, n.ID, 1); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("hapus dua kali: harapkan ErrNotFound, dapat %v", err)
	}
}

// U-21: nasabah yang sudah bertransaksi tidak boleh dihapus.
func TestNasabahService_HapusBertransaksiKonflik(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec(
		"INSERT INTO mutasi_saldo (nasabah_id, tipe, nominal, saldo_akhir) VALUES (?, 'setoran', 1000, 1000)",
		n.ID); err != nil {
		t.Fatal(err)
	}

	if err := svc.Hapus(ctx, n.ID, 1); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("harapkan ErrConflict, dapat %v", err)
	}
	sesudah, err := svc.Detail(ctx, n.ID)
	if err != nil {
		t.Fatalf("nasabah harus tetap ada: %v", err)
	}
	if !sesudah.Aktif {
		t.Error("status tidak boleh berubah saat hapus ditolak")
	}
}

func TestNasabahService_DaftarCariFilterPagination(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	for _, in := range []model.NasabahInput{
		{Nama: "Budi", Aktif: true},     // NSB-0001
		{Nama: "Siti", Aktif: true},     // NSB-0002
		{Nama: "Budiman", Aktif: false}, // NSB-0003
	} {
		if _, err := svc.Tambah(ctx, in, 1); err != nil {
			t.Fatal(err)
		}
	}

	kasus := []struct {
		nama       string
		filter     model.FilterNasabah
		harapTotal int
		harapBaris int
	}{
		{"semua", model.FilterNasabah{}, 3, 3},
		{"cari nama (huruf kecil)", model.FilterNasabah{Q: "budi"}, 2, 2},
		{"cari nomor rekening", model.FilterNasabah{Q: "NSB-0002"}, 1, 1},
		{"status aktif", model.FilterNasabah{Status: model.StatusAktif}, 2, 2},
		{"status nonaktif", model.FilterNasabah{Status: model.StatusNonaktif}, 1, 1},
		{"status asal-asalan dianggap semua", model.FilterNasabah{Status: "hapus"}, 3, 3},
		{"halaman 2 dengan limit 2", model.FilterNasabah{Page: 2, Limit: 2}, 3, 1},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			hal, err := svc.Daftar(ctx, k.filter)
			if err != nil {
				t.Fatal(err)
			}
			if hal.Total != k.harapTotal || len(hal.Data) != k.harapBaris {
				t.Fatalf("total=%d baris=%d, harapkan total=%d baris=%d", hal.Total, len(hal.Data), k.harapTotal, k.harapBaris)
			}
		})
	}

	hal, err := svc.Daftar(ctx, model.FilterNasabah{Page: -5, Limit: 500})
	if err != nil {
		t.Fatal(err)
	}
	if hal.Page != 1 || hal.Limit != 100 {
		t.Errorf("page/limit harus dirapikan ke 1/100, dapat %d/%d", hal.Page, hal.Limit)
	}
}

// Admin menambah nasabah sekaligus akun login (API.md §5.2).
func TestNasabahService_TambahDenganAkunLogin(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.TambahDenganAkun(ctx, model.NasabahInput{Nama: "Siti", Aktif: true},
		model.AkunNasabahInput{Email: " siti@example.com ", Password: "rahasia123"}, 1)
	if err != nil {
		t.Fatal(err)
	}

	var email, hash, role string
	var nasabahID int64
	var aktif bool
	if err := db.QueryRow("SELECT email, password_hash, role, nasabah_id, is_active FROM users WHERE nasabah_id = ?", n.ID).
		Scan(&email, &hash, &role, &nasabahID, &aktif); err != nil {
		t.Fatalf("akun login tidak dibuat: %v", err)
	}
	if email != "siti@example.com" || role != model.RoleNasabah || nasabahID != n.ID || !aktif {
		t.Errorf("akun salah: email=%q role=%q nasabah=%d aktif=%v", email, role, nasabahID, aktif)
	}
	if hash == "rahasia123" || bcrypt.CompareHashAndPassword([]byte(hash), []byte("rahasia123")) != nil {
		t.Error("password harus disimpan sebagai hash bcrypt")
	}

	d, err := svc.DetailLengkap(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if d.EmailAkun != "siti@example.com" || len(d.Mutasi) != 0 {
		t.Errorf("detail lengkap salah: %+v", d)
	}
}

// Email dobel: nasabah dan nomor rekeningnya ikut dibatalkan (satu transaksi).
func TestNasabahService_TambahEmailDobelDibatalkan(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()
	akun := model.AkunNasabahInput{Email: "budi@example.com", Password: "rahasia123"}

	if _, err := svc.TambahDenganAkun(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, akun, 1); err != nil {
		t.Fatal(err)
	}
	_, err := svc.TambahDenganAkun(ctx, model.NasabahInput{Nama: "Budi Palsu", Aktif: true}, akun, 1)
	var ve *ValidasiError
	if !errors.As(err, &ve) || ve.Field != "email" {
		t.Fatalf("harapkan ValidasiError email, dapat %v", err)
	}

	var jumlah int
	if err := db.QueryRow("SELECT COUNT(*) FROM nasabah").Scan(&jumlah); err != nil {
		t.Fatal(err)
	}
	if jumlah != 1 {
		t.Fatalf("nasabah dengan email dobel tidak boleh tersimpan, jumlah nasabah = %d", jumlah)
	}
	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Siti", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if n.NoInduk != "NSB-0002" {
		t.Fatalf("nomor rekening yang batal harus ikut dibatalkan, dapat %s", n.NoInduk)
	}
}

// T2.7: profil memakai ID dari sesi dan tidak bisa mengubah status/saldo.
func TestNasabahService_ProfilMilikSendiri(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	budi, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	siti, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Siti", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE nasabah SET saldo = 50000 WHERE id = ?", budi.ID); err != nil {
		t.Fatal(err)
	}

	u := model.User{ID: 10, Email: "budi@example.com", Role: model.RoleNasabah, NasabahID: &budi.ID, Aktif: true}
	p, err := svc.Profil(ctx, u)
	if err != nil {
		t.Fatal(err)
	}
	if p.ID != budi.ID || p.EmailAkun != "budi@example.com" {
		t.Fatalf("profil salah: %+v", p)
	}

	if err := svc.UbahProfil(ctx, u, model.ProfilInput{Nama: " Budi Santoso ", Alamat: "RT 05", NoTelp: "08123456"}); err != nil {
		t.Fatal(err)
	}
	sesudah, _ := svc.Detail(ctx, budi.ID)
	if sesudah.Nama != "Budi Santoso" || sesudah.Alamat != "RT 05" || !sesudah.Aktif ||
		sesudah.Saldo.String() != "50000" || sesudah.NoInduk != budi.NoInduk {
		t.Errorf("profil tersimpan salah / menyentuh data lain: %+v", sesudah)
	}
	lain, _ := svc.Detail(ctx, siti.ID)
	if lain.Nama != "Siti" {
		t.Errorf("profil nasabah lain ikut berubah: %+v", lain)
	}

	var ve *ValidasiError
	if err := svc.UbahProfil(ctx, u, model.ProfilInput{Nama: ""}); !errors.As(err, &ve) || ve.Field != "nama" {
		t.Errorf("harapkan ValidasiError nama, dapat %v", err)
	}
	admin := model.User{ID: 1, Username: "admin", Role: model.RoleAdmin}
	if _, err := svc.Profil(ctx, admin); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("admin tidak punya profil nasabah: harapkan ErrNotFound, dapat %v", err)
	}
}

func TestNasabahService_DetailLengkapLimaMutasiTerakhir(t *testing.T) {
	db := siapkanDBTestNasabah(t)
	svc := layananNasabahTes(db)
	ctx := context.Background()

	n, err := svc.Tambah(ctx, model.NasabahInput{Nama: "Budi", Aktif: true}, 1)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 7; i++ {
		if _, err := db.Exec(
			"INSERT INTO mutasi_saldo (nasabah_id, tipe, nominal, saldo_akhir, created_at)"+
				" VALUES (?, 'setoran', 1000, ?, DATE_ADD('2026-11-01', INTERVAL ? DAY))",
			n.ID, 1000*i, i); err != nil {
			t.Fatal(err)
		}
	}

	d, err := svc.DetailLengkap(ctx, n.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Mutasi) != 5 {
		t.Fatalf("harapkan 5 mutasi, dapat %d", len(d.Mutasi))
	}
	if d.Mutasi[0].SaldoAkhir.String() != "7000" || d.Mutasi[0].LabelTipe() != "Setoran" {
		t.Errorf("mutasi pertama harus yang terbaru: %+v", d.Mutasi[0])
	}
	if d.EmailAkun != "" {
		t.Errorf("nasabah tanpa akun: email harus kosong, dapat %q", d.EmailAkun)
	}
}
