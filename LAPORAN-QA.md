# LAPORAN QA — Berseri

**Tanggal audit:** 23 November 2026
**Commit dasar:** `d9fbacf` (+ perubahan QA Stream E yang belum di-commit)
**Lingkungan:** Windows, Go 1.26.6, MySQL 8.0 (Docker `berseri-db-1`), Chrome headless + Lighthouse
**Ruang lingkup:** Fase 5–6 (Stream E) dan verifikasi regresi lintas domain
**Dokumen terkait:** [TESTING.md](./TESTING.md), [SECURITY.md](./SECURITY.md), [RENCANA-E.md](./RENCANA-E.md), [README.md](./README.md)

---

## 1. Ringkasan

| Area | Status | Bukti |
| --- | --- | --- |
| Format, vet, build, unit/integration/render test | **Lulus** | `gofmt -l .` kosong; `go vet`, `go build`, `go test`, `go test -race -p 1` hijau |
| Unit test aturan bisnis U-01–U-27 | **27/27 lulus** | §3 |
| Integration HTTP I-01–I-20 | **Lulus; 3 skenario diverifikasi live/parsial** | §4 |
| Audit keamanan | **0 temuan kritis**; 2 temuan diperbaiki, 2 informasional terbuka | §5 |
| Lighthouse | Login **Perf 100 / A11y 97**; Dashboard **Perf 100 / A11y 100** | §6.1 |
| Responsif 360/768/1280 px | **Lulus**, tanpa overflow halaman | §6.2 |
| Cetak A4 | **Lulus**, 1 halaman, header periode + tanggal cetak, navigasi hilang | §6.3 |
| Tanpa JavaScript | **Lulus**, grafik diganti tabel fallback | §6.4 |
| Seed demo + rekonsiliasi | **Lulus**, saldo/stok/laba konsisten, idempoten | §7 |
| Quick start dari DB baru | **Lulus** | §7.3 |
| UAT bersama pengurus | **Belum dijalankan** — menunggu pengurus | §8 |

**Kesimpulan:** seluruh acceptance teknis Stream E terpenuhi. Satu-satunya gerbang yang belum bisa ditutup adalah UAT dan tanda tangan pengurus (T6.10), karena membutuhkan manusia di luar sesi ini.

---

## 2. Verifikasi build & test

Dijalankan 23 November 2026:

```bash
gofmt -l .                    # tidak ada output
go vet ./...                  # lulus
go build ./...                # lulus
go test ./...                 # lulus
go test -race -p 1 ./...      # lulus
```

Tes berjalan tanpa DB eksternal (repository/service memakai store in-memory dan fake). Verifikasi DB nyata dilakukan terpisah di §7.

---

## 3. Matriks U-01–U-27

Semua kasus lulus otomatis. Nama tes mengacu pada `internal/service/*_test.go` dan `internal/handler/*_test.go`.

| Kasus | Ringkasan | Status | Bukti |
| --- | --- | --- | --- |
| U-01 | Setoran tanpa tunggakan | Lulus | `TestSetoran_PotongTunggakan_U01_U04/U-01_tanpa_tunggakan` |
| U-02 | Setoran > tunggakan | Lulus | `TestSetoran_PotongTunggakan_U01_U04/U-02_setoran_>_tunggakan` |
| U-03 | Setoran < tunggakan | Lulus | `TestSetoran_PotongTunggakan_U01_U04/U-03_setoran_<_tunggakan` |
| U-04 | Setoran = tunggakan | Lulus | `TestSetoran_PotongTunggakan_U01_U04/U-04_setoran_=_tunggakan` |
| U-05 | Tarik valid | Lulus | `TestPenarikan_U05_U08` |
| U-06 | Tarik tepat batas | Lulus | `TestPenarikan_U05_U08` |
| U-07 | Tarik melanggar batas | Lulus | `TestPenarikan_U05_U08` |
| U-08 | Tarik nominal 0 | Lulus | `TestPenarikan_U05_U08` |
| U-09 | Iuran saldo cukup | Lulus | `TestIuran_U09_U12_U23` |
| U-10 | Iuran saldo kurang | Lulus | `TestIuran_U09_U12_U23` |
| U-11 | Iuran saldo 0 | Lulus | `TestIuran_U09_U12_U23` |
| U-12 | Iuran idempoten | Lulus | `TestIuran_U09_U12_U23` (run kedua `TotalDipotong=0`; `SudahDiprosesSebelumnya=3`, diskalakan dari 200) |
| U-13 | Pemilahan valid | Lulus | `TestTestingMD_U13_PemilahanValid`, `TestPemilahanService_Sukses`, `TestHitungPemilahan_Sukses` |
| U-14 | Pemilahan lebih berat | Lulus | `TestHitungPemilahan_Gagal/total_melebihi` |
| U-15 | Pemilahan stok kurang | Lulus | `TestHitungPemilahan_Gagal/stok_kurang`, `TestPemilahanService_GagalValidasiTidakMengubahApaPun` |
| U-16 | Hasil pemilahan memakai jenis campur | Lulus | `TestHitungPemilahan_Gagal/hasil_campur` |
| U-17 | Penjualan valid (HPP & laba) | Lulus | `TestTestingMD_U17_PenjualanValid`, `TestPenjualanService_Sukses_U17`, `TestHitungPenjualan_Sukses` |
| U-18 | Penjualan melebihi stok | Lulus | `TestHitungPenjualan_Gagal/stok_kurang`, `TestPenjualanService_StokKurangTidakMengubahApaPun` |
| U-19 | Snapshot harga | Lulus | `TestSetoran_Snapshot_Duplikat_Pembulatan_Counter`, `TestSampahService_UbahHargaTidakMengubahSnapshot`, `TestPenjualan_DetailMenampilkanSnapshot` |
| U-20 | Rekonsiliasi saldo | Lulus | `TestRekonsiliasiSaldo_U20` + query DB nyata 0 selisih (§7.2) |
| U-21 | Hapus nasabah bertransaksi | Lulus | `TestNasabahService_HapusBertransaksiKonflik`, `TestNasabahHapus` |
| U-22 | Hapus jenis yang dipakai | Lulus | `TestSampahService_JenisDipakaiTidakBolehDihapusAtauGantiKategori` |
| U-23 | Iuran melewati nasabah nonaktif | Lulus | `TestIuran_U09_U12_U23` |
| U-24 | Pembulatan half-up | Lulus | `TestSetoran_Snapshot_Duplikat_Pembulatan_Counter` — `(0,75+0,50) × 1.305,50 = 1.631,875 → 1.631,88` |
| U-25 | Soft delete master | Lulus | `TestNasabahService_HapusTanpaTransaksi`, `TestSampahService_HapusTanpaTransaksiDanFilter` |
| U-26 | Duplikat jenis setoran digabung | Lulus | `TestSetoran_Snapshot_Duplikat_Pembulatan_Counter` — dua baris menjadi satu detail 1,25 kg |
| U-27 | Duplikat jenis pemilahan/penjualan ditolak | Lulus | `TestHitungPemilahan_Gagal/hasil_duplikat`, `TestHitungPenjualan_Gagal/jenis_duplikat` |

---

## 4. Integration test HTTP (pendukung)

| Kasus | Status | Bukti |
| --- | --- | --- |
| I-01 login benar | Lulus | `TestLoginSukses`; live: `303 → /admin`, `Set-Cookie` ada |
| I-02 login salah | Lulus | `TestLoginSalah` (`401`, pesan generik) |
| I-03 `/admin` tanpa cookie | Lulus | `TestGudangRoute_AksesPerPeran`; live: `303 → /login?next=%2Fadmin%2F` |
| I-04 nasabah ke `/admin` | Lulus | `TestGudangRoute_AksesPerPeran`, `TestMasterHakAkses`; live `403` |
| I-05 nasabah akses tabungan sendiri | Lulus | `TestBerandaNasabah`, `TestProfilMemakaiIDDariSesi` |
| I-06 setoran valid | Lulus | `TestSetoranEndpoint_I06_I07_I14` |
| I-07 setoran tanpa item | Lulus | `TestSetoranEndpoint_I06_I07_I14` |
| I-08 pemilahan melebihi stok | Lulus | `TestPemilahan_AturanBisnisRender422`, `TestPemilahanService_GagalValidasiTidakMengubahApaPun` |
| I-09 penjualan melebihi stok | Lulus | `TestPenjualan_StokKurangRender422DenganNamaJenis` |
| I-10 cron tanpa secret | Lulus | `TestCronDanAdminIuran_I10_I11`; live `401` |
| I-11 cron dengan secret 2× | Lulus | `TestCronDanAdminIuran_I10_I11`, `TestIuran_U09_U12_U23` |
| I-12 hapus nasabah bertransaksi | Lulus | `TestNasabahHapus` (`303 …?err=conflict`) |
| I-13 total laporan = Σ detail | Lulus (parsial) | `TestHitungPenjualan_LabaHeaderSamaDenganJumlahDetail`, `TestGudang_InvarianLabaHeaderDanStokTidakNegatif`, query DB 0 selisih; belum ada assert HTTP tunggal |
| I-14 angka form tidak valid | Lulus | `TestSetoranEndpoint_I06_I07_I14` |
| I-15 `page=0` / `limit=101` | Lulus | `TestHitungPaging`; live `200`, tampil “Halaman 1 dari 1” |
| I-16 Origin asing | Lulus (live) | POST dengan `Origin: https://evil.example` → `403` |
| I-17 flash injection | Lulus | `TestPemilahan_FlashSetelahRedirect`; live `?ok=<script>` tidak dirender |
| I-18 GET login saat sudah login | Lulus | `TestFormLoginSudahLoginRedirect` |
| I-19 logout | Lulus | `TestLogoutHapusCookie` |
| I-20 jenis terhapus tidak tampil | Lulus | `TestSampahService_HapusTanpaTransaksiDanFilter`, `TestJenisFilterDiteruskan` |

---

## 5. Audit keamanan

### 5.1 Temuan

| ID | Severity | Temuan | Bukti | Perbaikan | Status |
| --- | --- | --- | --- | --- | --- |
| QA-01 | Rendah | Halaman login tidak punya landmark `<main>`; Lighthouse A11y 97 (target ≥90) | Lighthouse `landmark-one-main` | Rekomendasi: bungkus `.auth-panel` dengan `<main>` di `templates/auth_layout.html` (milik A) | Terbuka; pemilik A |
| QA-02 | Sedang | POST body 2 MB menghasilkan `500`, bukan `413` | Live sebelum perbaikan | `internal/handler/errors.go` memetakan `*http.MaxBytesError` → `413`; tes regresi `TestGagalMemetakanStatus`; live retest `413` | **Diperbaiki** |
| QA-03 | Rendah | README masih menyatakan proyek berhenti di Fase 0 | Review dokumen | README diperbarui (T6.9) | **Diperbaiki** |
| QA-04 | Rendah | Cetak laporan tidak menampilkan periode & tanggal cetak | PDF print | `.print-header` + `TanggalCetak` di template/model | **Diperbaiki** |
| QA-05 | Info | Dependensi tertinggal; `govulncheck` gagal karena `sum.golang.org` stream error | `go list -m -u all` | Buat branch upgrade terpisah (`mysql v1.8.1 → v1.10.x`, `decimal v1.4.0 → v1.6.x`, `x/crypto`, `x/net`) | Terbuka |
| QA-06 | Info | Kredensial demo ada di seed/README | `cmd/seed`, README | Aman untuk dev; checklist produksi mewajibkan ganti/nonaktifkan | Diterima (dev) |

### 5.2 Checklist SECURITY.md §7

Rincian bukti per item ada di [SECURITY.md](./SECURITY.md) §7a. Ringkasan:

| Item | Status |
| --- | --- |
| Query parameterized | ✅ diverifikasi (tidak ada `Sprintf` + SQL) |
| Tidak ada `template.HTML`/`template.JS` dengan data pengguna | ✅ (JS hanya `json.Marshal` grafik) |
| Tidak ada `innerHTML` dengan data pengguna | ✅ |
| Header keamanan & CSP tanpa CDN | ✅ live |
| Rate limit login/register | ✅ live `429` |
| Origin check POST | ✅ live `403` |
| `next` hanya path internal | ✅ live open redirect diabaikan |
| Error 500 tanpa stack trace | ✅ tes handler |
| Log tanpa password/cookie | ✅ review kode |
| Otorisasi lintas peran & kepemilikan | ✅ tes + live `403` |
| Rekonsiliasi saldo 0 selisih | ✅ DB nyata |
| `COOKIE_SECURE=true` + TLS | ⏳ produksi |
| Secret acak non-default | ⏳ produksi |
| Akun demo diganti | ⏳ produksi |
| MySQL user aplikasi non-root | ⏳ produksi |
| Backup & uji restore | ⏳ operasional |
| Dependensi diperbarui / tanpa CVE kritis | ⏳ `govulncheck` terblokir |

### 5.3 Probe live

| Uji | Ekspektasi | Hasil |
| --- | --- | --- |
| Nasabah `GET /admin/` | `403` | `403` |
| POST `Origin` asing | `403` | `403` |
| Cron tanpa/salah secret | `401` | `401` |
| `PUT /admin/setoran` | `405` | `405` |
| XSS pada `q` | teks ter-escape | ter-escape |
| Flash `?ok=<script>` | diabaikan | diabaikan |
| Open redirect `?next=https://evil` | diabaikan | redirect internal |
| `/.env`, `/db/schema.sql` | tidak tersedia | `404` |
| Body 2 MB | `413` | `413` (setelah perbaikan) |
| Cookie sesi | `HttpOnly; SameSite=Lax`; `Secure` bila produksi | sesuai |
| Rate limit login | `429` setelah batas | `429` |

### 5.4 Rekonsiliasi DB nyata

```text
rekonsiliasi saldo (saldo vs SUM(mutasi)) : 0 baris
laba header vs SUM(laba detail)           : 0 baris
stok/nilai stok negatif                   : 0 baris
```

---

## 6. Aksesibilitas, responsif, cetak, tanpa JS

### 6.1 Lighthouse

| Halaman | Performance | Accessibility | Catatan |
| --- | --- | --- | --- |
| `/login` | 100 | **97** | `landmark-one-main` (QA-01); target ≥90 terpenuhi |
| `/admin/` (terautentikasi) | 100 | **100** | — |

Lighthouse dashboard dijalankan pada Chrome yang sudah memiliki cookie sesi (`--port=9224 --disable-storage-reset`), karena header cookie manual tidak dihormati oleh Lighthouse.

### 6.2 Responsif

Diuji pada 360, 768, dan 1280 px untuk dashboard, laporan, stok, dan pengaturan:

| Halaman | 360 px | 768 px | 1280 px |
| --- | --- | --- | --- |
| Dashboard | tanpa overflow; KPI 1 kolom | KPI 3 kolom | KPI 4 kolom |
| Laporan | tanpa overflow; tabel scroll internal (286/507 px) | KPI 3 kolom | KPI 4 kolom |
| Stok/Pengaturan | tanpa overflow | — | — |

Nilai `documentElement.scrollWidth == innerWidth` pada semua kombinasi. Tabel lebar memakai `.table-wrap` dengan scroll horizontal internal.

### 6.3 Cetak A4

PDF dihasilkan dari Chrome `Page.printToPDF` dengan `preferCSSPageSize`:

- **1 halaman A4**.
- Header: `Laporan Keuangan`, `Bank Sampah Berseri`, `Periode: November 2026 · Dicetak: 23 Nov 2026 19:33`.
- KPI, tabel per jenis, total, dan tabel fallback grafik tercetak.
- Sidebar, topbar, filter bulan, dan tombol “Cetak Laporan” tidak tercetak.
- Tidak ada data terpotong.

### 6.4 Keyboard

Traversal Tab pada `/admin/pengaturan` mencapai dan melewati:

`Lewati ke konten` → brand → seluruh menu sidebar → `Keluar` → tombol buka/tutup sidebar → `iuran_nominal` → `min_saldo` → `min_setoran_kg` → `Simpan pengaturan` → `Batal` → kembali ke awal.

Setiap fokus terlihat (cincin `box-shadow` 3 px `rgba(76,195,138,.45)`). Tidak ada `<dialog>` kustom; konfirmasi memakai `window.confirm` bawaan sehingga `Esc` ditangani browser.

### 6.5 Tanpa JavaScript

Diuji nyata dengan CDP `Emulation.setScriptExecutionDisabled`:

| Halaman | `window.Chart` | Chart box | Fallback | Baris fallback |
| --- | --- | --- | --- | --- |
| Laporan | `undefined` | tersembunyi | **tampil** | 3 |
| Dashboard | `undefined` | tersembunyi (2) | **tampil** (2) | 7 dan 5 |

Dengan JS aktif, `Chart.js` dimuat hanya di dashboard, laporan, dan beranda nasabah; chart tampil tanpa error console dan fallback disembunyikan.

---

## 7. Seed demo & verifikasi angka

### 7.1 Isi seed

`cmd/seed/demo.go` menambah:

- 3 nasabah demo,
- 7 setoran tersebar pada 3 bulan,
- 2 penjualan,
- stok hasil setoran/pemilahan.

Semua perubahan saldo/stok dilakukan lewat service domain dalam transaksi, bukan SQL langsung. Seed idempoten: jika `setoran` sudah terisi, seluruh blok dilewati.

### 7.2 Angka vs query SQL (DB `bank_sampah`)

| Metrik | Nilai UI/seed | Query SQL | Selisih |
| --- | --- | --- | --- |
| Pendapatan November | `Rp 155.105` | `155.105,00` | 0 |
| HPP November | `Rp 122.020` | `122.020,00` | 0 |
| Laba November | `Rp 33.085` | `33.085,00` | 0 |
| Margin | `21,33%` | `33.085 / 155.105` | 0 |
| Total stok | `131,34 kg` | `131,34` | 0 |
| Nilai stok | `Rp 278.806` | `278.806,00` | 0 |
| Total saldo | `Rp 485.950` | `485.950,00` | 0 |
| Tunggakan | `Rp 0` | `0,00` | 0 |
| Rekonsiliasi | — | 0 baris | 0 |
| Laba header vs detail | — | 0 baris | 0 |

### 7.3 Quick start dari DB baru

Diverifikasi pada database terpisah `bank_sampah_qa`:

1. `CREATE DATABASE bank_sampah_qa …`
2. `db/schema.sql` → 6 jenis sampah, 5 pengaturan.
3. `db/seed.sql` → master data.
4. `go run ./cmd/seed` → akun + data demo; **exit 0**.
5. `go run ./cmd/seed` kedua → “sudah ada, dilewati”; **exit 0**.
6. `go run ./cmd/web` (port 8092) → `/healthz` `200`.
7. Login `admin/admin123` → `303 /admin`.
8. `/admin/` `200`; `/admin/laporan?bulan=2026-11` `200` dan memuat `Rp 155.105`, `Rp 122.020`, `Rp 33.085`, `21,33%`.

Database uji dihapus setelah verifikasi.

---

## 8. UAT dengan pengurus (T6.10)

Skenario disiapkan dari [TESTING.md](./TESTING.md) §6. **Belum dijalankan** karena membutuhkan pengurus.

| # | Skenario | Langkah inti | Hasil diharapkan | Hasil aktual | Status |
| --- | --- | --- | --- | --- | --- |
| UAT-1 | Admin mencatat setoran | Pilih nasabah bertunggakan → 2 baris → simpan | Redirect detail; nomor setoran; mutasi & stok bertambah | — | Siap |
| UAT-2 | Nasabah menarik saldo | Nominal yang menyisakan < Rp10.000 → lalu nominal valid | `422` dengan pesan; lalu `303`, saldo & mutasi berubah | — | Siap |
| UAT-3 | Iuran bulanan | 3 nasabah (cukup/kurang/nol) → jalankan cron 2× | Saldo/tunggakan sesuai; run kedua tidak berubah | — | Siap |
| UAT-4 | Pemilahan | Setoran campur → proses melebihi stok → proses valid | Ditolak `422`; lalu stok campur turun, hasil naik, residu tidak masuk stok | — | Siap |
| UAT-5 | Penjualan & laporan | Jual 3 jenis → buka laporan → cetak | Laba = pendapatan − HPP; cetak A4 rapi | — | Siap |
| UAT-6 | Otorisasi & sesi | Nasabah buka `/admin`; logout; ubah `session_version` | `403`; redirect login; sesi lama invalid | — | Siap |
| UAT-7 | Tanpa JS | Matikan JS → login → isi setoran 3 baris → simpan | Berhasil; grafik diganti tabel fallback | — | Siap |

### Persetujuan pengurus

| Nama | Jabatan | Tanggal | Tanda tangan |
| --- | --- | --- | --- |
|  |  |  |  |
|  |  |  |  |

---

## 9. Screenshot

Diambil 23 November 2026 setelah perbaikan kontras dan header cetak:

| File | Isi |
| --- | --- |
| [`docs/screenshots/login.png`](./docs/screenshots/login.png) | Halaman login |
| [`docs/screenshots/dashboard.png`](./docs/screenshots/dashboard.png) | Dashboard admin (5 KPI, 2 grafik, setoran terbaru) |
| [`docs/screenshots/laporan.png`](./docs/screenshots/laporan.png) | Laporan keuangan November 2026 |
| [`docs/screenshots/stok.png`](./docs/screenshots/stok.png) | Stok gudang |
| [`docs/screenshots/pengaturan.png`](./docs/screenshots/pengaturan.png) | Pengaturan |
| [`docs/screenshots/nasabah-beranda.png`](./docs/screenshots/nasabah-beranda.png) | Beranda nasabah |
| [`docs/screenshots/qa-browser.json`](./docs/screenshots/qa-browser.json) | Diagnostik responsif, chart, console |

---

## 10. Celah & tindak lanjut

1. **UAT pengurus (T6.10)** — belum dijalankan; perlu jadwal dan tanda tangan.
2. **QA-01 landmark login** — perbaikan satu baris di `templates/auth_layout.html` (pemilik A).
3. **Dependensi & `govulncheck`** — `sum.golang.org` stream error; jadwalkan upgrade di branch terpisah dan ulangi pemindaian.
4. **CI GitHub Actions** — konfigurasi ada di TESTING §9, tetapi belum diverifikasi berjalan pada repositori remote.
5. **Lingkungan produksi** — TLS, `COOKIE_SECURE=true`, secret acak, user MySQL non-root, backup/restore, dan penggantian akun demo masih checklist rilis.
6. **Artefak belum di-commit** — perubahan QA, `LAPORAN-QA.md`, README, SECURITY, RENCANA-E, dan `docs/screenshots/` masih di working tree.

---

## 11. Kriteria rilis

| Kriteria | Status |
| --- | --- |
| Semua unit & integration test lulus | ✅ |
| Semua template render tanpa error | ✅ |
| Semua skenario E2E manual lulus | ⏳ UAT belum dijalankan |
| Query rekonsiliasi 0 baris | ✅ |
| Tidak ada temuan keamanan kritis | ✅ |
| Lighthouse accessibility ≥ 90 | ✅ (97/100) |
| Dokumentasi diperbarui | ✅ (kecuali tanda tangan UAT) |
