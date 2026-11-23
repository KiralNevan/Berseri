# Berseri — Sistem Bank Sampah

Aplikasi web untuk digitalisasi operasional **Bank Sampah Berseri** (Kelompok 8, Teknik Informatika, FMIPA, Universitas Negeri Semarang, 2026).

> Status: **MVP lengkap (Fase 0–6)**. Auth, master data, setoran, penarikan, iuran, pemilahan, penjualan, stok, dashboard, laporan keuangan, pengaturan, seed demo, dan artefak QA sudah tersedia. Server-side rendering dengan `html/template`; tanpa SPA/REST API. Hasil pengujian: [LAPORAN-QA.md](./LAPORAN-QA.md).

## Daftar dokumen

| File | Isi | Untuk siapa |
| --- | --- | --- |
| [Rancangan Berseri.md](./Rancangan%20Berseri.md) | Dokumen akademik asli: analisis, use case, ERD, flowchart, mockup | Semua |
| [PRD.md](./PRD.md) | Kebutuhan produk, aturan bisnis, acceptance criteria, ruang lingkup | Product, dosen, QA |
| [ARCHITECTURE.md](./ARCHITECTURE.md) | Arsitektur SSR, lapisan, transaksi, deployment | Developer |
| [DATABASE.md](./DATABASE.md) | DDL MySQL 8, relasi, query laporan, invariant data | Developer |
| [API.md](./API.md) | Route HTTP & kontrak form (bukan REST) | Frontend & backend |
| [DESIGN.md](./DESIGN.md) | Design system, token, spesifikasi tiap halaman | Frontend/UI |
| [TODO.md](./TODO.md) | Roadmap implementasi per fase | Semua |
| [PEMBAGIAN-TUGAS.md](./PEMBAGIAN-TUGAS.md) | Pembagian tugas 5 orang per domain & fase | Tim |
| [TESTING.md](./TESTING.md) | Strategi dan matriks pengujian | QA/developer |
| [LAPORAN-QA.md](./LAPORAN-QA.md) | Hasil U-01–U-27, audit keamanan, a11y/cetak/responsif, UAT | QA, pengurus |
| [SECURITY.md](./SECURITY.md) | Threat model, kontrol keamanan, checklist rilis | Developer |
| [DECISIONS.md](./DECISIONS.md) | Catatan keputusan arsitektur (ADR) | Developer |
| [REFERENCE.md](./REFERENCE.md) | Pola proyek rujukan `go-produk` yang diadopsi | Developer |
| [AGENTS.md](./AGENTS.md) | Aturan kerja untuk agen AI/kontributor | AI agent |

## Fitur

**Autentikasi & sesi**

- Login admin/nasabah, registrasi nasabah, logout (POST), role guard.
- Cookie sesi HttpOnly bertanda tangan HMAC, `SameSite=Lax`, rotasi saat login.
- Rate limit login 5/menit/IP dan registrasi 3/jam/IP; pesan login generik.

**Admin**

- Dashboard: 5 KPI (laba bulan ini, stok, nilai stok, saldo, tunggakan), grafik setoran 7 hari, stok teratas, setoran terbaru.
- Nasabah: tambah/ubah/nonaktifkan/soft delete, pencarian, pagination, akun login opsional.
- Jenis & harga: CRUD dengan soft delete, validasi kategori/harga.
- Setoran: multi-baris, harga snapshot, pemotongan tunggakan otomatis, nomor setoran harian.
- Pemilahan: stok campur → hasil terpilah + residu; alokasi nilai proporsional, validasi total.
- Penjualan: multi-baris, HPP weighted average, laba per detail/header, nomor faktur harian.
- Stok gudang: KPI, filter kategori, pencarian, cetak.
- Laporan keuangan: filter bulan, 4 KPI, laba per jenis, margin, grafik + fallback tabel, cetak A4.
- Pengaturan: iuran, minimum saldo, minimum setoran; validasi inline dan flash.
- Iuran bulanan: idempoten per periode, memotong saldo lalu menambah tunggakan.

**Nasabah**

- Beranda ringkasan, tabungan & mutasi, tarik saldo (sisa minimal Rp10.000), profil.

**Non-fungsional**

- Semua perubahan saldo/stok dalam satu transaksi DB; `DECIMAL` (tanpa `float64`).
- XSS aman (`html/template`), query parameterized, CSP tanpa CDN, header keamanan.
- Responsif 360/768/1280 px, keyboard focus terlihat, Lighthouse Accessibility ≥ 90.
- Grafik Chart.js vendored; tanpa JavaScript tabel fallback tetap tampil.
- Flash hanya dari kode `ok`/`err`; error 500 tanpa stack trace.

## Stack

- **Rendering:** Go `html/template` (SSR), layout + partials
- **Backend:** Go 1.26 (`net/http` stdlib), `database/sql`
- **Database:** MySQL 8.0 (InnoDB, utf8mb4)
- **Auth:** cookie sesi HttpOnly bertanda tangan + bcrypt cost 12
- **Frontend:** HTML, CSS, JavaScript kecil untuk enhancement, Chart.js 4 (vendored)
- **Tanpa** framework frontend, **tanpa** ORM, **tanpa** REST API publik

Arsitektur mengikuti proyek rujukan `go-produk`: `cmd/web`, `internal/{config,auth,model,repository,service,handler,middleware}`, `templates/`, `static/`, `db/schema.sql`. Lihat [REFERENCE.md](./REFERENCE.md).

## Quick start

### Opsi A — Docker Compose

```bash
docker compose up --build
# buka http://localhost:8080
```

Compose menjalankan MySQL, memuat `db/schema.sql` + `db/seed.sql`, menjalankan seeder (akun + data demo), lalu web. Untuk mereset database:

```bash
docker compose down -v
docker compose up --build
```

### Opsi B — MySQL lokal

Prasyarat: Go 1.26+ dan MySQL 8.0.

```bash
# 1. Siapkan database
mysql -u root -p -e "CREATE DATABASE bank_sampah CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
mysql -u root -p bank_sampah < db/schema.sql
mysql -u root -p bank_sampah < db/seed.sql

# 2. Konfigurasi
cp .env.example .env
# edit DB_DSN, SESSION_SECRET, CRON_SECRET

# 3. Akun + data demo (bcrypt dihitung saat seed, idempoten)
go run ./cmd/seed

# 4. Jalankan
go run ./cmd/web
# buka http://localhost:8080
```

Akun demo:

| Role | Identifier | Password |
| --- | --- | --- |
| Admin | `admin` | `admin123` |
| Nasabah | `budi@example.com` | `nasabah123` |

> Ganti kata sandi demo dan set `COOKIE_SECURE=true` + TLS sebelum dipakai di lingkungan nyata.

`go run ./cmd/seed` mengisi akun demo sekaligus data contoh (3 nasabah, 7 setoran lintas bulan, 2 penjualan, stok). Bila `setoran` sudah terisi, seed melewati blok data demo; akun yang sudah ada juga dilewati.

## Screenshot

Diambil 23 November 2026 setelah perbaikan kontras dan header cetak.

| Halaman | File |
| --- | --- |
| Login | [`docs/screenshots/login.png`](./docs/screenshots/login.png) |
| Dashboard admin | [`docs/screenshots/dashboard.png`](./docs/screenshots/dashboard.png) |
| Laporan keuangan | [`docs/screenshots/laporan.png`](./docs/screenshots/laporan.png) |
| Stok gudang | [`docs/screenshots/stok.png`](./docs/screenshots/stok.png) |
| Pengaturan | [`docs/screenshots/pengaturan.png`](./docs/screenshots/pengaturan.png) |
| Beranda nasabah | [`docs/screenshots/nasabah-beranda.png`](./docs/screenshots/nasabah-beranda.png) |

Diagnostik responsif/chart/console: [`docs/screenshots/qa-browser.json`](./docs/screenshots/qa-browser.json).

## Perintah

| Tujuan | Perintah |
| --- | --- |
| Format | `gofmt -w .` |
| Vet | `go vet ./...` |
| Build | `go build ./...` |
| Jalankan | `go run ./cmd/web` |
| Test | `go test ./...` |
| Test + race | `go test -race -p 1 ./...` |
| Seed akun + demo | `go run ./cmd/seed` |
| Skema | `mysql -u root -p bank_sampah < db/schema.sql` |
| Seed master | `mysql -u root -p bank_sampah < db/seed.sql` |
| Docker | `docker compose up --build` |

Tidak ada build step frontend. Template dan aset statis disajikan langsung dari `templates/` dan `static/`.

## Struktur singkat

```text
cmd/web/                 # entry point: config, DB, repo, service, handler, router
cmd/seed/                # seeder akun & data demo
internal/
  config/                # env & konfigurasi
  auth/                  # cookie sesi (HMAC)
  model/                 # entitas, input form, view model
  repository/            # SQL per domain + WithTx
  service/               # aturan bisnis + transaksi DB
  handler/               # HTTP, parse form, render template
  middleware/            # logging, recover, security, auth, role, rate limit
templates/               # layout, partials, halaman per domain
static/                  # CSS, JS, Chart.js vendored, font, logo
db/                      # schema.sql & seed.sql
docs/screenshots/        # bukti screenshot & diagnostik QA
```

Detail lengkap: [ARCHITECTURE.md](./ARCHITECTURE.md).

## Alur singkat

1. Browser meminta halaman (`GET`).
2. Middleware memuat sesi, memeriksa role, dan menaruh user di context.
3. Handler memanggil service, lalu merender template.
4. Form dikirim (`POST`), service memvalidasi & menulis dalam transaksi DB.
5. Sukses → redirect `303` (PRG); gagal validasi → render ulang form `422`.

## Aturan bisnis yang tidak boleh dilanggar

1. Harga beli/jual dikunci pada detail transaksi (snapshot).
2. Tunggakan dilunasi lebih dulu dari nilai setoran.
3. Sisa saldo setelah penarikan minimal Rp10.000.
4. Iuran Rp15.000 per tanggal 1, idempoten per periode.
5. Residu pemilahan tidak masuk stok.
6. Laba penjualan = pendapatan − HPP (weighted average cost).
7. Semua perubahan saldo/stok dalam satu transaksi DB.
8. Transaksi tidak boleh dihapus/diubah diam-diam.
9. Master data memakai soft delete (`deleted_at`); transaksi append-only.

## QA & keamanan

- Unit U-01–U-27 lulus; integration/render test tersedia. Ringkasan: [LAPORAN-QA.md](./LAPORAN-QA.md).
- Audit keamanan: 0 temuan kritis; 2 temuan diperbaiki, 2 informasional terbuka.
- Lighthouse: login Performance 100 / Accessibility 97; dashboard 100 / 100.
- Cetak laporan A4 terverifikasi 1 halaman; grafik punya fallback tabel tanpa JS.
- Checklist rilis dan bukti per item: [SECURITY.md](./SECURITY.md) §7.

## Troubleshooting

| Gejala | Penyebab & solusi |
| --- | --- |
| `Access denied for user` | `DB_DSN` salah atau user tidak berhak. Periksa `.env`/environment. |
| `Unknown database 'bank_sampah'` | Jalankan `CREATE DATABASE` lalu `db/schema.sql`. |
| Port 8080 dipakai proses lain | Set `ADDR=:8081` (dan `BASE_URL` sesuai) lalu jalankan ulang. |
| Login berhasil tetapi kembali ke login | `BASE_URL` harus sama dengan origin yang dibuka; di HTTPS set `COOKIE_SECURE=true`. |
| Perubahan skema tidak muncul di Docker | Volume lama menyimpan DB. Jalankan `docker compose down -v` lalu `up --build`. |
| Seed tidak menambah data | Data demo sudah ada; log menampilkan “sudah ada, dilewati”. Kosongkan DB untuk mengulang. |
| Form POST ditolak `403` | `Origin`/`Referer` harus cocok dengan `BASE_URL`; jangan mengirim POST lintas origin. |
| `govulncheck` gagal | Butuh akses `sum.golang.org`; ulangi saat jaringan stabil atau gunakan `GONOSUMDB`/mirror internal. |

## Konteks

Proyek mata kuliah Pemrograman Web. Data dan angka pada mockup adalah contoh, bukan data nyata.
