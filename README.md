# Berseri — Sistem Bank Sampah

Aplikasi web untuk digitalisasi operasional **Bank Sampah Berseri** (Kelompok 8, Teknik Informatika, FMIPA, Universitas Negeri Semarang, 2026).

> Status: **Fase 0 (G1) & Fase 1 — Auth selesai**. Schema, config, pool DB, renderer, layout, middleware dasar, sesi login/registrasi/logout, rate limiting, dan deployment (Docker + systemd) sudah tersedia; fitur domain lain menyusul dari [TODO.md](./TODO.md). Dokumen di repositori ini tetap menjadi sumber kebenaran.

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
| [SECURITY.md](./SECURITY.md) | Threat model dan kontrol keamanan | Developer |
| [DECISIONS.md](./DECISIONS.md) | Catatan keputusan arsitektur (ADR) | Developer |
| [REFERENCE.md](./REFERENCE.md) | Pola proyek rujukan `go-produk` yang diadopsi | Developer |
| [AGENTS.md](./AGENTS.md) | Aturan kerja untuk agen AI/kontributor | AI agent |

## Stack

- **Rendering:** Go `html/template` (server-side rendering), layout + partials
- **Backend:** Go 1.22+ (`net/http` stdlib), `database/sql`
- **Database:** MySQL 8.0 (InnoDB, utf8mb4)
- **Auth:** cookie sesi HttpOnly bertanda tangan + bcrypt
- **Frontend:** HTML, CSS, JavaScript kecil untuk enhancement, Chart.js 4 (vendored)
- **Tanpa** framework frontend, **tanpa** ORM, **tanpa** REST API publik

Arsitektur mengikuti proyek rujukan `go-produk`: `cmd/web`, `internal/{config,auth,model,repository,service,handler,middleware}`, `templates/`, `static/`, `db/schema.sql`. Lihat [REFERENCE.md](./REFERENCE.md).

## Quick start

Prasyarat: Go 1.22+, MySQL 8.0.

```bash
# 1. Siapkan database
mysql -u root -p -e "CREATE DATABASE bank_sampah CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
mysql -u root -p bank_sampah < db/schema.sql
mysql -u root -p bank_sampah < db/seed.sql

# 2. Konfigurasi
cp .env.example .env
# edit DB_DSN, SESSION_SECRET, CRON_SECRET

# 3. Akun demo (bcrypt dihitung saat seed)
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

> Ganti kata sandi demo sebelum dipakai di lingkungan nyata.

## Struktur singkat

```text
cmd/web/                 # entry point: config, DB, repo, service, handler, router
cmd/seed/                # seeder akun & data contoh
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
```

Detail lengkap: [ARCHITECTURE.md](./ARCHITECTURE.md).

## Alur singkat

1. Browser meminta halaman (`GET`).
2. Middleware memuat sesi, memeriksa role, dan menaruh user di context.
3. Handler memanggil service, lalu merender template.
4. Form dikirim (`POST`), service memvalidasi & menulis dalam transaksi DB.
5. Sukses → redirect `303` (PRG); gagal validasi → render ulang form `422`.

## Aturan bisnis yang tidak boleh dilanggar

1. Harga beli/jual dikunci pada detail transaksi.
2. Tunggakan dilunasi lebih dulu dari nilai setoran.
3. Sisa saldo setelah penarikan minimal Rp10.000.
4. Iuran Rp15.000 per tanggal 1, idempoten per periode.
5. Residu pemilahan tidak masuk stok.
6. Laba penjualan = pendapatan − HPP (weighted average cost).
7. Semua perubahan saldo/stok dalam satu transaksi DB.
8. Transaksi tidak boleh dihapus/diubah diam-diam.
9. Master data memakai soft delete (`deleted_at`); transaksi append-only.

## Konteks

Proyek mata kuliah Pemrograman Web. Data dan angka pada mockup adalah contoh, bukan data nyata.
