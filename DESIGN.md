# DESIGN — Berseri

**Versi:** 2.0 (server-side rendering)
**Sumber visual:** Figma *Bank Sampah V1* + mockup di `Rancangan Berseri.md`
**Status:** Disetujui untuk implementasi
**Terkait:** [PRD.md](./PRD.md), [ARCHITECTURE.md](./ARCHITECTURE.md), [API.md](./API.md)

---

## 1. Prinsip desain

1. **Hijau, bersih, tegas.** Dominasi hijau tua untuk kepercayaan, lime untuk aksi, kuning untuk penekanan kecil.
2. **Angka adalah bintang.** Saldo, kg, dan rupiah ditampilkan besar dengan `tabular-nums`.
3. **Satu layar, satu tugas.** Setiap halaman admin punya satu aksi utama yang jelas.
4. **Status selalu terlihat.** Aktif/nonaktif, lunas/tunggakan, cukup/kurang stok memakai badge warna.
5. **Ramah petugas non-teknis.** Label jelas, ringkasan sebelum simpan, konfirmasi untuk aksi destruktif.
6. **Mobile-first untuk nasabah.** Admin dioptimalkan untuk desktop, tetapi tetap bisa dipakai di tablet.

## 2. Brand

### 2.1 Logo

- Simbol: dua panah melingkar (daur ulang) hijau mint + kuning, dengan tunas di tengah.
- Wordmark: **Berseri** tebal, di bawahnya **BANK SAMPAH** dengan letter-spacing lebar.
- Versi: penuh (sidebar/login) dan monokrom putih (di atas hijau tua).
- Berkas: `static/assets/logo.svg`.

### 2.2 Nada komunikasi

- Hangat, sederhana, tidak birokratis.
- Contoh: "Saldo Anda", bukan "Total kredit akun".
- Error menjelaskan tindakan: "Sisa saldo minimal Rp10.000. Kurangi nominal penarikan."

## 3. Design tokens

`static/css/tokens.css`:

```css
:root {
  /* Brand */
  --c-brand-950: #07231A;
  --c-brand-900: #0B2F22;
  --c-brand-800: #0E3B2A;
  --c-brand-700: #14503A;
  --c-brand-600: #1E7A52;
  --c-mint-500:  #4CC38A;
  --c-mint-200:  #BFE9D3;
  --c-mint-100:  #DDF3E4;
  --c-mint-50:   #EEF8F1;
  --c-lime-400:  #C5F433;
  --c-lime-300:  #D8FF6E;
  --c-amber-400: #F2B705;
  --c-amber-100: #FFF3D1;
  --c-red-500:   #D64545;
  --c-red-100:   #FBE3E3;
  --c-blue-500:  #2F80ED;
  --c-blue-100:  #E3EEFD;

  /* Netral */
  --c-ink-900: #1B2A22;
  --c-ink-700: #3D4F45;
  --c-ink-500: #6B7C72;
  --c-ink-300: #A7B5AC;
  --c-line:    #DCE6DE;
  --c-bg:      #F5F7F4;
  --c-surface: #FFFFFF;

  /* Tipografi */
  --font-sans: "Plus Jakarta Sans", "Segoe UI", system-ui, -apple-system, sans-serif;
  --text-xs:   12px;
  --text-sm:   13px;
  --text-base: 14px;
  --text-md:   16px;
  --text-lg:   18px;
  --text-xl:   22px;
  --text-2xl:  28px;
  --text-3xl:  34px;
  --text-4xl:  40px;

  /* Spasi */
  --space-1: 4px;
  --space-2: 8px;
  --space-3: 12px;
  --space-4: 16px;
  --space-5: 20px;
  --space-6: 24px;
  --space-8: 32px;
  --space-10: 40px;
  --space-12: 48px;

  /* Radius */
  --radius-sm: 8px;
  --radius-md: 12px;
  --radius-lg: 16px;
  --radius-xl: 24px;
  --radius-pill: 999px;

  /* Bayangan */
  --shadow-sm: 0 1px 2px rgba(11, 47, 34, .06);
  --shadow-md: 0 8px 24px rgba(11, 47, 34, .08);
  --shadow-lg: 0 20px 48px rgba(11, 47, 34, .16);

  /* Fokus */
  --focus-ring: 0 0 0 3px rgba(76, 195, 138, .45);

  /* Layout */
  --sidebar-w: 240px;
  --topbar-h: 72px;
  --content-max: 1200px;
}
```

### 3.1 Tipografi

| Token | Ukuran / line-height | Berat | Pemakaian |
| --- | --- | --- | --- |
| `display` | 40 / 48 | 800 | Angka saldo utama |
| `h1` | 28 / 36 | 700 | Judul halaman |
| `h2` | 22 / 30 | 700 | Judul kartu besar |
| `h3` | 18 / 26 | 600 | Subjudul |
| `body` | 14 / 22 | 400 | Teks umum |
| `body-md` | 16 / 24 | 400 | Form, tabel utama |
| `small` | 13 / 20 | 400 | Helper, meta |
| `caption` | 12 / 16 | 600, tracking .08em, uppercase | Label section, header tabel |

Aturan: maksimal 2 keluarga font (Plus Jakarta Sans + fallback sistem). Plus Jakarta Sans di-vendor di `static/fonts/*.woff2` dan dimuat dengan `@font-face`; tidak memakai Google Fonts/CDN. Angka uang memakai `font-variant-numeric: tabular-nums`.

### 3.2 Warna & kontras

| Pasangan | Rasio | Status |
| --- | --- | --- |
| `#FFFFFF` di `#0E3B2A` | 12.6:1 | AAA |
| `#0B2F22` di `#C5F433` | 11.8:1 | AAA |
| `#1B2A22` di `#FFFFFF` | 14.5:1 | AAA |
| `#6B7C72` di `#FFFFFF` | 4.6:1 | AA |
| `#D64545` di `#FFFFFF` | 4.6:1 | AA |
| `#FFFFFF` di `#1E7A52` | 5.1:1 | AA |

Jangan memakai lime untuk teks di atas putih (kontras rendah). Lime hanya untuk latar dengan teks hijau tua.

## 4. Layout

### 4.1 Shell admin/nasabah

```text
┌──────────────┬──────────────────────────────────────────────┐
│ Sidebar 240  │ Topbar 72                                    │
│  logo        │  breadcrumb / judul        [CTA] [avatar]    │
│  user chip   ├──────────────────────────────────────────────┤
│  nav         │ Content (max 1200, padding 24)               │
│  ...         │                                              │
│  logout      │                                              │
└──────────────┴──────────────────────────────────────────────┘
```

- Sidebar: `position: sticky; top: 0; height: 100vh; background: var(--c-brand-800); color: #fff`.
- Topbar: putih, border-bottom `1px solid var(--c-line)`, sticky.
- Content: `background: var(--c-bg)`, `padding: 24px`, `min-height: calc(100vh - 72px)`.
- Implementasi: `templates/layout.html` + `templates/partials/{header,sidebar,footer,flash}.html`; item aktif dari `PageData.Active`.
- Grid 12 kolom, gap 24. Dashboard: KPI `repeat(auto-fit, minmax(220px, 1fr))`; chart 2 kolom `1.4fr 1fr`; tabel full width.

### 4.2 Auth (login/register)

- Dua panel 50/50, tinggi 100vh.
- Panel brand: hijau tua, logo + tagline + ilustrasi/pattern halus.
- Panel form: putih, kartu maks 420px, vertikal center.
- Mobile: panel brand menjadi header pendek (logo + nama), form full width.
- Implementasi: `templates/auth_layout.html` + `templates/auth/{login,register}.html`.

### 4.3 Breakpoint

| Nama | Lebar | Perilaku |
| --- | --- | --- |
| `sm` | < 640 | Sidebar jadi drawer, KPI 1 kolom, tabel scroll horizontal |
| `md` | 640–1023 | KPI 2 kolom, sidebar drawer |
| `lg` | 1024–1279 | Sidebar tetap, chart 2 kolom |
| `xl` | ≥ 1280 | Layout penuh |

## 5. Komponen

> **Konteks SSR:** semua komponen dirender `html/template`. State halaman berasal dari view model server, bukan `fetch`. Form memakai `method="post"` dan `action` eksplisit; sukses → redirect 303 (PRG), gagal validasi → re-render 422 dengan nilai lama. Modal bersifat opsional; aksi utama tetap bisa dilakukan lewat halaman form biasa.

### 5.1 Tombol

| Varian | Latar | Teks | Border | Pemakaian |
| --- | --- | --- | --- | --- |
| Primary | `--c-brand-800` | putih | — | Simpan, Login |
| Accent | `--c-lime-400` | `--c-brand-900` | — | Aksi utama di atas hijau |
| Secondary | putih | `--c-ink-900` | `--c-line` | Batal, filter |
| Ghost | transparan | `--c-brand-700` | — | Aksi tersier |
| Danger | `--c-red-100` | `--c-red-500` | `--c-red-500` | Hapus |

- Tinggi 44px (mobile 48px), padding 12–18px, radius 10px.
- `:focus-visible` memakai `--focus-ring`.
- Saat submit: tombol disabled + spinner + label "Menyimpan…".
- Ikon 18px, gap 8px.

### 5.2 Input & select

- Tinggi 44px, radius 10px, border 1px `--c-line`, latar putih.
- Label 13px/600 di atas, wajib ditandai `*` merah.
- Placeholder `--c-ink-300`.
- Fokus: border `--c-brand-600` + ring.
- Error: border `--c-red-500`, helper text merah 12px, `aria-invalid="true"`.
- Select memakai chevron kanan; hindari select native di mobile bila perlu.
- Input angka: `inputmode="decimal"`, `step="0.01"`, rata kanan.
- Search: ikon kaca pembesar kiri, clear button.

### 5.3 Kartu

- Latar putih, radius 16px, border 1px `rgba(220,230,222,.9)`, shadow-sm, padding 20–24.
- Kartu statistik: label caption, nilai `text-3xl` 700, delta badge opsional, ikon chip 40px di kanan atas.
- Kartu hijau (saldo): latar `--c-brand-800`, teks putih, aksen lime.
- Kartu lime (no rekening): latar `--c-lime-400`, teks `--c-brand-900`.

### 5.4 Badge

| Varian | Latar | Teks |
| --- | --- | --- |
| Success | `--c-mint-100` | `--c-brand-700` |
| Warning | `--c-amber-100` | `#8A5A00` |
| Danger | `--c-red-100` | `--c-red-500` |
| Neutral | `#EEF1EE` | `--c-ink-700` |
| Info | `--c-blue-100` | `--c-blue-500` |

Bentuk pill, 12px/600, padding 4px 10px.

### 5.5 Tabel

- Header: caption uppercase, `--c-ink-500`, latar `--c-mint-50`, sticky.
- Baris: tinggi 52px, border-bottom `--c-line`, hover `--c-mint-50`.
- Angka rata kanan, `tabular-nums`; teks kiri.
- Aksi: tombol ikon 32px (Buku/Ubah/Hapus) dengan tooltip.
- Empty state: ikon + judul + penjelasan + CTA.
- Loading: skeleton 5 baris.
- Mobile: wrapper `overflow-x: auto`, kolom prioritas tetap terlihat.

### 5.6 Modal

- Overlay `rgba(7,35,26,.5)`, blur 2px.
- Dialog putih, radius 20px, max-width 480px, padding 24px, shadow-lg.
- Judul 20/700, deskripsi 14/400, aksi kanan bawah (Batal, Konfirmasi).
- Mobile: bottom sheet, radius atas 20px, full width.
- Fokus terperangkap; `Esc` menutup; klik overlay menutup (kecuali form penting).
- Implementasi: `<dialog>` native atau CSS; jika berisi form, form tetap `method="post"` dan tetap berfungsi tanpa JS (tampil sebagai halaman/section).
- Konfirmasi hapus boleh memakai `confirm()` sederhana; aksi destruktif tetap `POST` dengan tombol.

### 5.7 Flash & toast

- **Flash** (utama, SSR): `templates/partials/flash.html` dirender dari kode query `?ok=`/`?err=`.
  - Posisi kanan atas atau di atas konten, lebar 100% max 640px, border kiri 4px status.
  - Ikon + pesan tetap; auto-dismiss 4 detik via JS, tetap terlihat tanpa JS.
  - `role="status"` / `aria-live="polite"`; error form tetap inline, bukan hanya flash.
- **Toast** hanya untuk feedback JS opsional (mis. baris ditambahkan); tidak menggantikan flash server.
- Jangan render pesan bebas dari query string; hanya kode yang dipetakan server.

### 5.8 Grafik

- Chart.js 4, line & bar, **vendored** di `static/vendor/chart.umd.min.js` (bukan CDN).
- Data dirender server sebagai `<script type="application/json" id="chart-...">`; `static/js/charts.js` membaca dan menggambar.
- Warna seri: `#1E7A52`, `#4CC38A`, `#C5F433`, `#F2B705`, `#2F80ED`.
- Grid `#E6EEE8`, label `#6B7C72`, tooltip putih + shadow.
- Tinggi 240–280px; responsif; tanpa animasi bila `prefers-reduced-motion`.
- Sediakan tabel alternatif/aria-label untuk aksesibilitas; halaman tetap informatif tanpa JS.

### 5.9 Navigasi sidebar

- Section label: caption uppercase `rgba(255,255,255,.5)`, margin atas 20px.
- Item: tinggi 44px, radius 10px, padding 10px 12px, ikon 20px.
- Hover: `rgba(255,255,255,.08)`.
- Aktif: latar `--c-lime-400`, teks `--c-brand-900`, ikon `--c-brand-900` (ditentukan server lewat `PageData.Active`).
- Logout di bawah, warna `rgba(255,255,255,.7)`, berupa form `POST /logout`.

Struktur menu admin (route):

```text
UTAMA
  Beranda              /admin
  Nasabah              /admin/nasabah
DATA MASTER
  Jenis & Harga        /admin/jenis
TRANSAKSI
  Setoran              /admin/setoran
  Pemilahan            /admin/pemilahan
  Penjualan            /admin/penjualan
LAPORAN
  Stok Gudang          /admin/stok
  Laporan Keuangan     /admin/laporan
PENGATURAN
  Pengaturan           /admin/pengaturan
```

Menu nasabah (route):

```text
MENU
  Beranda              /nasabah/beranda
  Buku Tabungan        /nasabah/tabungan
  Data Nasabah         /nasabah/profil
  Informasi Layanan    /nasabah/layanan
```

## 6. Spesifikasi halaman

### 6.1 `/login`

- Split screen. Kiri: panel hijau tua + logo + tagline "Bank sampah digital untuk lingkungan yang lebih bersih".
- Kanan: kartu putih berisi judul **Login**, field **Email/Username** (`identifier`) dan **Kata Sandi**, tombol **Login** (primary, full width), tautan **Belum punya akun? Daftar**.
- Form: `POST /login`; sukses `303` ke `/admin` atau `/nasabah/beranda`.
- "Lupa kata sandi?" ditampilkan sebagai teks bantuan: "Hubungi pengurus untuk reset kata sandi" (bukan tautan mati).
- State: error inline di atas tombol (status 401), flash `?ok=registered|logout`, tombol disabled saat submit.
- Mobile: logo header, form full width.

### 6.2 `/register`

- Cermin login: form di kiri, brand di kanan.
- Field: **E-Mail**, **Kata Sandi**, **Ulangi Kata Sandi**; opsional **Nama Lengkap**.
- Form: `POST /register`; validasi inline (email format, password ≥ 8, konfirmasi cocok).
- Sukses: `303 /login?ok=registered`; flash "Akun berhasil dibuat. Silakan login." Nomor rekening ditampilkan di beranda nasabah setelah login.
- Gagal: re-render `422` dengan nilai lama (kecuali kata sandi) dan pesan per field.

### 6.3 `/nasabah/beranda`

- Sapaan: "Selamat datang, {nama}!" + tanggal.
- 3 kartu:
  1. **No. Rekening** (lime) + **Total Saldo** besar + ikon mata untuk sembunyikan.
  2. **Total Sampah Disetor** (hijau) + nilai kg.
  3. **Total Poin** (netral) + `—` + tooltip "Segera hadir".
- **Kontribusi Anda**: line chart 12 bulan (kg), filter tahun.
- **Aktivitas Terakhir**: tabel 5 setoran (tanggal, jenis sampah, berat, nilai, status) + **Lihat Semua**.
- Empty state: "Belum ada setoran. Mulai setor sampah pertamamu!"

### 6.4 `/nasabah/profil`

- Kartu profil: nama, nomor rekening, alamat, status (badge Aktif/Nonaktif), saldo.
- Form **Ubah Profil** (inline/card) berisi nama, alamat, telepon; `POST /nasabah/profil`.
- Read-only: nomor rekening, saldo, status.
- Sukses `303 ?ok=profile`; gagal `422` re-render dengan nilai lama.

### 6.5 `/nasabah/tabungan`

- Kartu **Kartu Tabungan Digital** hijau tua: nomor rekening, total saldo, badge status, tombol **Tarik Saldo** (lime).
- Form tarik (modal atau section): sisa saldo, nominal, opsi **E-Wallet/Tunai/Bank**, tombol **Tarik** dan **Batal**; `POST /nasabah/tabungan/tarik`.
- **Riwayat Mutasi**: filter bulan + tipe (query string), kolom tanggal, jenis, nominal (+/−), saldo akhir, status.
- Warna nominal: hijau untuk masuk, merah untuk keluar.
- Empty state mutasi.
- Sukses `303 ?ok=withdrawn`; gagal `422` re-render dengan pesan "Sisa saldo minimal Rp10.000".

### 6.6 `/nasabah/layanan`

- Kartu **Batas Minimum**: minimum berat setoran per jenis, minimum sisa saldo.
- Kartu **Katalog**: daftar harga per kg (kode, nama, harga beli) dari data server, diurutkan kategori. Tidak menampilkan `nilai_stok`/HPP.
- Catatan: "Harga dapat berubah mengikuti harga pengepul."
- FAQ singkat (accordion, `<details>`): cara setor, cara tarik, iuran.

### 6.7 `/admin`

- KPI: **Keuntungan bulan ini** (hijau tua, laba + badge margin), **Total Stok**, **Nilai Stok**, **Total Saldo Nasabah**, **Total Tunggakan**.
- **Grafik setoran 7 hari** (bar/line) + total 7 hari.
- **Stok per jenis** (horizontal bar, 6 teratas).
- **Riwayat setoran terbaru** (5 baris) + **Lihat semua**.
- CTA kanan atas **Setoran baru** → `/admin/setoran`.
- Tombol **Jalankan iuran** → form `POST /admin/iuran` dengan konfirmasi.
- Empty state: "Belum ada transaksi bulan ini."

### 6.8 `/admin/nasabah`

- Header: judul, **Tambah nasabah** (primary) → `/admin/nasabah/form`.
- Search "Cari ID, nama, nomor rekening" (query `q`), filter status.
- Tabel: ID, Nama, No. Rekening, Telepon, Saldo, Status, Aksi (Buku, Ubah, Hapus).
- Tambah/Ubah memakai halaman form terpisah (`/admin/nasabah/form`, `/admin/nasabah/{id}/edit`) berisi nama, alamat, telepon, email+password opsional (tambah), status (ubah).
- Hapus: form `POST /admin/nasabah/{id}/hapus` + konfirmasi; jika konflik, redirect ke daftar dengan flash "Nasabah sudah memiliki transaksi".
- Pagination.

### 6.9 `/admin/jenis`

- Tabel: Kode, Nama, Kategori (badge), Harga Beli, Harga Jual, Stok, Aksi.
- **Tambah jenis sampah** → `/admin/jenis/form`: kode, nama, kategori (segmented Terpilah/Campur), harga beli, harga jual, tombol Simpan/Batal.
- Ubah: `/admin/jenis/{id}/edit` dengan field sama; kode read-only.
- Hapus: `POST /admin/jenis/{id}/hapus` + konfirmasi; konflik → redirect daftar dengan `?err=conflict`.
- Catatan bawah: "Harga baru tidak mengubah transaksi lama."

### 6.10 `/admin/setoran`

- Kiri (form `POST /admin/setoran`):
  - No. Setoran (read-only, pratinjau dari counter), Tanggal.
  - Nasabah (select dengan pencarian JS) + badge saldo & tunggakan.
  - Rincian sampah: baris (jenis, berat kg, harga/kg otomatis, subtotal, hapus), **+ Tambah baris**.
  - Catatan (opsional).
  - **Simpan setoran** + **Reset formulir**.
- Kanan (Ringkasan setoran, sticky):
  - Total nilai, Potongan tunggakan (−), Masuk ke saldo, Saldo sebelum, Saldo sesudah, Sisa tunggakan.
  - Ringkasan dihitung server saat re-render; JS boleh memperbarui live dengan rumus yang sama.
  - Teks bantuan: "Nilai setoran dipakai melunasi tunggakan lebih dulu."
- Validasi: nasabah wajib, minimal 1 baris, berat > 0; gagal → `422` re-render dengan ringkasan dan pesan.
- Setelah simpan: `303 /admin/setoran/{id}?ok=created`; halaman detail menampilkan nomor setoran + tombol "Setoran baru" / "Lihat riwayat".
- Tanpa JS: minimal 3 baris default tetap bisa diisi; baris tambahan opsional.

### 6.11 `/admin/pemilahan`

- Kiri: kartu **Sampah campur diproses** — stok tersedia, input berat diproses, peringatan bila > stok.
- Kanan: **Hasil pemilahan** — baris jenis + berat, residu, **+ Tambah jenis**.
- Indikator total hasil vs berat awal: badge **Sesuai** / **Kurang** / **Lebih**.
- Form `POST /admin/pemilahan`; **Simpan pemilahan**.
- Bila total > berat awal: tombol disabled (JS) + pesan; server tetap menolak dengan `422`.
- Info: "Residu tidak masuk stok."
- Sukses: `303 ?ok=created`; riwayat di bawah halaman.

### 6.12 `/admin/penjualan`

- Kiri: form `POST /admin/penjualan` — nama pengepul, tanggal, tabel item (jenis, stok tersedia, berat jual, harga jual, subtotal), **+ Tambah jenis**.
- Kanan: **Ringkasan** — jumlah jenis, total berat, total penjualan, tombol **Simpan penjualan**.
- Peringatan: "Berat jual boleh lebih kecil dari stok karena sampah mengering."
- Validasi berat > stok per baris; server menolak `422`.
- Sukses: `303 /admin/penjualan/{id}?ok=created`; halaman detail menampilkan faktur + HPP/laba/margin.

### 6.13 `/admin/stok`

- 3 KPI: jumlah jenis, total stok kg, total nilai stok.
- Search + filter kategori (Semua/Terpilah/Campur) via query string.
- Tabel: Kode, Jenis, Kategori, Stok kg, Harga beli rata-rata, Nilai stok.
- Tombol **Cetak stok** (print CSS).
- Read-only; info "Stok berubah otomatis dari setoran, pemilahan, penjualan."

### 6.14 `/admin/laporan`

- Filter periode bulan (query `bulan=YYYY-MM`, default bulan berjalan).
- 4 KPI: Total Pendapatan, Total HPP, Total Laba, Margin Laba.
- Tabel keuntungan per jenis: berat jual, pendapatan, HPP, laba, margin.
- Bar chart laba per jenis (data server + Chart.js vendored; fallback tabel).
- Tombol **Cetak laporan** (print CSS).
- Empty state: "Belum ada penjualan pada periode ini."

### 6.15 `/admin/pengaturan`

- Form `POST /admin/pengaturan` untuk `iuran_nominal`, `min_saldo`, `min_setoran_kg`.
- Validasi angka ≥ 0; sukses `303 ?ok=updated`, gagal `422` re-render.
- Catatan: perubahan berlaku untuk transaksi/periode berikutnya.

## 7. Format data

Format utama dilakukan server lewat `FuncMap` template; JS hanya untuk ringkasan live.

| Data | Helper Go | Contoh |
| --- | --- | --- |
| Rupiah | `{{ rupiah .Saldo }}` | `Rp 12.500` |
| Rupiah desimal | `{{ rupiah2 .Nilai }}` (bila perlu) | `Rp 1.300,50` |
| Berat | `{{ kg .Berat }}` | `12,5 kg` |
| Tanggal pendek | `{{ tanggal .Tanggal }}` | `02 Nov 2026` |
| Tanggal panjang | `{{ tanggal_panjang .Tanggal }}` | `02 Nov 2026 09:15` |
| Persentase | `{{ persen .Margin }}` | `20,5%` |
| Kosong | `—` | `—` |
| Nominal keluar | tanda minus + merah | `−Rp 15.000` |

JS (`app.js`) memakai formatter setara untuk ringkasan live:

```js
const rupiah = new Intl.NumberFormat('id-ID', {
  style: 'currency', currency: 'IDR', maximumFractionDigits: 0
});
const kg = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 2 });
```

## 8. Aksesibilitas

- Semua input punya `<label for>`; placeholder bukan pengganti label.
- Error dihubungkan dengan `aria-describedby` dan `aria-invalid`.
- Fokus terlihat di semua elemen interaktif.
- Modal: fokus masuk, `Esc` menutup, fokus kembali ke pemicu.
- Tabel: `<caption>` atau `aria-label`; header `<th scope="col">`.
- Grafik: `role="img"` + `aria-label` ringkasan; sediakan tabel data.
- Kontras minimal AA; jangan mengandalkan warna saja untuk status (tambahkan teks/ikon).
- `prefers-reduced-motion` menonaktifkan animasi.
- Skip link "Lewati ke konten" pada halaman dengan sidebar.

## 9. Print

- `@media print`: sembunyikan sidebar, topbar, tombol aksi, filter.
- Latar putih, teks hitam, border tabel tipis.
- Header cetak: logo, nama bank sampah, judul laporan, periode, tanggal cetak.
- Footer: nomor halaman.
- A4 portrait, margin 15mm.
- Tabel tidak terpotong di tengah baris (`break-inside: avoid`).

## 10. Aset & ikon

- Ikon: set outline 20px, stroke 1.75, gaya konsisten (Lucide).
- Logo: SVG, versi penuh & putih.
- Empty state: ilustrasi SVG sederhana (daun/tempat sampah), bukan foto.
- Tidak memakai gambar stok/foto orang.
- Favicon: simbol logo 32px.

## 11. Checklist QA desain

- [ ] Semua halaman memakai token, tidak ada warna hardcode di luar token.
- [ ] Semua tombol punya state hover, focus, disabled, loading.
- [ ] Semua form punya label, helper, dan error inline.
- [ ] Semua tabel punya empty, loading, error state.
- [ ] Semua modal bisa ditutup dengan `Esc` dan fokus kembali.
- [ ] Layout 360px, 768px, 1280px tidak overflow.
- [ ] Kontras teks ≥ AA.
- [ ] Format Rupiah/kg/tanggal konsisten (helper Go = formatter JS).
- [ ] Halaman cetak rapi di A4.
- [ ] Tidak ada teks placeholder "Lorem ipsum".
- [ ] Form berfungsi tanpa JS; minimal 1–3 baris default.
- [ ] POST sukses → 303; validasi gagal → 422 dengan nilai lama.
- [ ] Flash hanya dari kode `ok`/`err` yang dipetakan server.
- [ ] Tidak ada `innerHTML` dengan data pengguna; grafik memakai JSON server.
- [ ] Semua halaman memakai `templates/layout.html` atau `auth_layout.html`.
