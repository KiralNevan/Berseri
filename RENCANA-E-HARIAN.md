# Rencana Kerja E — 18 Nov 2026

**Cakupan hari ini:** bagian E yang tidak menunggu Fase 1 (auth) dan domain B/C/D.
**Aturan:** tidak commit, tidak push. `cmd/web/main.go`, `templates/layout.html`, `db/schema.sql`, `db/seed.sql` tetap milik A dan tidak disentuh.

## 1. Ringkasan target

| Task | Target hari ini | Status |
| --- | --- | --- |
| T5.6 | Pengaturan: model, repo, service, handler, template, tes | Selesai |
| T5.1 | Repo + service dashboard + tes (rentang bulan, hari kosong, margin) | Selesai |
| T5.2 | Repo + service laporan per jenis + tes (total = Σ detail, bulan kosong) | Selesai |
| T5.3 | Template dashboard admin + render test (tanpa route aktif) | Selesai |
| T5.4 | Template laporan keuangan + render test | Selesai |
| T5.5 | Muat Chart.js + `charts.js` hanya di halaman chart, fallback tabel | Selesai |

## 2. File baru

```text
internal/model/pengaturan.go
internal/model/laporan.go
internal/service/errors.go
internal/service/pengaturan.go
internal/service/laporan.go
internal/repository/pengaturan.go
internal/repository/laporan.go
internal/handler/pengaturan.go
internal/handler/laporan.go
templates/admin/pengaturan.html
templates/admin/beranda.html
templates/admin/laporan.html
```

Tes:

```text
internal/service/pengaturan_test.go
internal/service/laporan_test.go
internal/handler/pengaturan_test.go
internal/handler/render_laporan_test.go
internal/repository/pengaturan_test.go
internal/repository/laporan_test.go
```

Penyesuaian kecil (bukan file milik orang lain): `static/css/components.css` (section komponen laporan), `static/js/app.js` (`data-confirm`, `data-print`).

## 3. Kontrak yang dipakai

- `GET/POST /admin/pengaturan` — field `iuran_nominal`, `min_saldo`, `min_setoran_kg`; sukses `303 ?ok=updated`; gagal `422` dengan nilai lama.
- `GET /admin` — 5 KPI, grafik setoran 7 hari, stok 6 teratas, setoran terbaru 5, CTA.
- `GET /admin/laporan?bulan=YYYY-MM` — 4 KPI, tabel per jenis, total = Σ baris, bar chart laba.
- Grafik: `chart-setoran`, `chart-stok`, `chart-laba`; nilai JSON berupa string desimal (tanpa `float64`).
- Handler mengirim `Routes(*http.ServeMux)`; penyambungan ke `main.go` dilakukan A.

## 4. Urutan eksekusi

1. `internal/service/errors.go` + validasi pengaturan.
2. Repo/service/T5.6 + handler + template + tes.
3. Repo/service T5.1 + T5.2 + tes.
4. Template T5.3/T5.4 + CSS komponen + render test.
5. `gofmt -l .`, `go vet ./...`, `go build ./...`, `go test ./...`.

## 5. Bukti verifikasi

- `gofmt -l .` kosong.
- `go vet ./...` dan `go build ./...` bersih.
- `go test ./...` lulus; tes DB otomatis dilewati bila `DB_DSN` kosong atau bukan `bank_sampah_test`.
- Render test memastikan tidak ada `{{` tersisa dan chart JSON valid.

## 6. Di luar cakupan hari ini

- Akses halaman lewat router + role guard (menunggu A Fase 1).
- Angka nyata dashboard/laporan (menunggu C dan D).
- `POST /admin/iuran` (milik C); tombol disiapkan, route belum ada.
- Seed demo T6.6, audit T6.4, README T6.9, UAT T6.10.

## 7. Catatan koordinasi

- `service.ValidasiError` dan `service.AppError` diletakkan di `internal/service/errors.go` agar B/C/D memakai tipe yang sama.
- A perlu menyambungkan `LaporanHandler.Routes` dan `PengaturanHandler.Routes` setelah auth siap.
- D tetap pemilik `templates/admin/stok.html` dan aturan `@media print` di `pages.css`.
