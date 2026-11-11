# Pembagian Tugas — Berseri (5 Orang)

**Versi:** 1.0
**Status:** Rencana kerja tim
**Terkait:** [TODO.md](./TODO.md), [PRD.md](./PRD.md), [ARCHITECTURE.md](./ARCHITECTURE.md), [API.md](./API.md), [DESIGN.md](./DESIGN.md), [AGENTS.md](./AGENTS.md)

---

## Cara memakai dokumen ini

- Pembagian dilakukan **per fitur (vertical slice)**: satu orang memiliki `repository → service → handler → template → test` untuk domainnya.
- Urutan fase tetap mengikuti [TODO.md](./TODO.md). Fase 0–1 adalah **critical path** yang harus selesai lebih dulu.
- Tandai `[x]` hanya jika acceptance criteria task terpenuhi dan tes lulus.
- Semua aturan di [AGENTS.md](./AGENTS.md) tetap berlaku (decimal, lock order, PRG 303, tanpa `template.HTML`, dll).
- Setiap orang memakai branch sendiri: `feat/<slug>` dan PR ke `main` (lihat §8).

---

## 1. Ringkasan pembagian

| Orang | Peran | Domain fitur | Fase / Task | Beban |
| --- | --- | --- | --- | --- |
| **A** | Fondasi & Auth | Infrastruktur, autentikasi, sesi, role guard, shell UI, deploy | Fase 0, Fase 1, T6.7, T6.8 | Berat di awal |
| **B** | Data Master | Nasabah, jenis sampah & harga, profil, halaman layanan | Fase 2, T6.3 | Sedang |
| **C** | Ledger Saldo | Setoran, tunggakan, mutasi, penarikan, iuran, buku tabungan, beranda nasabah | Fase 3, T6.2 (ledger) | Berat |
| **D** | Gudang | Pemilahan, penjualan + HPP/laba, stok, print | Fase 4, T6.2 (gudang) | Sedang-berat |
| **E** | Dashboard & Laporan + QA Lead | Dashboard admin, laporan keuangan, Chart.js, pengaturan, QA/keamanan/UAT | Fase 5, T6.1, T6.4–T6.6, T6.9, T6.10 | Berat di akhir |

---

## 2. Detail per orang

### A — Fondasi & Auth

**Tujuan:** aplikasi kosong bisa jalan, terhubung DB, dan menyajikan login/register dengan role guard.

| Task | Deliverable | Acceptance |
| --- | --- | --- |
| T0.1 | `go.mod`, `cmd/web/main.go`, `.gitignore`, `.env.example` | `go build ./...` sukses |
| T0.2 | `internal/config/config.go` | Env wajib kosong → error jelas |
| T0.3 | `internal/repository/tx.go`, pool MySQL | Ping sukses; rollback saat error |
| T0.4 | `db/schema.sql` | 12 tabel + FK + CHECK + `deleted_at` |
| T0.5–T0.6 | `db/seed.sql`, `cmd/seed/main.go` | Admin & nasabah demo login |
| T0.7–T0.9 | Renderer, layout, partials, halaman error | `rupiah`/`kg`/`tanggal` tersedia |
| T0.10–T0.11 | Middleware dasar, `/healthz` | Panic → 500; DB gagal → 503 |
| T1.1–T1.8 | Model/repo user, auth service, cookie sesi, middleware auth+role, login, register, logout, rate limit | Login sukses 303; role salah 403; percobaan ke-6 → 429 |
| T1.9–T1.10 | Shell + sidebar + flash, redirect root | Menu sesuai role |
| T6.7 | `Dockerfile`, `docker-compose.yml` | `docker compose up` jalan |
| T6.8 | `deploy/*` systemd + cron iuran | Timer memanggil `/cron/iuran-bulanan` |

**File milik A:** `cmd/web/**`, `internal/config/**`, `internal/auth/**`, `internal/middleware/**`, `templates/layout.html`, `templates/auth_layout.html`, `templates/partials/**`, `templates/error.html`, `db/schema.sql`, `db/seed.sql`, `cmd/seed/**`.

---

### B — Data Master

**Tujuan:** admin dapat mengelola nasabah dan jenis sampah; nasabah dapat melihat profil dan katalog harga.

| Task | Deliverable | Acceptance |
| --- | --- | --- |
| T2.1 | `internal/repository/nasabah.go` | List/search/pagination; `GetForUpdate`; filter `deleted_at IS NULL` |
| T2.2 | `internal/service/nasabah.go` | Nomor rekening otomatis; guard hapus konflik |
| T2.3 | `internal/handler/nasabah.go`, `templates/admin/nasabah/{list,form,detail}.html` | CRUD + search + status; error inline |
| T2.4–T2.5 | Repo & service jenis sampah | `GetManyForUpdate` urut `id ASC`; kode unik; snapshot aman |
| T2.6 | `internal/handler/sampah.go`, `templates/admin/jenis/{list,form}.html` | CRUD + filter kategori; hapus guard |
| T2.7 | Profil nasabah | Ubah nama/alamat/telp; 303 `?ok=profile` |
| T2.8 | Halaman layanan | Katalog harga aktif + batas minimum; tanpa HPP |
| T2.9 | Soft delete + audit | `deleted_at` diisi; list default menyembunyikan |
| T6.3 | `internal/handler/render_test.go` | Semua halaman render tanpa error |

**File milik B:** `internal/{repository,service,handler}/{nasabah,sampah}.go`, `templates/admin/nasabah/**`, `templates/admin/jenis/**`, `templates/nasabah/{profil,layanan}.html`.

**Kontrak yang wajib disepakati lebih dulu (dipakai C):**
```go
func (r *NasabahRepo) GetForUpdate(ctx context.Context, db DBTX, id int64) (model.Nasabah, error)
func (r *SampahRepo) GetManyForUpdate(ctx context.Context, db DBTX, ids []int64) ([]model.JenisSampah, error) // urut id ASC
```

---

### C — Ledger Saldo

**Tujuan:** inti ledger — setoran + potong tunggakan, penarikan, iuran idempoten, buku tabungan. Semua invariant saldo harus 0 selisih.

| Task | Deliverable | Acceptance |
| --- | --- | --- |
| T3.1 | `internal/repository/{mutasi,counter}.go` | Insert mutasi + snapshot; counter atomik |
| T3.2 | Service penarikan | `saldo − nominal ≥ 10.000`; mutasi `tarik`; lock nasabah |
| T3.3 | Nomor dokumen | `STR-YYYYMMDD-NNNN`; pratinjau tanpa increment |
| T3.4 | `internal/service/setoran.go` | Snapshot harga; potong tunggakan; 2 mutasi; stok naik |
| T3.5 | `templates/admin/setoran/{form,detail}.html` | Baris dinamis; ringkasan server; 303 detail |
| T3.6 | Iuran idempoten | Run 2× periode sama tidak dobel |
| T3.7–T3.8 | Tabungan nasabah & admin | Saldo, filter bulan/tipe, pagination; tarik |
| T3.9 | Beranda nasabah | 3 kartu + grafik 12 bulan + 5 aktivitas |
| T3.10 | Iuran manual admin | `POST /admin/iuran` → 303 `?ok=iuran` |
| T6.2 | Integration test ledger | Login, setoran, tarik, iuran; cek 303 + `Location` |

**File milik C:** `internal/{repository,service,handler}/{setoran,mutasi,counter,iuran}.go`, `templates/admin/setoran/**`, `templates/nasabah/{tabungan,beranda}.html`, `templates/admin/nasabah/tabungan.html`.

**Verifikasi wajib (rekonsiliasi 0 selisih):**
```sql
SELECT n.id, n.saldo, COALESCE(SUM(m.nominal),0) AS ledger
FROM nasabah n LEFT JOIN mutasi_saldo m ON m.nasabah_id = n.id
GROUP BY n.id, n.saldo
HAVING ABS(n.saldo - ledger) > 0.009;
```

---

### D — Gudang

**Tujuan:** pemilahan dengan alokasi biaya, penjualan dengan HPP/laba, halaman stok, dan cetak.

| Task | Deliverable | Acceptance |
| --- | --- | --- |
| T4.1 | `internal/service/pemilahan.go` | Validasi stok & total; alokasi biaya proporsional |
| T4.2 | Handler + template pemilahan | Riwayat + total; error inline |
| T4.3 | `internal/service/penjualan.go` | `HPP = avg_cost × berat`; laba per detail; stok turun |
| T4.4 | Handler + template penjualan | `INV-...`; stok tersedia; 303 detail |
| T4.5 | Halaman stok | 3 KPI, filter, tabel, cetak |
| T4.6 | `static/css/pages.css` | Sidebar/tombol hilang saat cetak; A4 rapi |
| T6.2 | Integration test gudang | Stok tidak negatif; `laba header = Σ detail` |

**File milik D:** `internal/{service,handler}/{pemilahan,penjualan}.go`, `templates/admin/pemilahan/form.html`, `templates/admin/penjualan/{form,detail}.html`, `templates/admin/stok.html`, `static/css/pages.css`.

**Dependensi:** butuh `jenis_sampah.stok_kg`, `nilai_stok`, dan `avg_cost` dari C (T3.4) sebelum T4.1/T4.3.

---

### E — Dashboard & Laporan + QA Lead

**Tujuan:** dashboard admin, laporan keuangan per jenis, grafik Chart.js, pengaturan, serta memimpin QA/keamanan/UAT.

| Task | Deliverable | Acceptance |
| --- | --- | --- |
| T5.1 | Service laporan dashboard | 5 KPI + 7 hari + stok + setoran terbaru |
| T5.2 | Laporan keuangan | Ringkasan + per jenis + margin per periode |
| T5.3 | `templates/admin/beranda.html` | KPI, 2 grafik, tabel, CTA |
| T5.4 | `templates/admin/laporan.html` | Filter periode, 4 KPI, tabel, bar chart |
| T5.5 | Chart.js vendored + `charts.js` | Tanpa CDN; fallback tabel tanpa JS |
| T5.6 | Pengaturan | GET/POST; validasi angka |
| T6.1 | Koordinasi seluruh unit test (U-01–U-27) | Semua kasus TESTING.md lulus |
| T6.4 | Audit keamanan | Checklist SECURITY.md terpenuhi |
| T6.5 | Responsif & a11y | 360/768/1280; keyboard; kontras |
| T6.6 | Seed demo lengkap | Dashboard & laporan berisi data contoh |
| T6.9 | README final + screenshot | Quick start terverifikasi |
| T6.10 | UAT dengan pengurus | Skenario E2E TESTING.md lulus |

**File milik E:** `internal/service/laporan.go`, `internal/repository/laporan.go`, `internal/handler/{laporan,pengaturan}.go`, `templates/admin/{beranda,laporan,pengaturan,stok}.html` (koordinasi dengan D untuk `stok.html`), `static/js/charts.js`, `static/vendor/chart.umd.min.js`.

---

## 3. Urutan & paralelisasi

```text
Minggu 1   A: Fase 0 + Fase 1        (critical path, ~4–5 hari)
           B/C/D/E: baca dokumen, siapkan model & kontrak interface, belum coding

Minggu 2   A selesai → B, C, E mulai paralel
           B (Fase 2) ──► C butuh repo nasabah & jenis sampah
           C (Fase 3) ──► D butuh stok dari setoran
           E (Fase 5) mulai dari laporan read-only + pengaturan

Minggu 3   B selesai, bantu D; C selesai, lanjut test ledger
           D (Fase 4) + E (dashboard/laporan)

Minggu 4   Semua: T6.1–T6.3 (unit/integration/render); E pimpin T6.4–T6.10
```

**Diagram dependensi:**

```text
T0 → T1 (A) ─┬─► T2 (B) ──► T3 (C) ──► T4 (D) ──► T5 (E) ──► T6
             │        └──────────────► T3
             └──────────────────────► T5 (laporan read-only bisa lebih awal)
```

---

## 4. File rawan rebutan (satu pemilik)

| File | Pemilik | Aturan |
| --- | --- | --- |
| `cmd/web/main.go` (wiring) | **A** | Orang lain mengirim konstruktor; hanya A menyambung route |
| `db/schema.sql`, `db/seed.sql` | **A** | Perubahan skema lewat usulan ke A |
| `templates/layout.html`, `templates/partials/**` | **A** | B/C/D/E hanya mengisi `{{define "content"}}` |
| `static/css/{tokens,base,layout,components,pages}.css` | **A** (base/layout), **E** (komponen laporan), **D** (pages/cetak) | Section terpisah, hindari timpa |
| `static/js/app.js` | **B** (form master), **C/D** (baris setoran/pemilahan/penjualan) | Fungsi terpisah; sepakati nama helper |
| `templates/admin/stok.html` | **D** (tabel & print), **E** (KPI/laporan) | D pemilik file; E mengirim partial KPI |

**Aturan umum:** jangan mengubah file milik orang lain tanpa koordinasi di PR/chat. Perubahan lintas domain = PR terpisah dengan reviewer pemilik file.

---

## 5. Tanggung jawab test

| Orang | Test wajib |
| --- | --- |
| A | Auth service (login/register/logout), middleware role, `/healthz` |
| B | Nasabah service (nomor rekening, guard hapus), jenis service (kode unik, snapshot), render test semua template master |
| C | Setoran (snapshot, potong tunggakan, 2 mutasi), penarikan (batas 10.000), iuran idempoten, integrasi `SUM(nominal) = saldo` |
| D | Pemilahan (validasi stok & total, alokasi proporsional), penjualan (HPP, laba, stok tidak negatif), `laba header = Σ detail` |
| E | Laporan (KPI & margin), render template, a11y, audit keamanan, UAT |

**Perintah verifikasi (semua orang):**
```bash
gofmt -w .
go vet ./...
go build ./...
go test ./...
go test -race -p 1 ./...
```

---

## 6. Definition of Done per fitur

- [ ] Perilaku sesuai acceptance criteria di [PRD.md](./PRD.md) §7.
- [ ] Unit test aturan bisnis domain lulus; integration test untuk route baru.
- [ ] Route diuji manual: GET, POST, redirect `303`, error `422/404/409`.
- [ ] Form mempertahankan nilai lama saat validasi gagal; error inline.
- [ ] UI punya state kosong/error; tombol submit memberi feedback.
- [ ] Tidak ada `float64` untuk uang/berat, `template.HTML`, atau `innerHTML` dengan data pengguna.
- [ ] Tidak ada data sensitif di log.
- [ ] `API.md`/`DATABASE.md`/`DESIGN.md` diperbarui bila perilaku berubah.
- [ ] Tidak ada perubahan tak terkait dalam diff.

---

## 7. Ritme kerja tim

| Kapan | Aktivitas |
| --- | --- |
| Awal minggu | Sync 15 menit: status task, blocker, kontrak interface |
| Harian | PR kecil (< 400 baris) ke `main`; reviewer = pemilik file terdampak |
| Tengah minggu | Cek rekonsiliasi saldo & stok di DB dev |
| Akhir minggu | Demo fitur yang selesai + update checklist TODO.md |
| Sebelum rilis | E pimpin UAT; semua perintah verifikasi §5 hijau |

---

## 8. Git & PR

Ikuti aturan [AGENTS.md](./AGENTS.md) §10 dan aturan global:

1. `git status -sb` sebelum mulai.
2. Buat branch **sebelum** staging: `git switch -c feat/<slug>` (contoh: `feat/setoran-tunggakan`).
3. Stage path spesifik, **bukan** `git add -A`.
4. Commit dengan pesan jelas: `feat(setoran): potong tunggakan otomatis`.
5. Push branch, buka PR, laporkan URL.
6. Jangan push langsung ke `main`.

**Penamaan branch per orang:**

| Orang | Contoh branch |
| --- | --- |
| A | `feat/fondasi-auth`, `feat/deploy` |
| B | `feat/master-nasabah`, `feat/master-jenis` |
| C | `feat/setoran-ledger`, `feat/iuran` |
| D | `feat/pemilahan`, `feat/penjualan` |
| E | `feat/dashboard-laporan`, `feat/pengaturan` |

---

## 9. Peta task → orang (ringkas)

| Fase | Task | Orang |
| --- | --- | --- |
| 0 | T0.1–T0.11 | A |
| 1 | T1.1–T1.10 | A |
| 2 | T2.1–T2.9 | B |
| 3 | T3.1–T3.5, T3.9–T3.10 | C |
| 3 | T3.6–T3.8 | C |
| 4 | T4.1–T4.6 | D |
| 5 | T5.1–T5.6 | E |
| 6 | T6.1, T6.4–T6.6, T6.9–T6.10 | E |
| 6 | T6.2 (ledger) | C |
| 6 | T6.2 (gudang) | D |
| 6 | T6.3 | B |
| 6 | T6.7–T6.8 | A |

---

## 10. Penyeimbangan beban (opsional)

Jika ingin beban lebih rata:

- Setelah Fase 1 selesai, **A** mengambil T6.4 (audit keamanan) dan T6.9 (README).
- **E** menyerahkan T6.5 (responsif/a11y) ke **B** karena B sudah pegang template master.
- **C** meminta **B** membantu T3.7 (tabungan) bila Fase 2 selesai lebih cepat.

---

> Jika ada keputusan pembagian yang berubah, perbarui dokumen ini dan catat alasannya sebagai ADR baru di [DECISIONS.md](./DECISIONS.md).
