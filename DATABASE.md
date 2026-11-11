# DATABASE — Berseri

**DBMS:** MySQL 8.0 (InnoDB, utf8mb4, `utf8mb4_0900_ai_ci`)
**Status:** Disetujui
**Terkait:** [ARCHITECTURE.md](./ARCHITECTURE.md), [API.md](./API.md)

---

## 1. Prinsip skema

1. **12 tabel**: 9 tabel inti dari dokumen rancangan + `users`, `pengaturan`, `counters`.
2. Semua tabel transaksi memakai InnoDB agar bisa ikut satu transaksi.
3. Uang `DECIMAL(12,2)`; berat `DECIMAL(10,2)`; nilai stok `DECIMAL(14,2)`.
4. Tidak ada `FLOAT`/`DOUBLE` untuk uang atau berat.
5. Snapshot harga disimpan di detail transaksi.
6. `mutasi_saldo` adalah ledger append-only; `nominal` bertanda.
7. Master data memakai **soft delete** (`deleted_at`); transaksi tidak dihapus. Query default menambahkan `deleted_at IS NULL`.
8. Waktu disimpan UTC (`DATETIME`), ditampilkan WIB oleh aplikasi.

## 2. ERD

```mermaid
erDiagram
    NASABAH {
        int id PK
        varchar no_induk UK
        varchar nama
        text alamat
        varchar no_telp
        decimal saldo
        decimal tunggakan
        bool is_active
        datetime deleted_at
    }
    USERS {
        int id PK
        varchar email UK
        varchar username UK
        varchar password_hash
        enum role
        int nasabah_id FK
        int session_version
        bool is_active
    }
    JENIS_SAMPAH {
        int id PK
        varchar kode UK
        varchar nama
        enum kategori
        decimal harga_beli
        decimal harga_jual
        decimal stok_kg
        decimal nilai_stok
        bool is_active
        datetime deleted_at
    }
    SETORAN {
        int id PK
        int nasabah_id FK
        varchar no_setoran UK
        decimal total_nilai
        decimal potongan_tunggakan
        decimal saldo_masuk
        datetime tanggal
    }
    SETORAN_DETAIL {
        int id PK
        int setoran_id FK
        int jenis_sampah_id FK
        decimal berat_kg
        decimal harga_per_kg
        decimal subtotal
    }
    PEMILAHAN {
        int id PK
        int jenis_sampah_campur_id FK
        decimal berat_campur_kg
        decimal berat_residu_kg
        decimal nilai_campur
        datetime tanggal
    }
    PEMILAHAN_DETAIL {
        int id PK
        int pemilahan_id FK
        int jenis_sampah_id FK
        decimal berat_kg
        decimal nilai_alokasi
    }
    PENJUALAN_PENGEPUL {
        int id PK
        varchar no_faktur UK
        varchar pengepul
        decimal total_nilai
        decimal total_hpp
        decimal total_laba
        datetime tanggal
    }
    PENJUALAN_DETAIL {
        int id PK
        int penjualan_id FK
        int jenis_sampah_id FK
        decimal berat_kg
        decimal harga_jual_kg
        decimal subtotal
        decimal harga_beli_rata2
        decimal hpp
        decimal laba
    }
    MUTASI_SALDO {
        int id PK
        int nasabah_id FK
        enum tipe
        decimal nominal
        decimal saldo_akhir
        decimal tunggakan_akhir
        char periode
    }
    PENGATURAN {
        varchar nama PK
        varchar nilai
    }
    COUNTERS {
        varchar name PK
        bigint value
    }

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

## 3. DDL lengkap (`db/schema.sql`)

```sql
-- Berseri — skema awal
SET NAMES utf8mb4;
SET time_zone = '+00:00';

-- ------------------------------------------------------------
-- 1. Nasabah
-- ------------------------------------------------------------
CREATE TABLE nasabah (
    id            INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    no_induk      VARCHAR(20)  NOT NULL,
    nama          VARCHAR(100) NOT NULL,
    alamat        TEXT NULL,
    no_telp       VARCHAR(20) NULL,
    saldo         DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    tunggakan     DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    is_active     TINYINT(1) NOT NULL DEFAULT 1,
    deleted_at    DATETIME NULL,
    created_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_nasabah_no_induk (no_induk),
    KEY idx_nasabah_nama (nama),
    KEY idx_nasabah_active (is_active),
    KEY idx_nasabah_deleted (deleted_at),
    CONSTRAINT chk_nasabah_saldo     CHECK (saldo >= 0),
    CONSTRAINT chk_nasabah_tunggakan CHECK (tunggakan >= 0)
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 2. Users (kredensial & peran)
-- ------------------------------------------------------------
CREATE TABLE users (
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    email           VARCHAR(120) NULL,
    username        VARCHAR(50)  NULL,
    password_hash   VARCHAR(255) NOT NULL,
    role            ENUM('admin','nasabah') NOT NULL,
    nasabah_id      INT UNSIGNED NULL,
    session_version INT UNSIGNED NOT NULL DEFAULT 0,
    is_active       TINYINT(1) NOT NULL DEFAULT 1,
    created_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_users_email    (email),
    UNIQUE KEY uq_users_username (username),
    UNIQUE KEY uq_users_nasabah  (nasabah_id),
    KEY idx_users_role (role),
    CONSTRAINT fk_users_nasabah FOREIGN KEY (nasabah_id)
        REFERENCES nasabah(id) ON DELETE CASCADE,
    CONSTRAINT chk_users_identity CHECK (
        (role = 'nasabah' AND nasabah_id IS NOT NULL AND email IS NOT NULL)
        OR
        (role = 'admin' AND nasabah_id IS NULL AND username IS NOT NULL)
    )
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 3. Jenis sampah
-- ------------------------------------------------------------
CREATE TABLE jenis_sampah (
    id          INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    kode        VARCHAR(20) NOT NULL,
    nama        VARCHAR(50) NOT NULL,
    kategori    ENUM('terpilah','campur') NOT NULL,
    harga_beli  DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    harga_jual  DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    stok_kg     DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    nilai_stok  DECIMAL(14,2) NOT NULL DEFAULT 0.00,
    is_active   TINYINT(1) NOT NULL DEFAULT 1,
    deleted_at  DATETIME NULL,
    created_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uq_jenis_kode (kode),
    KEY idx_jenis_kategori (kategori),
    KEY idx_jenis_active (is_active),
    KEY idx_jenis_deleted (deleted_at),
    CONSTRAINT chk_jenis_harga_beli CHECK (harga_beli >= 0),
    CONSTRAINT chk_jenis_harga_jual CHECK (harga_jual >= 0),
    CONSTRAINT chk_jenis_stok       CHECK (stok_kg >= 0),
    CONSTRAINT chk_jenis_nilai      CHECK (nilai_stok >= 0)
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 4. Setoran
-- ------------------------------------------------------------
CREATE TABLE setoran (
    id                  INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nasabah_id          INT UNSIGNED NOT NULL,
    no_setoran          VARCHAR(30) NOT NULL,
    total_nilai         DECIMAL(12,2) NOT NULL,
    potongan_tunggakan  DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    saldo_masuk         DECIMAL(12,2) NOT NULL,
    catatan             VARCHAR(255) NULL,
    tanggal             DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by          INT UNSIGNED NULL,
    UNIQUE KEY uq_setoran_no (no_setoran),
    KEY idx_setoran_nasabah_tanggal (nasabah_id, tanggal),
    KEY idx_setoran_tanggal (tanggal),
    CONSTRAINT fk_setoran_nasabah FOREIGN KEY (nasabah_id)
        REFERENCES nasabah(id),
    CONSTRAINT fk_setoran_user FOREIGN KEY (created_by)
        REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_setoran_total     CHECK (total_nilai >= 0),
    CONSTRAINT chk_setoran_potongan  CHECK (potongan_tunggakan >= 0
                                            AND potongan_tunggakan <= total_nilai),
    CONSTRAINT chk_setoran_masuk     CHECK (saldo_masuk >= 0)
) ENGINE=InnoDB;

CREATE TABLE setoran_detail (
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    setoran_id      INT UNSIGNED NOT NULL,
    jenis_sampah_id INT UNSIGNED NOT NULL,
    berat_kg        DECIMAL(10,2) NOT NULL,
    harga_per_kg    DECIMAL(10,2) NOT NULL,
    subtotal        DECIMAL(12,2) NOT NULL,
    UNIQUE KEY uq_setoran_detail (setoran_id, jenis_sampah_id),
    KEY idx_setoran_detail_jenis (jenis_sampah_id),
    CONSTRAINT fk_setoran_detail_setoran FOREIGN KEY (setoran_id)
        REFERENCES setoran(id) ON DELETE CASCADE,
    CONSTRAINT fk_setoran_detail_jenis FOREIGN KEY (jenis_sampah_id)
        REFERENCES jenis_sampah(id),
    CONSTRAINT chk_setoran_detail_berat    CHECK (berat_kg > 0),
    CONSTRAINT chk_setoran_detail_harga    CHECK (harga_per_kg >= 0),
    CONSTRAINT chk_setoran_detail_subtotal CHECK (subtotal >= 0)
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 5. Pemilahan
-- ------------------------------------------------------------
CREATE TABLE pemilahan (
    id                     INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    jenis_sampah_campur_id INT UNSIGNED NOT NULL,
    berat_campur_kg        DECIMAL(10,2) NOT NULL,
    berat_residu_kg        DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    nilai_campur           DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    keterangan             VARCHAR(255) NULL,
    tanggal                DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by             INT UNSIGNED NULL,
    KEY idx_pemilahan_tanggal (tanggal),
    KEY idx_pemilahan_campur (jenis_sampah_campur_id),
    CONSTRAINT fk_pemilahan_campur FOREIGN KEY (jenis_sampah_campur_id)
        REFERENCES jenis_sampah(id),
    CONSTRAINT fk_pemilahan_user FOREIGN KEY (created_by)
        REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_pemilahan_berat  CHECK (berat_campur_kg > 0),
    CONSTRAINT chk_pemilahan_residu CHECK (berat_residu_kg >= 0
                                           AND berat_residu_kg <= berat_campur_kg),
    CONSTRAINT chk_pemilahan_nilai  CHECK (nilai_campur >= 0)
) ENGINE=InnoDB;

CREATE TABLE pemilahan_detail (
    id              INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    pemilahan_id    INT UNSIGNED NOT NULL,
    jenis_sampah_id INT UNSIGNED NOT NULL,
    berat_kg        DECIMAL(10,2) NOT NULL,
    nilai_alokasi   DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    UNIQUE KEY uq_pemilahan_detail (pemilahan_id, jenis_sampah_id),
    KEY idx_pemilahan_detail_jenis (jenis_sampah_id),
    CONSTRAINT fk_pemilahan_detail_pemilahan FOREIGN KEY (pemilahan_id)
        REFERENCES pemilahan(id) ON DELETE CASCADE,
    CONSTRAINT fk_pemilahan_detail_jenis FOREIGN KEY (jenis_sampah_id)
        REFERENCES jenis_sampah(id),
    CONSTRAINT chk_pemilahan_detail_berat CHECK (berat_kg > 0),
    CONSTRAINT chk_pemilahan_detail_nilai CHECK (nilai_alokasi >= 0)
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 6. Penjualan ke pengepul
-- ------------------------------------------------------------
CREATE TABLE penjualan_pengepul (
    id           INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    no_faktur    VARCHAR(30) NOT NULL,
    pengepul     VARCHAR(100) NOT NULL,
    total_nilai  DECIMAL(12,2) NOT NULL,
    total_hpp    DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    total_laba   DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    tanggal      DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_by   INT UNSIGNED NULL,
    UNIQUE KEY uq_penjualan_no (no_faktur),
    KEY idx_penjualan_tanggal (tanggal),
    CONSTRAINT fk_penjualan_user FOREIGN KEY (created_by)
        REFERENCES users(id) ON DELETE SET NULL,
    CONSTRAINT chk_penjualan_total CHECK (total_nilai >= 0),
    CONSTRAINT chk_penjualan_hpp   CHECK (total_hpp >= 0)
) ENGINE=InnoDB;

CREATE TABLE penjualan_detail (
    id                INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    penjualan_id      INT UNSIGNED NOT NULL,
    jenis_sampah_id   INT UNSIGNED NOT NULL,
    berat_kg          DECIMAL(10,2) NOT NULL,
    harga_jual_kg     DECIMAL(10,2) NOT NULL,
    subtotal          DECIMAL(12,2) NOT NULL,
    harga_beli_rata2  DECIMAL(10,2) NOT NULL DEFAULT 0.00,
    hpp               DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    laba              DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    UNIQUE KEY uq_penjualan_detail (penjualan_id, jenis_sampah_id),
    KEY idx_penjualan_detail_jenis (jenis_sampah_id),
    CONSTRAINT fk_penjualan_detail_penjualan FOREIGN KEY (penjualan_id)
        REFERENCES penjualan_pengepul(id) ON DELETE CASCADE,
    CONSTRAINT fk_penjualan_detail_jenis FOREIGN KEY (jenis_sampah_id)
        REFERENCES jenis_sampah(id),
    CONSTRAINT chk_penjualan_detail_berat    CHECK (berat_kg > 0),
    CONSTRAINT chk_penjualan_detail_harga    CHECK (harga_jual_kg >= 0),
    CONSTRAINT chk_penjualan_detail_subtotal CHECK (subtotal >= 0),
    CONSTRAINT chk_penjualan_detail_hpp      CHECK (hpp >= 0)
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 7. Mutasi saldo (buku tabungan digital)
-- ------------------------------------------------------------
CREATE TABLE mutasi_saldo (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nasabah_id       INT UNSIGNED NOT NULL,
    tipe             ENUM('setoran','tarik','iuran_bulanan','bayar_tunggakan') NOT NULL,
    nominal          DECIMAL(12,2) NOT NULL,          -- bertanda: + masuk, - keluar
    saldo_akhir      DECIMAL(12,2) NOT NULL,
    tunggakan_akhir  DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    periode          CHAR(7) NULL,                    -- YYYY-MM, hanya untuk iuran
    metode           VARCHAR(20) NULL,                -- tunai|bank|e-wallet
    ref_type         VARCHAR(30) NULL,                -- setoran|penarikan|iuran
    ref_id           INT UNSIGNED NULL,
    keterangan       VARCHAR(255) NULL,
    created_at       DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    KEY idx_mutasi_nasabah_created (nasabah_id, created_at),
    KEY idx_mutasi_tipe (tipe),
    UNIQUE KEY uq_mutasi_iuran (nasabah_id, periode, tipe),
    CONSTRAINT fk_mutasi_nasabah FOREIGN KEY (nasabah_id)
        REFERENCES nasabah(id),
    CONSTRAINT chk_mutasi_saldo     CHECK (saldo_akhir >= 0),
    CONSTRAINT chk_mutasi_tunggakan CHECK (tunggakan_akhir >= 0),
    CONSTRAINT chk_mutasi_metode    CHECK (metode IS NULL OR metode IN ('tunai','bank','e-wallet'))
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 8. Pengaturan
-- ------------------------------------------------------------
CREATE TABLE pengaturan (
    nama        VARCHAR(50) PRIMARY KEY,
    nilai       VARCHAR(255) NOT NULL,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 9. Counters (nomor dokumen)
-- ------------------------------------------------------------
CREATE TABLE counters (
    name   VARCHAR(40) PRIMARY KEY,
    value  BIGINT UNSIGNED NOT NULL DEFAULT 0
) ENGINE=InnoDB;
```

## 4. Seed (`db/seed.sql`)

```sql
INSERT IGNORE INTO pengaturan (nama, nilai) VALUES
    ('iuran_nominal',      '15000'),
    ('min_saldo',          '10000'),
    ('min_setoran_kg',     '1'),
    ('nama_bank_sampah',   'Bank Sampah Berseri'),
    ('alamat_bank_sampah', 'Sekretariat RW — Semarang');

INSERT IGNORE INTO jenis_sampah (kode, nama, kategori, harga_beli, harga_jual) VALUES
    ('KRD', 'Kardus',          'terpilah', 1300.00, 1800.00),
    ('KRT', 'Kertas',          'terpilah', 1300.00, 1900.00),
    ('PET', 'Botol PET',       'terpilah', 3500.00, 4500.00),
    ('PP',  'Plastik PP',      'terpilah', 2500.00, 3500.00),
    ('BSI', 'Besi',            'terpilah', 2800.00, 3200.00),
    ('PLC', 'Plastik Campur',  'campur',   1000.00,    0.00);
```

Akun demo dibuat oleh `go run ./cmd/seed` karena hash bcrypt tidak praktis ditulis di SQL:

| Role | Identifier | Password | Profil |
| --- | --- | --- | --- |
| admin | `admin` | `admin123` | — |
| nasabah | `budi@example.com` | `nasabah123` | Budi Santoso, `NSB-0001` |

## 5. Nomor dokumen

### 5.1 Format

| Dokumen | Format | Contoh |
| --- | --- | --- |
| Nomor rekening | `NSB-` + 4 digit | `NSB-0001` |
| Setoran | `STR-YYYYMMDD-NNNN` | `STR-20261102-0001` |
| Faktur | `INV-YYYYMMDD-NNNN` | `INV-20261102-0001` |

Tanggal pada **nomor dokumen** memakai zona `APP_TZ` (default Asia/Jakarta). Timestamp transaksi (`tanggal`, `created_at`) tetap disimpan UTC.

### 5.2 Increment atomik

```sql
INSERT INTO counters (name, value) VALUES (?, LAST_INSERT_ID(1))
ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1);
SELECT LAST_INSERT_ID();
```

`LAST_INSERT_ID(expr)` membuat nilai dapat dibaca lewat `SELECT LAST_INSERT_ID()` pada koneksi yang sama. Panggil di dalam transaksi yang sama dengan insert dokumen.

Nama counter:

- `nasabah` → global
- `setoran:20261102` → per hari
- `faktur:20261102` → per hari

## 6. Invariant data

| Invariant | Cara cek |
| --- | --- |
| `SUM(mutasi.nominal) = nasabah.saldo` | Query rekonsiliasi §7.1 |
| `mutasi.tunggakan_akhir` terakhir = `nasabah.tunggakan` | Query §7.2 |
| `stok_kg >= 0` dan `nilai_stok >= 0` | CHECK + service |
| `setoran.potongan_tunggakan <= setoran.total_nilai` | CHECK |
| `SUM(setoran_detail.subtotal) = setoran.total_nilai` | Service (dalam transaksi) |
| `SUM(penjualan_detail.subtotal) = penjualan.total_nilai` | Service |
| `penjualan.total_laba = total_nilai − total_hpp` | Service |
| Tidak ada mutasi ganda iuran per periode | UNIQUE `uq_mutasi_iuran` |
| Master yang dihapus tidak muncul di daftar/aktif | Query default `deleted_at IS NULL` |

## 7. Query operasional

### 7.1 Rekonsiliasi saldo

```sql
SELECT n.id, n.no_induk, n.nama, n.saldo,
       COALESCE(SUM(m.nominal), 0) AS saldo_ledger,
       n.saldo - COALESCE(SUM(m.nominal), 0) AS selisih
FROM nasabah n
LEFT JOIN mutasi_saldo m ON m.nasabah_id = n.id
GROUP BY n.id, n.no_induk, n.nama, n.saldo
HAVING ABS(selisih) > 0.009;
```

Harus mengembalikan 0 baris.

### 7.2 Rekonsiliasi tunggakan

```sql
SELECT n.id, n.no_induk, n.tunggakan,
       (SELECT m.tunggakan_akhir
        FROM mutasi_saldo m
        WHERE m.nasabah_id = n.id
        ORDER BY m.created_at DESC, m.id DESC
        LIMIT 1) AS tunggakan_terakhir
FROM nasabah n
HAVING tunggakan_terakhir IS NOT NULL
   AND ABS(n.tunggakan - tunggakan_terakhir) > 0.009;
```

### 7.3 Stok dan nilai stok

```sql
SELECT id, kode, nama, kategori, stok_kg,
       CASE WHEN stok_kg > 0 THEN nilai_stok / stok_kg ELSE 0 END AS harga_rata2,
       nilai_stok
FROM jenis_sampah
WHERE is_active = 1
  AND deleted_at IS NULL
ORDER BY kategori, nama;
```

### 7.4 Buku tabungan

```sql
SELECT id, tipe, nominal, saldo_akhir, tunggakan_akhir,
       periode, metode, ref_type, ref_id, keterangan, created_at
FROM mutasi_saldo
WHERE nasabah_id = ?
ORDER BY created_at DESC, id DESC
LIMIT ? OFFSET ?;
```

### 7.5 Laba per jenis (periode)

```sql
SELECT js.id, js.kode, js.nama,
       SUM(pd.berat_kg)                          AS berat_jual,
       SUM(pd.subtotal)                          AS pendapatan,
       SUM(pd.hpp)                               AS hpp,
       SUM(pd.laba)                              AS laba,
       CASE WHEN SUM(pd.subtotal) > 0
            THEN SUM(pd.laba) / SUM(pd.subtotal) * 100
            ELSE 0 END                           AS margin
FROM penjualan_detail pd
JOIN penjualan_pengepul p ON p.id = pd.penjualan_id
JOIN jenis_sampah js      ON js.id = pd.jenis_sampah_id
WHERE p.tanggal >= ? AND p.tanggal < ?
GROUP BY js.id, js.kode, js.nama
ORDER BY laba DESC;
```

### 7.6 Dashboard admin

> Timestamp disimpan UTC. Pengelompokan harian/bulanan memakai WIB; contoh memakai offset `+07:00`. Service mengganti offset sesuai `APP_TZ` dan menghitung batas rentang dalam UTC.

```sql
-- Keuntungan bulan berjalan
SELECT COALESCE(SUM(total_nilai),0) AS pendapatan,
       COALESCE(SUM(total_hpp),0)   AS hpp,
       COALESCE(SUM(total_laba),0)  AS laba
FROM penjualan_pengepul
WHERE tanggal >= ? AND tanggal < ?;

-- Stok & nilai
SELECT COALESCE(SUM(stok_kg),0) AS total_stok,
       COALESCE(SUM(nilai_stok),0) AS total_nilai_stok
FROM jenis_sampah WHERE is_active = 1 AND deleted_at IS NULL;

-- Saldo & tunggakan
SELECT COALESCE(SUM(saldo),0) AS total_saldo,
       COALESCE(SUM(tunggakan),0) AS total_tunggakan
FROM nasabah WHERE is_active = 1 AND deleted_at IS NULL;

-- Setoran 7 hari (WIB)
SELECT DATE(CONVERT_TZ(s.tanggal, '+00:00', '+07:00')) AS hari,
       SUM(sd.berat_kg) AS berat
FROM setoran s
JOIN setoran_detail sd ON sd.setoran_id = s.id
WHERE s.tanggal >= ?
GROUP BY hari
ORDER BY hari;
```

### 7.7 Kontribusi nasabah per bulan

```sql
SELECT DATE_FORMAT(CONVERT_TZ(s.tanggal, '+00:00', '+07:00'), '%Y-%m') AS bulan,
       SUM(sd.berat_kg) AS berat
FROM setoran s
JOIN setoran_detail sd ON sd.setoran_id = s.id
WHERE s.nasabah_id = ?
  AND s.tanggal >= ?
GROUP BY bulan
ORDER BY bulan;
```

### 7.8 Kandidat iuran

```sql
SELECT id, saldo
FROM nasabah
WHERE is_active = 1
  AND deleted_at IS NULL
  AND NOT EXISTS (
      SELECT 1 FROM mutasi_saldo m
      WHERE m.nasabah_id = nasabah.id
        AND m.tipe = 'iuran_bulanan'
        AND m.periode = ?
  )
ORDER BY id
FOR UPDATE;
```

## 8. Strategi skema & migrasi

- Instalasi awal: `db/schema.sql`, lalu `db/seed.sql`.
- Perubahan setelah rilis: buat folder `db/migrations/` dan simpan file bernomor (`001_*.sql`, `002_*.sql`, dst.).
- Forward-only; **jangan edit file yang sudah dijalankan**.
- Terapkan manual (`mysql < file`) atau lewat `cmd/migrate` (fase 1.1).
- Setiap migrasi harus idempoten bila memungkinkan (`IF NOT EXISTS`, `INSERT IGNORE`).
- Perubahan destruktif (drop column) harus lewat migrasi terpisah + backup.
- Soft delete tidak mengubah skema; cukup isi `deleted_at`.

## 9. Catatan pemetaan ke dokumen asli

| Dokumen asli | Perubahan | Alasan |
| --- | --- | --- |
| 9 tabel | + `users`, `pengaturan`, `counters` | Auth, konfigurasi, nomor dokumen |
| `jenis_sampah` tanpa `nilai_stok` | + `nilai_stok` | HPP & laporan laba |
| `pemilahan` tanpa jenis campur | + `jenis_sampah_campur_id`, `nilai_campur` | Validasi stok & alokasi biaya |
| `pemilahan_detail` tanpa nilai | + `nilai_alokasi` | Audit biaya |
| `penjualan_*` tanpa HPP | + `total_hpp`, `total_laba`, `hpp`, `laba`, `harga_beli_rata2` | Laporan laba konsisten |
| `mutasi_saldo.tipe` 4 nilai | tetap 4, nominal bertanda | Ledger konsisten |
| `mutasi_saldo` tanpa snapshot | + `tunggakan_akhir`, `periode`, `metode`, `ref_*` | Audit & idempotensi |
| `nasabah.no_induk` | tetap, dipakai sebagai nomor rekening | Menyatukan istilah |
| Master data | + `deleted_at` | Soft delete; riwayat transaksi tetap utuh |
