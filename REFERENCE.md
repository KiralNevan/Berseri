# REFERENCE — Proyek rujukan `go-produk`

**Sumber:** `C:\Kuliah Dan Projek\SMT 5\Pemograman Web\go-produk.zip` (proyek `go-class`).
**Tujuan:** menyelaraskan struktur, lapisan, dan gaya kode Berseri dengan proyek rujukan, tanpa menyalin domainnya.

---

## 1. Struktur yang diamati

```text
go-produk/
├── cmd/web/main.go
├── internal/
│   ├── config/config.go
│   ├── handler/
│   │   ├── halaman.go
│   │   ├── produk.go
│   │   └── render.go
│   ├── middleware/logging.go
│   ├── model/produk.go
│   ├── repository/produk.go
│   └── service/produk.go
├── templates/
│   ├── layout.html
│   ├── header.html
│   ├── sidebar.html
│   ├── footer.html
│   ├── home.html
│   ├── profil.html
│   └── produk/{list,form,detail}.html
├── db/schema.sql
├── .env
├── go.mod
└── go.sum
```

## 2. Pola yang diadopsi

| Pola di rujukan | Penerapan di Berseri |
| --- | --- |
| `cmd/web/main.go` sebagai entry point | `cmd/web/main.go` |
| `internal/config` + `godotenv` | `internal/config/config.go` + secret & zona waktu |
| `internal/model` + `ErrNotFound` | `internal/model/*.go` + `ErrNotFound`, `ErrConflict` |
| `internal/repository` berisi SQL per domain | `internal/repository/*.go` + helper `WithTx` |
| `internal/service` berisi validasi & aturan | `internal/service/*.go` + `ValidasiError` |
| `internal/handler` memanggil service | `internal/handler/*.go` + `PageData` |
| `Renderer` + `html/template` | `internal/handler/render.go` |
| `templates/layout.html` + header/sidebar/footer | `templates/layout.html` + `templates/partials/` |
| `html/template` auto-escape | Semua data dirender lewat template; tanpa `innerHTML` |
| `http.NewServeMux` pola Go 1.22 | `GET /admin/nasabah/{id}` dsb. |
| `middleware.Logging` | `middleware.Logging` + `Recover`, `Auth`, `RequireRole`, `Security` |
| `db/schema.sql` | `db/schema.sql` + `db/seed.sql` |
| Soft delete `deleted_at` | `nasabah` dan `jenis_sampah` |
| Helper `rupiah(int)` | `rupiah`, `rupiah2`, `kg`, `tanggal`, `tanggal_panjang`, `persen` di `FuncMap` |
| PRG: `http.Redirect` 303 setelah POST | Semua form POST |
| `gagal(w, err)` memetakan error | `gagal(w, r, err)` + re-render form untuk validasi |
| `ValidasiError` di service | `ValidasiError` + `AppError` domain |
| `strconv.Atoi` untuk form | `strconv.ParseInt`/`decimal.NewFromString` |
| `.env` + `DB_DSN` | `.env` + `DB_DSN`, `SESSION_SECRET`, `CRON_SECRET` |

## 3. Perbedaan yang disengaja

| Area | Rujukan | Berseri | Alasan |
| --- | --- | --- | --- |
| Rendering | SSR murni | SSR + JS kecil untuk grafik & baris dinamis | Mockup membutuhkan grafik dan form multi-baris |
| Uang/berat | `int` | `DECIMAL` + `shopspring/decimal` | Berat kg pecahan dan saldo harus tepat |
| Akses DB | Repo langsung `*sql.DB` | Repo + `WithTx` | Saldo/stok harus atomik |
| Auth | Tidak ada | `users`, cookie sesi, role | Dua peran: admin & nasabah |
| Hapus | Soft delete | Soft delete master; transaksi append-only | Audit keuangan |
| Error | `http.Error` | Re-render form + halaman error | Input pengguna tidak hilang |
| Aset | CSS inline | `static/css` & `static/js` | Halaman lebih banyak |
| Grafik | Tidak ada | Chart.js vendored | Dashboard & laporan |
| Tes | Tidak ada | Unit + integration | Kualitas & nilai akademik |
| CSRF | Tidak ada | `SameSite=Lax` + cek Origin | Form POST lintas situs |

## 4. Checklist keselarasan

- [ ] `cmd/web/main.go` ada dan hanya berisi wiring.
- [ ] `internal/{config,model,repository,service,handler,middleware}` ada.
- [ ] `templates/layout.html` + partials; halaman di `templates/<domain>/`.
- [ ] `db/schema.sql` dan `db/seed.sql` ada.
- [ ] `go run ./cmd/web` menjalankan aplikasi.
- [ ] Handler tidak berisi SQL; repository tidak berisi aturan bisnis.
- [ ] `gagal` memetakan `ValidasiError`, `ErrNotFound`, `ErrConflict`, dan error tak dikenal.
- [ ] `rupiah`, `kg`, `tanggal` tersedia di template.
- [ ] POST sukses selalu redirect 303 (PRG).
- [ ] `deleted_at` dipakai untuk master data.
- [ ] Tidak ada `float64` untuk uang/berat.

## 5. Catatan

Proyek rujukan adalah CRUD sederhana tanpa transaksi, auth, atau tes. Berseri memakai **pola strukturnya**, bukan seluruh isinya. Keputusan yang menyimpang dicatat di [DECISIONS.md](./DECISIONS.md).
