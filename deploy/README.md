# Deploy — systemd (T6.8)

Alternatif non-Docker untuk menjalankan Berseri di server Linux (systemd),
sesuai SECURITY.md §4.12 (TLS terminasi di reverse proxy seperti
Caddy/nginx, binary jalan sebagai user non-root, hanya port 80/443 yang
dibuka ke luar).

## 1. Siapkan user & direktori

```bash
sudo useradd --system --no-create-home --shell /usr/sbin/nologin berseri
sudo mkdir -p /opt/berseri
```

## 2. Build & salin berkas

Di mesin yang punya akses jaringan (untuk `go mod` dan `go build`):

```bash
go build -o berseri-web ./cmd/web
go build -o berseri-seed ./cmd/seed
```

Salin ke server:

```
/opt/berseri/berseri-web
/opt/berseri/berseri-seed   # hanya dipakai sekali saat setup awal
/opt/berseri/templates/     # seluruh isi folder templates/ di repo
/opt/berseri/static/        # seluruh isi folder static/ di repo
/opt/berseri/.env           # lihat .env.example — isi SESSION_SECRET,
                             # CRON_SECRET, DB_DSN, BASE_URL (https://...),
                             # COOKIE_SECURE=true untuk produksi
```

```bash
sudo chown -R berseri:berseri /opt/berseri
```

## 3. Jalankan skema + seed (sekali, saat setup awal)

```bash
mysql -u root -p -e "CREATE DATABASE bank_sampah CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci;"
mysql -u root -p bank_sampah < db/schema.sql
mysql -u root -p bank_sampah < db/seed.sql
sudo -u berseri /opt/berseri/berseri-seed   # akun demo admin/nasabah
```

## 4. Pasang unit systemd

```bash
sudo cp deploy/berseri.service deploy/berseri-iuran.service deploy/berseri-iuran.timer \
  /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable --now berseri.service
sudo systemctl enable --now berseri-iuran.timer
```

## 5. Verifikasi

```bash
systemctl status berseri.service
curl http://127.0.0.1:8080/healthz        # lihat API.md §11.2
systemctl list-timers berseri-iuran.timer
sudo systemctl start berseri-iuran.service   # uji manual, tanpa menunggu tanggal 1
journalctl -u berseri-iuran.service -n 20
```

## Catatan

- `berseri.service` membaca konfigurasi dari `/opt/berseri/.env` lewat
  `EnvironmentFile=` — format file sama seperti `.env.example` di root
  repo (`KEY=value` per baris, tanpa quote).
- `berseri-iuran.service` memanggil `POST {BASE_URL}/cron/iuran-bulanan`
  dengan header `X-Cron-Secret` (API.md §11.1). Endpoint ini sudah
  diimplementasikan (Orang C, T3.6) dan terdaftar di `cmd/web/main.go`
  lewat `cronHandler.Routes`. Otorisasi memakai perbandingan
  `X-Cron-Secret` secara constant-time; secret kosong atau salah dibalas
  `401`. Body `{"periode":"YYYY-MM"}`; bila kosong, server memakai bulan
  berjalan di zona `APP_TZ`. Proses idempoten (SECURITY.md §4.9),
  sehingga aman dipanggil ulang bila sebelumnya gagal/timeout; sukses
  dibalas `200` berisi ringkasan JSON.
- Taruh reverse proxy (Caddy/nginx) di depan `berseri.service` untuk
  TLS; `berseri.service` sendiri hanya listen di `ADDR` (default
  `:8080`, lihat `.env`), bukan port 80/443 langsung.