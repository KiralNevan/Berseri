# Rencana Kerja — Orang E (Dashboard & Laporan + QA Lead)

**Pemilik:** E
**Cakupan:** Fase 5 (T5.1–T5.6), Fase 6 (T6.1, T6.4–T6.6, T6.9, T6.10)
**Target:** dashboard admin & laporan keuangan akurat, grafik Chart.js tanpa CDN dengan fallback tabel, halaman pengaturan, serta memimpin QA/keamanan/UAT sampai rilis.
**Rujukan wajib:** [TODO.md](./TODO.md), [PRD.md](./PRD.md) §7.8–§8, [ARCHITECTURE.md](./ARCHITECTURE.md) §11–§12, [DATABASE.md](./DATABASE.md) §7.5–§7.6, [API.md](./API.md) §10, [DESIGN.md](./DESIGN.md) §6.7/§6.13–§6.15, [TESTING.md](./TESTING.md), [SECURITY.md](./SECURITY.md), [AGENTS.md](./AGENTS.md).

---

## Status eksekusi

| Task | Status | Catatan |
| --- | --- | --- |
| T5.1 | Selesai | Repo + service + tes; angka dashboard cocok query DB nyata |
| T5.2 | Selesai | Repo + service + tes; total = Σ detail, 0 selisih |
| T5.3–T5.4 | Selesai | Template + render test; route aktif lewat `cmd/web` |
| T5.5 | Selesai | Chart.js 4.6.1 + `charts.js` hanya di halaman chart; fallback tabel terbukti tanpa JS |
| T5.6 | Selesai | Repo/service/handler/template + tes; route disambungkan A |
| T6.1 | Selesai (lokal) | U-01–U-27 27/27; integration & render test; CI remote belum diverifikasi |
| T6.4 | Selesai dengan catatan | 0 temuan kritis; 2 diperbaiki; `govulncheck` terblokir, dependensi tertinggal |
| T6.5 | Selesai | Lighthouse login 97/100, dashboard 100/100; responsif, keyboard, cetak, tanpa JS |
| T6.6 | Selesai | `cmd/seed/demo.go` lewat service; idempoten; rekonsiliasi 0 |
| T6.9 | Selesai | README + 6 screenshot; quick start DB baru terverifikasi |
| T6.10 | Siap dijalankan | Skenario & tabel UAT tersedia; menunggu pengurus untuk eksekusi/tanda tangan |

> E bekerja paling awal pada **lapisan baca** (laporan, pengaturan) yang tidak bergantung pada UI orang lain.

---

## Catatan desain Figma (V1)

**Sumber:** [Bank Sampah V1 — node 2-4](https://www.figma.com/design/5Plo2NwJnWpnRNAlKIpCk1/Bank-Sampah-V1?node-id=2-4) (dibaca 11 Nov 2026).

**Peta frame yang relevan:**

| Node | Layar | Pemilik |
| --- | --- | --- |
| `2-2` | Dashboard admin | E |
| `2-11` | Laporan Keuangan | E |
| `2-12` | Stok Gudang | E/D (template milik D) |
| `2-4` | Form Setoran | C |
| `2-6` | Detail Nasabah | B |
| `2-8` | Pemilahan | D |
| `2-13` | Board overview semua layar | — |

### Dashboard (`2-2`)

- Sidebar hijau tua, brand **Berseri** + label kecil "BANK SAMPAH"; grup menu: **UTAMA** (Beranda, Nasabah), **PENDATAAN HARGA** (Jenis & Harga), **TRANSAKSI** (Setoran, Pemilahan, Penjualan), **LAPORAN** (Stok Gudang, Laporan Keuangan); item aktif berupa pill lime; Logout di bawah.
- Header **Dashboard** + CTA **Setoran Baru** (hijau) + avatar bulat.
- Kartu hero hijau tua: label **Keuntungan Bulan Ini**, nilai besar `Rp148.700`, badge lime **Margin 20,5%**, sparkline hijau/kuning.
- 4 kartu putih: **Total Stok** (`437,0 kg`), **Nilai Stok** (`Rp848.500`), **Total Saldo**, **Total Tunggakan** (ikon peringatan).
- **Grafik Setoran** + chip "7 hari terakhir"; bar chart, satu bar disorot kuning, total di bawah (`Total 107 kg`).
- **Stok per jenis**: daftar jenis + nilai kg dengan penanda warna.
- **Riwayat Setoran Terbaru** + tautan "Lihat semua"; kolom: No. Setoran, Tanggal, Nasabah, Total Nilai, Potongan Tunggakan, Masuk Saldo, Aksi (badge status).

### Laporan Keuangan (`2-11`)

- Header **Laporan Keuangan** + tombol **Cetak Laporan** di kanan atas.
- 4 KPI: **Total Pendapatan**, **Total nilai Penjualan** (maksudnya HPP), **Total Keuntungan**, **Margin Laba**.
- Tabel **Keuntungan penjualan per jenis** dengan badge periode **November 2026**; kolom: Jenis Sampah, Berat jual (kg), Pendapatan, Nilai penjualan, Keuntungan, Margin dalam (%); baris data + **Total**.
- **Grafik Keuntungan**: bar chart per jenis (Kardus, Botol PET, Besi), chip "7 hari terakhir".
- Catatan kaki: `Keuntungan = Pendapatan − Nilai penjualan; Margin = Keuntungan / Pendapatan × 100%`.

### Stok Gudang (`2-12`)

- 3 KPI: **Jenis Sampah** (jumlah), **Total Stok** (kg), **Total Nilai Stok**.
- Pencarian **"Cari Kode atau Nama jenis"**.
- Tabel: Kode, Nama, Kategori (badge hijau *Terpilah* / kuning *Campur*), Stok (kg), Harga Beli/kg, Nilai stok.
- Catatan: stok berubah otomatis dari setoran/pemilahan/penjualan.

### Selisih desain vs dokumen (putuskan sadar, jangan diam-diam)

| Hal | Figma | Dokumen | Keputusan implementasi |
| --- | --- | --- | --- |
| Filter bulan laporan | Hanya badge "November 2026" | API/DESIGN: `?bulan=YYYY-MM` | **Tambahkan filter bulan**; badge tetap sebagai label periode terpilih |
| Label HPP | "Total nilai Penjualan", "Nilai penjualan" | PRD/API: **HPP** | Pakai label **Total HPP / HPP**; beri tooltip "nilai beli barang yang terjual" |
| Istilah laba | "Keuntungan" | Kode/DB: `laba` | UI **Keuntungan**, kode & query `laba`; jangan campur di service |
| Chip grafik laporan | "7 hari terakhir" | Laporan per bulan | Ganti menjadi **"Bulan terpilih"** |
| Filter kategori & cetak stok | Tidak terlihat | PRD/DESIGN wajib | **Tambahkan** filter kategori + tombol cetak |
| Tombol "Jalankan iuran" | Tidak terlihat | DESIGN §6.7 wajib | **Tambahkan** aksi sekunder + konfirmasi |
| Status setoran | Badge "Selesai" | Tidak ada kolom status di DB | Badge statis **"Tercatat"** (tidak mengubah skema) |
| Empty state | Tidak digambar | PRD/TESTING wajib | Implementasikan empty state di semua tabel/grafik |

**Prinsip visual:** pakai `static/css/tokens.css` (hijau tua, lime, kuning, merah); jangan hardcode warna dari screenshot. Radius kartu 12–16 px, shadow halus, ikon garis, badge pill. Di <1024 px sidebar jadi drawer; KPI 2 kolom (≥640) / 1 kolom (<640); grafik full-width dengan tinggi tetap.

---

## 0. Prinsip & batas file

- E memiliki: `internal/repository/laporan.go`, `internal/repository/pengaturan.go`, `internal/service/laporan.go`, `internal/handler/{laporan,pengaturan}.go`, `templates/admin/{beranda,laporan,pengaturan}.html`, `static/js/charts.js`, `static/vendor/chart.umd.min.js`.
- **Koordinasi wajib:**
  - `templates/admin/stok.html` milik **D** (tabel & cetak); E mengirim partial/logika KPI saja.
  - `static/css/pages.css` milik **D** (cetak); E menaruh gaya komponen laporan di `components.css` pada section terpisah, minta D menambahkan aturan `@media print`.
  - `cmd/seed/**` milik **A**; E menambah file baru `cmd/seed/demo.go` dan meminta A menyambungkan pemanggilannya.
  - `cmd/web/main.go` milik **A**; E mengirim konstruktor + route builder, bukan mengedit wiring sendiri.
- Jangan menghitung ulang uang di JS; semua angka final dari server.
- Agregat `DECIMAL` di-scan sebagai `string` → `shopspring/decimal`. Tidak ada `float64`.
- Batas bulan/tanggal memakai `APP_TZ`; data disimpan UTC.

---

## 1. Hasil akhir yang harus bisa didemokan

| # | Demo | Bukti |
| --- | --- | --- |
| 1 | `/admin` menampilkan 5 KPI | Angka sama dengan query manual DATABASE §7.6 |
| 2 | Grafik setoran 7 hari + stok 6 teratas | Chart.js lokal; tanpa JS tabel fallback tampil |
| 3 | Riwayat setoran terbaru 5 baris + CTA | Tautan ke detail/daftar |
| 4 | `/admin/laporan?bulan=2026-11` | 4 KPI + tabel per jenis + margin = laba/pendapatan |
| 5 | Filter bulan & empty state | Bulan tanpa penjualan → pesan kosong, bukan error |
| 6 | Cetak laporan & stok | A4 rapi, sidebar/tombol hilang |
| 7 | `/admin/pengaturan` GET/POST | Validasi angka, `303 ?ok=updated`, 422 mempertahankan nilai |
| 8 | QA | U-01–U-27 lulus, checklist keamanan, a11y, UAT tertanda tangan |

---

## 2. Dependensi & gerbang mulai

| Dari | Yang dibutuhkan | Kapan |
| --- | --- | --- |
| A | `Renderer.Tampil`, `PageData`, layout/sidebar, `middleware.UserDari`, role guard, flash, config `APP_TZ`, pool DB | Sebelum T5.3/T5.4 |
| B | `jenis_sampah` & `nasabah` terisi; `SampahRepo` untuk stok | Sebelum data nyata dashboard |
| C | Setoran + mutasi berjalan (data grafik & setoran terbaru) | Sebelum uji angka dashboard |
| D | Penjualan + `jenis_sampah.stok_kg/nilai_stok`; template `stok.html`; print CSS | Sebelum laporan/cetak final |
| A | `cmd/seed/main.go` untuk menyambung `demo.go` | T6.6 |

**Bisa dikerjakan lebih awal tanpa UI:** T5.1/T5.2 (repository + service + unit test), T5.6 (pengaturan), unduh Chart.js, dan prototipe query di DB dev.

---

## 3. Urutan eksekusi

```text
Tahap 0 (paralel Fase 0–1)   baca dokumen, siapkan view model, unduh Chart.js, uji query manual
Tahap 1                      T5.6 pengaturan (paling mandiri)
Tahap 2                      T5.1 + T5.2 repository/service laporan (TDD, fixture DB)
Tahap 3                      T5.3 + T5.4 template dashboard & laporan (setelah shell A)
Tahap 4                      T5.5 Chart.js + charts.js + fallback
Tahap 5                      T6.1 koordinasi tes, T6.4 audit, T6.5 responsif/a11y
Tahap 6                      T6.6 seed demo, T6.9 README, T6.10 UAT
```

> Jangan menunggu semua domain selesai untuk menulis service laporan; cukup schema + fixture. Angka nyata diverifikasi ulang setelah C/D selesai.

---

## 4. Detail per task

### T5.6 — Pengaturan (kerjakan pertama)

- [ ] `internal/repository/pengaturan.go`:
  - `AmbilSemua(ctx, db) (map[string]string, error)` — `SELECT nama, nilai FROM pengaturan`.
  - `SimpanBanyak(ctx, tx, map[string]string) error` — upsert per key (`INSERT ... ON DUPLICATE KEY UPDATE nilai = VALUES(nilai)`).
- [ ] `internal/service/laporan.go` (atau `pengaturan.go` bila tim sepakat memisah):
  - `AmbilPengaturan(ctx) (model.Pengaturan, error)` dengan default dari seed.
  - `SimpanPengaturan(ctx, in model.PengaturanInput) error`: parse `iuran_nominal`, `min_saldo`, `min_setoran_kg` memakai `decimal.NewFromString`; wajib ≥ 0; tolak format tidak valid dengan `ValidasiError` per field; simpan satu transaksi.
- [ ] `internal/handler/pengaturan.go`: GET render form; POST validasi → sukses `303 /admin/pengaturan?ok=updated`; gagal `422` + nilai lama.
- [ ] `templates/admin/pengaturan.html`: 3 field + catatan "berlaku untuk transaksi/periode berikutnya"; label `for`/`id`; error inline.
- **Acceptance:** GET/POST benar; angka negatif/`abc` → 422; sukses 303 `?ok=updated`.
- **Tes:** validasi angka, default, upsert idempoten.

---

### T5.1 — Service laporan dashboard

- [ ] `internal/repository/laporan.go`:
  - `RingkasanBulan(ctx, db, mulaiUTC, selesaiUTC)` → pendapatan, HPP, laba dari `penjualan_pengepul` (DATABASE §7.6).
  - `RingkasanStok(ctx, db)` → total stok & nilai stok (`is_active = 1 AND deleted_at IS NULL`).
  - `RingkasanSaldo(ctx, db)` → total saldo & tunggakan (nasabah aktif, belum dihapus).
  - `SetoranHarian(ctx, db, mulaiUTC, lokasi)` → berat per hari (7 hari terakhir).
  - `StokTeratas(ctx, db, limit)` → 6 jenis, urut `stok_kg DESC`.
  - `SetoranTerbaru(ctx, db, limit)` → 5 setoran + nama nasabah.
- [ ] `internal/service/laporan.go`:
  - `Dashboard(ctx, sekarang time.Time) (model.DashboardView, error)`.
  - Hitung rentang bulan berjalan **di APP_TZ** → konversi UTC; isi hari yang kosong dengan 0 agar grafik 7 titik.
  - `Margin = laba / pendapatan × 100`; pendapatan 0 → margin 0 (jangan bagi nol).
  - Siapkan `ChartSetoran`/`ChartStok` via `json.Marshal` + `template.JS` (aman: encoder meng-escape `<`, `>`, `&`).
- [ ] View model (contoh):
  ```go
  type DashboardView struct {
      PageData
      LabaBulan, Pendapatan, Margin       decimal.Decimal
      TotalStok, NilaiStok                decimal.Decimal
      TotalSaldo, Tunggakan               decimal.Decimal
      SeriSetoran []TitikHarian
      StokTeratas []BarisStok
      SetoranBaru []SetoranRingkas
      ChartSetoran, ChartStok template.JS
      HariIni string
  }
  ```
- **Acceptance:** 5 KPI + grafik 7 hari + stok + setoran terbaru; angka = query manual.
- **Tes:** rentang bulan (awal/akhir, beda zona), pengisian hari kosong, margin 0, scan decimal.

---

### T5.2 — Laporan keuangan per jenis

- [ ] `internal/repository/laporan.go`:
  - `LabaPerJenis(ctx, db, mulaiUTC, selesaiUTC)` — query DATABASE §7.5 (JOIN header, detail, jenis; `GROUP BY`; urut laba DESC).
  - `TotalPenjualan(ctx, db, mulaiUTC, selesaiUTC)` — pendapatan/HPP/laba dari header.
- [ ] `internal/service/laporan.go`:
  - `Keuangan(ctx, bulan string) (model.LaporanView, error)`.
  - Validasi `bulan` format `YYYY-MM`; default bulan berjalan; invalid → `ValidasiError` atau fallback ke bulan berjalan (pilih satu, konsisten dengan API.md).
  - `Margin` per jenis & total; pendapatan 0 → 0.
  - Siapkan `ChartLaba` (label jenis + nilai laba) untuk bar chart.
- [ ] View model: `Bulan`, `LabelBulan`, `Pendapatan`, `HPP`, `Laba`, `Margin`, `Baris []LabaJenis`, `ChartLaba template.JS`.
- **Acceptance:** filter periode benar; total = Σ baris; margin konsisten; bulan tanpa data → empty state.
- **Tes:** parse bulan, batas akhir bulan (inklusif awal, eksklusif bulan berikutnya), total vs detail, margin 0.

---

### T5.3 — Template dashboard admin

- [ ] `templates/admin/beranda.html` (`{{define "content"}}`):
  - Komposisi mengikuti Figma `2-2`: hero "Keuntungan Bulan Ini" + badge margin, lalu 4 kartu (Total Stok, Nilai Stok, Total Saldo, Total Tunggakan); bawahnya Grafik Setoran + Stok per jenis, lalu Riwayat Setoran Terbaru.
  - 5 kartu KPI: Keuntungan bulan ini + badge margin, Total Stok, Nilai Stok, Total Saldo, Total Tunggakan.
  - Grafik setoran 7 hari + total 7 hari; grafik stok 6 teratas.
  - Tabel setoran terbaru 5 baris + "Lihat semua".
  - CTA "Setoran baru" → `/admin/setoran`; tombol "Jalankan iuran" (`POST /admin/iuran` + konfirmasi).
  - Empty state "Belum ada transaksi bulan ini."
- [ ] `internal/handler/laporan.go`: `Dashboard(w, r)` ambil view model, render; `Active = "beranda"`.
- [ ] Format angka lewat `FuncMap` (`rupiah`, `kg`, `persen`), bukan JS.
- **Acceptance:** semua elemen DESIGN §6.7; data kosong tidak error; role admin.
- **Tes render:** data contoh + data kosong.

---

### T5.4 — Template laporan keuangan

- [ ] `templates/admin/laporan.html`:
  - Tata letak mengikuti Figma `2-11` (header + Cetak, 4 KPI, tabel per jenis, bar chart). Figma tidak punya filter bulan; **tetap tambahkan** sesuai API.
  - Filter `<form method="get">` bulan (`<input type="month" name="bulan">`), tombol Terapkan.
  - 4 KPI: Pendapatan, HPP, Laba, Margin.
  - Tabel per jenis: kode, nama, berat jual, pendapatan, HPP, laba, margin.
  - Bar chart laba per jenis + tabel fallback.
  - Tombol **Cetak laporan** (`window.print()` boleh, tetap ada tanpa JS via CSS print).
  - Empty state "Belum ada penjualan pada periode ini."
- [ ] `internal/handler/laporan.go`: `Keuangan(w, r)` baca `bulan`, render.
- **Acceptance:** filter bekerja; total = Σ detail; cetak A4 (koordinasi D).
- **Tes:** I-13 (total = sum detail), render bulan kosong.

---

### T5.5 — Chart.js vendored + `charts.js`

- [x] Unduh **Chart.js 4.6.1 UMD** sekali ke `static/vendor/chart.umd.min.js` (SHA-256 `87364CC2…925D2`); lisensi di `static/vendor/CHARTJS-LICENSE.md`. Tidak ada CDN di template.
- [x] `static/js/charts.js`:
  - Cari `<script type="application/json" id="chart-setoran">` / `chart-stok` / `chart-laba`.
  - `JSON.parse(el.textContent)`; buat chart; `textContent`/API Chart.js saja (tanpa `innerHTML`).
  - Bar setoran & stok: hijau, satu bar disorot kuning (Figma `2-2`); bar laba: hijau (Figma `2-11`).
  - Saat chart berhasil dibuat, sembunyikan tabel fallback (`[data-chart-fallback]`) atau tampilkan container chart.
  - Tanpa JS / gagal parse: tabel fallback tetap terlihat, tidak ada error console.
  - Hormati preferensi ukuran; `maintainAspectRatio: false`.
- [x] Muat `charts.js` hanya di halaman yang punya chart (beranda/laporan).
- **Acceptance:** grafik tampil; tanpa JS tabel tampil; data pengguna tidak masuk `template.HTML`.
- **Tes manual:** JS mati, data kosong, nama jenis berisi karakter khusus.

---

## 5. QA Lead (Fase 6)

### T6.1 — Koordinasi unit test U-01–U-27

- [x] Buat peta kasus → pemilik dan cek keberadaan tes di repo (bukan hanya lulus di mesin masing-masing).
- [x] E sendiri menulis: laporan (KPI, margin, rentang bulan, total vs detail), pengaturan (validasi, upsert), render halaman E, chart JSON.
- [x] Jalankan verifikasi penuh minimal 2×/minggu dan sebelum rilis:
  ```bash
  gofmt -l .
  go vet ./...
  go build ./...
  go test ./...
  go test -race -p 1 ./...
  ```
- [ ] Pastikan CI (TESTING §9) aktif: MySQL service, schema + seed, `DB_DSN`, secret. *(Konfigurasi ada; belum diverifikasi berjalan di GitHub.)*
- [x] Catat celah di `LAPORAN-QA.md` (lihat §8).

**Peta pemilik kasus:**

| Kasus | Domain | Pemilik |
| --- | --- | --- |
| U-01–U-12, U-19–U-20, U-23–U-26 | setoran, tarik, iuran, snapshot, rekonsiliasi | C |
| U-13–U-18, U-27 | pemilahan, penjualan, HPP, stok | D |
| U-21–U-22, U-25 | hapus master & soft delete | B |
| Laporan, margin, pengaturan, render E | dashboard/laporan | E |

---

### T6.4 — Audit keamanan

- [x] Telusuri checklist [SECURITY.md](./SECURITY.md) §7 dan tandai bukti per item.
- [x] Periksa: `template.HTML`/`template.JS` (hanya chart JSON), `innerHTML`, `Sprintf` + SQL, log password/cookie, cookie flags, Origin check, rate limit, `next` internal, error 500 tanpa stack trace, otorisasi lintas peran & kepemilikan.
- [ ] Jalankan `govulncheck ./...` (bila tersedia) dan `go list -m -u all` untuk dependensi. *( `go list -m -u all` selesai; `govulncheck` gagal karena `sum.golang.org` stream error.)*
- [x] Verifikasi tidak ada secret/demo credential sensitif di repo; akun demo terdokumentasi aman.
- [x] Rekonsiliasi saldo & stok 0 selisih (DATABASE §7.1) di DB dev.
- **Output:** checklist terisi + daftar temuan (severity, bukti, perbaikan, status) di `LAPORAN-QA.md`.

---

### T6.5 — Responsif & a11y

- [x] Uji 360/768/1280 px: tidak ada overflow horizontal; KPI menumpuk; tabel bisa di-scroll.
- [x] Keyboard: Tab mencapai semua kontrol, fokus terlihat, modal/`<dialog>` bisa `Esc`. *(Tidak ada dialog kustom; konfirmasi memakai `window.confirm`.)*
- [x] Kontras WCAG AA; label form `for`/`id`; pesan error terbaca pembaca layar.
- [x] Grafik: `aria-label`/ringkasan teks + tabel fallback.
- [x] Cetak: A4, header/tanggal/periode, sidebar & tombol hilang.
- [x] Lighthouse halaman login & dashboard: Performance ≥ 85, Accessibility ≥ 90. *(Login 100/97, dashboard 100/100; temuan `main` landmark di login dicatat QA-01.)*

---

### T6.6 — Seed demo lengkap

- [x] Buat `cmd/seed/demo.go` (paket `main`, file baru) berisi data: beberapa nasabah, setoran multi-bulan, penjualan, stok, sehingga dashboard/laporan terisi.
- [x] Koordinasi dengan A agar `cmd/seed/main.go` memanggil `seedDemo(...)` setelah akun demo; tetap idempoten/aman diulang bila memungkinkan.
- [x] Jangan mengubah saldo/stok di luar service. Untuk data demo, panggil service domain (C/D) atau jalankan lewat helper resmi; bila terpaksa SQL, dokumentasikan dan pastikan invariant (`SUM(mutasi)=saldo`, `laba header=Σ detail`).
- **Acceptance:** setelah seed, `/admin` dan `/admin/laporan?bulan=...` berisi data bermakna; angka konsisten. *(Terverifikasi: laba Rp 33.085, saldo Rp 485.950, stok 131,34 kg; rekonsiliasi 0.)*

---

### T6.9 — README final + screenshot

- [x] Perbarui status proyek (bukan "Fase 0"), fitur, akun demo, perintah, struktur, troubleshooting, dan tautan dokumen.
- [x] Tambah screenshot: login, dashboard admin, laporan, tabungan nasabah, stok → `docs/screenshots/`. *(6 file, termasuk pengaturan.)*
- [x] Verifikasi ulang quick start dari repo bersih (DB baru) dan tulis hasilnya. *(DB `bank_sampah_qa`; login & laporan 200; angka cocok.)*
- [x] Jangan menaruh secret asli di README.

---

### T6.10 — UAT dengan pengurus

- [x] Siapkan skenario UAT dari [TESTING.md](./TESTING.md) §6 (setoran, tarik, iuran, pemilahan, penjualan, laporan, otorisasi, tanpa JS) dalam bahasa pengguna.
- [x] Sediakan `LAPORAN-QA.md` berisi tabel: skenario, langkah, hasil diharapkan, hasil aktual, status, catatan.
- [ ] Jalankan bersama pengurus; catat temuan; prioritas perbaikan; ulangi skenario yang gagal. *(Menunggu jadwal pengurus.)*
- [ ] Tanda tangan/approval pengurus (nama, tanggal) di dokumen yang sama. *(Blok tanda tangan sudah disiapkan.)*

---

## 6. Kontrak dengan pemilik file lain

Kirim lebih awal agar tidak saling menunggu:

```go
// internal/service/laporan.go — dipakai handler E
func (s *LaporanService) Dashboard(ctx context.Context, sekarang time.Time) (model.DashboardView, error)
func (s *LaporanService) Keuangan(ctx context.Context, bulan string) (model.LaporanView, error)

// internal/service/pengaturan.go
func (s *PengaturanService) Ambil(ctx context.Context) (model.Pengaturan, error)
func (s *PengaturanService) Simpan(ctx context.Context, in model.PengaturanInput) error

// route builder yang dikirim ke A (A yang menyambung ke main.go)
func (h *LaporanHandler) Routes(mux *http.ServeMux)
func (h *PengaturanHandler) Routes(mux *http.ServeMux)
```

**Kebutuhan dari domain lain:**

| Kebutuhan | Dari | Bentuk |
| --- | --- | --- |
| Data stok + filter untuk `/admin/stok` | D | `SampahService.DaftarStok(ctx, filter) (model.StokView, error)` + D menyediakan `stok.html` |
| Partial KPI untuk `stok.html` | E | fragment/`{{define}}` yang dirender D di template-nya |
| Print CSS laporan | D | aturan `@media print` di `pages.css` |
| Data penjualan untuk laporan | D | pastikan `penjualan_pengepul.tanggal` dan detail terisi |
| Setoran untuk grafik/terbaru | C | pastikan `setoran` + detail terisi |
| Shell, flash, `UserDari` | A | `PageData`, `layout.html`, role guard |
| Pemanggilan `seedDemo` | A | tambah satu baris di `cmd/seed/main.go` |

---

## 7. Rencana tes E

| Jenis | Kasus |
| --- | --- |
| Unit | rentang bulan APP_TZ, isi hari kosong, margin 0, scan decimal, validasi pengaturan, JSON chart valid |
| Integration | GET `/admin`, GET `/admin/laporan` (bulan valid/invalid/kosong), GET/POST `/admin/pengaturan`, I-13, role guard |
| Render | `admin/beranda.html`, `admin/laporan.html`, `admin/pengaturan.html` dengan data & kosong; tidak ada `{{` tersisa |
| QA | U-01–U-27 (koordinasi), checklist keamanan, a11y/responsif, cetak, tanpa JS |
| UAT | Skenario TESTING §6 |

**Verifikasi angka manual (wajib):**

```sql
-- total laporan = jumlah detail
SELECT p.id, p.total_laba, SUM(d.laba)
FROM penjualan_pengepul p
JOIN penjualan_detail d ON d.penjualan_id = p.id
WHERE p.tanggal >= ? AND p.tanggal < ?
GROUP BY p.id, p.total_laba
HAVING ABS(p.total_laba - SUM(d.laba)) > 0.009;

-- rekonsiliasi saldo
SELECT n.id, n.saldo, COALESCE(SUM(m.nominal),0) AS ledger
FROM nasabah n LEFT JOIN mutasi_saldo m ON m.nasabah_id = n.id
GROUP BY n.id, n.saldo
HAVING ABS(n.saldo - ledger) > 0.009;
```

---

## 8. Artefak QA yang harus ada sebelum rilis

| Artefak | Isi |
| --- | --- |
| `LAPORAN-QA.md` | Matriks U-01–U-27 (status/pemilik), hasil audit keamanan, a11y/responsif, hasil UAT + approval |
| `docs/screenshots/` | Screenshot login, dashboard, laporan, stok, tabungan |
| README | Quick start terverifikasi + status final |
| SECURITY.md | Checklist §7 terisi dengan bukti |

> Jika menemukan bug lintas domain, buat issue/PR terpisah dengan reviewer pemilik file; jangan memperbaiki diam-diam di branch E.

---

## 9. Definition of Done (E)

- [x] Dashboard: 5 KPI, 2 grafik, stok, setoran terbaru, CTA, empty state; angka cocok query manual.
- [x] Laporan: filter bulan, 4 KPI, tabel per jenis, margin benar, empty state, cetak A4.
- [x] Chart.js vendored (tanpa CDN), fallback tabel tanpa JS, tidak ada XSS.
- [x] Pengaturan GET/POST + validasi + flash + nilai lama.
- [x] Unit/integration/render test E lulus; U-01–U-27 terverifikasi.
- [x] Audit keamanan & a11y/responsif selesai; temuan kritis nol.
- [ ] Seed demo mengisi dashboard/laporan; README final; UAT disetujui. *(Seed & README selesai; UAT menunggu pengurus.)*
- [x] `gofmt`, `go vet`, `go build`, `go test`, `go test -race -p 1` hijau.
- [ ] Tidak ada perubahan file milik orang lain tanpa koordinasi; diff bersih. *(Perubahan belum di-commit; `cmd/seed/main.go` diubah satu baris sesuai kontrak T6.6.)*

---

## 10. Risiko & mitigasi (khusus E)

| Risiko | Mitigasi |
| --- | --- |
| Batas bulan salah karena UTC vs WIB | Hitung rentang `[awal bulan, awal bulan berikutnya)` di `APP_TZ`, konversi ke UTC; tes kasus 1 dan akhir bulan |
| `SUM(DECIMAL)` dipindai `float64` | Scan `string`/`decimal.Decimal`; larang float di service laporan |
| Pembagian nol saat margin | `pendapatan == 0` → margin 0 |
| Grafik XSS | `template.JS` hanya dari `json.Marshal`; `charts.js` pakai `textContent` |
| CDN tidak tersedia | Vendor Chart.js + license; fallback tabel |
| Bentrok `stok.html`/`pages.css`/`cmd/seed` | Kontrak + PR terpisah + reviewer pemilik |
| Angka dashboard beda dengan laporan | Gunakan definisi yang sama (header penjualan, filter tanggal identik); uji silang |
| Data demo merusak invariant | Seed lewat service domain atau verifikasi query rekonsiliasi setelah seed |
| Tes saling menghapus data | `go test -race -p 1`, truncate antar test, DB test terpisah |
| Performa laporan | Manfaatkan index `idx_penjualan_tanggal`; filter rentang pada kolom (tanpa fungsi); target p95 ≤ 500 ms |

---

## 11. Branch & commit yang disarankan

| Branch | Isi |
| --- | --- |
| `feat/laporan-pengaturan` | T5.6, T5.1–T5.2 (repo/service/test) |
| `feat/dashboard-laporan` | T5.3–T5.5 (handler/template/chart) |
| `feat/qa-rilis` | T6.1, T6.4–T6.6, T6.9–T6.10 + artefak QA |

Contoh commit: `feat(laporan): KPI dashboard & rentang bulan APP_TZ`, `feat(chart): vendor Chart.js + fallback tabel`, `test(qa): matriks U-01–U-27`.
