# API — Route HTTP & Kontrak Form Berseri

**Base URL:** `http://localhost:8080`
**Gaya:** Server-side rendering (`html/template`), form HTML, PRG (`POST → Redirect → GET`).
**Bukan** REST/JSON API. Dokumen ini menggantikan bagian “Daftar endpoint REST API” pada `Rancangan Berseri.md`.

---

## 1. Konvensi

| Aspek | Aturan |
| --- | --- |
| Halaman | `GET` mengembalikan HTML |
| Aksi | `POST` menerima `application/x-www-form-urlencoded` |
| Sukses POST | `303 See Other` + `Location` (PRG) |
| Gagal validasi | Re-render form yang sama, status `422`, nilai lama dipertahankan |
| Gagal otorisasi | Redirect `/login?next=...` (belum login) atau halaman `403` |
| Flash sukses | Query `?ok=<kode>`; kode dipetakan server ke pesan tetap |
| Flash gagal | Query `?err=<kode>`; kode dipetakan server ke pesan tetap |
| Tanggal form | `YYYY-MM-DD` atau `YYYY-MM-DDTHH:MM` |
| Uang | Input angka tanpa `Rp`/titik; disimpan `DECIMAL(12,2)` |
| Berat | Input angka kg, koma/titik desimal; disimpan `DECIMAL(10,2)` |
| Pagination | `?page=1&limit=20` (limit maks 100) |
| CSRF | `SameSite=Lax` + cek `Origin`/`Referer` untuk POST |
| Bahasa | Pesan error Indonesia |

### 1.1 Kode flash

| Kode | Pesan |
| --- | --- |
| `created` | Data berhasil disimpan |
| `updated` | Perubahan berhasil disimpan |
| `deleted` | Data berhasil dihapus |
| `withdrawn` | Penarikan berhasil dicatat |
| `profile` | Profil berhasil diperbarui |
| `registered` | Akun berhasil dibuat. Silakan login |
| `logout` | Anda telah keluar |
| `iuran` | Pemotongan iuran selesai |
| `err=conflict` | Data tidak dapat diproses karena sudah dipakai |
| `err=notfound` | Data tidak ditemukan |
| `err=stock` | Stok tidak mencukupi |
| `err=balance` | Sisa saldo tidak mencukupi |
| `err=rule` | Aturan bisnis tidak terpenuhi |

> Jangan pernah mengirim pesan bebas lewat query string. Hanya kode di atas yang dikenali.

## 2. Daftar route

| # | Method & Path | Role | Handler | Template / hasil |
| --- | --- | --- | --- | --- |
| 1 | `GET /{$}` | publik | `Halaman.Beranda` | Redirect sesuai role / `/login` |
| 2 | `GET /login` | publik | `Auth.FormLogin` | `auth/login.html` |
| 3 | `POST /login` | publik | `Auth.Login` | 303 ke beranda role |
| 4 | `GET /register` | publik | `Auth.FormRegister` | `auth/register.html` |
| 5 | `POST /register` | publik | `Auth.Register` | 303 `/login?ok=registered` |
| 6 | `POST /logout` | login | `Auth.Logout` | 303 `/login?ok=logout` |
| 7 | `GET /nasabah/beranda` | nasabah | `Nasabah.Beranda` | `nasabah/beranda.html` |
| 8 | `GET /nasabah/profil` | nasabah | `Nasabah.Profil` | `nasabah/profil.html` |
| 9 | `POST /nasabah/profil` | nasabah | `Nasabah.SimpanProfil` | 303 `?ok=profile` |
| 10 | `GET /nasabah/tabungan` | nasabah | `Nasabah.Tabungan` | `nasabah/tabungan.html` |
| 11 | `POST /nasabah/tabungan/tarik` | nasabah | `Nasabah.TarikSendiri` | 303 `?ok=withdrawn` |
| 12 | `GET /nasabah/layanan` | nasabah | `Nasabah.Layanan` | `nasabah/layanan.html` |
| 13 | `GET /admin` | admin | `Admin.Beranda` | `admin/beranda.html` |
| 14 | `GET /admin/nasabah` | admin | `NasabahAdmin.Daftar` | `admin/nasabah/list.html` |
| 15 | `GET /admin/nasabah/form` | admin | `NasabahAdmin.FormTambah` | `admin/nasabah/form.html` |
| 16 | `POST /admin/nasabah` | admin | `NasabahAdmin.Simpan` | 303 `/admin/nasabah?ok=created` |
| 17 | `GET /admin/nasabah/{id}` | admin | `NasabahAdmin.Detail` | `admin/nasabah/detail.html` |
| 18 | `GET /admin/nasabah/{id}/edit` | admin | `NasabahAdmin.FormEdit` | `admin/nasabah/form.html` |
| 19 | `POST /admin/nasabah/{id}/edit` | admin | `NasabahAdmin.Update` | 303 `?ok=updated` |
| 20 | `POST /admin/nasabah/{id}/hapus` | admin | `NasabahAdmin.Hapus` | 303 `?ok=deleted` / `?err=conflict` |
| 21 | `GET /admin/nasabah/{id}/tabungan` | admin | `NasabahAdmin.Tabungan` | `admin/nasabah/tabungan.html` |
| 22 | `POST /admin/nasabah/{id}/tarik` | admin | `NasabahAdmin.Tarik` | 303 `?ok=withdrawn` |
| 23 | `GET /admin/jenis` | admin | `SampahAdmin.Daftar` | `admin/jenis/list.html` |
| 24 | `GET /admin/jenis/form` | admin | `SampahAdmin.FormTambah` | `admin/jenis/form.html` |
| 25 | `POST /admin/jenis` | admin | `SampahAdmin.Simpan` | 303 `?ok=created` |
| 26 | `GET /admin/jenis/{id}/edit` | admin | `SampahAdmin.FormEdit` | `admin/jenis/form.html` |
| 27 | `POST /admin/jenis/{id}/edit` | admin | `SampahAdmin.Update` | 303 `?ok=updated` |
| 28 | `POST /admin/jenis/{id}/hapus` | admin | `SampahAdmin.Hapus` | 303 `?ok=deleted` / `?err=conflict` |
| 29 | `GET /admin/setoran` | admin | `Setoran.Form` | `admin/setoran/form.html` |
| 30 | `POST /admin/setoran` | admin | `Setoran.Simpan` | 303 `/admin/setoran/{id}?ok=created` |
| 31 | `GET /admin/setoran/{id}` | admin | `Setoran.Detail` | `admin/setoran/detail.html` |
| 32 | `GET /admin/pemilahan` | admin | `Pemilahan.Form` | `admin/pemilahan/form.html` |
| 33 | `POST /admin/pemilahan` | admin | `Pemilahan.Simpan` | 303 `?ok=created` |
| 34 | `GET /admin/penjualan` | admin | `Penjualan.Form` | `admin/penjualan/form.html` |
| 35 | `POST /admin/penjualan` | admin | `Penjualan.Simpan` | 303 `/admin/penjualan/{id}?ok=created` |
| 36 | `GET /admin/penjualan/{id}` | admin | `Penjualan.Detail` | `admin/penjualan/detail.html` |
| 37 | `GET /admin/stok` | admin | `Stok.Tampil` | `admin/stok.html` |
| 38 | `GET /admin/laporan` | admin | `Laporan.Keuangan` | `admin/laporan.html` |
| 39 | `GET /admin/pengaturan` | admin | `Pengaturan.Form` | `admin/pengaturan.html` |
| 40 | `POST /admin/pengaturan` | admin | `Pengaturan.Simpan` | 303 `?ok=updated` |
| 41 | `POST /admin/iuran` | admin | `Iuran.Jalankan` | 303 `/admin?ok=iuran` |
| 42 | `POST /cron/iuran-bulanan` | secret | `Cron.Iuran` | JSON |
| 43 | `GET /healthz` | publik | `Halaman.Health` | JSON |
| 44 | `GET /static/*` | publik | `http.FileServer` | CSS/JS/aset |

> Route literal (`/admin/nasabah/form`) lebih spesifik daripada wildcard (`/admin/nasabah/{id}`) pada Go 1.22 `ServeMux`, sehingga aman.

## 3. Auth

### 3.1 `GET /login`

Query: `next` (opsional, path internal), `ok` (opsional).

### 3.2 `POST /login`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `identifier` | ya | Email (nasabah) atau username (admin) |
| `password` | ya | 8–72 karakter |

Sukses: set cookie `berseri_session`, `303` ke:
- admin → `/admin`
- nasabah → `/nasabah/beranda`
- atau `next` bila ada dan merupakan path internal.

Gagal: re-render `auth/login.html`, status `401`, pesan `"Email/username atau kata sandi salah"`. Akun nonaktif: `403`.

### 3.3 `GET /register` & `POST /register`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `email` | ya | Format email, unik, maks 120 |
| `password` | ya | 8–72 karakter |
| `password_confirm` | ya | Sama dengan `password` |
| `nama` | tidak | 1–100; jika kosong memakai bagian lokal email |

Sukses: buat `nasabah` + `users` dalam satu transaksi, nomor rekening otomatis, `303 /login?ok=registered`. Gagal: re-render `auth/register.html`, status `422`.

### 3.4 `POST /logout`

Tanpa field. Hapus cookie, `303 /login?ok=logout`.

## 4. Nasabah (self-service)

### 4.1 `GET /nasabah/beranda`

Data: nomor rekening, saldo, total kg, total poin (`—`), kontribusi 12 bulan, 5 aktivitas terakhir.

### 4.2 `GET /nasabah/profil` & `POST /nasabah/profil`

Field POST: `nama`, `alamat`, `no_telp`.

Sukses: `303 /nasabah/profil?ok=profile`. Gagal: `422` re-render.

### 4.3 `GET /nasabah/tabungan`

Query: `bulan=YYYY-MM`, `tipe=setoran|tarik|iuran_bulanan|bayar_tunggakan`, `page`.

### 4.4 `POST /nasabah/tabungan/tarik`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `nominal` | ya | > 0, 2 desimal |
| `metode` | ya | `tunai`, `bank`, `e-wallet` |
| `keterangan` | tidak | ≤ 255 |

Validasi: `saldo − nominal ≥ 10.000`. Sukses: `303 /nasabah/tabungan?ok=withdrawn`. Gagal: `422` re-render dengan pesan.

### 4.5 `GET /nasabah/layanan`

Data: katalog harga aktif + pengaturan publik (`min_saldo`, `min_setoran_kg`, nama/alamat bank sampah). Tidak menampilkan `nilai_stok`/HPP.

## 5. Admin — nasabah

### 5.1 `GET /admin/nasabah`

Query: `q` (nama/no_induk), `status=aktif|nonaktif`, `page`, `limit`.

### 5.2 `GET /admin/nasabah/form` & `POST /admin/nasabah`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `nama` | ya | 1–100 |
| `alamat` | tidak | ≤ 500 |
| `no_telp` | tidak | 6–20 |
| `email` | tidak | Jika diisi, `password` wajib |
| `password` | tidak | 8–72; membuat akun login |
| `is_active` | tidak | Default aktif |

Sukses: `303 /admin/nasabah?ok=created`. Gagal: `422` re-render.

### 5.3 `GET /admin/nasabah/{id}`

Detail + saldo + tunggakan + 5 mutasi terakhir.

### 5.4 `GET /admin/nasabah/{id}/edit` & `POST .../edit`

Field: `nama`, `alamat`, `no_telp`, `is_active`. `saldo`, `tunggakan`, `no_induk` tidak dapat diubah.

### 5.5 `POST /admin/nasabah/{id}/hapus`

Soft delete (`deleted_at = NOW(), is_active = 0`). Jika nasabah sudah punya transaksi → `303 ...?err=conflict` (gunakan nonaktifkan).

### 5.6 `GET /admin/nasabah/{id}/tabungan`

Sama dengan buku tabungan, tetapi untuk admin. Query filter bulan/tipe/page.

### 5.7 `POST /admin/nasabah/{id}/tarik`

Field sama dengan §4.4. Sukses: `303 /admin/nasabah/{id}/tabungan?ok=withdrawn`.

## 6. Admin — jenis sampah

### 6.1 `GET /admin/jenis`

Query: `kategori=terpilah|campur`, `q`, `active=1|0`.

### 6.2 `GET /admin/jenis/form` & `POST /admin/jenis`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `kode` | ya | 2–20, huruf/angka, unik, tidak diubah setelah dibuat |
| `nama` | ya | 1–50 |
| `kategori` | ya | `terpilah`, `campur` |
| `harga_beli` | ya | ≥ 0, 2 desimal |
| `harga_jual` | ya | ≥ 0, 2 desimal |

Stok awal 0. Sukses: `303 /admin/jenis?ok=created`.

### 6.3 `GET /admin/jenis/{id}/edit` & `POST .../edit`

Field: `nama`, `kategori`, `harga_beli`, `harga_jual`, `is_active`. Perubahan harga tidak mengubah transaksi lama. Kategori jenis yang sudah dipakai transaksi tidak dapat diganti (`422` di field `kategori`); jenis tersebut tetap boleh dinonaktifkan.

### 6.4 `POST /admin/jenis/{id}/hapus`

Soft delete. Jika sudah dipakai detail transaksi → `?err=conflict`.

## 7. Admin — setoran

### 7.1 `GET /admin/setoran`

Handler menyiapkan:
- daftar nasabah aktif (dengan saldo & tunggakan),
- daftar jenis aktif (harga beli),
- pratinjau `no_setoran` (dari counter, tanpa menaikkan),
- tanggal hari ini (WIB),
- 3 baris kosong default.

### 7.2 `POST /admin/setoran`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `nasabah_id` | ya | Integer, nasabah aktif |
| `tanggal` | tidak | `YYYY-MM-DD`; default hari ini |
| `jenis_sampah_id[]` | ya | ≥ 1 baris, jenis aktif; duplikat digabung |
| `berat_kg[]` | ya | > 0, 2 desimal, jumlah sama dengan jenis |
| `catatan` | tidak | ≤ 255 |

Perhitungan server:
- `subtotal = berat × harga_beli_saat_itu`
- `total = Σ subtotal`
- `potongan = min(total, tunggakan)`
- `saldo_masuk = total − potongan`

Sukses: `303 /admin/setoran/{id}?ok=created`.
Gagal validasi: `422` re-render form dengan ringkasan & pesan.

### 7.3 `GET /admin/setoran/{id}`

Header + detail (harga snapshot) + mutasi terkait.

## 8. Admin — pemilahan

### 8.1 `GET /admin/pemilahan`

Data: daftar jenis campur + stok, daftar jenis hasil, riwayat pemilahan (filter `from`/`to`).

### 8.2 `POST /admin/pemilahan`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `jenis_sampah_campur_id` | ya | Jenis kategori `campur`, stok cukup |
| `berat_campur_kg` | ya | > 0, ≤ stok campur |
| `berat_residu_kg` | tidak | ≥ 0, ≤ berat campur |
| `jenis_sampah_id[]` | ya | ≥ 1, bukan jenis campur, tidak duplikat |
| `berat_hasil_kg[]` | ya | > 0, jumlah sama dengan jenis |
| `keterangan` | tidak | ≤ 255 |

Validasi: `Σ hasil + residu ≤ berat_campur`. Residu tidak masuk stok. Biaya campur dialokasikan proporsional berat hasil.

Sukses: `303 /admin/pemilahan?ok=created`. Gagal: `422` re-render.

## 9. Admin — penjualan

### 9.1 `GET /admin/penjualan`

Data: daftar jenis dengan stok & harga jual, riwayat penjualan, pratinjau `no_faktur`.

### 9.2 `POST /admin/penjualan`

| Field | Wajib | Aturan |
| --- | --- | --- |
| `nama_pengepul` | ya | 1–100 |
| `tanggal` | tidak | `YYYY-MM-DD`; default hari ini |
| `jenis_sampah_id[]` | ya | ≥ 1, tidak duplikat |
| `berat_kg[]` | ya | > 0, ≤ stok per jenis |
| `harga_jual_kg[]` | tidak | ≥ 0; jika kosong memakai harga master |

Perhitungan server:
- `subtotal = berat × harga_jual`
- `harga_beli_rata2 = nilai_stok / stok_kg`
- `hpp = harga_beli_rata2 × berat`
- `laba = subtotal − hpp`

Sukses: `303 /admin/penjualan/{id}?ok=created`. Gagal: `422` re-render.

### 9.3 `GET /admin/penjualan/{id}`

Faktur + detail + total HPP/laba/margin.

## 10. Admin — stok, laporan, pengaturan

### 10.1 `GET /admin/stok`

Query: `kategori`, `q`. Data: total jenis, total kg, total nilai stok, tabel per jenis. Tombol cetak.

### 10.2 `GET /admin/laporan`

Query: `bulan=YYYY-MM` (default bulan berjalan). Data: pendapatan, HPP, laba, margin, tabel per jenis, data grafik.

### 10.3 `GET /admin/pengaturan` & `POST /admin/pengaturan`

Field: `iuran_nominal`, `min_saldo`, `min_setoran_kg`. Sukses: `303 ?ok=updated`.

### 10.4 `POST /admin/iuran`

Field: `periode=YYYY-MM`. Menjalankan iuran idempoten. Sukses: `303 /admin?ok=iuran`.

## 11. Cron & health (JSON)

### 11.1 `POST /cron/iuran-bulanan`

Header: `X-Cron-Secret: <CRON_SECRET>`.
Body JSON:

```json
{ "periode": "2026-11" }
```

Response `200`:

```json
{
  "status": "success",
  "data": {
    "periode": "2026-11",
    "total_nasabah": 200,
    "lunas_potong_saldo": 172,
    "masuk_tunggakan": 28,
    "sudah_diproses_sebelumnya": 0,
    "total_dipotong": 2580000,
    "total_tunggakan_baru": 420000
  }
}
```

Tanpa/secret salah → `401`. Periode tidak valid → `422`.

### 11.2 `GET /healthz`

```json
{ "status": "ok", "db": "ok", "time": "2026-11-02T02:15:00Z" }
```

DB gagal → `503`.

## 12. Halaman error

| Status | Template | Kapan |
| --- | --- | --- |
| 403 | `error.html` | Role salah / kepemilikan salah |
| 404 | `error.html` | Resource tidak ada |
| 409 | `error.html` | Konflik (data dipakai) |
| 422 | form yang sama | Validasi form |
| 500 | `error.html` | Error tak terduga (tanpa detail internal) |

## 13. Aturan validasi ringkas

| Field | Aturan |
| --- | --- |
| `email` | Format email, maks 120, unik |
| `password` | 8–72 karakter |
| `nama` | 1–100 karakter |
| `no_telp` | 6–20 karakter, boleh `+`, angka, spasi, `-` |
| `kode` | 2–20 karakter, huruf/angka, unik, tidak diubah |
| `harga_beli`, `harga_jual` | ≥ 0, maks 2 desimal |
| `berat_kg`, `berat_campur_kg`, `berat_hasil_kg` | > 0, maks 2 desimal |
| `berat_residu_kg` | ≥ 0, maks 2 desimal |
| `nominal` | > 0, 2 desimal |
| `metode` | `tunai`, `bank`, `e-wallet` |
| `periode` | `YYYY-MM`; tidak lebih dari 1 bulan ke depan |
| `bulan` | `YYYY-MM` |
| `items` | 1–50 baris; tidak duplikat jenis (setoran digabung service) |
| `tanggal` | Format valid; tidak lebih dari 7 hari ke depan |
| `page` | ≥ 1 |
| `limit` | 1–100 |

## 14. Keamanan form

- Semua POST memerlukan sesi (kecuali `/login`, `/register`, `/cron/*`).
- Cookie `SameSite=Lax` tidak dikirim pada POST lintas situs.
- Middleware `Security` memeriksa `Origin`/`Referer` untuk POST; jika ada dan host tidak cocok dengan `BASE_URL` → `403`.
- Tidak ada CORS.
- Form tidak memuat token CSRF terpisah pada MVP; bila nanti ada klien lintas origin, tambahkan double-submit token.
- `http.MaxBytesReader` membatasi body form (1 MB).

## 15. Pemetaan dari REST API dokumen asli

| Dokumen asli | Route baru |
| --- | --- |
| `POST /api/transaksi/setoran` | `POST /admin/setoran` |
| `POST /api/transaksi/pemilahan` | `POST /admin/pemilahan` |
| `POST /api/transaksi/penjualan` | `POST /admin/penjualan` |
| `GET /api/nasabah` | `GET /admin/nasabah` |
| `POST /api/nasabah` | `POST /admin/nasabah` |
| `PUT /api/nasabah/:id` | `POST /admin/nasabah/{id}/edit` |
| `POST /api/nasabah/:id/tarik` | `POST /admin/nasabah/{id}/tarik` |
| `GET /api/nasabah/:id/mutasi` | `GET /admin/nasabah/{id}/tabungan` |
| `GET /api/laporan/stok` | `GET /admin/stok` |
| `GET /api/laporan/keuangan` | `GET /admin/laporan` |
| `POST /api/cron/iuran-bulanan` | `POST /cron/iuran-bulanan` |
| `index.html` (dashboard admin) | `GET /admin` |
| `nasabah.html` | `GET /admin/nasabah` |
| `setoran.html` | `GET /admin/setoran` |
| `pemilahan.html` | `GET /admin/pemilahan` |
| `penjualan.html` | `GET /admin/penjualan` |

> Keputusan: SSR + route path, bukan REST/JSON. Lihat [DECISIONS.md](./DECISIONS.md) ADR-002.
