# TESTING — Berseri

**Versi:** 2.0 (SSR)
**Terkait:** [PRD.md](./PRD.md), [API.md](./API.md), [DATABASE.md](./DATABASE.md), [SECURITY.md](./SECURITY.md), [ARCHITECTURE.md](./ARCHITECTURE.md)

---

## 1. Strategi

| Level | Cakupan | Alat | Target |
| --- | --- | --- | --- |
| Unit | Aturan bisnis service, perhitungan decimal | `go test` | ≥ 80% service |
| Integration | Handler + DB nyata (MySQL test), form POST | `go test`, `httptest`, DB `bank_sampah_test` | Semua route utama |
| Template | Render setiap halaman dengan data contoh | `go test`, `html/template` | Tidak ada error/placeholder |
| E2E manual | Alur pengguna lengkap | Browser | Semua skenario §7 |
| Non-fungsional | Responsif, a11y, performa, cetak | Lighthouse, keyboard, print preview | Lihat §9 |

## 2. Setup database test

```sql
CREATE DATABASE bank_sampah_test
  CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;
```

```bash
mysql -u root -p bank_sampah_test < db/schema.sql
mysql -u root -p bank_sampah_test < db/seed.sql
```

Konfigurasi test memakai `DB_DSN` ke `bank_sampah_test`. Setiap test yang menulis data harus membersihkan tabel:

```sql
SET FOREIGN_KEY_CHECKS = 0;
TRUNCATE mutasi_saldo;
TRUNCATE setoran_detail;
TRUNCATE setoran;
TRUNCATE pemilahan_detail;
TRUNCATE pemilahan;
TRUNCATE penjualan_detail;
TRUNCATE penjualan_pengepul;
TRUNCATE users;
TRUNCATE nasabah;
TRUNCATE jenis_sampah;
TRUNCATE counters;
TRUNCATE pengaturan;
SET FOREIGN_KEY_CHECKS = 1;
```

Gunakan `t.Cleanup` atau helper `setupTestDB(t)` yang menjalankan truncate sebelum test. **Jangan** menjalankan test DB secara paralel tanpa isolasi; CI memakai `-p 1`.

Tes database gudang (`internal/service/gudang_integration_test.go`, `internal/handler/gudang_integration_test.go`) memakai helper `internal/testutil`. Set `TEST_DB_DSN` (atau `DB_DSN`) ke database yang namanya berakhiran `_test`; tanpa env, tes dilewati. Helper mengosongkan data gudang dan memulihkan 6 jenis seed serta admin id 1 sebelum tiap tes, sehingga aman dijalankan setelah tes lain yang men-TRUNCATE. Jalankan: `go test ./... -count=1 -p 1`.

## 3. Unit test — aturan bisnis

### 3.1 Matriks kasus

| # | Kasus | Input | Hasil yang diharapkan |
| --- | --- | --- | --- |
| U-01 | Setoran tanpa tunggakan | total 21.150; tunggakan 0; saldo 15.000 | saldo 36.150; tunggakan 0; 1 mutasi `setoran` |
| U-02 | Setoran > tunggakan | total 21.150; tunggakan 10.000; saldo 15.000 | potongan 10.000; saldo 26.150; tunggakan 0; 2 mutasi |
| U-03 | Setoran < tunggakan | total 5.000; tunggakan 10.000; saldo 0 | potongan 5.000; saldo 0; tunggakan 5.000 |
| U-04 | Setoran = tunggakan | total 10.000; tunggakan 10.000; saldo 7.000 | potongan 10.000; saldo 7.000; tunggakan 0 |
| U-05 | Tarik valid | saldo 30.000; nominal 20.000 | saldo 10.000; mutasi `tarik` −20.000 |
| U-06 | Tarik tepat batas | saldo 20.000; nominal 10.000 | saldo 10.000 |
| U-07 | Tarik melanggar | saldo 30.000; nominal 20.001 | `INSUFFICIENT_BALANCE`; saldo tidak berubah |
| U-08 | Tarik nominal 0 | nominal 0 | `VALIDATION_ERROR` |
| U-09 | Iuran cukup | saldo 20.000; iuran 15.000 | saldo 5.000; tunggakan 0 |
| U-10 | Iuran kurang | saldo 5.000; iuran 15.000 | saldo 0; tunggakan 10.000 |
| U-11 | Iuran saldo 0 | saldo 0; iuran 15.000 | saldo 0; tunggakan 15.000 |
| U-12 | Iuran idempoten | jalankan 2x periode 2026-11 | run kedua tidak mengubah saldo; `sudah_diproses_sebelumnya` = 200 |
| U-13 | Pemilahan valid | campur 20; hasil 10,5 + 7; residu 2,5 | total 20; stok campur −20; hasil +17,5; residu 0 stok |
| U-14 | Pemilahan lebih berat | campur 20; hasil 18 + residu 3 | `RULE_VIOLATION` |
| U-15 | Pemilahan stok kurang | stok 10; proses 20 | `INSUFFICIENT_STOCK` |
| U-16 | Pemilahan hasil = input | hasil memakai jenis campur | `VALIDATION_ERROR` |
| U-17 | Penjualan valid | stok 120; jual 116; avg 1.300; harga 1.800 | HPP 150.800; laba 58.000; stok 4 |
| U-18 | Penjualan > stok | stok 10; jual 11 | `INSUFFICIENT_STOCK` |
| U-19 | Harga snapshot | ubah harga master setelah setoran | detail setoran tetap harga lama |
| U-20 | Rekonsiliasi | beberapa transaksi | `SUM(nominal) = saldo` |
| U-21 | Hapus nasabah bertransaksi | nasabah punya setoran | `CONFLICT`; tidak ada hard delete |
| U-22 | Hapus jenis dipakai | jenis dipakai detail | `CONFLICT` |
| U-23 | Iuran melewati nonaktif | nasabah nonaktif | tidak diproses |
| U-24 | Pembulatan | 1,005 kg × 1.300 | 1.306,50 (round half up) |
| U-25 | Soft delete | hapus nasabah tanpa transaksi | `deleted_at` terisi; list default tidak memuat |
| U-26 | Duplikat jenis setoran | dua baris jenis sama | digabung (jumlah berat); tidak ada detail ganda |
| U-27 | Duplikat jenis pemilahan/penjualan | dua baris jenis sama | `VALIDATION_ERROR` |

### 3.2 Contoh test Go — setoran & tunggakan

```go
func TestCatatSetoran_PotongTunggakan(t *testing.T) {
    ctx := context.Background()
    env := setupTestDB(t) // schema + truncate + fixture

    nasabah := env.CreateNasabah(t, model.Nasabah{
        Nama:      "Budi",
        Saldo:     decimal.RequireFromString("15000"),
        Tunggakan: decimal.RequireFromString("10000"),
    })
    kardus := env.CreateJenis(t, model.JenisSampah{
        Kode: "KRD", Nama: "Kardus", Kategori: "terpilah",
        HargaBeli: decimal.RequireFromString("1300"),
    })
    pet := env.CreateJenis(t, model.JenisSampah{
        Kode: "PET", Nama: "Botol PET", Kategori: "terpilah",
        HargaBeli: decimal.RequireFromString("3500"),
    })

    res, err := env.Setoran.CatatSetoran(ctx, model.SetoranInput{
        NasabahID: nasabah.ID,
        Items: []model.SetoranItem{
            {JenisSampahID: kardus.ID, BeratKg: decimal.RequireFromString("5.5")},
            {JenisSampahID: pet.ID, BeratKg: decimal.RequireFromString("4.0")},
        },
    }, env.AdminID)
    require.NoError(t, err)

    assertDecimal(t, "21150", res.TotalNilai)
    assertDecimal(t, "10000", res.PotonganTunggakan)
    assertDecimal(t, "11150", res.SaldoMasuk)
    assertDecimal(t, "26150", res.SaldoSesudah)
    assertDecimal(t, "0", res.TunggakanSesudah)

    mutasi := env.ListMutasi(t, nasabah.ID)
    require.Len(t, mutasi, 2)
    assert.Equal(t, "setoran", mutasi[0].Tipe)
    assert.Equal(t, "bayar_tunggakan", mutasi[1].Tipe)

    env.AssertSaldoKonsisten(t, nasabah.ID)
}
```

### 3.3 Contoh test Go — penarikan

```go
func TestTarikSaldo_BatasMinimum(t *testing.T) {
    env := setupTestDB(t)
    n := env.CreateNasabah(t, model.Nasabah{Saldo: decimal.RequireFromString("30000")})

    _, err := env.Nasabah.Tarik(context.Background(), n.ID, model.TarikInput{
        Nominal: decimal.RequireFromString("20001"),
        Metode:  "tunai",
    })
    require.Error(t, err)
    var appErr *service.AppError
    require.ErrorAs(t, err, &appErr)
    assert.Equal(t, "INSUFFICIENT_BALANCE", appErr.Code)

    after := env.GetNasabah(t, n.ID)
    assertDecimal(t, "30000", after.Saldo)
}
```

### 3.4 Contoh test Go — HPP

```go
func TestPenjualan_HPPWeightedAverage(t *testing.T) {
    env := setupTestDB(t)
    krd := env.CreateJenis(t, model.JenisSampah{
        Kode: "KRD", Kategori: "terpilah",
        StokKg:    decimal.RequireFromString("120"),
        NilaiStok: decimal.RequireFromString("156000"), // avg 1300
        HargaJual: decimal.RequireFromString("1800"),
    })

    res, err := env.Penjualan.Catat(context.Background(), model.PenjualanInput{
        NamaPengepul: "UD Jaya",
        Items: []model.PenjualanItem{{
            JenisSampahID: krd.ID,
            BeratKg:       decimal.RequireFromString("116"),
            HargaJualKg:   decimal.RequireFromString("1800"),
        }},
    }, env.AdminID)
    require.NoError(t, err)

    assertDecimal(t, "208800", res.TotalNilai)
    assertDecimal(t, "150800", res.TotalHPP)
    assertDecimal(t, "58000", res.TotalLaba)

    after := env.GetJenis(t, krd.ID)
    assertDecimal(t, "4", after.StokKg)
    assertDecimal(t, "5200", after.NilaiStok)
}
```

## 4. Integration test — HTTP form

| # | Skenario | Harapan |
| --- | --- | --- |
| I-01 | `POST /login` kredensial benar | `303`, `Set-Cookie` ada, `Location` beranda role |
| I-02 | Login salah | `401`, form dirender ulang, pesan generik |
| I-03 | `GET /admin` tanpa cookie | `303 /login?next=/admin` |
| I-04 | Nasabah `GET /admin` | `403` halaman error |
| I-05 | Nasabah `GET /nasabah/tabungan` milik sendiri | `200` |
| I-06 | `POST /admin/setoran` valid | `303 /admin/setoran/{id}?ok=created`; saldo/stok berubah |
| I-07 | `POST /admin/setoran` tanpa item | `422`, form + nilai lama |
| I-08 | `POST /admin/pemilahan` melebihi stok | `422`, form dipertahankan, pesan jelas |
| I-09 | `POST /admin/penjualan` melebihi stok | `422`, pesan jelas |
| I-10 | `POST /cron/iuran-bulanan` tanpa secret | `401` JSON |
| I-11 | Cron dengan secret, 2x | `200`; run kedua tidak mengubah saldo |
| I-12 | `POST /admin/nasabah/{id}/hapus` bertransaksi | `303 ...?err=conflict`; data tidak berubah |
| I-13 | `GET /admin/laporan` | Total = sum detail |
| I-14 | Angka form tidak valid (`berat_kg=abc`) | `422`, bukan panic |
| I-15 | `page=0` / `limit=101` | Diklem/ditolak; tidak error 500 |
| I-16 | POST dengan `Origin` asing | `403` |
| I-17 | Flash `?ok=created` | Pesan tetap muncul; teks bebas tidak dirender |
| I-18 | `GET /login` saat sudah login | `303` ke beranda role |
| I-19 | `POST /logout` | `303 /login?ok=logout`; cookie dihapus |
| I-20 | `GET /admin/jenis` setelah soft delete | Jenis terhapus tidak tampil |

Contoh:

```go
func TestSetoranEndpoint(t *testing.T) {
    env := setupHTTPTest(t)
    adminCookie := env.LoginAsAdmin(t)

    form := url.Values{}
    form.Set("nasabah_id", "1")
    form.Set("tanggal", "2026-11-02")
    form.Add("jenis_sampah_id", "1")
    form.Add("berat_kg", "5.5")

    req := httptest.NewRequest(http.MethodPost, "/admin/setoran",
        strings.NewReader(form.Encode()))
    req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
    req.AddCookie(adminCookie)
    rec := httptest.NewRecorder()

    env.Router.ServeHTTP(rec, req)

    require.Equal(t, http.StatusSeeOther, rec.Code)
    assert.Equal(t, "/admin/setoran/1?ok=created", rec.Header().Get("Location"))
}
```

Untuk validasi gagal, cek `422` dan body memuat nilai lama:

```go
require.Equal(t, http.StatusUnprocessableEntity, rec.Code)
assert.Contains(t, rec.Body.String(), `value="5.5"`)
assert.Contains(t, rec.Body.String(), "Berat harus lebih dari 0")
```

## 5. Test render template

- Render setiap halaman dengan view model contoh (tanpa DB).
- Pastikan status `200`, tidak ada error template, dan tidak ada literal `{{`.
- Uji halaman error `404`/`409`/`500`.
- Uji `auth_layout.html` untuk login/register.
- Uji `PageData.Active` menghasilkan kelas aktif yang benar.
- Uji `rupiah`, `kg`, `tanggal` menghasilkan format Indonesia.

```go
func TestRenderSemuaHalaman(t *testing.T) {
    rd := handler.NewRenderer()
    for _, page := range handler.DaftarHalaman() {
        rec := httptest.NewRecorder()
        rd.Tampil(rec, httptest.NewRequest(http.MethodGet, "/", nil), page, http.StatusOK, sampleData(page))
        require.Equal(t, http.StatusOK, rec.Code, page)
        assert.NotContains(t, rec.Body.String(), "{{", page)
    }
}
```

## 6. E2E manual — skenario

### 6.1 Admin mencatat setoran
1. Login admin.
2. Buka `/admin/setoran` → pilih nasabah dengan tunggakan.
3. Tambah 2 baris; pastikan harga terisi dan subtotal benar.
4. Periksa ringkasan: total, potongan, saldo masuk, saldo sebelum/sesudah, sisa tunggakan.
5. Simpan → redirect ke `/admin/setoran/{id}?ok=created`; nomor setoran tampil.
6. Buka `/admin/nasabah/{id}/tabungan` → dua mutasi tampil.
7. Buka `/admin/stok` → stok bertambah.

### 6.2 Nasabah menarik saldo
1. Login nasabah.
2. Buka `/nasabah/tabungan` → Tarik Saldo.
3. Isi nominal yang menyisakan < Rp10.000 → `422`, pesan jelas, nilai lama tetap.
4. Isi nominal valid → `303 ?ok=withdrawn`, saldo berkurang, mutasi muncul.

### 6.3 Iuran
1. Siapkan 3 nasabah: saldo cukup, kurang, nol.
2. Jalankan cron untuk periode.
3. Pastikan saldo/tunggakan sesuai.
4. Jalankan lagi → tidak ada perubahan.

### 6.4 Pemilahan
1. Catat setoran plastik campur.
2. Buka `/admin/pemilahan` → stok campur terlihat.
3. Isi berat melebihi stok → tombol disabled/error, server menolak.
4. Isi valid → stok campur turun, hasil naik, residu tidak masuk stok.

### 6.5 Penjualan & laporan
1. Buka `/admin/penjualan` → pilih 3 jenis, berat ≤ stok.
2. Simpan → redirect detail; stok turun.
3. Buka `/admin/laporan` → laba per jenis = pendapatan − HPP.
4. Cetak → A4 rapi.

### 6.6 Otorisasi & sesi
1. Login nasabah → buka `/admin` langsung → `403`.
2. Logout → buka `/admin` → redirect `/login?next=/admin`.
3. Ubah `session_version` di DB → request berikutnya harus login ulang.

### 6.7 Tanpa JS
1. Matikan JavaScript.
2. Login, buka setoran, isi 3 baris default, simpan → berhasil.
3. Sidebar mobile tetap dapat diakses (link biasa).
4. Grafik tidak tampil, tetapi tabel fallback tampil.

## 7. Frontend checklist

- [ ] Login/register: error inline, nilai lama dipertahankan, tombol disabled saat submit.
- [ ] Sidebar: item aktif benar, logout berfungsi (form POST).
- [ ] Semua tabel: empty state, error state, pagination.
- [ ] Semua form: `method="post"`, `action` eksplisit, label `for`.
- [ ] Modal/`<dialog>`: `Esc`, klik overlay, fokus kembali; form tetap berfungsi tanpa JS.
- [ ] Format Rupiah/kg/tanggal konsisten dengan helper Go.
- [ ] Grafik tampil dan punya label; tabel fallback ada.
- [ ] Flash hanya dari kode `ok`/`err`.
- [ ] Tidak ada `console.error` di alur normal.
- [ ] Tidak ada data pengguna dirender via `innerHTML`.

## 8. Non-fungsional

| Aspek | Cara uji | Target |
| --- | --- | --- |
| Performa halaman | `hey -n 200 -c 10` pada daftar | p95 ≤ 500 ms |
| Lighthouse | Halaman login & dashboard | Performance ≥ 85, Accessibility ≥ 90 |
| Keyboard | Tab melalui form & modal | Semua elemen tercapai, fokus terlihat |
| Responsif | 360, 768, 1280 px | Tidak ada overflow horizontal |
| Cetak | Print preview A4 | Tidak terpotong, header/footer ada |
| Rekonsiliasi | Query §7.1 DATABASE.md | 0 baris |
| Tanpa JS | Matikan JS | Alur utama tetap berfungsi |

## 9. CI

```yaml
# .github/workflows/ci.yml
name: ci
on: [push, pull_request]
jobs:
  test:
    runs-on: ubuntu-latest
    services:
      mysql:
        image: mysql:8.0
        env:
          MYSQL_ROOT_PASSWORD: root
          MYSQL_DATABASE: bank_sampah_test
        ports: ["3306:3306"]
        options: >-
          --health-cmd="mysqladmin ping -h 127.0.0.1 -proot"
          --health-interval=5s --health-timeout=5s --health-retries=20
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-go@v5
        with: { go-version: "1.22" }
      - run: gofmt -l . && test -z "$(gofmt -l .)"
      - run: go vet ./...
      - run: mysql -h 127.0.0.1 -uroot -proot bank_sampah_test < db/schema.sql
      - run: mysql -h 127.0.0.1 -uroot -proot bank_sampah_test < db/seed.sql
      - run: go test -race -p 1 ./...
        env:
          DB_DSN: root:root@tcp(127.0.0.1:3306)/bank_sampah_test?parseTime=true&loc=UTC
          SESSION_SECRET: test-session-secret-32-bytes-minimum
          CRON_SECRET: test-cron-secret
```

`-p 1` mencegah paket test berjalan paralel dan saling menghapus data di DB test yang sama.

## 10. Kriteria rilis

- [ ] Semua unit & integration test lulus.
- [ ] Semua template render tanpa error.
- [ ] Semua skenario E2E manual lulus.
- [ ] Query rekonsiliasi 0 baris.
- [ ] Tidak ada temuan keamanan kritis ([SECURITY.md](./SECURITY.md)).
- [ ] Lighthouse accessibility ≥ 90.
- [ ] Dokumentasi diperbarui.
