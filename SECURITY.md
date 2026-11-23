# SECURITY — Berseri

**Versi:** 2.0 (SSR)
**Klasifikasi data:** Data pribadi + catatan keuangan (internal)
**Terkait:** [ARCHITECTURE.md](./ARCHITECTURE.md), [API.md](./API.md), [TESTING.md](./TESTING.md)

---

## 1. Aset yang dilindungi

| Aset | Dampak bila bocor/berubah |
| --- | --- |
| Saldo & tunggakan nasabah | Kerugian finansial, hilang kepercayaan |
| Mutasi saldo (ledger) | Riwayat keuangan tidak dapat diaudit |
| Stok & nilai stok | Laporan laba salah |
| Kata sandi & sesi | Pengambilalihan akun |
| Data pribadi (nama, alamat, telepon, email) | Pelanggaran privasi |
| `SESSION_SECRET`, `CRON_SECRET` | Pemalsuan sesi / pemanggilan cron liar |
| Backup database | Kebocoran menyeluruh |

## 2. Aktor & kemampuan

| Aktor | Kemampuan | Sasaran |
| --- | --- | --- |
| Pengguna anonim | Akses internet, register | Login brute force, spam registrasi |
| Nasabah terautentikasi | Cookie sesi sendiri | Melihat data nasabah lain, menaikkan saldo |
| Admin terautentikasi | Akses penuh | Penyalahgunaan sah; akun dicuri |
| Penyerang dengan akses jaringan | Intersepsi bila tanpa TLS | Cookie, kredensial |
| Penyerang dengan akses DB | Baca/tulis langsung | Manipulasi saldo/stok |

## 3. Trust boundary

```text
Browser (tidak tepercaya)
   │  HTTPS + cookie HttpOnly
   ▼
Reverse proxy (TLS termination)
   │  HTTP localhost
   ▼
Go server (tepercaya, memegang secret)
   │  SQL parameterized
   ▼
MySQL (tepercaya, localhost)
```

- Semua input dari browser **tidak tepercaya**, termasuk header, cookie, dan field form.
- Halaman HTML **mengandung data**; otorisasi dilakukan middleware + service sebelum render.
- Tidak ada REST API publik; satu-satunya JSON adalah `/healthz` dan `/cron/iuran-bulanan`.
- Cron adalah pemanggil eksternal; wajib secret.

## 4. Kontrol keamanan

### 4.1 Autentikasi

- Kata sandi di-hash **bcrypt cost 12**; tidak pernah disimpan/di-log dalam bentuk asli.
- Panjang kata sandi 8–72 karakter (batas bcrypt).
- Login memakai pesan generik untuk mencegah enumerasi akun.
- Rate limit: login 5/menit/IP; register 3/jam/IP.
- Akun nonaktif tidak dapat login.
- Reset kata sandi oleh admin menaikkan `session_version` sehingga sesi lama invalid.

### 4.2 Sesi

- Cookie `berseri_session`: `HttpOnly`, `SameSite=Lax`, `Secure` (produksi), `Path=/`.
- Nilai: `userID|role|sessionVersion|exp|nonce` + HMAC-SHA256.
- Verifikasi signature dengan `hmac.Equal` (constant-time).
- Umur 7 hari; rotasi nilai saat login.
- Logout menghapus cookie; `session_version` dapat dipakai untuk logout semua perangkat.
- Tidak ada token di `localStorage`/`sessionStorage`.

### 4.3 Otorisasi

- Middleware `Auth` + `RequireRole` untuk seluruh `/admin/*` dan `/nasabah/*`.
- Cek kepemilikan pada route nasabah (mis. mutasi hanya milik user yang login).
- Jangan pernah mempercayai `role`/`user_id` dari form; ambil dari context sesi.
- Route admin tidak dapat dirender untuk cookie nasabah (403).
- Service tetap memvalidasi kepemilikan/ID, bukan hanya middleware.
- Route `/cron/*` tidak memakai sesi; memakai `X-Cron-Secret`.

### 4.4 CSRF

- `SameSite=Lax` mencegah cookie dikirim pada POST lintas situs.
- Middleware `Security` memeriksa `Origin`/`Referer` untuk semua POST (kecuali `/cron/*`): host harus cocok dengan `BASE_URL`.
- Form memakai `method="post"` + `action` eksplisit; tidak ada state change lewat GET.
- Tidak ada CORS lintas origin.
- Token CSRF double-submit ditambahkan bila nanti ada klien lintas origin; pada MVP, SameSite + Origin check cukup.
- `POST /logout` juga dilindungi (bukan link GET).

### 4.5 Injeksi SQL

- Semua query memakai placeholder `?`.
- Tidak ada string concatenation dengan input pengguna.
- Nama tabel/kolom dinamis tidak diizinkan; gunakan whitelist bila terpaksa.
- Error SQL tidak dikirim ke client.

### 4.6 XSS & template injection

- Semua data dirender dengan `html/template` yang otomatis meng-escape.
- Tidak memakai `template.HTML`, `template.CSS`, atau `template.URL` untuk data pengguna.
- `template.JS` hanya untuk data grafik hasil `json.Marshal` (aman karena `<`, `>`, `&` di-escape).
- Tidak memakai `innerHTML` dengan data pengguna; gunakan `textContent`.
- Jangan render pesan bebas dari query string; hanya kode `ok`/`err` yang dipetakan server.
- CSP (tanpa CDN; Chart.js vendored):

```text
default-src 'self';
script-src 'self';
style-src 'self';
img-src 'self' data:;
font-src 'self';
connect-src 'self';
frame-ancestors 'none';
base-uri 'self';
form-action 'self';
```

- `X-Content-Type-Options: nosniff`
- `X-Frame-Options: DENY`
- `Referrer-Policy: same-origin`
- `Permissions-Policy: camera=(), microphone=(), geolocation=()`
- HSTS di produksi.

### 4.7 Validasi input

- Form dibaca dengan `r.ParseForm()` dan `http.MaxBytesReader` (maks 1 MB).
- Validasi tipe, panjang, rentang, jumlah baris, dan duplikasi jenis.
- Tolak `NaN`/`Infinity`; gunakan `decimal.NewFromString`.
- Tanggal divalidasi dan dinormalisasi ke UTC.
- ID harus integer positif; jangan pernah memakai ID dari form untuk otorisasi.
- Field asing diabaikan, tetapi tidak pernah dipercaya; hanya field yang dikenal yang diproses.
- Tidak ada upload file pada MVP.

### 4.8 Rahasia

- `SESSION_SECRET` ≥ 32 byte acak; `CRON_SECRET` ≥ 16 byte acak.
- Disimpan di environment, bukan repo.
- `.env` masuk `.gitignore`; `.env.example` hanya placeholder.
- Rotasi secret = semua sesi invalid (dapat diterima).
- Jangan menampilkan secret di error/log.

### 4.9 Cron

- Header `X-Cron-Secret` wajib; bandingkan constant-time.
- Endpoint idempoten; aman bila dipanggil ulang.
- Batasi ke jaringan/internal bila memungkinkan.
- Log setiap eksekusi (periode, jumlah, durasi) tanpa data pribadi.

### 4.10 Logging & monitoring

- Log JSON terstruktur; sertakan `request_id`, status, durasi.
- Jangan log: password, cookie, token, body lengkap, alamat.
- Pantau: lonjakan 401/403/429, error 500, kegagalan cron, percobaan login gagal.
- Simpan log minimal 30 hari.

### 4.11 Database

- User aplikasi MySQL dengan hak minimum (SELECT/INSERT/UPDATE/DELETE pada `bank_sampah`), bukan `root`.
- MySQL listen `127.0.0.1`.
- Backup terenkripsi, akses terbatas, uji restore berkala.
- `mysqldump --single-transaction` agar konsisten.
- Jangan ekspos port MySQL ke internet.

### 4.12 Deployment

- TLS wajib di produksi (Caddy/Let's Encrypt).
- Jalankan sebagai user non-root.
- `COOKIE_SECURE=true`, `BASE_URL=https://...`.
- Patch OS, Go, MySQL.
- Firewall: hanya 80/443 terbuka.
- Sajikan `/static/` dari binary yang sama; jangan expose direktori `templates/`, `db/`, atau `.env`.

## 5. Pemetaan OWASP Top 10 (2021)

| Risiko | Mitigasi di Berseri |
| --- | --- |
| A01 Broken Access Control | Role middleware, cek kepemilikan, page guard, test I-03–I-05 |
| A02 Cryptographic Failures | TLS, bcrypt, HMAC, cookie Secure |
| A03 Injection | Query parameterized, `html/template` auto-escape, CSP, validasi form |
| A04 Insecure Design | Aturan bisnis eksplisit, transaksi DB, idempotensi |
| A05 Security Misconfiguration | Header keamanan, user DB minimum, secret env |
| A06 Vulnerable Components | Dependensi minimal, `go list -m -u`, review |
| A07 Auth Failures | Rate limit, pesan generik, session_version |
| A08 Data Integrity Failures | Snapshot harga, ledger append-only, backup |
| A09 Logging Failures | Log terstruktur, alert 401/403/500 |
| A10 SSRF | Tidak ada request keluar dari server |

## 6. Ancaman spesifik & mitigasi

| ID | Ancaman | Mitigasi |
| --- | --- | --- |
| S-01 | Nasabah mengubah `nasabah_id` di form setoran | Route setoran hanya admin; `nasabah_id` divalidasi ada & aktif |
| S-02 | Nasabah memanggil `/nasabah/tabungan/tarik` dengan nominal besar | Validasi saldo di service, bukan hanya UI |
| S-03 | Admin curang mengubah saldo manual | Tidak ada route ubah saldo; semua lewat transaksi |
| S-04 | Replay request setoran | PRG 303 + tombol disable; idempotency key fase 2 |
| S-05 | Cron dipanggil pihak luar | `X-Cron-Secret` constant-time |
| S-06 | Iuran dobel | Unique `(nasabah, periode, tipe)` |
| S-07 | SQL injection lewat pencarian | Parameterized `LIKE` |
| S-08 | XSS lewat nama nasabah | `html/template` auto-escape, tanpa `template.HTML`, CSP |
| S-09 | Session fixation | Rotasi cookie saat login, HMAC |
| S-10 | Brute force | Rate limit + pesan generik + monitoring |
| S-11 | Backup bocor | Enkripsi, akses terbatas, retensi |
| S-12 | Akses langsung file `.env`/`db/` | Di luar web root; hanya `/static/` disajikan; permission 600 |
| S-13 | Open redirect lewat `?next=` | Hanya path internal (mulai `/`, tanpa `//`/skema) yang diterima |

## 7. Checklist sebelum rilis

- [ ] `COOKIE_SECURE=true` dan TLS aktif.
- [ ] `SESSION_SECRET` & `CRON_SECRET` acak, bukan default.
- [ ] Akun demo diganti/dinonaktifkan.
- [ ] MySQL user aplikasi bukan root; port tidak terbuka.
- [x] Semua query parameterized (review `grep -R "Sprintf.*SELECT"`).
- [x] Tidak ada `template.HTML`/`template.JS` dengan data pengguna.
- [x] Tidak ada `innerHTML` dengan data pengguna.
- [x] Header keamanan & CSP terpasang (tanpa CDN).
- [x] Rate limit login/register aktif.
- [x] Origin check POST aktif.
- [x] `next` hanya menerima path internal.
- [x] Error 500 tidak membocorkan stack trace.
- [x] Log tidak memuat password/cookie.
- [ ] Backup berjalan & restore diuji.
- [ ] Dependensi diperbarui; tidak ada CVE kritis.
- [x] Uji otorisasi lintas peran & kepemilikan.
- [x] Rekonsiliasi saldo 0 selisih.

### 7a. Bukti audit — 23 November 2026

| Item | Bukti | Status |
| --- | --- | --- |
| Query parameterized | Tidak ada `Sprintf` yang membentuk SQL; semua query memakai `?` | ✅ kode |
| Tanpa `template.HTML`/`template.JS` data pengguna | `template.JS` hanya dari `json.Marshal` grafik (`ChartSetoran`, `ChartStok`, `ChartLaba`) | ✅ kode |
| Tanpa `innerHTML` | `static/js/*.js` memakai `textContent`/API Chart.js | ✅ kode |
| Header & CSP | CSP, `nosniff`, `frame-ancestors 'none'`, `Referrer-Policy`, `Permissions-Policy` terpasang; HSTS saat produksi | ✅ live |
| Rate limit | Login 5/menit/IP; register 3/jam/IP; probe menghasilkan `429` | ✅ live |
| Origin check | POST `Origin` asing → `403` | ✅ live |
| `next` internal | `?next=https://evil.example` diabaikan; redirect tetap internal | ✅ live |
| Error 500 | Halaman error generik; tes `TestPemilahan_ErrorServerJadi500TanpaBocor` | ✅ tes |
| Logging | Review handler/service: tidak ada password, cookie, token, atau body lengkap di log | ✅ review |
| Otorisasi | Tes role guard + probe nasabah ke `/admin/` → `403` | ✅ tes + live |
| Rekonsiliasi | `SUM(mutasi_saldo) = saldo` untuk semua nasabah → 0 selisih; laba header = Σ detail → 0 selisih | ✅ DB nyata |
| Body terlalu besar | 2 MB → `413` (limit 1 MB) | ✅ live |
| TLS & cookie Secure | Dev `COOKIE_SECURE=false`; wajib `true` + TLS di produksi | ⏳ produksi |
| Secret acak | `.env.example` hanya placeholder; produksi wajib generate | ⏳ produksi |
| Akun demo | `admin/admin123`, `budi@example.com/nasabah123` hanya untuk dev | ⏳ produksi |
| User MySQL | Dev memakai `root`; produksi wajib user hak minimum | ⏳ produksi |
| Backup/restore | Belum dijalankan | ⏳ operasional |
| Dependensi | `go list -m -u all` menunjukkan versi lebih baru; `govulncheck` gagal karena `sum.golang.org` | ⏳ tindak lanjut |

Rincian lengkap: [LAPORAN-QA.md](./LAPORAN-QA.md) §5.

## 8. Respons insiden

1. **Identifikasi** — catat waktu, endpoint, user, `request_id`.
2. **Batasi** — nonaktifkan akun/rotasi secret/hentikan cron bila perlu.
3. **Investigasi** — periksa log, mutasi, dan backup.
4. **Pulihkan** — restore backup bila data rusak; verifikasi rekonsiliasi.
5. **Perbaiki** — patch akar masalah + tambah test regresi.
6. **Laporkan** — beri tahu pengurus; dokumentasikan penyebab & tindakan.

## 9. Privasi data

- Data yang dikumpulkan: nama, alamat, telepon, email, riwayat transaksi.
- Tujuan: operasional bank sampah dan komunikasi terkait tabungan.
- Akses: admin dan pemilik akun. Tidak dibagikan ke pihak ketiga.
- Retensi transaksi minimal 5 tahun; data pribadi dihapus/dianonimkan bila akun ditutup (kebijakan pengurus).
- Jangan memakai data nasabah untuk keperluan di luar bank sampah.
- Tampilkan data pribadi seminimal mungkin di UI (masking nomor telepon bila perlu).

## 10. Pengujian keamanan

| Uji | Cara | Ekspektasi |
| --- | --- | --- |
| Auth bypass | Akses `/admin` tanpa cookie | `303 /login?next=/admin` |
| Privilege escalation | Cookie nasabah ke `/admin` | `403` |
| IDOR | Nasabah A minta mutasi B | `403`/tidak ditemukan |
| SQLi | `q=' OR 1=1 --` | Tidak error, hasil kosong/aman |
| XSS | Nama `<script>alert(1)</script>` | Tampil sebagai teks (auto-escape) |
| Template injection | Nama `{{.User}}` | Tampil literal, bukan dieksekusi |
| CSRF | POST lintas origin | Ditolak (`403`) |
| Rate limit | 6 login gagal | `429` |
| Cron secret | Tanpa/secret salah | `401` |
| Body besar | 2 MB | `413` |
| Method salah | `PUT /admin/setoran` | `405` |
| Flash injection | `?ok=<script>` | Tidak dirender; kode tak dikenal diabaikan |
| Open redirect | `/login?next=https://evil` | Diabaikan; redirect internal |
