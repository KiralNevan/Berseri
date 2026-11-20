package service

import (
	"context"
	"errors"
	"testing"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/go-sql-driver/mysql"
	"golang.org/x/crypto/bcrypt"
)

type userStoreStub struct {
	identifier map[string]string // identifier -> hash
	user       map[string]model.User
	emailAda   map[string]bool
}

func (s *userStoreStub) CariByIdentifier(_ context.Context, identifier string) (model.User, string, error) {
	hash, ok := s.identifier[identifier]
	if !ok {
		return model.User{}, "", model.ErrNotFound
	}
	return s.user[identifier], hash, nil
}

func (s *userStoreStub) BuatNasabahDenganUser(_ context.Context, _ repository.DBTX, _, email, _ string) (model.User, error) {
	if s.emailAda[email] {
		return model.User{}, &mysql.MySQLError{Number: 1062, Message: "Duplicate entry"}
	}
	return model.User{ID: 99, Email: email, Role: model.RoleNasabah}, nil
}

func txStub(_ context.Context, fn func(db repository.DBTX) error) error {
	return fn(nil)
}

func hashUntukTes(t *testing.T, password string) string {
	t.Helper()
	h, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.MinCost)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}
	return string(h)
}

func TestAuthServiceLoginSukses(t *testing.T) {
	store := &userStoreStub{
		identifier: map[string]string{"admin": hashUntukTes(t, "admin123")},
		user:       map[string]model.User{"admin": {ID: 1, Role: model.RoleAdmin, Aktif: true}},
	}
	svc := &AuthService{Users: store}

	u, err := svc.Login(context.Background(), "admin", "admin123")
	if err != nil {
		t.Fatalf("Login: %v", err)
	}
	if u.ID != 1 || u.Role != model.RoleAdmin {
		t.Fatalf("user = %+v", u)
	}
}

func TestAuthServiceLoginSalah(t *testing.T) {
	store := &userStoreStub{
		identifier: map[string]string{"admin": hashUntukTes(t, "admin123")},
		user:       map[string]model.User{"admin": {ID: 1, Role: model.RoleAdmin, Aktif: true}},
	}
	svc := &AuthService{Users: store}

	t.Run("identifier tidak ada", func(t *testing.T) {
		_, err := svc.Login(context.Background(), "siapa", "apapun")
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("err = %v, mau ErrKredensialSalah", err)
		}
	})

	t.Run("password salah", func(t *testing.T) {
		_, err := svc.Login(context.Background(), "admin", "salah")
		if !errors.Is(err, ErrKredensialSalah) {
			t.Fatalf("err = %v, mau ErrKredensialSalah", err)
		}
	})
}

func TestAuthServiceLoginAkunNonaktif(t *testing.T) {
	store := &userStoreStub{
		identifier: map[string]string{"budi@example.com": hashUntukTes(t, "nasabah123")},
		user:       map[string]model.User{"budi@example.com": {ID: 2, Role: model.RoleNasabah, Aktif: false}},
	}
	svc := &AuthService{Users: store}

	_, err := svc.Login(context.Background(), "budi@example.com", "nasabah123")
	if !errors.Is(err, ErrAkunNonaktif) {
		t.Fatalf("err = %v, mau ErrAkunNonaktif", err)
	}
}

func TestAuthServiceRegisterValidasi(t *testing.T) {
	svc := &AuthService{Tx: txStub, Users: &userStoreStub{}}

	kasus := []struct {
		nama  string
		in    model.RegisterInput
		field string
	}{
		{"email kosong", model.RegisterInput{Email: "", Password: "password1"}, "email"},
		{"email tidak valid", model.RegisterInput{Email: "bukan-email", Password: "password1"}, "email"},
		{"email dengan nama tampilan ditolak", model.RegisterInput{Email: "Nama <a@b.com>", Password: "password1"}, "email"},
		{"password terlalu pendek", model.RegisterInput{Email: "a@b.com", Password: "pendek"}, "password"},
	}

	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			_, err := svc.Register(context.Background(), k.in)
			var ve *ValidasiError
			if !errors.As(err, &ve) {
				t.Fatalf("err = %v, mau *ValidasiError", err)
			}
			if ve.Field != k.field {
				t.Fatalf("field = %q, mau %q", ve.Field, k.field)
			}
		})
	}
}

func TestAuthServiceRegisterSukses(t *testing.T) {
	svc := &AuthService{Tx: txStub, Users: &userStoreStub{emailAda: map[string]bool{}}}

	u, err := svc.Register(context.Background(), model.RegisterInput{
		Email:    "baru@example.com",
		Password: "password1",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if u.Email != "baru@example.com" || u.Role != model.RoleNasabah {
		t.Fatalf("user = %+v", u)
	}
}

func TestAuthServiceRegisterEmailDuplikat(t *testing.T) {
	svc := &AuthService{Tx: txStub, Users: &userStoreStub{emailAda: map[string]bool{"ada@example.com": true}}}

	_, err := svc.Register(context.Background(), model.RegisterInput{
		Email:    "ada@example.com",
		Password: "password1",
	})
	var ve *ValidasiError
	if !errors.As(err, &ve) || ve.Field != "email" {
		t.Fatalf("err = %v, mau *ValidasiError{Field: email}", err)
	}
}

func TestAuthServiceRegisterNamaDefaultDariEmail(t *testing.T) {
	svc := &AuthService{Tx: txStub, Users: &userStoreStub{}}

	_, err := svc.Register(context.Background(), model.RegisterInput{
		Email:    "tanpa.nama@example.com",
		Password: "password1",
		Nama:     "",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
}
