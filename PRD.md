# PRD — Berseri: Sistem Bank Sampah

**Versi:** 2.0 (server-side rendering)
**Status:** Disetujui untuk implementasi MVP
**Pemilik produk:** Kelompok 8 — Teknik Informatika UNNES
**Sumber:** `Rancangan Berseri.md`, mockup Figma *Bank Sampah V1*
**Terakhir diperbarui:** 11 November 2026

---

## 1. Ringkasan produk

Berseri adalah aplikasi web pengganti buku tabungan kertas Bank Sampah RW. Aplikasi mencatat setoran sampah nasabah, saldo dan tunggakan, stok gudang, proses pemilahan plastik campur, penjualan ke pengepul, serta laporan keuntungan per jenis sampah.

Satu aplikasi melayani dua peran:

- **Nasabah** — melihat saldo, buku tabungan, harga sampah, dan melakukan penarikan.
- **Pengurus/petugas (admin)** — mengelola data master, mencatat seluruh transaksi, dan membaca laporan.

Aplikasi dirender di server dengan Go `html/template` (SSR) mengikuti proyek rujukan `go-produk`; tidak ada SPA atau REST API publik. Lihat [ARCHITECTURE.md](./ARCHITECTURE.md) dan [REFERENCE.md](./REFERENCE.md).

## 2. Latar belakang & masalah

| Masalah | Dampak |
| --- | --- |
| Pencatatan setoran memakai buku kertas | Riwayat mudah hilang, sulit dicari, rawan salah hitung |
| Saldo dan tunggakan dihitung manual | Selisih saldo, nasabah kehilangan kepercayaan |
| Stok gudang tidak tercatat per jenis | Sulit tahu stok dan nilainya |
| Keuntungan penjualan tidak diketahui | Pengurus tidak bisa mengevaluasi jenis sampah yang menguntungkan |
| Berat menyusut saat pengeringan | Laba tidak bisa dihitung hanya dari selisih harga per kg |

## 3. Tujuan & metrik keberhasilan

| Tujuan | Metrik | Target |
| --- | --- | --- |
| Digitalisasi transaksi | Persentase setoran tercatat di sistem | 100% pada akhir semester |
| Akurasi saldo | `SUM(mutasi.nominal) = nasabah.saldo` | 0 selisih |
| Akurasi stok | Selisih stok sistem vs opname fisik | ≤ 2% per bulan |
| Kecepatan operasional | Waktu mencatat satu setoran | ≤ 60 detik |
| Transparansi laba | Laporan laba per jenis tersedia | ≤ 1 menit setelah penjualan disimpan |
| Kemudahan nasabah | Nasabah dapat melihat saldo & mutasi mandiri | 100% nasabah aktif |

## 4. Persona & aktor

### 4.1 Bu Sri — Pengurus RW (admin)
- Usia 50+, terbiasa Excel sederhana, tidak nyaman dengan istilah teknis.
- Tugas: menimbang, mencatat setoran, memilah, menjual, memeriksa laporan.
- Kebutuhan: form besar dan jelas, ringkasan otomatis, tombol simpan sulit salah tekan, bisa mencetak laporan.

### 4.2 Budi — Nasabah
- Usia 35, mengakses lewat ponsel.
- Tugas: menyetor sampah, mengecek saldo, menarik tabungan.
- Kebutuhan: saldo terlihat langsung, riwayat jelas, penarikan mudah, tidak perlu memahami istilah akuntansi.

### 4.3 Petugas gudang
- Menimbang ulang saat penjualan, mencatat hasil pemilahan.
- Kebutuhan: stok tersedia terlihat saat input, validasi berat berlebih.

### 4.4 Pengepul
- Pihak luar; **tidak memakai aplikasi**. Namanya dicatat pada faktur penjualan.

## 5. Ruang lingkup

### 5.1 Termasuk MVP

- Autentikasi dan otorisasi dua peran (admin, nasabah).
- Registrasi mandiri nasabah + penerbitan nomor rekening otomatis.
- CRUD nasabah, jenis sampah, harga beli/jual, status aktif.
- Pencatatan setoran (terpilah & campur) dengan snapshot harga.
- Pemotongan tunggakan otomatis dari setoran.
- Penarikan saldo dengan batas minimum sisa Rp10.000.
- Autodebet iuran Rp15.000 per tanggal 1, idempoten, dapat dipicu manual oleh admin.
- Pemilahan sampah campur menjadi jenis turunan + residu.
- Penjualan ke pengepul dengan pengurangan stok dan perhitungan HPP/laba.
- Stok gudang beserta nilai stok.
- Buku tabungan/mutasi per nasabah.
- Dashboard nasabah dan dashboard admin.
- Laporan stok dan laporan keuangan per jenis (bisa dicetak).
- Pengaturan nominal iuran, saldo minimum, minimum setoran.

### 5.2 Tidak termasuk MVP (backlog)

| Fitur | Alasan |
| --- | --- |
| Integrasi e-wallet/bank nyata | Butuh kerja sama penyedia pembayaran |
| Poin/reward nasabah | Belum ada aturan bisnis di dokumen sumber; mockup hanya placeholder |
| Notifikasi WhatsApp/email | Infrastruktur tambahan |
| Multi-RW / multi-gudang | Di luar skenario satu RW |
| Barcode/QR penimbangan | Perangkat tambahan |
| Aplikasi mobile native | Web responsif sudah cukup |
| Pembatalan/koreksi transaksi | Dibutuhkan, tetapi masuk fase 2 (lihat risiko R-04) |
| Reset password (admin/nasabah) | Dijadwalkan 1.1; pada MVP reset manual oleh pengembang |
| REST API publik | Aplikasi SSR; `/api/v1` ditambahkan hanya bila ada klien mobile |

## 6. Alur utama

### 6.1 Nasabah
1. Daftar dengan email + kata sandi → sistem menerbitkan nomor rekening.
2. Login → dashboard: nomor rekening, saldo, total sampah disetor, grafik kontribusi, aktivitas terakhir.
3. Menyetor sampah di gudang; petugas mencatat; saldo bertambah.
4. Membuka Buku Tabungan → melihat mutasi → melakukan penarikan.
5. Melihat katalog harga dan syarat setoran/penarikan.

### 6.2 Admin
1. Login → dashboard: keuntungan bulan ini, stok, nilai stok, total saldo, total tunggakan, grafik setoran 7 hari, riwayat setoran terbaru.
2. Mengelola nasabah dan jenis/harga sampah.
3. Mencatat setoran: pilih nasabah, tambah baris jenis + berat, lihat ringkasan potongan tunggakan, simpan.
4. Memilah plastik campur: masukkan berat diproses, hasil per jenis, residu; sistem memvalidasi total.
5. Menjual ke pengepul: pilih jenis, berat jual (boleh menyusut), harga jual; sistem menghitung laba.
6. Memeriksa stok gudang dan laporan keuangan; mencetak.

## 7. Kebutuhan fungsional

Format acceptance: **Given** kondisi, **When** aksi, **Then** hasil.

### 7.1 Autentikasi & akun

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-AUTH-01 | Registrasi mandiri nasabah dengan email + kata sandi | Given email belum terdaftar, When register valid, Then akun + profil nasabah dibuat, nomor rekening `NSB-xxxx` diterbitkan, dan user dapat login |
| FR-AUTH-02 | Login untuk admin (username) dan nasabah (email) | Given kredensial benar dan akun aktif, When login, Then cookie sesi HttpOnly terbentuk dan pengguna diarahkan ke beranda sesuai role |
| FR-AUTH-03 | Logout | When logout, Then cookie dihapus dan sesi tidak dapat dipakai lagi |
| FR-AUTH-04 | Proteksi halaman berbasis role | Given nasabah login, When membuka `/admin/*`, Then 403/redirect dan data admin tidak dirender |
| FR-AUTH-05 | Nasabah hanya boleh mengakses data miliknya | Given nasabah A, When meminta mutasi nasabah B, Then 403 |
| FR-AUTH-06 | Admin dapat mereset kata sandi nasabah | When admin mengirim kata sandi sementara, Then nasabah dapat login dengan kata sandi itu dan sesi lama tidak valid |

### 7.2 Data nasabah

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-NAS-01 | Admin menambah nasabah | Given data valid dan nomor rekening belum dipakai, When simpan, Then nasabah tersimpan dengan saldo & tunggakan 0 |
| FR-NAS-02 | Daftar & pencarian nasabah | When mencari nama/nomor rekening, Then hasil terfilter, dengan pagination |
| FR-NAS-03 | Ubah profil nasabah | When admin/nasabah mengubah nama, alamat, telepon, Then perubahan tersimpan; saldo & tunggakan tidak dapat diubah manual |
| FR-NAS-04 | Nonaktifkan nasabah | When status nonaktif, Then nasabah tidak bisa login/transaksi dan tidak ikut autodebet iuran |
| FR-NAS-05 | Hapus nasabah | Given nasabah belum punya transaksi, When hapus, Then data diarsipkan (soft delete); jika sudah punya transaksi, Then ditolak dengan pesan konflik dan gunakan nonaktifkan |

### 7.3 Jenis sampah & harga

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-SMP-01 | CRUD jenis sampah | Kode unik, nama, kategori `terpilah`/`campur`, harga beli, harga jual |
| FR-SMP-02 | Ubah harga kapan saja | When harga diubah, Then transaksi lama tetap memakai harga snapshot |
| FR-SMP-03 | Stok tidak dapat diubah manual | Stok hanya berubah dari setoran, pemilahan, penjualan |
| FR-SMP-04 | Hapus jenis | Given belum dipakai transaksi, When hapus, Then diarsipkan (soft delete); jika sudah dipakai, Then ditolak dengan pesan konflik dan hanya boleh dinonaktifkan |
| FR-SMP-05 | Katalog harga untuk nasabah | When nasabah membuka layanan, Then harga aktif tampil |

### 7.4 Setoran

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-SET-01 | Catat setoran multi-item | Given minimal 1 item dengan berat > 0, When simpan, Then setoran + detail tersimpan, stok bertambah |
| FR-SET-02 | Hitung nilai otomatis | `subtotal = berat × harga_beli_saat_itu`, `total = Σ subtotal` |
| FR-SET-03 | Snapshot harga | Harga pada detail tidak berubah saat harga master diubah |
| FR-SET-04 | Potong tunggakan | `potongan = min(total, tunggakan)`, `saldo_masuk = total − potongan` |
| FR-SET-05 | Catat mutasi | Dua baris bila ada tunggakan: `setoran (+total)` dan `bayar_tunggakan (−potongan)` |
| FR-SET-06 | Nomor setoran otomatis | Format `STR-YYYYMMDD-NNNN`, unik |
| FR-SET-07 | Simulasi sebelum simpan | UI menampilkan total, potongan, saldo masuk, saldo sebelum/sesudah, sisa tunggakan |
| FR-SET-08 | Validasi nasabah aktif | Nasabah nonaktif tidak dapat menerima setoran |

### 7.5 Saldo, penarikan, iuran

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-SAL-01 | Tarik saldo (nasabah & admin) | Given `saldo − nominal ≥ 10.000` dan nominal > 0, When tarik, Then saldo berkurang dan mutasi `tarik` tercatat |
| FR-SAL-02 | Tolak penarikan melanggar batas | Given sisa < 10.000, When tarik, Then 422 dengan pesan jelas |
| FR-SAL-03 | Autodebet iuran | Setiap periode, `potong = min(saldo, 15.000)`; `tunggakan += 15.000 − potong` |
| FR-SAL-04 | Idempotensi iuran | When proses periode yang sama dijalankan dua kali, Then tidak ada potongan ganda |
| FR-SAL-05 | Mutasi kronologis | Setiap mutasi menyimpan nominal bertanda, saldo akhir, tunggakan akhir, tipe, referensi |
| FR-SAL-06 | Rekonsiliasi | `SUM(nominal) = saldo` untuk setiap nasabah |

### 7.6 Pemilahan

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-PML-01 | Catat pemilahan | Input jenis campur, berat diproses, hasil per jenis, residu |
| FR-PML-02 | Validasi stok campur | `berat_diproses ≤ stok_campur`; jika tidak, 422 dan form dipertahankan |
| FR-PML-03 | Validasi total berat | `Σ hasil + residu ≤ berat_diproses`; selisih = susut yang diizinkan |
| FR-PML-04 | Update stok | Stok campur berkurang; stok hasil bertambah; residu tidak masuk stok |
| FR-PML-05 | Alokasi biaya | Biaya campur dialokasikan ke hasil proporsional berat; residu tidak mendapat stok |
| FR-PML-06 | Larangan hasil = input | Jenis hasil tidak boleh sama dengan jenis campur yang diproses |

### 7.7 Penjualan

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-JUAL-01 | Catat faktur penjualan | Nama pengepul, tanggal, minimal 1 item |
| FR-JUAL-02 | Snapshot harga jual | Harga jual per kg disimpan di detail |
| FR-JUAL-03 | Validasi stok | `berat_jual ≤ stok`; jika tidak, 422 dan form dipertahankan |
| FR-JUAL-04 | Hitung HPP & laba | `HPP = avg_cost × berat`, `laba = subtotal − HPP`; disimpan per detail |
| FR-JUAL-05 | Update stok & nilai stok | Stok dan nilai stok berkurang sebesar berat dan HPP |
| FR-JUAL-06 | Nomor faktur otomatis | Format `INV-YYYYMMDD-NNNN`, unik |
| FR-JUAL-07 | Ringkasan | Halaman detail memuat total pendapatan, total HPP, total laba, margin |

### 7.8 Stok & laporan

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-STOK-01 | Daftar stok per jenis | Menampilkan kode, nama, kategori, stok kg, harga beli rata-rata, nilai stok |
| FR-STOK-02 | Filter & pencarian stok | Filter kategori dan pencarian nama/kode |
| FR-STOK-03 | Cetak stok | Halaman cetak A4 berisi header, tanggal, tabel, total |
| FR-LAP-01 | Dashboard admin | Keuntungan bulan ini + margin, total stok, nilai stok, total saldo, total tunggakan, grafik setoran 7 hari, stok per jenis, setoran terbaru |
| FR-LAP-02 | Laporan keuangan per jenis | Periode filter; kolom berat jual, pendapatan, HPP, laba, margin |
| FR-LAP-03 | Buku tabungan nasabah | Mutasi dengan filter bulan/tipe, saldo berjalan |
| FR-LAP-04 | Kontribusi nasabah | Total kg per bulan (12 bulan terakhir) |
| FR-LAP-05 | Cetak laporan keuangan | A4, header, periode, total, margin |

### 7.9 Pengaturan

| ID | Kebutuhan | Acceptance criteria |
| --- | --- | --- |
| FR-PNG-01 | Ubah nominal iuran | Admin mengubah `iuran_nominal`; berlaku untuk periode berikutnya |
| FR-PNG-02 | Ubah saldo minimum & minimum setoran | Berlaku pada validasi berikutnya |

## 8. Aturan bisnis

| ID | Aturan |
| --- | --- |
| BR-01 | Harga beli dan harga jual dikunci pada detail transaksi saat transaksi dibuat. |
| BR-02 | `nilai_setoran = Σ(berat_kg × harga_beli_saat_transaksi)`. |
| BR-03 | `potongan_tunggakan = min(total_nilai, tunggakan)`. |
| BR-04 | `saldo_masuk = total_nilai − potongan_tunggakan`; `saldo += saldo_masuk`; `tunggakan −= potongan`. |
| BR-05 | Penarikan valid hanya jika `nominal > 0` dan `saldo − nominal ≥ 10.000`. |
| BR-06 | Iuran bulanan Rp15.000: `potong = min(saldo, 15.000)`; `saldo −= potong`; `tunggakan += 15.000 − potong`. |
| BR-07 | Iuran idempoten per `(nasabah, periode)`; periode format `YYYY-MM`. |
| BR-08 | Pemilahan: `berat_diproses ≤ stok_campur` dan `Σ hasil + residu ≤ berat_diproses`. Residu tidak menambah stok. |
| BR-09 | Biaya bahan campur dialokasikan ke hasil proporsional berat hasil; residu tidak menerima alokasi stok. |
| BR-10 | Penjualan: `berat_jual ≤ stok`; `HPP = (nilai_stok / stok_kg) × berat_jual`; `laba = subtotal − HPP`. |
| BR-11 | Master (nasabah/jenis) hanya boleh dihapus jika belum dirujuk transaksi; hapus = soft delete (`deleted_at`). |
| BR-12 | Semua perubahan saldo/stok terjadi dalam satu transaksi DB; gagal sebagian harus rollback. |
| BR-13 | `mutasi_saldo.nominal` bertanda: positif = masuk, negatif = keluar. `SUM(nominal) = saldo`. |
| BR-14 | Nomor rekening (`no_induk`) unik berformat `NSB-0001`, diterbitkan sistem, tidak dapat diubah pengguna. |
| BR-15 | Waktu disimpan UTC; ditampilkan Asia/Jakarta. Nomor dokumen memakai tanggal WIB. |
| BR-16 | Nasabah nonaktif tidak dapat login, menerima setoran, atau ikut iuran. |
| BR-17 | Transaksi yang sudah tersimpan tidak dapat diubah/dihapus pada MVP. |
| BR-18 | Stok dan nilai stok tidak boleh negatif; pembulatan 2 desimal. |

## 9. Kebutuhan non-fungsional

| ID | Aspek | Kebutuhan |
| --- | --- | --- |
| NFR-01 | Platform | Web, berjalan di Chrome/Edge/Firefox/Safari versi 2 terakhir |
| NFR-02 | Kapasitas | 200 nasabah, ±50 transaksi/hari, 10 pengguna bersamaan |
| NFR-03 | Performa | p95 halaman ≤ 500 ms pada data satu tahun |
| NFR-04 | Ketersediaan | ≥ 99% pada jam operasional (06.00–18.00 WIB) |
| NFR-05 | Konsistensi | Semua mutasi saldo/stok atomik; tidak ada partial write |
| NFR-06 | Keamanan | Kata sandi bcrypt; cookie HttpOnly; otorisasi per peran dan kepemilikan |
| NFR-07 | Auditabilitas | Mutasi dan detail transaksi tidak dapat dihapus; menyimpan snapshot harga |
| NFR-08 | Usability | Form utama selesai ≤ 60 detik; pesan error berbahasa Indonesia |
| NFR-09 | Aksesibilitas | Kontras WCAG AA, navigasi keyboard, label form, fokus terlihat |
| NFR-10 | Responsif | Nyaman dipakai di layar 360px–1440px |
| NFR-11 | Maintainability | Pemisahan handler/service/repository; unit test aturan bisnis |
| NFR-12 | Portabilitas | Satu binary Go + MySQL; konfigurasi via environment variable |
| NFR-13 | Rendering | Server-side rendering `html/template`; JS hanya enhancement; halaman tetap berfungsi tanpa JS |

## 10. Data & integrasi

- Sumber data: input petugas dan registrasi nasabah.
- Tidak ada integrasi pihak ketiga pada MVP.
- Data pribadi: nama, alamat, telepon, email. Hanya admin dan pemilik akun yang boleh melihat.
- Retensi: data transaksi disimpan minimal 5 tahun; backup harian 14 hari.

## 11. Asumsi & dependensi

- Satu RW, satu gudang, satu unit bank sampah.
- Mata uang IDR; satuan berat kg; pembulatan 2 desimal.
- Harga pengepul diinput manual oleh petugas (tidak ada integrasi pengepul).
- Penarikan dicatat sebagai transaksi keluar; pencairan uang dilakukan di luar sistem.
- Server memiliki MySQL 8.0 dan dapat diakses dari browser nasabah.
- Rendering mengikuti proyek rujukan `go-produk`: `html/template`, `cmd/web`, `internal/*`, `templates/`, `db/schema.sql`.
- Chart.js disajikan dari `static/vendor/` (tanpa CDN).

## 12. Risiko

| ID | Risiko | Dampak | Mitigasi |
| --- | --- | --- | --- |
| R-01 | Berat menyusut saat penyimpanan | Laba salah | HPP berbasis nilai stok (WAC), bukan selisih harga; opname berkala |
| R-02 | Harga berubah di tengah transaksi | Nilai tidak konsisten | Snapshot harga di detail |
| R-03 | Iuran terpotong dua kali | Kerugian nasabah | Unique key `(nasabah, periode, tipe)` |
| R-04 | Salah input transaksi | Saldo/stok salah | Belum ada void di MVP; fase 2 wajib menambah pembatalan dengan jurnal balik |
| R-05 | Stok sistem ≠ fisik | Laporan menyesatkan | Opname + halaman penyesuaian stok (fase 2) |
| R-06 | Kata sandi lemah | Akun disalahgunakan | Minimal 8 karakter, bcrypt, rate limit login |
| R-07 | Cron tidak berjalan | Iuran tidak terpotong | Tombol manual admin + monitoring log |

## 13. Rencana rilis

| Rilis | Isi | Kriteria keluar |
| --- | --- | --- |
| MVP 1.0 | Seluruh FR pada §7 kecuali FR-AUTH-06 (reset kata sandi oleh admin) | Semua tes bisnis lulus, E2E manual lulus, tidak ada temuan keamanan kritis |
| 1.1 | Reset kata sandi (admin/nasabah), ekspor CSV, halaman pengaturan lanjutan | — |
| 2.0 | Pembatalan transaksi, opname stok, poin/reward, notifikasi | — |

## 14. Definisi "selesai" untuk sebuah fitur

- Perilaku sesuai acceptance criteria.
- Unit test aturan bisnis lulus.
- Route & kontrak form terdokumentasi di `API.md`.
- UI memiliki state kosong/error; form mempertahankan nilai lama saat gagal.
- Tidak ada data sensitif di log.
- Dokumentasi diperbarui bila perilaku berubah.

## 15. Glosarium

| Istilah | Arti |
| --- | --- |
| Nasabah | Anggota bank sampah yang menyetor sampah |
| Setoran | Transaksi penyerahan sampah oleh nasabah |
| Tunggakan | Iuran yang belum terbayar karena saldo tidak cukup |
| Mutasi | Satu baris perubahan saldo (buku tabungan digital) |
| Pemilahan | Proses memisahkan plastik campur menjadi jenis turunan + residu |
| Residu | Bagian sampah yang tidak dapat dijual |
| HPP | Harga pokok penjualan; nilai perolehan sampah yang dijual |
| WAC | Weighted Average Cost, metode rata-rata tertimbang untuk HPP |
| Snapshot harga | Harga yang disimpan pada detail transaksi dan tidak berubah |
