# DECISIONS — Catatan Keputusan Arsitektur (ADR)

Format: **Konteks → Keputusan → Konsekuensi → Alternatif**.
Status: `Diterima`, `Ditolak`, `Ditunda`.
Semua keputusan mengacu pada proyek rujukan `go-produk` ([REFERENCE.md](./REFERENCE.md)) bila relevan.

---

## ADR-001 — Model autentikasi: tabel `users` terpisah

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Dokumen rancangan memakai `nasabah` untuk data anggota, tetapi mockup menampilkan login email/kata sandi dan registrasi mandiri. Tidak ada tabel kredensial. Admin juga perlu login dengan username.

### Keputusan
Tambahkan tabel `users` dengan `role ENUM('admin','nasabah')` dan `nasabah_id` opsional. Kredensial tidak disimpan di `nasabah`.

- Nasabah: `email` unik, `nasabah_id` wajib.
- Admin: `username` unik, `nasabah_id` NULL.
- `session_version` untuk mencabut sesi.

### Konsekuensi
- (+) Pemisahan jelas antara profil dan kredensial.
- (+) Satu mekanisme login untuk dua peran.
- (−) Satu tabel tambahan dan join saat memuat sesi.
- (−) Registrasi harus membuat dua baris dalam satu transaksi.

### Alternatif
- Kolom `email`/`password_hash` langsung di `nasabah`: ditolak karena admin tidak punya profil nasabah.
- Tabel `admins` terpisah: ditolak karena duplikasi logika auth.

---

## ADR-002 — Server-side rendering dengan `html/template`

**Tanggal:** 11 Nov 2026
**Status:** Diterima (menggantikan rencana REST API)

### Konteks
Proyek rujukan `go-produk` memakai `html/template`, `internal/handler`, `internal/service`, `internal/repository`, dan `templates/layout.html`. Aplikasi bank sampah didominasi tabel dan form admin; SPA + REST API menambah kode, kontrak, dan permukaan bug tanpa manfaat.

### Keputusan
- Semua halaman dirender server dengan `html/template`.
- Tidak ada REST API publik. Endpoint JSON hanya `/healthz` dan `/cron/iuran-bulanan`.
- Struktur mengikuti rujukan: `cmd/web`, `internal/*`, `templates/`, `static/`, `db/schema.sql`.
- JS hanya untuk enhancement (sidebar, baris dinamis, grafik, konfirmasi).

### Konsekuensi
- (+) Lebih sedikit kode dan dependensi.
- (+) `html/template` otomatis meng-escape data (mitigasi XSS).
- (+) PRG alami untuk form.
- (−) Tidak ada klien mobile pada MVP.
- (−) Grafik membutuhkan jembatan JSON di template.

### Alternatif
- SPA + REST: ditolak karena menyimpang dari rujukan dan menambah kompleksitas.
- SSR + API hibrida: ditunda; tambahkan `/api/v1` bila ada klien lain.

---

## ADR-003 — Penamaan route kanonik

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Dokumen rancangan memakai beberapa nama tidak konsisten: `/api/transaksi/setoran` vs `/api/setoran`; `/api/cron/iuran-bulanan` vs `/api/cron/iuran`; tipe mutasi `penarikan` vs `tarik`.

### Keputusan
Gunakan satu set route kanonik di [API.md](./API.md):

- `POST /admin/setoran`
- `POST /admin/pemilahan`
- `POST /admin/penjualan`
- `POST /cron/iuran-bulanan`
- `POST /admin/nasabah/{id}/tarik`
- Tipe mutasi: `setoran`, `tarik`, `iuran_bulanan`, `bayar_tunggakan`.

### Konsekuensi
- (+) Handler, template, dan tes memakai nama yang sama.
- (−) Menyimpang dari sebagian tabel di dokumen akademik; dijelaskan di `API.md` §15.

### Alternatif
Mempertahankan alias ganda: ditolak karena menambah permukaan bug.

---

## ADR-004 — HPP memakai weighted average cost (WAC)

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Stok per jenis berasal dari banyak setoran dengan harga beli berbeda. Saat menjual, laporan harus menyebut "nilai perolehan" yang benar, terutama karena berat menyusut saat pengeringan.

### Keputusan
Simpan `stok_kg` dan `nilai_stok` per jenis. HPP penjualan:

```text
harga_beli_rata2 = nilai_stok / stok_kg
hpp              = harga_beli_rata2 × berat_jual
laba             = subtotal − hpp
```

Saat setoran: `stok_kg += berat`, `nilai_stok += berat × harga_beli`.
Saat pemilahan: biaya campur dialokasikan ke hasil proporsional berat hasil.
Saat penjualan: `stok_kg -= berat`, `nilai_stok -= hpp`.

### Konsekuensi
- (+) Laba konsisten walau berat menyusut.
- (+) Satu angka biaya per jenis, mudah dipahami pengurus.
- (−) Tidak melacak batch; harga rata-rata berubah setelah pembelian baru.
- (−) Perlu menjaga `nilai_stok` tidak negatif karena pembulatan.

### Alternatif
- FIFO batch: lebih akurat, tetapi jauh lebih kompleks dan tidak diperlukan untuk 200 nasabah.
- Harga master saat jual: ditolak karena tidak mencerminkan biaya sebenarnya.

---

## ADR-005 — Nominal mutasi bertanda + snapshot saldo/tunggakan

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Dokumen menyimpan `nominal` dan `saldo_akhir`, tetapi tidak jelas apakah nominal selalu positif. Rekonsiliasi membutuhkan penjumlahan sederhana.

### Keputusan
- `nominal` bertanda: positif masuk, negatif keluar.
- Setiap baris menyimpan `saldo_akhir` dan `tunggakan_akhir`.
- Setoran dengan tunggakan menghasilkan **dua** baris: `setoran (+total)` dan `bayar_tunggakan (−potongan)`.

### Konsekuensi
- (+) `SUM(nominal) = saldo` dapat diuji kapan saja.
- (+) Riwayat menunjukkan alasan potongan.
- (−) Dua baris untuk satu setoran; UI harus menampilkan keduanya dengan jelas.

### Alternatif
Satu baris dengan `nominal = saldo_masuk` dan metadata potongan: ditolak karena tidak memakai tipe `bayar_tunggakan` dan menyulitkan audit.

---

## ADR-006 — Iuran idempoten via unique key

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Cron bisa terpanggil dua kali (retry, manual, server restart). Potongan ganda merugikan nasabah.

### Keputusan
`UNIQUE KEY uq_mutasi_iuran (nasabah_id, periode, tipe)` pada `mutasi_saldo`. Service melewati nasabah yang sudah punya mutasi `iuran_bulanan` untuk periode tersebut. Proses per nasabah dalam transaksi terpisah agar satu kegagalan tidak membatalkan 199 nasabah lain.

### Konsekuensi
- (+) Aman terhadap retry.
- (+) Ringkasan menyebut jumlah yang dilewati.
- (−) Butuh kolom `periode` yang hanya diisi untuk iuran; baris lain NULL (diizinkan MySQL untuk unique).

### Alternatif
Tabel `iuran_log` terpisah: ditolak karena menambah tabel tanpa manfaat besar.

---

## ADR-007 — Nomor dokumen dengan tabel `counters`

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Nomor setoran/faktur harus unik dan berurutan per hari. `COUNT(*) + 1` rawan race condition. Mockup menampilkan nomor sebelum disimpan.

### Keputusan
Tabel `counters(name PK, value)` dengan increment atomik:

```sql
INSERT INTO counters (name, value) VALUES (?, LAST_INSERT_ID(1))
ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1);
```

Nama counter memuat tanggal WIB: `setoran:20261102`, `faktur:20261102`, `nasabah`.

Pratinjau nomor dihitung handler saat `GET` (membaca counter tanpa menaikkan); nomor final dibuat di service saat `POST`. Tidak ada endpoint pratinjau terpisah.

### Konsekuensi
- (+) Atomik dan sederhana.
- (+) Tidak bergantung pada ID auto-increment.
- (−) Satu tabel utilitas tambahan.
- (−) Nomor pratinjau bisa berbeda dari hasil final bila ada transaksi bersamaan; UI menandai "dibuat saat disimpan".

### Alternatif
- `MAX(no_setoran)` + retry: ditolak karena lebih rawan dan lambat.
- Membuat nomor saat halaman dibuka: ditolak karena menghasilkan nomor yatim bila batal.

---

## ADR-008 — Chart.js di-vendor, bukan CDN

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Mockup membutuhkan grafik garis dan batang. CDN menambah dependensi jaringan dan memperlebar CSP.

### Keputusan
- Chart.js 4 UMD disimpan di `static/vendor/chart.umd.min.js`.
- Data grafik dirender server sebagai `<script type="application/json" id="...">`; `charts.js` membaca dan menggambar.
- Tabel fallback tersedia tanpa JS.
- CSP `script-src 'self'`.

### Konsekuensi
- (+) Aplikasi tetap berfungsi offline setelah aset dimuat.
- (+) CSP ketat.
- (−) Ukuran repo bertambah (~200 KB).
- (−) Perlu memperbarui file saat upgrade Chart.js.

### Alternatif
- CDN: ditolak karena CSP dan koneksi.
- SVG buatan sendiri: ditolak karena waktu pengembangan.

---

## ADR-009 — Go stdlib + dependensi minimal

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Butuh router, driver MySQL, hash kata sandi, decimal, pembacaan `.env`, dan assertion test.

### Keputusan
- Router: `net/http` Go 1.22 (`GET /admin/nasabah/{id}`).
- DB: `github.com/go-sql-driver/mysql`.
- Password: `golang.org/x/crypto/bcrypt`.
- Decimal: `github.com/shopspring/decimal`.
- Env: `github.com/joho/godotenv`.
- Test: `github.com/stretchr/testify` (**test-only**, tidak masuk binary produksi).

Tidak memakai ORM, tidak memakai framework web.

### Konsekuensi
- (+) Dependensi minimal, mudah diaudit.
- (+) SQL eksplisit, cocok untuk tugas akademik.
- (−) Menulis query dan scanning manual.
- (−) Tidak ada middleware bawaan; harus menulis sendiri.

### Alternatif
Chi/Gin + GORM: ditolak karena menambah lapisan yang tidak perlu.

---

## ADR-010 — Simpan UTC, tampilkan WIB

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Server dan pengguna berada di WIB, tetapi penyimpanan waktu harus konsisten.

### Keputusan
- DB menyimpan `DATETIME` UTC.
- Form menerima tanggal lokal; handler mengonversi ke UTC.
- Template memformat ke `Asia/Jakarta` lewat `FuncMap`.
- Nomor dokumen memakai tanggal WIB (`APP_TZ`).

### Konsekuensi
- (+) Tidak ambigu saat deploy di zona lain.
- (−) Konversi harus konsisten di handler dan template.

### Alternatif
Menyimpan WIB langsung: ditolak karena rawan saat migrasi/server berbeda zona.

---

## ADR-011 — Penarikan langsung, tanpa persetujuan

**Tanggal:** 11 Nov 2026
**Status:** Diterima (dapat ditinjau)

### Konteks
Mockup nasabah punya tombol "Tarik Saldo", sedangkan dokumen menyebut "petugas melayani penarikan". Tidak ada status persetujuan.

### Keputusan
Nasabah dapat membuat penarikan langsung bila aturan saldo terpenuhi. Pencairan uang dilakukan di luar sistem. Admin juga dapat membuat penarikan untuk nasabah. Tidak ada status `pending`.

### Konsekuensi
- (+) Alur sederhana, sesuai mockup.
- (−) Tidak ada kontrol admin sebelum saldo berkurang.
- (−) Risiko penyalahgunaan akun; mitigasi: rate limit, verifikasi email, dan admin dapat menonaktifkan akun.

### Alternatif
Status `pending` + persetujuan admin: ditunda ke fase 2 bila pengurus membutuhkan.

---

## ADR-012 — Poin/reward di luar MVP

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Mockup menampilkan "Total Poin" dan "reward", tetapi tidak ada aturan perolehan poin di dokumen kebutuhan.

### Keputusan
- View model mengirim `TotalPoin: nil`.
- UI menampilkan `—` dengan tooltip "Segera hadir" atau menyembunyikan kartu.
- Tidak ada tabel/kolom poin.

### Konsekuensi
- (+) Tidak mengarang aturan bisnis.
- (−) Mockup dan aplikasi sedikit berbeda.

### Alternatif
Menebak aturan poin (mis. 1 poin per kg): ditolak karena tidak berdasar.

---

## ADR-013 — Transaksi tidak dapat diubah/dihapus pada MVP

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Salah input pasti terjadi. Namun, reversal memengaruhi saldo, stok, dan laporan.

### Keputusan
- Tidak ada route edit/delete untuk setoran, pemilahan, penjualan, mutasi.
- Koreksi dilakukan manual di DB oleh pengembang pada MVP (terdokumentasi).
- Fase 2 menambahkan `void` dengan jurnal balik dan alasan.

### Konsekuensi
- (+) Integritas ledger terjaga.
- (−) Koreksi darurat tidak ramah pengguna.
- (−) Risiko R-04 di PRD harus dipantau.

### Alternatif
Edit langsung: ditolak karena merusak audit trail.

---

## ADR-014 — Halaman diproteksi page guard

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
SSR menghasilkan HTML yang berisi data. Halaman admin tidak boleh dirender untuk nasabah, meskipun data tetap difilter service.

### Keputusan
Middleware `Auth` + `RequireRole` memeriksa cookie dan role untuk `/admin/*` dan `/nasabah/*`, lalu:
- belum login → `303 /login?next=...`
- role salah → halaman `403`

Otorisasi data tetap di service (mis. nasabah hanya boleh melihat mutasi miliknya).

### Konsekuensi
- (+) Navigasi jelas; tidak ada data admin terkirim ke nasabah.
- (−) Setiap route harus terdaftar pada grup middleware yang benar.

### Alternatif
Hanya guard di handler: ditolak karena mudah terlupa saat menambah route.

---

## ADR-015 — Format nomor rekening `NSB-0001`

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Mockup menampilkan nomor rekening 10 digit, sedangkan dokumen tidak menentukan format. Nomor harus mudah dibaca dan diucapkan.

### Keputusan
Format `NSB-0001` (prefix + 4 digit, nol di depan), dibuat dari counter `nasabah` secara atomik. Nomor tidak berubah dan tidak dipakai ulang.

### Konsekuensi
- (+) Mudah dibaca dan diurutkan.
- (+) Tidak bergantung pada ID auto-increment.
- (−) Tidak sesuai mockup 10 digit; diperbarui di DESIGN.md.
- (−) Counter harus tersedia sebelum nasabah pertama dibuat.

### Alternatif
10 digit numerik: ditolak karena sulit diucapkan dan rawan salah ketik.

---

## ADR-016 — Decimal, bukan `int`, untuk uang dan berat

**Tanggal:** 11 Nov 2026
**Status:** Diterima (menyimpang dari rujukan)

### Konteks
Proyek rujukan memakai `int` untuk harga dan stok karena domainnya sederhana. Berseri menerima berat kg pecahan (mis. 5,55 kg), harga per kg, potongan tunggakan, dan HPP rata-rata yang dapat menghasilkan pecahan.

### Keputusan
- MySQL: `DECIMAL(12,2)` untuk uang, `DECIMAL(10,2)` untuk berat.
- Go: `shopspring/decimal`; scan `DECIMAL` sebagai `string` lalu `decimal.NewFromString`.
- Pembulatan 2 desimal di boundary.
- Tidak memakai `float64`.

### Konsekuensi
- (+) Perhitungan uang/berat eksak.
- (+) Rekonsiliasi dapat diuji tanpa toleransi floating point.
- (−) Satu dependensi tambahan.
- (−) Lebih banyak kode konversi dibanding `int`.

### Alternatif
- `int64` rupiah + gram: layak, tetapi mengubah skema dan menambah konversi di semua lapisan.
- `float64`: ditolak karena galat pembulatan pada saldo.

---

## ADR-017 — Soft delete untuk data master

**Tanggal:** 11 Nov 2026
**Status:** Diterima (mengadopsi rujukan)

### Konteks
Proyek rujukan memakai `deleted_at` untuk produk. Menghapus nasabah/jenis secara hard delete dapat memutus riwayat atau memicu FK error.

### Keputusan
- `nasabah` dan `jenis_sampah` memiliki `deleted_at DATETIME NULL`.
- Hapus = `deleted_at = NOW(), is_active = 0`.
- Query default menambahkan `deleted_at IS NULL`.
- Hapus ditolak (`?err=conflict`) bila data sudah dirujuk transaksi; gunakan nonaktifkan.
- Transaksi dan mutasi tetap append-only (tanpa `deleted_at`).

### Konsekuensi
- (+) Riwayat dan audit terjaga.
- (+) Tidak ada FK error saat menghapus master.
- (−) Kode unik (`no_induk`, `kode`) tidak dapat dipakai ulang.
- (−) Semua query master harus konsisten memfilter `deleted_at`.

### Alternatif
Hard delete + `ON DELETE RESTRICT`: ditolak karena menghilangkan jejak dan menyulitkan koreksi.

---

## ADR-018 — PRG + re-render form untuk validasi

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Form POST yang di-refresh dapat mengirim ulang data (double submit). Sebaliknya, redirect saat validasi gagal menghilangkan input pengguna.

### Keputusan
- POST sukses → `303 See Other` ke halaman tujuan dengan `?ok=<kode>`.
- POST gagal validasi → render ulang form yang sama dengan status `422`, nilai lama, dan pesan error.
- Flash sukses/gagal memakai kode tetap, bukan teks bebas dari query string.

### Konsekuensi
- (+) Tidak ada double submit saat refresh.
- (+) Input pengguna tidak hilang.
- (−) Handler form harus menyiapkan ulang view model (daftar, ringkasan) saat error.
- (−) Tombol submit perlu dinonaktifkan via JS sebagai lapisan tambahan.

### Alternatif
Redirect dengan pesan error di query: ditolak karena input hilang dan rawan XSS.

---

## ADR-019 — Aset statis & progressive enhancement

**Tanggal:** 11 Nov 2026
**Status:** Diterima

### Konteks
Rujukan menaruh CSS inline di layout. Berseri memiliki ~16 halaman dan membutuhkan grafik serta form multi-baris.

### Keputusan
- CSS di `static/css/` (tokens, base, layout, components, pages).
- JS di `static/js/` (`app.js`, `charts.js`), dimuat sebagai module.
- Chart.js di `static/vendor/`.
- Semua form berfungsi tanpa JS (minimal 1–3 baris default).
- Tidak memakai `fetch` untuk data halaman; data dirender server.
- Render aman di JS: `textContent`, bukan `innerHTML`.

### Konsekuensi
- (+) Aset dapat di-cache dan di-CSP dengan ketat.
- (+) Halaman tetap berfungsi bila JS gagal.
- (−) Perlu menjaga format Rupiah/kg antara Go dan JS.
- (−) Tidak ada bundler; urutan `<script>` harus benar.

### Alternatif
CSS inline per layout: ditolak karena duplikasi dan sulit dirawat.
