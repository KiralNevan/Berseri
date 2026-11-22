package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/mail"
	"regexp"
	"strings"
	"unicode/utf8"

	"golang.org/x/crypto/bcrypt"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
)

// Penomor membuat nomor urut dari tabel `counters` (ADR-007).
// Saat wiring di main.go (milik A), isi dengan repository.GudangRepo{}
// (fungsi NomorBerikutnya milik D), supaya tidak ada salinan fungsi counter
// yang sama di banyak file.
type Penomor interface {
	NomorBerikutnya(ctx context.Context, db repository.DBTX, nama string) (int64, error)
}

// NasabahService berisi aturan bisnis data nasabah (T2.2).
type NasabahService struct {
	DB    *sql.DB
	Repo  *repository.NasabahRepo
	Nomor Penomor
}

const (
	// counterNasabah sama dengan yang dipakai register (anggota A), jadi nomor
	// rekening dari admin maupun dari register mandiri tidak akan pernah dobel.
	counterNasabah      = "nasabah"
	limitDefaultNasabah = 20
	limitMaksNasabah    = 100
	jumlahMutasiDetail  = 5 // API.md §5.3: detail nasabah menampilkan 5 mutasi terakhir
)

// FormatNoRekening mengubah angka counter menjadi nomor rekening: 1 → "NSB-0001".
func FormatNoRekening(n int64) string {
	return fmt.Sprintf("NSB-%04d", n)
}

// polaTelp: hanya angka, spasi, tanda + dan - (API.md §13).
var polaTelp = regexp.MustCompile(`^[0-9+\- ]+$`)

// rapikanNasabahInput membuang spasi di awal/akhir setiap isian.
func rapikanNasabahInput(in model.NasabahInput) model.NasabahInput {
	in.Nama = strings.TrimSpace(in.Nama)
	in.Alamat = strings.TrimSpace(in.Alamat)
	in.NoTelp = strings.TrimSpace(in.NoTelp)
	return in
}

// ValidasiNasabah memeriksa SEMUA field sekaligus dan mengembalikan pesan per field
// (kunci = nama field di form). Map kosong berarti valid.
// Diekspor agar handler bisa menampilkan semua error di bawah masing-masing field
// (gaya materi kuliah pertemuan 4); service tetap memanggilnya lagi sebagai pengaman.
func ValidasiNasabah(in model.NasabahInput) map[string]string {
	in = rapikanNasabahInput(in)
	errs := map[string]string{}

	// utf8.RuneCountInString menghitung huruf, bukan byte (len("é") = 2).
	switch {
	case in.Nama == "":
		errs["nama"] = "Nama wajib diisi."
	case utf8.RuneCountInString(in.Nama) > 100:
		errs["nama"] = "Nama maksimal 100 karakter."
	}

	if utf8.RuneCountInString(in.Alamat) > 500 {
		errs["alamat"] = "Alamat maksimal 500 karakter."
	}

	if in.NoTelp != "" {
		panjang := utf8.RuneCountInString(in.NoTelp)
		switch {
		case panjang < 6 || panjang > 20:
			errs["no_telp"] = "Nomor telepon 6–20 karakter."
		case !polaTelp.MatchString(in.NoTelp):
			errs["no_telp"] = "Nomor telepon hanya boleh angka, spasi, + dan -."
		}
	}
	return errs
}

// ValidasiAkunNasabah memeriksa isian akun login opsional di form tambah nasabah
// (API.md §5.2 & §13). Email kosong berarti nasabah dibuat tanpa akun login.
func ValidasiAkunNasabah(akun model.AkunNasabahInput) map[string]string {
	email := strings.TrimSpace(akun.Email)
	errs := map[string]string{}

	if email == "" {
		if akun.Password != "" {
			errs["email"] = "Isi email jika ingin membuat akun login."
		}
		return errs
	}
	alamat, err := mail.ParseAddress(email)
	if err != nil || alamat.Address != email || utf8.RuneCountInString(email) > 120 {
		errs["email"] = "Format email tidak valid."
	}
	if n := utf8.RuneCountInString(akun.Password); n < 8 || n > 72 {
		errs["password"] = "Kata sandi 8–72 karakter (wajib jika email diisi)."
	}
	return errs
}

var urutanFieldNasabah = []string{"nama", "alamat", "no_telp", "email", "password"}

// validasiNasabahGagal mengubah hasil ValidasiNasabah menjadi *ValidasiError
// (field pertama sesuai urutan form), atau nil jika valid.
func validasiNasabahGagal(in model.NasabahInput) error {
	return errorPertama(ValidasiNasabah(in), urutanFieldNasabah...)
}

// Daftar mengambil satu halaman nasabah. Nilai filter yang aneh dirapikan dulu:
// page < 1 → 1, limit kosong → 20, limit > 100 → 100, status selain aktif/nonaktif → semua.
func (s *NasabahService) Daftar(ctx context.Context, f model.FilterNasabah) (model.HalamanNasabah, error) {
	f.Q = strings.TrimSpace(f.Q)
	if f.Status != model.StatusAktif && f.Status != model.StatusNonaktif {
		f.Status = ""
	}
	if f.Page < 1 {
		f.Page = 1
	}
	if f.Limit < 1 {
		f.Limit = limitDefaultNasabah
	}
	if f.Limit > limitMaksNasabah {
		f.Limit = limitMaksNasabah
	}

	data, total, err := s.Repo.Daftar(ctx, f)
	if err != nil {
		return model.HalamanNasabah{}, err
	}
	return model.HalamanNasabah{Data: data, Total: total, Page: f.Page, Limit: f.Limit}, nil
}

// Detail mengambil satu nasabah; model.ErrNotFound jika tidak ada atau sudah dihapus.
func (s *NasabahService) Detail(ctx context.Context, id int64) (model.Nasabah, error) {
	return s.Repo.CariByID(ctx, id)
}

// DetailLengkap mengambil data halaman detail admin: nasabah, email akun login,
// dan 5 mutasi saldo terakhir (API.md §5.3).
func (s *NasabahService) DetailLengkap(ctx context.Context, id int64) (model.NasabahDetail, error) {
	n, err := s.Repo.CariByID(ctx, id)
	if err != nil {
		return model.NasabahDetail{}, err
	}
	email, err := s.Repo.EmailAkun(ctx, id)
	if err != nil {
		return model.NasabahDetail{}, err
	}
	mutasi, err := s.Repo.MutasiTerakhir(ctx, id, jumlahMutasiDetail)
	if err != nil {
		return model.NasabahDetail{}, err
	}
	return model.NasabahDetail{Nasabah: n, EmailAkun: email, Mutasi: mutasi}, nil
}

// Tambah membuat nasabah baru oleh admin tanpa akun login.
func (s *NasabahService) Tambah(ctx context.Context, in model.NasabahInput, adminID int64) (model.Nasabah, error) {
	return s.TambahDenganAkun(ctx, in, model.AkunNasabahInput{}, adminID)
}

// TambahDenganAkun membuat nasabah baru oleh admin dengan nomor rekening otomatis.
// Saldo dan tunggakan selalu mulai dari 0. Jika akun.Email diisi, akun login
// nasabah ikut dibuat di transaksi yang sama: bila email ternyata sudah dipakai,
// data nasabah dan nomor rekeningnya ikut dibatalkan.
func (s *NasabahService) TambahDenganAkun(ctx context.Context, in model.NasabahInput, akun model.AkunNasabahInput, adminID int64) (model.Nasabah, error) {
	in = rapikanNasabahInput(in)
	akun.Email = strings.TrimSpace(akun.Email)

	errs := ValidasiNasabah(in)
	for field, pesan := range ValidasiAkunNasabah(akun) {
		errs[field] = pesan
	}
	if err := errorPertama(errs, urutanFieldNasabah...); err != nil {
		return model.Nasabah{}, err
	}

	// bcrypt sengaja lambat, jadi dihitung SEBELUM transaksi dibuka agar
	// baris counter tidak terkunci lama.
	var hash []byte
	if akun.Email != "" {
		var err error
		hash, err = bcrypt.GenerateFromPassword([]byte(akun.Password), BcryptCost)
		if err != nil {
			return model.Nasabah{}, fmt.Errorf("hash password: %w", err)
		}
	}

	var hasil model.Nasabah
	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		n, err := s.TambahDalamTx(ctx, tx, in)
		if err != nil {
			return err
		}
		hasil = n
		if akun.Email == "" {
			return nil
		}
		return s.Repo.TambahAkun(ctx, tx, n.ID, akun.Email, string(hash), n.Aktif)
	})
	if errors.Is(err, repository.ErrEmailDipakai) {
		return model.Nasabah{}, &ValidasiError{Field: "email", Pesan: "Email sudah terdaftar."}
	}
	if err != nil {
		return model.Nasabah{}, err
	}

	// Email dan password tidak dicatat di log (AGENTS.md §6.7).
	slog.InfoContext(ctx, "nasabah dibuat",
		"request_id", middleware.ReqID(ctx), "nasabah_id", hasil.ID, "no_induk", hasil.NoInduk,
		"dengan_akun", akun.Email != "", "admin_id", adminID)
	return hasil, nil
}

// TambahDalamTx menerbitkan nomor rekening lalu menyimpan nasabah, di dalam
// transaksi milik pemanggil. Nomor rekening dan baris nasabah tersimpan bersama:
// jika insert gagal, transaksi di-rollback dan nomor counter ikut batal.
func (s *NasabahService) TambahDalamTx(ctx context.Context, tx repository.DBTX, in model.NasabahInput) (model.Nasabah, error) {
	nomor, err := s.Nomor.NomorBerikutnya(ctx, tx, counterNasabah)
	if err != nil {
		return model.Nasabah{}, err
	}
	id, err := s.Repo.Tambah(ctx, tx, model.Nasabah{
		NoInduk: FormatNoRekening(nomor),
		Nama:    in.Nama,
		Alamat:  in.Alamat,
		NoTelp:  in.NoTelp,
		Aktif:   in.Aktif,
	})
	if err != nil {
		return model.Nasabah{}, err
	}
	return s.Repo.GetForUpdate(ctx, tx, id)
}

// Ubah memperbarui nama, alamat, telepon, dan status. Saldo, tunggakan, dan nomor
// rekening tidak ikut berubah karena memang tidak ada di NasabahInput.
// Jika status berubah, akun login nasabah ikut dinonaktifkan/diaktifkan dan sesi
// lamanya tidak berlaku lagi.
func (s *NasabahService) Ubah(ctx context.Context, id int64, in model.NasabahInput, adminID int64) error {
	in = rapikanNasabahInput(in)
	if err := validasiNasabahGagal(in); err != nil {
		return err
	}

	var statusBerubah bool
	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		// Kunci dulu: memastikan data ada (404 jika tidak) dan tidak bentrok
		// dengan transaksi lain yang sedang mengubah nasabah yang sama.
		lama, err := s.Repo.GetForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}

		baru := lama
		baru.Nama, baru.Alamat, baru.NoTelp, baru.Aktif = in.Nama, in.Alamat, in.NoTelp, in.Aktif
		if err := s.Repo.Ubah(ctx, tx, baru); err != nil {
			return err
		}

		statusBerubah = lama.Aktif != in.Aktif
		if statusBerubah {
			return s.Repo.UbahStatusAkun(ctx, tx, id, in.Aktif)
		}
		return nil
	})
	if err != nil {
		return err
	}

	if statusBerubah {
		slog.InfoContext(ctx, "status nasabah diubah",
			"request_id", middleware.ReqID(ctx), "nasabah_id", id, "aktif", in.Aktif, "admin_id", adminID)
	} else {
		slog.InfoContext(ctx, "nasabah diubah",
			"request_id", middleware.ReqID(ctx), "nasabah_id", id, "admin_id", adminID)
	}
	return nil
}

// Hapus mengarsipkan nasabah (soft delete). Nasabah yang sudah punya transaksi
// ditolak dengan model.ErrConflict: ia hanya boleh dinonaktifkan (FR-NAS-05).
func (s *NasabahService) Hapus(ctx context.Context, id int64, adminID int64) error {
	err := repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		// Nasabah dikunci dulu, jadi selama pengecekan ini tidak mungkin ada
		// setoran baru yang masuk (service setoran juga mengunci nasabah dulu).
		if _, err := s.Repo.GetForUpdate(ctx, tx, id); err != nil {
			return err
		}
		punya, err := s.Repo.PunyaTransaksi(ctx, tx, id)
		if err != nil {
			return err
		}
		if punya {
			return model.ErrConflict
		}
		if err := s.Repo.HapusSoft(ctx, tx, id); err != nil {
			return err
		}
		return s.Repo.UbahStatusAkun(ctx, tx, id, false)
	})
	if err != nil {
		return err
	}

	slog.InfoContext(ctx, "nasabah dihapus (soft delete)",
		"request_id", middleware.ReqID(ctx), "nasabah_id", id, "admin_id", adminID)
	return nil
}

// nasabahMilik mengambil ID nasabah milik user yang sedang login. ID selalu
// diambil dari sesi, tidak pernah dari form/URL (materi Authorization: identitas
// dari server), jadi nasabah tidak mungkin membuka/mengubah profil orang lain.
func nasabahMilik(u model.User) (int64, error) {
	if u.Role != model.RoleNasabah || u.NasabahID == nil {
		return 0, model.ErrNotFound
	}
	return *u.NasabahID, nil
}

// Profil mengambil data profil nasabah yang sedang login (T2.7).
func (s *NasabahService) Profil(ctx context.Context, u model.User) (model.NasabahDetail, error) {
	id, err := nasabahMilik(u)
	if err != nil {
		return model.NasabahDetail{}, err
	}
	n, err := s.Repo.CariByID(ctx, id)
	if err != nil {
		return model.NasabahDetail{}, err
	}
	return model.NasabahDetail{Nasabah: n, EmailAkun: u.Email}, nil
}

// UbahProfil menyimpan nama, alamat, dan telepon milik nasabah yang sedang login.
// Status aktif, saldo, tunggakan, dan nomor rekening tetap seperti semula.
func (s *NasabahService) UbahProfil(ctx context.Context, u model.User, in model.ProfilInput) error {
	id, err := nasabahMilik(u)
	if err != nil {
		return err
	}
	data := rapikanNasabahInput(model.NasabahInput{Nama: in.Nama, Alamat: in.Alamat, NoTelp: in.NoTelp})
	if err := validasiNasabahGagal(data); err != nil {
		return err
	}

	err = repository.WithTx(ctx, s.DB, func(tx *sql.Tx) error {
		lama, err := s.Repo.GetForUpdate(ctx, tx, id)
		if err != nil {
			return err
		}
		baru := lama
		baru.Nama, baru.Alamat, baru.NoTelp = data.Nama, data.Alamat, data.NoTelp
		return s.Repo.Ubah(ctx, tx, baru)
	})
	if err != nil {
		return err
	}

	slog.InfoContext(ctx, "profil nasabah diubah oleh pemiliknya",
		"request_id", middleware.ReqID(ctx), "nasabah_id", id, "user_id", u.ID)
	return nil
}
