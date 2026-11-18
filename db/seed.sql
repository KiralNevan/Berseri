-- Berseri — seed master
SET NAMES utf8mb4;
SET time_zone = '+00:00';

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
