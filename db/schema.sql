-- Berseri — skema awal
SET NAMES utf8mb4;
SET time_zone = '+00:00';

-- ------------------------------------------------------------
-- 1. Nasabah
-- ------------------------------------------------------------
CREATE TABLE IF NOT EXISTS nasabah (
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
CREATE TABLE IF NOT EXISTS users (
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
CREATE TABLE IF NOT EXISTS jenis_sampah (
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
CREATE TABLE IF NOT EXISTS setoran (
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

CREATE TABLE IF NOT EXISTS setoran_detail (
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
CREATE TABLE IF NOT EXISTS pemilahan (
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

CREATE TABLE IF NOT EXISTS pemilahan_detail (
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
CREATE TABLE IF NOT EXISTS penjualan_pengepul (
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

CREATE TABLE IF NOT EXISTS penjualan_detail (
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
CREATE TABLE IF NOT EXISTS mutasi_saldo (
    id               INT UNSIGNED AUTO_INCREMENT PRIMARY KEY,
    nasabah_id       INT UNSIGNED NOT NULL,
    tipe             ENUM('setoran','tarik','iuran_bulanan','bayar_tunggakan') NOT NULL,
    nominal          DECIMAL(12,2) NOT NULL,
    saldo_akhir      DECIMAL(12,2) NOT NULL,
    tunggakan_akhir  DECIMAL(12,2) NOT NULL DEFAULT 0.00,
    periode          CHAR(7) NULL,
    metode           VARCHAR(20) NULL,
    ref_type         VARCHAR(30) NULL,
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
CREATE TABLE IF NOT EXISTS pengaturan (
    nama        VARCHAR(50) PRIMARY KEY,
    nilai       VARCHAR(255) NOT NULL,
    updated_at  DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) ENGINE=InnoDB;

-- ------------------------------------------------------------
-- 9. Counters (nomor dokumen)
-- ------------------------------------------------------------
CREATE TABLE IF NOT EXISTS counters (
    name   VARCHAR(40) PRIMARY KEY,
    value  BIGINT UNSIGNED NOT NULL DEFAULT 0
) ENGINE=InnoDB;
