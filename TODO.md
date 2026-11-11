# TODO — Roadmap Implementasi Berseri

**Versi:** 2.0 (SSR, selaras `go-produk`)
**Status:** Rencana eksekusi
**Terkait:** [PRD.md](./PRD.md), [ARCHITECTURE.md](./ARCHITECTURE.md), [DATABASE.md](./DATABASE.md), [API.md](./API.md), [DESIGN.md](./DESIGN.md), [REFERENCE.md](./REFERENCE.md)

---

## Cara memakai dokumen ini

- Kerjakan **berurutan per fase**; fase berikutnya bergantung pada fase sebelumnya.
- Satu task = satu deliverable yang bisa diuji.
- Estimasi: **S** ≤ 2 jam, **M** ≤ 1 hari, **L** 1–2 hari.
- Tandai `[x]` hanya jika acceptance criteria terpenuhi dan tes lulus.
- Setiap task wajib memperbarui dokumentasi terkait bila perilaku berubah.
- Pola struktur mengikuti proyek rujukan: `cmd/web`, `internal/*`, `templates/`, `db/schema.sql`. Lihat [REFERENCE.md](./REFERENCE.md).

## Definition of Done (semua task)

- [ ] Kode ter-format (`gofmt`), lolos `go vet`.
- [ ] Unit test aturan bisnis lulus (bila menyentuh service).
- [ ] Route diuji manual: GET, POST, redirect 303, error 422/404/409.
- [ ] Form mempertahankan nilai lama saat validasi gagal.
- [ ] UI punya state kosong/error; tombol submit memberi feedback.
- [ ] Tidak ada data sensitif di log.
- [ ] Dokumentasi (`API.md`, `DATABASE.md`, `DESIGN.md`) diperbarui bila perlu.

---

## Fase 0 — Fondasi SSR

**Tujuan:** aplikasi kosong bisa jalan, terhubung DB, dan menyajikan halaman login.
**Kriteria keluar:** `go run ./cmd/web` menyala, `GET /healthz` → 200, `GET /login` menampilkan form.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T0.1 | Inisialisasi module + struktur folder | `go.mod`, `cmd/web/main.go`, `.gitignore`, `.env.example` | `go build ./...` sukses; folder sesuai ARCHITECTURE §5 | S |
| T0.2 | Config loader + validasi env | `internal/config/config.go` | `godotenv`; env wajib kosong → error jelas; default benar | S |
| T0.3 | Koneksi MySQL + pool + `WithTx` | `internal/repository/tx.go`, `cmd/web/main.go` | Ping sukses; rollback saat error; `DBTX` dipakai repo | S |
| T0.4 | Skema awal | `db/schema.sql` | 12 tabel + FK + CHECK + `deleted_at` master | M |
| T0.5 | Seed master | `db/seed.sql` | 6 jenis sampah + 5 pengaturan | S |
| T0.6 | Seeder akun | `cmd/seed/main.go` | Admin & nasabah demo login; bcrypt cost 12 | S |
| T0.7 | Renderer + layout + partials | `internal/handler/render.go`, `templates/layout.html`, `templates/partials/*` | Halaman contoh dirender; `rupiah`/`kg`/`tanggal` tersedia | M |
| T0.8 | Static file server | `cmd/web/main.go`, `static/**` | `/static/css/app.css` 200; `Cache-Control` wajar | S |
| T0.9 | Halaman error + `gagal` | `internal/handler/errors.go`, `templates/error.html` | 404/409/500 dirender; detail internal tidak bocor | S |
| T0.10 | Middleware dasar | `internal/middleware/{recover,logging,security}.go` | Panic → 500; header keamanan; log request + request ID | S |
| T0.11 | Health check | `internal/handler/halaman.go` | `GET /healthz` JSON; DB gagal → 503 | S |

**Verifikasi fase:**

```bash
go build ./...
mysql -u root -p bank_sampah < db/schema.sql
mysql -u root -p bank_sampah < db/seed.sql
go run ./cmd/seed
go run ./cmd/web
curl -i http://localhost:8080/healthz
curl -i http://localhost:8080/login
```

---

## Fase 1 — Auth & shell

**Tujuan:** login/logout/register, sesi cookie, role guard, shell admin/nasabah.
**Kriteria keluar:** admin & nasabah login, diarahkan ke beranda berbeda; `/admin/*` menolak nasabah.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T1.1 | Model & repo user | `internal/model/user.go`, `internal/repository/user.go` | Cari via email/username; cek `is_active`, `session_version` | S |
| T1.2 | Auth service | `internal/service/auth.go` | Login, register (nasabah + user satu tx), ganti password | M |
| T1.3 | Cookie sesi | `internal/auth/session.go` | HMAC-SHA256; HttpOnly, SameSite=Lax, Secure opsional | S |
| T1.4 | Middleware auth + role | `internal/middleware/{auth,role}.go` | Belum login → redirect `/login?next=`; role salah → 403 | S |
| T1.5 | Handler & template login | `internal/handler/auth.go`, `templates/auth/login.html` | POST sukses 303; gagal 401 re-render | M |
| T1.6 | Handler & template register | `internal/handler/auth.go`, `templates/auth/register.html` | Validasi email/password; 303 `/login?ok=registered` | M |
| T1.7 | Logout | `internal/handler/auth.go` | POST → hapus cookie → 303 `/login?ok=logout` | S |
| T1.8 | Rate limit login/register | `internal/middleware/ratelimit.go` | Percobaan ke-6 → 429 halaman error | S |
| T1.9 | Shell + sidebar + flash | `templates/layout.html`, `templates/partials/{header,sidebar,flash}.html` | Menu sesuai role; item aktif; flash dari kode | M |
| T1.10 | Redirect root | `internal/handler/halaman.go` | `/` → `/admin`, `/nasabah/beranda`, atau `/login` | S |

**Verifikasi fase:**

```bash
curl -i -c cookie.txt -X POST http://localhost:8080/login \
  -d 'identifier=admin&password=admin123'
curl -i -b cookie.txt http://localhost:8080/admin
curl -i -b cookie.txt http://localhost:8080/nasabah/beranda   # harus 403/redirect
```

---

## Fase 2 — Data master

**Tujuan:** CRUD nasabah & jenis sampah, profil nasabah, halaman layanan.
**Kriteria keluar:** admin dapat menambah/mengubah/menonaktifkan nasabah dan jenis; hapus ter-guard; soft delete.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T2.1 | Repo nasabah | `internal/repository/nasabah.go` | List/search/pagination; `GetForUpdate`; filter `deleted_at IS NULL` | M |
| T2.2 | Service nasabah | `internal/service/nasabah.go` | Nomor rekening otomatis; validasi; guard hapus konflik | M |
| T2.3 | Handler + template nasabah | `internal/handler/nasabah.go`, `templates/admin/nasabah/{list,form,detail}.html` | CRUD + search + status; form error inline | L |
| T2.4 | Repo jenis sampah | `internal/repository/sampah.go` | List filter kategori; `GetManyForUpdate` urut `id ASC` | S |
| T2.5 | Service jenis sampah | `internal/service/sampah.go` | Kode unik; stok awal 0; perubahan harga tidak mengubah snapshot | M |
| T2.6 | Handler + template jenis | `internal/handler/sampah.go`, `templates/admin/jenis/{list,form}.html` | CRUD + filter kategori; hapus guard | L |
| T2.7 | Profil nasabah | `internal/handler/nasabah.go`, `templates/nasabah/profil.html` | GET read-only; POST ubah nama/alamat/telp; 303 `?ok=profile` | M |
| T2.8 | Halaman layanan | `internal/handler/nasabah.go`, `templates/nasabah/layanan.html` | Katalog harga aktif + batas minimum; tanpa HPP | S |
| T2.9 | Soft delete + audit | `db/schema.sql`, repo | `deleted_at` diisi; list default menyembunyikan | S |

**Verifikasi fase:**

```bash
# login admin lalu
curl -i -b cookie.txt -X POST http://localhost:8080/admin/jenis \
  -d 'kode=KRD&nama=Kardus&kategori=terpilah&harga_beli=1300&harga_jual=1800'
curl -i -b cookie.txt http://localhost:8080/admin/jenis
```

---

## Fase 3 — Saldo, setoran, iuran

**Tujuan:** inti ledger: setoran + tunggakan, penarikan, iuran idempoten, buku tabungan.
**Kriteria keluar:** semua invariant saldo terpenuhi; rekonsiliasi 0 selisih.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T3.1 | Repo mutasi + counter | `internal/repository/{mutasi,counter}.go` | Insert mutasi + snapshot; counter atomik | M |
| T3.2 | Service penarikan | `internal/service/nasabah.go` | `saldo − nominal ≥ 10.000`; mutasi `tarik`; lock nasabah | M |
| T3.3 | Nomor dokumen | `internal/service/counter.go` | `STR-YYYYMMDD-NNNN`; pratinjau tanpa increment | S |
| T3.4 | Service setoran | `internal/service/setoran.go` | Snapshot harga; potong tunggakan; 2 mutasi; stok naik | L |
| T3.5 | Handler + template setoran | `internal/handler/setoran.go`, `templates/admin/setoran/{form,detail}.html` | Baris dinamis; ringkasan server; 303 detail | L |
| T3.6 | Iuran idempoten | `internal/service/iuran.go`, `internal/handler/cron.go` | Run 2× periode sama tidak dobel; summary benar | L |
| T3.7 | Tabungan nasabah | `internal/handler/nasabah.go`, `templates/nasabah/tabungan.html` | Saldo, filter bulan/tipe, pagination; modal tarik | L |
| T3.8 | Tabungan admin | `templates/admin/nasabah/tabungan.html` | Riwayat + tarik atas nama nasabah | M |
| T3.9 | Beranda nasabah | `templates/nasabah/beranda.html`, `internal/service/laporan.go` | 3 kartu + grafik 12 bulan + 5 aktivitas | M |
| T3.10 | Iuran manual admin | `internal/handler/setoran.go` atau `iuran.go` | `POST /admin/iuran` → 303 `?ok=iuran` | S |

**Verifikasi fase (wajib):**

```sql
-- harus 0 baris
SELECT n.id, n.saldo, COALESCE(SUM(m.nominal),0) ledger
FROM nasabah n LEFT JOIN mutasi_saldo m ON m.nasabah_id = n.id
GROUP BY n.id, n.saldo
HAVING ABS(n.saldo - ledger) > 0.009;
```

---

## Fase 4 — Gudang

**Tujuan:** pemilahan dengan alokasi biaya, penjualan dengan HPP/laba, halaman stok.
**Kriteria keluar:** stok & nilai stok konsisten; laba per jenis benar.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T4.1 | Service pemilahan | `internal/service/pemilahan.go` | Validasi stok & total; alokasi biaya proporsional | L |
| T4.2 | Handler + template pemilahan | `internal/handler/pemilahan.go`, `templates/admin/pemilahan/{form,list}.html` | Riwayat + total; error inline | L |
| T4.3 | Service penjualan + HPP | `internal/service/penjualan.go` | `HPP = avg_cost × berat`; laba per detail; stok turun | L |
| T4.4 | Handler + template penjualan | `internal/handler/penjualan.go`, `templates/admin/penjualan/{form,detail,list}.html` | `INV-...`; stok tersedia; 303 detail | L |
| T4.5 | Halaman stok | `internal/handler/laporan.go`, `templates/admin/stok.html` | 3 KPI, filter, tabel, cetak | M |
| T4.6 | Print styles | `static/css/pages.css` | Sidebar/tombol hilang saat cetak; A4 rapi | S |

**Verifikasi fase:**

```sql
-- stok tidak negatif
SELECT * FROM jenis_sampah WHERE stok_kg < 0 OR nilai_stok < 0;
-- laba header = sum detail
SELECT p.id, p.total_laba, SUM(d.laba) FROM penjualan_pengepul p
JOIN penjualan_detail d ON d.penjualan_id = p.id
GROUP BY p.id, p.total_laba HAVING ABS(p.total_laba - SUM(d.laba)) > 0.009;
```

---

## Fase 5 — Dashboard admin & laporan

**Tujuan:** dashboard admin, laporan keuangan, grafik, cetak, pengaturan.
**Kriteria keluar:** angka dashboard cocok dengan query manual; grafik tampil; cetak A4 rapi.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T5.1 | Service laporan dashboard | `internal/service/laporan.go`, `internal/repository/laporan.go` | 5 KPI + 7 hari + stok + setoran terbaru | M |
| T5.2 | Laporan keuangan | `internal/service/laporan.go` | Ringkasan + per jenis + margin per periode | M |
| T5.3 | Template dashboard admin | `internal/handler/halaman.go`, `templates/admin/beranda.html` | KPI, 2 grafik, tabel, CTA | L |
| T5.4 | Template laporan | `templates/admin/laporan.html` | Filter periode, 4 KPI, tabel, bar chart | L |
| T5.5 | Chart.js vendored + `charts.js` | `static/vendor/chart.umd.min.js`, `static/js/charts.js` | Tanpa CDN; fallback tabel tanpa JS | M |
| T5.6 | Pengaturan | `internal/handler/pengaturan.go`, `internal/repository/pengaturan.go`, `templates/admin/pengaturan.html` | GET/POST; validasi angka | S |

---

## Fase 6 — Pengerasan & rilis

**Tujuan:** kualitas, keamanan, dokumentasi, deploy.
**Kriteria keluar:** semua tes lulus, tidak ada temuan kritis, demo siap.

| ID | Task | File utama | Acceptance | Est |
| --- | --- | --- | --- | --- |
| T6.1 | Unit test aturan bisnis | `internal/service/*_test.go` | 20 kasus di TESTING.md lulus | L |
| T6.2 | Integration test handler | `internal/handler/*_test.go` | Login, setoran, tarik, iuran, penjualan (form POST) | L |
| T6.3 | Test render template | `internal/handler/render_test.go` | Semua halaman render tanpa error | M |
| T6.4 | Audit keamanan | seluruh app | Checklist SECURITY.md terpenuhi | M |
| T6.5 | Responsif & a11y | `templates/**`, `static/**` | 360/768/1280; keyboard; kontras | M |
| T6.6 | Seed demo lengkap | `cmd/seed/main.go` | Dashboard & laporan berisi data contoh | M |
| T6.7 | Docker + compose | `Dockerfile`, `docker-compose.yml` | `docker compose up` jalan | M |
| T6.8 | Systemd + cron iuran | `deploy/*` | Timer memanggil `/cron/iuran-bulanan` | S |
| T6.9 | README final + screenshot | `README.md` | Quick start terverifikasi | S |
| T6.10 | UAT dengan pengurus | — | Skenario E2E TESTING.md lulus | M |

---

## Fase 7 — Backlog pasca-MVP

| ID | Fitur | Alasan |
| --- | --- | --- |
| T7.1 | Pembatalan/void transaksi + jurnal balik | Koreksi salah input |
| T7.2 | Opname & penyesuaian stok | Selisih fisik |
| T7.3 | Reset kata sandi mandiri | Mengurangi beban admin |
| T7.4 | Ekspor CSV laporan | Kebutuhan arsip |
| T7.5 | Poin/reward nasabah | Mockup sudah menampilkan |
| T7.6 | Notifikasi WhatsApp/email | Engagement |
| T7.7 | Multi-RW/multi-gudang | Skala |
| T7.8 | Audit log aksi admin | Kepatuhan |
| T7.9 | REST API `/api/v1` | Klien mobile di masa depan |

---

## Urutan kritis

```text
T0 → T1 → T2 → T3 → T4 → T5 → T6
              └── T3.6 (iuran) bisa paralel dengan T3.7–T3.9 setelah T3.1
```

## Pertanyaan terbuka

| # | Pertanyaan | Status | Dampak |
| --- | --- | --- | --- |
| Q1 | Nasabah boleh menarik langsung tanpa persetujuan admin? | **Diputuskan:** ya (ADR-010) | Alur & UI |
| Q2 | Format nomor rekening: `NSB-0001` atau 10 digit? | **Diputuskan:** `NSB-0001` (ADR-015) | Data & UI |
| Q3 | Poin/reward masuk penilaian? | **Diputuskan:** di luar MVP (ADR-011) | Scope |
| Q4 | Perlu bukti setoran cetak untuk nasabah? | Terbuka | Fitur tambahan |
| Q5 | Siapa menjalankan cron iuran di produksi? | Terbuka | Deployment |
| Q6 | Perlu halaman pengaturan admin di MVP? | **Diputuskan:** ya, halaman minimal (T5.6) | Scope |

> Keputusan default tercatat di [DECISIONS.md](./DECISIONS.md). Jika jawaban berubah, perbarui ADR terkait.
