# AGENTS — Aturan kerja repositori Berseri

Dokumen ini wajib dibaca oleh agen AI dan kontributor sebelum mengubah kode. Aturan global (`~/.config/opencode/AGENTS.md`) tetap berlaku; dokumen ini menambahkan aturan spesifik proyek.

---

## 1. Status proyek

Repositori berisi **dokumen perencanaan** dan **scaffold Fase 0** (`go.mod`, `cmd/web`, struktur folder). Implementasi fitur dimulai dari [TODO.md](./TODO.md) Fase 0. Arsitektur mengikuti proyek rujukan `go-produk` (lihat [REFERENCE.md](./REFERENCE.md)): **server-side rendering** dengan `html/template`, bukan SPA/REST API.

## 2. Urutan membaca

1. [README.md](./README.md) — gambaran & quick start.
2. [REFERENCE.md](./REFERENCE.md) — pola proyek rujukan yang diadopsi.
3. [PRD.md](./PRD.md) — kebutuhan & aturan bisnis.
4. [ARCHITECTURE.md](./ARCHITECTURE.md) — struktur, lapisan, transaksi.
5. [DATABASE.md](./DATABASE.md) — skema & invariant.
6. [API.md](./API.md) — route HTTP & kontrak form.
7. [DESIGN.md](./DESIGN.md) — UI & token.
8. [TODO.md](./TODO.md) — urutan task.
9. [DECISIONS.md](./DECISIONS.md) — keputusan yang sudah dikunci.
10. [PEMBAGIAN-TUGAS.md](./PEMBAGIAN-TUGAS.md) — pembagian tugas tim.

`Rancangan Berseri.md` adalah dokumen akademik sumber. **Jangan mengubahnya** kecuali diminta eksplisit.

## 3. Aturan emas (tidak boleh dilanggar)

1. **Jangan** mengubah saldo/stok di luar service dan tanpa transaksi DB.
2. **Jangan** memakai `float64` untuk uang/berat. Pakai `shopspring/decimal`.
3. **Jangan** menghitung ulang harga dari master saat menampilkan transaksi lama; baca snapshot di detail.
4. **Jangan** menghapus/mengubah baris transaksi atau mutasi pada MVP.
5. **Jangan** menaruh logika bisnis di handler/repository atau SQL di handler.
6. **Jangan** memakai `template.HTML`, `template.JS`, atau `innerHTML` dengan data pengguna.
7. **Jangan** menulis secret ke repo, log, atau response.
8. **Jangan** mengubah nama field form/DB tanpa memperbarui `API.md`/`DATABASE.md`.
9. **Selalu** lock `nasabah` sebelum `jenis_sampah`, dan `jenis_sampah` urut `id ASC`.
10. **Selalu** redirect 303 setelah POST sukses (PRG).
11. **Selalu** memperbarui dokumentasi bila perilaku berubah.

## 4. Perintah

| Tujuan | Perintah |
| --- | --- |
| Format | `gofmt -w .` |
| Vet | `go vet ./...` |
| Build | `go build ./...` |
| Jalankan | `go run ./cmd/web` |
| Test | `go test ./...` |
| Test + race | `go test -race -p 1 ./...` |
| Seed akun | `go run ./cmd/seed` |
| Skema | `mysql -u root -p bank_sampah < db/schema.sql` |
| Seed master | `mysql -u root -p bank_sampah < db/seed.sql` |

Tidak ada build step frontend. Template dan aset statis disajikan langsung dari `templates/` dan `static/`.

## 5. Struktur & kepemilikan file

| Folder | Isi | Aturan |
| --- | --- | --- |
| `cmd/web/` | Entry point & wiring | Hanya konstruksi dependency + router |
| `cmd/seed/` | Seeder akun/demo | Boleh pakai bcrypt |
| `internal/config/` | Konfigurasi env | Validasi saat start; tanpa akses DB |
| `internal/auth/` | Cookie sesi | Tanpa akses DB |
| `internal/model/` | Struct entitas, input form, view model | Tanpa query/HTTP |
| `internal/repository/` | SQL per domain + `WithTx` | Tanpa aturan bisnis |
| `internal/service/` | Aturan bisnis + transaksi | Tanpa `http.ResponseWriter` |
| `internal/handler/` | HTTP, parse form, render template | Tanpa SQL |
| `internal/middleware/` | Lintas potong | Tanpa akses tabel |
| `templates/` | `layout.html`, partials, halaman | Auto-escape; tanpa data pengguna di `template.HTML` |
| `static/` | CSS, JS, Chart.js, logo | Tanpa framework |
| `db/` | `schema.sql`, `seed.sql` | Forward-only; jangan edit yang sudah dijalankan |

## 6. Konvensi backend (Go)

### 6.1 Signature handler

```go
func (h *SetoranHandler) Simpan(w http.ResponseWriter, r *http.Request) {
    if err := r.ParseForm(); err != nil {
        gagal(w, r, err)
        return
    }
    in, verr := setoranDariForm(r)
    if verr != nil {
        h.tampilForm(w, r, http.StatusUnprocessableEntity, in, verr.Error())
        return
    }
    user := middleware.UserDari(r.Context())
    res, err := h.Svc.CatatSetoran(r.Context(), in, user.ID)
    if err != nil {
        var ve *service.ValidasiError
        if errors.As(err, &ve) {
            h.tampilForm(w, r, http.StatusUnprocessableEntity, in, ve.Pesan)
            return
        }
        var ae *service.AppError
        if errors.As(err, &ae) && ae.Status == http.StatusUnprocessableEntity {
            h.tampilForm(w, r, http.StatusUnprocessableEntity, in, ae.Pesan)
            return
        }
        gagal(w, r, err)
        return
    }
    http.Redirect(w, r, fmt.Sprintf("/admin/setoran/%d?ok=created", res.ID), http.StatusSeeOther)
}
```

### 6.2 Service + transaksi

```go
func (s *SetoranService) CatatSetoran(ctx context.Context, in model.SetoranInput, adminID int64) (model.Setoran, error) {
    var out model.Setoran
    err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
        n, err := s.Nasabah.GetForUpdate(ctx, tx, in.NasabahID)
        if err != nil {
            return err
        }
        jenis, err := s.Sampah.GetManyForUpdate(ctx, tx, in.JenisIDs())
        if err != nil {
            return err
        }
        // validasi, hitung decimal, insert, update, mutasi
        return nil
    })
    return out, err
}
```

### 6.3 Repository

```go
func (r *NasabahRepo) GetForUpdate(ctx context.Context, db DBTX, id int64) (model.Nasabah, error) {
    var n model.Nasabah
    err := db.QueryRowContext(ctx, `
        SELECT id, no_induk, nama, saldo, tunggakan, is_active
        FROM nasabah
        WHERE id = ? AND deleted_at IS NULL
        FOR UPDATE`, id).Scan(&n.ID, &n.NoInduk, &n.Nama, &n.Saldo, &n.Tunggakan, &n.Aktif)
    if errors.Is(err, sql.ErrNoRows) {
        return n, model.ErrNotFound
    }
    return n, err
}
```

- Baca memakai `r.DB`; tulis dalam transaksi memakai `tx` (tipe `DBTX`).
- Jangan menaruh aturan bisnis di repository.

### 6.4 Decimal

```go
berat, err := decimal.NewFromString(r.PostFormValue("berat_kg")) // boundary form
harga := decimal.NewFromString(row.HargaBeli)                    // dari DB
subtotal := berat.Mul(harga).Round(2)
```

Jangan memakai `decimal.NewFromFloat` untuk nilai dari DB; scan sebagai string lalu `NewFromString`.

### 6.5 Error domain

```go
var ErrSaldoKurang = &AppError{
    Code: "INSUFFICIENT_BALANCE", Status: http.StatusUnprocessableEntity,
    Pesan: "Sisa saldo setelah penarikan minimal Rp10.000",
}
```

Bungkus error internal dengan `fmt.Errorf("...: %w", err)`; jangan bocorkan ke pengguna.

`AppError` dengan `Status == 422` adalah aturan bisnis yang bisa diperbaiki pengguna (saldo kurang, stok kurang). Handler form menangkapnya dan **re-render form 422** dengan `Pesan`, bukan halaman error. `AppError` status lain (401/403/404/409) dirender sebagai halaman error.

### 6.6 SQL

- Selalu parameterized (`?`), tidak pernah string concat.
- Gunakan `context` pada semua query.
- Daftar memakai `LIMIT ? OFFSET ?` + `COUNT(*)` terpisah.
- Scan `DECIMAL` ke `string` atau `decimal.Decimal`, bukan `float64`.
- Tanggal: simpan UTC; parsing input dengan `time.Parse`.
- Master data: filter `deleted_at IS NULL` secara default.

### 6.7 Logging

```go
slog.InfoContext(ctx, "setoran dibuat",
    "request_id", reqID,
    "setoran_id", id,
    "nasabah_id", nasabahID,
    "total", total.String(),
)
```

Jangan log password, cookie, token, atau alamat lengkap.

## 7. Konvensi template

- Satu file halaman mendefinisikan `{{define "content"}}...{{end}}`; layout memanggil `{{template "content" .}}`.
- Partial memakai `{{define "header"}}`, `{{define "sidebar"}}`, `{{define "footer"}}`.
- Gunakan `{{ .Nama }}`; `html/template` meng-escape otomatis.
- Jangan memakai `{{ .Nama | safeHTML }}` atau `template.HTML`.
- Data grafik: `{{ .ChartJSON }}` bertipe `template.JS` dari `json.Marshal`.
- Format angka lewat `FuncMap`:
  - `{{ rupiah .Saldo }}` → `Rp 26.150`
  - `{{ rupiah2 .Nilai }}` → `Rp 1.300,50`
  - `{{ kg .Berat }}` → `12,5 kg`
  - `{{ tanggal .Tanggal }}` → `02 Nov 2026`
  - `{{ tanggal_panjang .Tanggal }}` → `02 Nov 2026 09:15`
  - `{{ persen .Margin }}` → `20,5%`
- Form:
  - `method="post"` dan `action` eksplisit.
  - Label `for` + `id`; error di bawah field.
  - Tombol submit dinonaktifkan lewat JS saat submit (progressive enhancement).
- Flash:
  - Sukses: `?ok=created` → `templates/partials/flash.html` memetakan kode ke pesan tetap.
  - Jangan render pesan bebas dari query string.

## 8. Konvensi frontend

- Tanpa framework; `static/js/app.js` memakai ES module atau IIFE.
- Tanpa `fetch` untuk data halaman; data sudah dirender server.
- JS hanya untuk:
  - buka/tutup sidebar di mobile,
  - konfirmasi hapus,
  - tambah/hapus baris form setoran/pemilahan/penjualan,
  - hitung ringkasan live (opsional; server tetap menghitung ulang),
  - grafik Chart.js.
- Render aman: `textContent`, bukan `innerHTML`.
- Format Rupiah/kg di JS (untuk ringkasan live) harus sama dengan helper Go.
- Semua form tetap berfungsi tanpa JS (minimal 1–3 baris default).

## 9. Tes

- Unit test service untuk setiap aturan bisnis (lihat [TESTING.md](./TESTING.md)).
- Integration test handler memakai `httptest` + `application/x-www-form-urlencoded`; cek status `303` dan `Location`.
- Test template: render setiap halaman dengan data contoh; pastikan tidak error.
- Test DB memakai `bank_sampah_test`; truncate antar test.
- Jangan memakai `time.Now()` langsung di service; suntikkan `Clock`.
- Jalankan `go test ./...` sebelum menyatakan selesai.

## 10. Git & PR

Ikuti aturan global:

1. `git status -sb`
2. Buat branch **sebelum** staging: `git switch -c feat/<slug>`
3. Stage path spesifik, bukan `git add -A`
4. Commit dengan pesan jelas: `feat(setoran): potong tunggakan otomatis`
5. Push branch, buka PR, laporkan URL
6. Jangan push langsung ke `main`

Jika repositori belum diinisialisasi sebagai git, konfirmasi ke pengguna sebelum `git init`.

## 11. Definition of Done

- [ ] `gofmt -w .` dan `go vet ./...` bersih
- [ ] `go test ./...` lulus
- [ ] Route diuji manual (GET + POST + redirect)
- [ ] Form punya error inline dan nilai lama dipertahankan
- [ ] UI state loading/empty/error ada (SSR: empty/error; loading via tombol)
- [ ] Tidak ada secret/float/uang di log
- [ ] Tidak ada `template.HTML`/`innerHTML` dengan data pengguna
- [ ] Dokumen terkait diperbarui
- [ ] Tidak ada perubahan tak terkait dalam diff

## 12. Saat ragu

- Perilaku bisnis → [PRD.md](./PRD.md) §8.
- Bentuk data → [DATABASE.md](./DATABASE.md).
- Route/form → [API.md](./API.md).
- Tampilan → [DESIGN.md](./DESIGN.md).
- Pola kode rujukan → [REFERENCE.md](./REFERENCE.md).
- Keputusan yang sudah diambil → [DECISIONS.md](./DECISIONS.md).
- Jika masih ambigu, **tanyakan** daripada menebak; catat jawabannya sebagai ADR baru.
