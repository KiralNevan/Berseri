# ARCHITECTURE — Berseri

**Versi:** 2.0 (selaras dengan proyek rujukan `go-produk`)
**Status:** Disetujui
**Terkait:** [PRD.md](./PRD.md), [DATABASE.md](./DATABASE.md), [API.md](./API.md), [REFERENCE.md](./REFERENCE.md), [DECISIONS.md](./DECISIONS.md)

---

## 1. Prinsip arsitektur

1. **Server-side rendering (SSR).** Halaman dirender Go `html/template`; browser menerima HTML siap pakai. Tidak ada SPA dan tidak ada REST API publik.
2. **Satu binary.** Server Go menyajikan halaman, aset statis, dan endpoint utilitas (cron/health).
3. **Lapisan jelas.** `handler → service → repository → MySQL`. Handler tidak berisi SQL; repository tidak berisi aturan bisnis.
4. **Aturan bisnis di service.** Transaksi DB, locking, dan perhitungan decimal berada di service.
5. **Uang dan stok tidak pernah floating point.** `DECIMAL` di MySQL, `shopspring/decimal` di Go.
6. **Snapshot, bukan referensi harga.** Detail transaksi menyimpan harga saat kejadian.
7. **Semua perubahan saldo/stok atomik.** Satu transaksi DB per operasi bisnis.
8. **Progressive enhancement.** Form dan navigasi bekerja tanpa JS; JS hanya untuk grafik, baris dinamis, dan konfirmasi.
9. **Keamanan di server.** Otorisasi di middleware + service; template auto-escape; cookie HttpOnly.

## 2. Mengapa SSR

Proyek rujukan (`go-produk`) memakai `html/template`, `internal/handler`, `internal/service`, `internal/repository`, dan `templates/layout.html`. Pola ini cocok untuk aplikasi bank sampah:

- Sebagian besar halaman adalah tabel dan form admin.
- Tidak perlu API terpisah untuk frontend.
- Lebih sedikit kode dan dependensi.
- `html/template` otomatis meng-escape data (mitigasi XSS).
- PRG (`POST → Redirect → GET`) mencegah submit ganda saat refresh.

Grafik tetap memakai Chart.js, tetapi datanya dirender server ke `<script type="application/json">`; JS hanya menggambar.

## 3. Konteks sistem

```mermaid
flowchart LR
    N[Nasabah<br/>browser] -->|HTTPS| RP[Reverse proxy<br/>Caddy/Nginx]
    A[Admin/petugas<br/>browser] -->|HTTPS| RP
    RP --> APP[Go server<br/>cmd/web]
    APP -->|SQL| DB[(MySQL 8.0)]
    APP -->|serve| ST[static/]
    APP -->|render| TPL[templates/]
    CRON[Scheduler<br/>systemd timer] -->|POST /cron/iuran-bulanan<br/>X-Cron-Secret| APP
    APP -->|stdout| LOG[Log collector]
```

Tidak ada layanan eksternal pada MVP. Pengepul tidak terhubung ke sistem.

## 4. Komponen

```mermaid
flowchart TB
    B[Browser] -->|HTTP + cookie| MW[Middleware<br/>recover, log, security, auth, role]
    MW --> H[Handler]
    H -->|render| R[Renderer html/template]
    H --> S[Service]
    S --> REPO[Repository]
    REPO --> DB[(MySQL)]
    H -->|serve| ST[static/]
```

## 5. Struktur folder

```text
berseri/
├── cmd/
│   ├── web/main.go                 # wiring: config, DB, repo, service, handler, router
│   └── seed/main.go                # bcrypt admin/nasabah + data demo
├── internal/
│   ├── config/config.go            # env → Config, validasi
│   ├── auth/session.go             # tanda tangan cookie, set/clear, parse
│   ├── model/
│   │   ├── errors.go               # ErrNotFound, ErrConflict
│   │   ├── user.go
│   │   ├── nasabah.go
│   │   ├── sampah.go
│   │   ├── transaksi.go
│   │   ├── laporan.go
│   │   └── pengaturan.go
│   ├── repository/
│   │   ├── tx.go                   # DBTX, WithTx
│   │   ├── user.go
│   │   ├── nasabah.go
│   │   ├── sampah.go
│   │   ├── setoran.go
│   │   ├── pemilahan.go
│   │   ├── penjualan.go
│   │   ├── mutasi.go
│   │   ├── counter.go
│   │   ├── pengaturan.go
│   │   └── laporan.go
│   ├── service/
│   │   ├── errors.go               # ValidasiError, AppError
│   │   ├── auth.go
│   │   ├── nasabah.go
│   │   ├── sampah.go
│   │   ├── setoran.go
│   │   ├── pemilahan.go
│   │   ├── penjualan.go
│   │   ├── iuran.go
│   │   ├── counter.go
│   │   └── laporan.go
│   ├── handler/
│   │   ├── render.go               # Renderer + FuncMap
│   │   ├── errors.go               # gagal, halaman error
│   │   ├── halaman.go              # redirect, beranda admin, health
│   │   ├── auth.go
│   │   ├── nasabah.go
│   │   ├── sampah.go
│   │   ├── setoran.go
│   │   ├── pemilahan.go
│   │   ├── penjualan.go
│   │   ├── laporan.go
│   │   ├── pengaturan.go
│   │   ├── iuran.go
│   │   └── cron.go
│   └── middleware/
│       ├── logging.go
│       ├── recover.go
│       ├── security.go             # header, Origin check
│       ├── auth.go                 # muat sesi → context
│       ├── role.go                 # RequireRole
│       └── ratelimit.go
├── templates/
│   ├── layout.html                 # shell admin/nasabah
│   ├── auth_layout.html            # shell login/register
│   ├── error.html
│   ├── partials/
│   │   ├── header.html
│   │   ├── sidebar.html
│   │   ├── footer.html
│   │   └── flash.html
│   ├── auth/
│   │   ├── login.html
│   │   └── register.html
│   ├── nasabah/
│   │   ├── beranda.html
│   │   ├── profil.html
│   │   ├── tabungan.html
│   │   └── layanan.html
│   └── admin/
│       ├── beranda.html
│       ├── nasabah/{list,form,detail,tabungan}.html
│       ├── jenis/{list,form}.html
│       ├── setoran/{form,detail}.html
│       ├── pemilahan/form.html
│       ├── penjualan/{form,detail}.html
│       ├── stok.html
│       ├── laporan.html
│       └── pengaturan.html
├── static/
│   ├── css/{tokens,base,layout,components,pages}.css
│   ├── js/{app,charts}.js
│   ├── vendor/chart.umd.min.js
│   ├── fonts/*.woff2
│   └── assets/logo.svg
├── db/
│   ├── schema.sql
│   └── seed.sql
├── .env.example
├── go.mod
└── README.md
```

## 6. Tanggung jawab lapisan

| Lapisan | Tanggung jawab | Tidak boleh |
| --- | --- | --- |
| `middleware` | Request ID, log, recover panic, header keamanan, Origin check, muat sesi, cek role, rate limit | Logika bisnis, akses tabel |
| `handler` | Parse form, panggil service, pilih template, tulis status/redirect, re-render form saat validasi gagal | Query SQL, hitung saldo/stok |
| `service` | Aturan bisnis, transaksi, locking, decimal, pemetaan error domain | Tulis HTTP response, sentuh `http.ResponseWriter` |
| `repository` | Query SQL, scan, insert/update, `WithTx` | Aturan bisnis, keputusan status |
| `model` | Struct entitas, input form, view model | Query, HTTP |
| `auth` | Tanda tangan/verifikasi cookie sesi | Akses DB |
| `config` | Baca env, validasi | Akses DB |

## 7. Pipeline request

### 7.1 GET halaman

```mermaid
sequenceDiagram
    participant B as Browser
    participant M as Middleware
    participant H as Handler
    participant S as Service
    participant R as Repository
    participant D as MySQL
    participant T as Template

    B->>M: GET /admin/setoran + cookie
    M->>M: recover, log, security headers
    M->>M: parse sesi, cek role admin
    M->>H: context(user)
    H->>S: DataFormSetoran(ctx)
    S->>R: daftar nasabah, jenis, counter
    R->>D: SELECT ...
    D-->>R: rows
    R-->>S: data
    S-->>H: view model
    H->>T: render layout + setoran/form.html
    T-->>B: HTML
```

### 7.2 POST form (PRG)

```mermaid
sequenceDiagram
    participant B as Browser
    participant H as Handler
    participant S as Service
    participant DB as MySQL

    B->>H: POST /admin/setoran (form-urlencoded)
    H->>H: ParseForm + validasi bentuk
    H->>S: CatatSetoran(ctx, input, adminID)
    S->>DB: BEGIN
    S->>DB: SELECT nasabah FOR UPDATE
    S->>DB: SELECT jenis ... FOR UPDATE
    S->>DB: INSERT/UPDATE + mutasi
    S->>DB: COMMIT
    S-->>H: hasil
    H-->>B: 303 Location: /admin/setoran/{id}?ok=created
    B->>H: GET /admin/setoran/{id}?ok=created
    H-->>B: HTML detail + flash sukses
```

Jika validasi gagal, handler **tidak redirect**; ia merender ulang form dengan status `422`, nilai yang sudah diisi, dan pesan error.

### 7.3 Urutan middleware

1. `Recover` — paling luar.
2. `Logging` + request ID.
3. `Security` — header keamanan; untuk POST cek `Origin`/`Referer`.
4. `RateLimit` pada `/login` dan `/register`.
5. `Auth` — muat sesi; redirect ke `/login?next=...` bila belum login.
6. `RequireRole` — admin/nasabah.
7. Handler.

`next` hanya boleh path internal (mulai `/`, bukan `//` atau URL absolut); jika tidak valid, jatuh ke beranda role.

## 8. Repository & transaksi

### 8.1 `DBTX` dan `WithTx`

`internal/repository/tx.go`:

```go
type DBTX interface {
    ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
    QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
    QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

func WithTx(ctx context.Context, db *sql.DB, fn func(tx *sql.Tx) error) error {
    tx, err := db.BeginTx(ctx, nil)
    if err != nil {
        return fmt.Errorf("begin tx: %w", err)
    }
    if err := fn(tx); err != nil {
        _ = tx.Rollback()
        return err
    }
    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit tx: %w", err)
    }
    return nil
}
```

Repository menerima `DBTX` agar bisa dipakai dengan `*sql.DB` (baca) atau `*sql.Tx` (tulis):

```go
func (r *NasabahRepo) GetForUpdate(ctx context.Context, db DBTX, id int64) (model.Nasabah, error) {
    // SELECT ... FOR UPDATE
}
```

### 8.2 Pola service

```go
func (s *SetoranService) CatatSetoran(ctx context.Context, in model.SetoranInput, adminID int64) (model.Setoran, error) {
    var out model.Setoran
    err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
        n, err := s.Nasabah.GetForUpdate(ctx, tx, in.NasabahID)
        if err != nil { return err }
        if !n.Aktif { return &ValidasiError{Pesan: "Nasabah nonaktif"} }

        jenis, err := s.Sampah.GetManyForUpdate(ctx, tx, in.JenisIDs())
        if err != nil { return err }

        // hitung subtotal, total, potongan, saldo_masuk
        // insert setoran + detail
        // update stok/nilai_stok + saldo/tunggakan
        // insert mutasi
        return nil
    })
    return out, err
}
```

### 8.3 Urutan lock (anti-deadlock)

1. `nasabah` (satu baris) — `SELECT ... FOR UPDATE`.
2. `jenis_sampah` yang terlibat — `WHERE id IN (...) ORDER BY id FOR UPDATE`.
3. `counters` — increment atomik.
4. Tulis header, detail, update saldo/stok, insert mutasi.

Jangan pernah lock `jenis_sampah` lalu `nasabah` pada alur lain.

### 8.4 Isolation & idempotensi

- Default MySQL `REPEATABLE READ`.
- `FOR UPDATE` untuk saldo/stok.
- Iuran idempoten via `UNIQUE(nasabah_id, periode, tipe)`.
- Nomor dokumen via `counters` atomik.
- Retry POST form: PRG + tombol disable; `Idempotency-Key` tidak diperlukan pada MVP.

## 9. Autentikasi & sesi

- Tabel `users` memisahkan kredensial dari profil `nasabah`.
- Role: `admin`, `nasabah`.
- Kata sandi: bcrypt cost 12.
- Cookie `berseri_session`: `userID|role|sessionVersion|exp|nonce` + HMAC-SHA256.
- Cookie: `HttpOnly`, `SameSite=Lax`, `Secure` di produksi, `Path=/`, umur 7 hari.
- `users.session_version` dinaikkan saat reset kata sandi/logout semua perangkat.
- Middleware `Auth` memuat user dari DB, memeriksa `is_active` dan `session_version`, lalu menaruh `model.User` di context.
- `RequireRole("admin")` untuk seluruh route `/admin/*`.
- Route `/nasabah/*` memerlukan role `nasabah`; admin yang membuka diarahkan ke `/admin`.
- `/cron/*` tidak memakai sesi; memakai `X-Cron-Secret`.

## 10. Error handling & PRG

### 10.1 Tipe error

```go
type ValidasiError struct {
    Field string
    Pesan string
}
func (e *ValidasiError) Error() string { return e.Pesan }

type AppError struct {
    Code   string // INSUFFICIENT_BALANCE, INSUFFICIENT_STOCK, ...
    Pesan  string
    Status int
}
```

`model.ErrNotFound` dan `model.ErrConflict` untuk kasus umum.

### 10.2 Pemetaan

| Error | Perilaku |
| --- | --- |
| `*service.ValidasiError` | Re-render form yang sama, status `422`, tampilkan pesan di field/atas form |
| `model.ErrNotFound` | Render `error.html` 404 |
| `model.ErrConflict` | Aksi hapus: `303` ke daftar dengan `?err=conflict`; konteks lain: `error.html` 409 |
| `*service.AppError` | Jika `Status == 422` dan aksi berupa form: re-render form 422 dengan `Pesan`; selain itu render `error.html` sesuai status |
| error lain | Log + render `error.html` 500 tanpa detail internal |

### 10.3 PRG & flash

- POST sukses → `http.Redirect(w, r, tujuan+"?ok=<kode>", http.StatusSeeOther)`.
- Handler tujuan membaca `ok`/`err`, memetakan kode ke pesan tetap (bukan teks bebas), lalu mengirim ke template sebagai `Flash`.
- Kode sukses: `created`, `updated`, `deleted`, `withdrawn`, `iuran`, `profile`, `registered`, `logout`.
- Kode error: `conflict`, `notfound`, `stock`, `balance`, `rule`.
- Jangan menaruh pesan bebas di query string (mencegah XSS/reflected content).

## 11. Template & rendering

- `internal/handler/render.go` mem-parse `layout.html` + partials + satu file halaman per halaman.
- `auth_layout.html` dipakai untuk login/register (tanpa sidebar).
- `Renderer.Tampil(w, r, file, status, data)` merender ke `bytes.Buffer` dahulu; error template tidak menghasilkan halaman setengah jadi.
- `FuncMap`: `rupiah`, `rupiah2`, `kg`, `tanggal`, `tanggal_panjang`, `persen`, `add`, `seq`.
- `PageData` berisi `Title`, `Active`, `User`, `Flash`; view model halaman menyematkan `PageData`.
- `html/template` otomatis meng-escape. **Jangan** memakai `template.HTML` untuk data pengguna.
- `template.JS` hanya untuk data grafik yang sudah di-`json.Marshal` (aman karena `<`, `>`, `&` di-escape).
- Template error page: `templates/error.html`.

Contoh `PageData`:

```go
type PageData struct {
    Title  string
    Active string
    User   model.User
    Flash  *Flash
}

type SetoranFormView struct {
    PageData
    NasabahList []model.Nasabah
    JenisList   []model.JenisSampah
    Input       model.SetoranInput
    Error       string
    NoSetoran   string
    HariIni     string
}
```

## 12. Static assets & grafik

- `static/` disajikan di `/static/` oleh `http.FileServer`.
- CSS dipisah: `tokens.css`, `base.css`, `layout.css`, `components.css`, `pages.css`.
- JS: `app.js` (sidebar, konfirmasi, baris dinamis, format input), `charts.js` (Chart.js).
- Font Plus Jakarta Sans di-vendor di `static/fonts/*.woff2`; tidak memakai Google Fonts.
- Chart.js **di-vendor** di `static/vendor/chart.umd.min.js`; tidak memakai CDN.
- Data grafik dirender sebagai:

```html
<script type="application/json" id="chart-setoran">{{ .ChartSetoran }}</script>
```

`ChartSetoran` bertipe `template.JS` dari `json.Marshal`. `charts.js` membaca `textContent`, `JSON.parse`, lalu membuat chart. Sediakan tabel fallback agar halaman tetap informatif tanpa JS.

## 13. Skema data ringkas

Detail: [DATABASE.md](./DATABASE.md). ERD:

```mermaid
erDiagram
    NASABAH ||--o{ SETORAN : melakukan
    NASABAH ||--o{ MUTASI_SALDO : memiliki
    NASABAH ||--o| USERS : "akun login"
    SETORAN ||--|{ SETORAN_DETAIL : "terdiri dari"
    JENIS_SAMPAH ||--o{ SETORAN_DETAIL : dirujuk
    PEMILAHAN ||--|{ PEMILAHAN_DETAIL : menghasilkan
    JENIS_SAMPAH ||--o{ PEMILAHAN_DETAIL : dirujuk
    JENIS_SAMPAH ||--o{ PEMILAHAN : "campur diproses"
    PENJUALAN_PENGEPUL ||--|{ PENJUALAN_DETAIL : "terdiri dari"
    JENIS_SAMPAH ||--o{ PENJUALAN_DETAIL : dirujuk
    USERS ||--o{ SETORAN : "dicatat oleh"
```

Tabel utilitas: `pengaturan` (key-value) dan `counters` (nomor dokumen). Master data memakai `deleted_at` (soft delete); transaksi append-only.

## 14. Route ringkas

Kontrak lengkap: [API.md](./API.md).

| Grup | Route |
| --- | --- |
| Auth | `GET/POST /login`, `GET/POST /register`, `POST /logout` |
| Nasabah | `GET /nasabah/beranda`, `/nasabah/profil`, `/nasabah/tabungan`, `/nasabah/layanan`, `POST /nasabah/tabungan/tarik` |
| Admin | `GET /admin`, `/admin/nasabah`, `/admin/jenis`, `/admin/setoran`, `/admin/pemilahan`, `/admin/penjualan`, `/admin/stok`, `/admin/laporan`, `/admin/pengaturan` |
| Admin aksi | `POST /admin/setoran`, `/admin/pemilahan`, `/admin/penjualan`, `/admin/nasabah/{id}/tarik`, `/admin/iuran`, `/admin/pengaturan` |
| Utilitas | `POST /cron/iuran-bulanan`, `GET /healthz` |

## 15. Deployment

```bash
CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o berseri ./cmd/web
./berseri
```

Topologi:

```text
Internet → Caddy (TLS) → berseri:8080 → MySQL 8.0 (localhost)
```

- Caddy menangani HTTPS otomatis.
- MySQL hanya listen localhost; user aplikasi bukan root.
- `systemd` unit menjalankan binary, restart on failure.
- Backup harian `mysqldump --single-transaction`, retensi 14 hari.
- Cron iuran: systemd timer 00:05 WIB memanggil `POST /cron/iuran-bulanan` dengan `X-Cron-Secret`; endpoint idempoten.

### Environment variable

| Nama | Wajib | Default | Keterangan |
| --- | --- | --- | --- |
| `ADDR` | tidak | `:8080` | Alamat listen |
| `DB_DSN` | ya | — | `user:pass@tcp(host:port)/db?parseTime=true&loc=UTC` |
| `SESSION_SECRET` | ya | — | ≥ 32 byte acak |
| `CRON_SECRET` | ya | — | ≥ 16 byte acak |
| `APP_TZ` | tidak | `Asia/Jakarta` | Zona tampilan & nomor dokumen |
| `BASE_URL` | tidak | `http://localhost:8080` | Cek Origin |
| `COOKIE_SECURE` | tidak | `false` | `true` di produksi |

## 16. Observability

- `GET /healthz` → `{"status":"ok","db":"ok","time":"..."}`.
- Log JSON/teks per request: method, path, status, durasi, user ID.
- Audit trail: mutasi dan detail transaksi append-only.
- Rekonsiliasi saldo/tunggakan dijalankan manual atau lewat perintah SQL di DATABASE.md.

## 17. Batasan & pengembangan

| Batasan MVP | Rencana |
| --- | --- |
| Tanpa pembatalan transaksi | Fase 2: jurnal balik + status void |
| Tanpa opname stok | Fase 2: penyesuaian stok dengan alasan |
| Tanpa notifikasi | Fase 3 |
| Tanpa multi-RW | Fase 3: `unit_id` |
| Sesi stateless | Revocation via `session_version` |
| Tanpa REST API | Tambah `/api/v1` bila ada klien mobile |

## 18. Keselarasan dengan proyek rujukan

Lihat [REFERENCE.md](./REFERENCE.md). Ringkasnya: struktur `cmd/web` + `internal/*` + `templates/` + `db/schema.sql` diadopsi; transaksi, auth, decimal, dan tes ditambahkan karena kebutuhan domain.
