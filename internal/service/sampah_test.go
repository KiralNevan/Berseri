package service

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

// ---------------------------------------------------------------- tanpa database

func TestValidasiJenis(t *testing.T) {
	valid := model.JenisInput{Kode: "pet", Nama: "Botol PET", Kategori: "terpilah", HargaBeli: "3500", HargaJual: "4500,50"}
	kasus := []struct {
		nama       string
		ubah       func(*model.JenisInput)
		baru       bool
		fieldSalah []string
	}{
		{"valid (kode huruf kecil & koma desimal diterima)", func(*model.JenisInput) {}, true, nil},
		{"harga nol boleh", func(in *model.JenisInput) { in.HargaJual = "0" }, true, nil},
		{"kode 1 huruf", func(in *model.JenisInput) { in.Kode = "P" }, true, []string{"kode"}},
		{"kode 21 huruf", func(in *model.JenisInput) { in.Kode = strings.Repeat("A", 21) }, true, []string{"kode"}},
		{"kode ada spasi/simbol", func(in *model.JenisInput) { in.Kode = "PE-T" }, true, []string{"kode"}},
		{"kode diabaikan saat edit", func(in *model.JenisInput) { in.Kode = "" }, false, nil},
		{"nama 51 huruf", func(in *model.JenisInput) { in.Nama = strings.Repeat("a", 51) }, true, []string{"nama"}},
		{"kategori asing", func(in *model.JenisInput) { in.Kategori = "logam" }, true, []string{"kategori"}},
		{"harga negatif", func(in *model.JenisInput) { in.HargaBeli = "-1" }, true, []string{"harga_beli"}},
		{"harga 3 desimal", func(in *model.JenisInput) { in.HargaBeli = "1.005" }, true, []string{"harga_beli"}},
		{"harga bukan angka", func(in *model.JenisInput) { in.HargaJual = "Rp1.000" }, true, []string{"harga_jual"}},
		{"harga melebihi DECIMAL(10,2)", func(in *model.JenisInput) { in.HargaJual = "100000000" }, true, []string{"harga_jual"}},
		{"semua kosong", func(in *model.JenisInput) { *in = model.JenisInput{} }, true,
			[]string{"kode", "nama", "kategori", "harga_beli", "harga_jual"}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			in := valid
			k.ubah(&in)
			errs := ValidasiJenis(in, k.baru)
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

func TestValidasiAkunNasabah(t *testing.T) {
	kasus := []struct {
		nama       string
		akun       model.AkunNasabahInput
		fieldSalah []string
	}{
		{"tanpa akun", model.AkunNasabahInput{}, nil},
		{"akun valid", model.AkunNasabahInput{Email: "budi@example.com", Password: "rahasia123"}, nil},
		{"email tanpa password", model.AkunNasabahInput{Email: "budi@example.com"}, []string{"password"}},
		{"password tanpa email", model.AkunNasabahInput{Password: "rahasia123"}, []string{"email"}},
		{"email salah format", model.AkunNasabahInput{Email: "budi@", Password: "rahasia123"}, []string{"email"}},
		{"password 73 karakter", model.AkunNasabahInput{Email: "a@b.co", Password: strings.Repeat("x", 73)}, []string{"password"}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			errs := ValidasiAkunNasabah(k.akun)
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

// ---------------------------------------------------------------- dengan database

// siapkanDBTestJenis memakai database tes yang sama dengan tes nasabah, lalu
// mengosongkan juga tabel transaksi gudang dan jenis_sampah.
func siapkanDBTestJenis(t *testing.T) *sql.DB {
	t.Helper()
	db := siapkanDBTestNasabah(t)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	conn, err := db.Conn(ctx)
	if err != nil {
		t.Fatalf("koneksi db tes: %v", err)
	}
	defer conn.Close()
	for _, q := range []string{
		"SET FOREIGN_KEY_CHECKS = 0",
		"TRUNCATE pemilahan_detail", "TRUNCATE pemilahan",
		"TRUNCATE penjualan_detail", "TRUNCATE penjualan_pengepul",
		"TRUNCATE jenis_sampah",
		"SET FOREIGN_KEY_CHECKS = 1",
	} {
		if _, err := conn.ExecContext(ctx, q); err != nil {
			t.Fatalf("%s: %v", q, err)
		}
	}
	return db
}

func layananJenisTes(db *sql.DB) *SampahService {
	return &SampahService{DB: db, Repo: &repository.SampahRepo{DB: db}}
}

func jenisBaru(kode string) model.JenisInput {
	return model.JenisInput{Kode: kode, Nama: "Jenis " + kode, Kategori: model.KategoriTerpilah,
		HargaBeli: "1300", HargaJual: "1800", Aktif: true}
}

func TestSampahService_TambahKodeUnik(t *testing.T) {
	db := siapkanDBTestJenis(t)
	svc := layananJenisTes(db)
	ctx := context.Background()

	j, err := svc.Tambah(ctx, jenisBaru(" krd "), 1)
	if err != nil {
		t.Fatal(err)
	}
	if j.Kode != "KRD" || j.HargaBeli.String() != "1300" || !j.StokKg.IsZero() || !j.NilaiStok.IsZero() {
		t.Fatalf("data tersimpan salah: %+v", j)
	}

	// Kode sama (beda huruf besar/kecil) ditolak di field kode.
	_, err = svc.Tambah(ctx, jenisBaru("Krd"), 1)
	var ve *ValidasiError
	if !errors.As(err, &ve) || ve.Field != "kode" {
		t.Fatalf("harapkan ValidasiError kode, dapat %v", err)
	}

	// Kode milik jenis yang sudah dihapus tetap tidak bisa dipakai ulang.
	if err := svc.Hapus(ctx, j.ID, 1); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Tambah(ctx, jenisBaru("KRD"), 1); !errors.As(err, &ve) || ve.Field != "kode" {
		t.Fatalf("kode jenis terhapus: harapkan ValidasiError kode, dapat %v", err)
	}
}

// Snapshot aman: mengubah harga master tidak mengubah harga di transaksi lama,
// dan stok tidak ikut berubah lewat form.
func TestSampahService_UbahHargaTidakMengubahSnapshot(t *testing.T) {
	db := siapkanDBTestJenis(t)
	svc := layananJenisTes(db)
	ctx := context.Background()

	j, err := svc.Tambah(ctx, jenisBaru("KRD"), 1)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.Exec("UPDATE jenis_sampah SET stok_kg = 10, nilai_stok = 13000 WHERE id = ?", j.ID); err != nil {
		t.Fatal(err)
	}
	isiSetoranTes(t, db, j.ID, "1300.00")

	in := j.Input()
	in.Nama, in.HargaBeli, in.HargaJual = "Kardus", "1500", "2000.50"
	if err := svc.Ubah(ctx, j.ID, in, 1); err != nil {
		t.Fatal(err)
	}

	sesudah, err := svc.Detail(ctx, j.ID)
	if err != nil {
		t.Fatal(err)
	}
	if sesudah.Nama != "Kardus" || sesudah.HargaBeli.String() != "1500" || sesudah.HargaJual.String() != "2000.5" {
		t.Errorf("perubahan tidak tersimpan: %+v", sesudah)
	}
	if sesudah.Kode != "KRD" || sesudah.StokKg.String() != "10" || sesudah.NilaiStok.String() != "13000" {
		t.Errorf("kode/stok/nilai stok tidak boleh berubah: %+v", sesudah)
	}

	var hargaLama string
	if err := db.QueryRow("SELECT harga_per_kg FROM setoran_detail WHERE jenis_sampah_id = ?", j.ID).Scan(&hargaLama); err != nil {
		t.Fatal(err)
	}
	if hargaLama != "1300.00" {
		t.Errorf("snapshot harga setoran lama berubah menjadi %s", hargaLama)
	}

	// Kirim data yang sama persis lagi tetap sukses.
	if err := svc.Ubah(ctx, j.ID, in, 1); err != nil {
		t.Fatalf("ubah tanpa perubahan harus sukses, dapat %v", err)
	}
	if err := svc.Ubah(ctx, 9999, in, 1); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("ubah id tidak ada: harapkan ErrNotFound, dapat %v", err)
	}
}

func TestSampahService_JenisDipakaiTidakBolehDihapusAtauGantiKategori(t *testing.T) {
	db := siapkanDBTestJenis(t)
	svc := layananJenisTes(db)
	ctx := context.Background()

	j, err := svc.Tambah(ctx, jenisBaru("PET"), 1)
	if err != nil {
		t.Fatal(err)
	}
	isiSetoranTes(t, db, j.ID, "3500.00")

	if err := svc.Hapus(ctx, j.ID, 1); !errors.Is(err, model.ErrConflict) {
		t.Fatalf("hapus jenis terpakai: harapkan ErrConflict, dapat %v", err)
	}

	in := j.Input()
	in.Kategori = model.KategoriCampur
	var ve *ValidasiError
	if err := svc.Ubah(ctx, j.ID, in, 1); !errors.As(err, &ve) || ve.Field != "kategori" {
		t.Fatalf("ganti kategori jenis terpakai: harapkan ValidasiError kategori, dapat %v", err)
	}

	// Menonaktifkan tetap boleh.
	in = j.Input()
	in.Aktif = false
	if err := svc.Ubah(ctx, j.ID, in, 1); err != nil {
		t.Fatalf("nonaktifkan jenis terpakai harus boleh: %v", err)
	}
	aktif, err := svc.DaftarAktif(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(aktif) != 0 {
		t.Errorf("jenis nonaktif tidak boleh muncul di katalog: %+v", aktif)
	}
}

func TestSampahService_HapusTanpaTransaksiDanFilter(t *testing.T) {
	db := siapkanDBTestJenis(t)
	svc := layananJenisTes(db)
	ctx := context.Background()

	krd, _ := svc.Tambah(ctx, jenisBaru("KRD"), 1)
	plc := jenisBaru("PLC")
	plc.Nama, plc.Kategori = "Plastik Campur", model.KategoriCampur
	if _, err := svc.Tambah(ctx, plc, 1); err != nil {
		t.Fatal(err)
	}
	nonaktif := jenisBaru("BSI")
	nonaktif.Nama, nonaktif.Aktif = "Besi", false
	if _, err := svc.Tambah(ctx, nonaktif, 1); err != nil {
		t.Fatal(err)
	}

	kasus := []struct {
		nama   string
		filter model.FilterJenis
		harap  int
	}{
		{"semua", model.FilterJenis{}, 3},
		{"kategori campur", model.FilterJenis{Kategori: "campur"}, 1},
		{"cari nama", model.FilterJenis{Q: "plastik"}, 1},
		{"cari kode", model.FilterJenis{Q: "bsi"}, 1},
		{"aktif saja", model.FilterJenis{Aktif: "1"}, 2},
		{"nonaktif saja", model.FilterJenis{Aktif: "0"}, 1},
		{"filter asal dianggap semua", model.FilterJenis{Kategori: "x", Aktif: "ya"}, 3},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			data, err := svc.Daftar(ctx, k.filter)
			if err != nil {
				t.Fatal(err)
			}
			if len(data) != k.harap {
				t.Fatalf("harapkan %d jenis, dapat %d", k.harap, len(data))
			}
		})
	}

	if err := svc.Hapus(ctx, krd.ID, 1); err != nil {
		t.Fatal(err)
	}
	data, _ := svc.Daftar(ctx, model.FilterJenis{})
	if len(data) != 2 {
		t.Errorf("jenis terhapus tidak boleh muncul di daftar, dapat %d baris", len(data))
	}
	if _, err := svc.Detail(ctx, krd.ID); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("detail jenis terhapus: harapkan ErrNotFound, dapat %v", err)
	}
	if err := svc.Hapus(ctx, krd.ID, 1); !errors.Is(err, model.ErrNotFound) {
		t.Errorf("hapus dua kali: harapkan ErrNotFound, dapat %v", err)
	}
}

// isiSetoranTes membuat satu setoran + detail langsung lewat SQL (meniru hasil
// service setoran anggota C) untuk jenis tertentu.
func isiSetoranTes(t *testing.T, db *sql.DB, jenisID int64, harga string) {
	t.Helper()
	res, err := db.Exec("INSERT INTO nasabah (no_induk, nama) VALUES (CONCAT('TES-', ?), 'Penyetor')", jenisID)
	if err != nil {
		t.Fatal(err)
	}
	nasabahID, _ := res.LastInsertId()
	res, err = db.Exec(
		"INSERT INTO setoran (nasabah_id, no_setoran, total_nilai, saldo_masuk) VALUES (?, CONCAT('STR-TES-', ?), ?, ?)",
		nasabahID, jenisID, harga, harga)
	if err != nil {
		t.Fatal(err)
	}
	setoranID, _ := res.LastInsertId()
	if _, err := db.Exec(
		"INSERT INTO setoran_detail (setoran_id, jenis_sampah_id, berat_kg, harga_per_kg, subtotal) VALUES (?, ?, 1, ?, ?)",
		setoranID, jenisID, harga, harga); err != nil {
		t.Fatal(err)
	}
}
