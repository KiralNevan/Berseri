package service

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

const BcryptCost = 12

var (
	ErrKredensialSalah = &AppError{Code: "INVALID_CREDENTIALS", Status: http.StatusUnauthorized,
		Pesan: "Email/username atau kata sandi salah."}
	ErrAkunNonaktif = &AppError{Code: "ACCOUNT_INACTIVE", Status: http.StatusForbidden,
		Pesan: "Akun Anda nonaktif. Hubungi pengurus."}
)

type UserStore interface {
	CariByIdentifier(ctx context.Context, identifier string) (model.User, string, error)
	BuatNasabahDenganUser(ctx context.Context, db repository.DBTX, nama, email, passwordHash string) (model.User, error)
}

type AuthService struct {
	Tx    TxRunner
	Users UserStore
}

func (s *AuthService) Login(ctx context.Context, identifier, password string) (model.User, error) {
	identifier = strings.TrimSpace(identifier)

	u, hash, err := s.Users.CariByIdentifier(ctx, identifier)
	if errors.Is(err, model.ErrNotFound) {
		return model.User{}, ErrKredensialSalah
	}
	if err != nil {
		return model.User{}, err
	}

	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password)); err != nil {
		return model.User{}, ErrKredensialSalah
	}
	if !u.Aktif {
		return model.User{}, ErrAkunNonaktif
	}
	return u, nil
}

func (s *AuthService) Register(ctx context.Context, in model.RegisterInput) (model.User, error) {
	email := strings.TrimSpace(in.Email)
	alamat, err := mail.ParseAddress(email)
	if err != nil || alamat.Address != email || utf8.RuneCountInString(email) > 120 {
		return model.User{}, &ValidasiError{Field: "email", Pesan: "Format email tidak valid."}
	}

	if n := utf8.RuneCountInString(in.Password); n < 8 || n > 72 {
		return model.User{}, &ValidasiError{Field: "password", Pesan: "Kata sandi harus 8-72 karakter."}
	}

	nama := strings.TrimSpace(in.Nama)
	if nama == "" {
		if lokal, _, ok := strings.Cut(email, "@"); ok {
			nama = lokal
		} else {
			nama = email
		}
	}
	if n := utf8.RuneCountInString(nama); n < 1 || n > 100 {
		return model.User{}, &ValidasiError{Field: "nama", Pesan: "Nama harus 1-100 karakter."}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), BcryptCost)
	if err != nil {
		return model.User{}, fmt.Errorf("hash password: %w", err)
	}

	var out model.User
	err = s.Tx(ctx, func(db repository.DBTX) error {
		u, err := s.Users.BuatNasabahDenganUser(ctx, db, nama, email, string(hash))
		if err != nil {
			return err
		}
		out = u
		return nil
	})
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return model.User{}, &ValidasiError{Field: "email", Pesan: "Email sudah terdaftar."}
		}
		return model.User{}, err
	}
	return out, nil
}
