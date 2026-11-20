package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/KiralNevan/Berseri/internal/model"
)

type UserRepo struct {
	DB *sql.DB
}

const kolomUser = "id, COALESCE(email, ''), COALESCE(username, ''), password_hash, " +
	"role, nasabah_id, session_version, is_active"

func scanUser(s scanner) (model.User, string, error) {
	var u model.User
	var hash string
	err := s.Scan(&u.ID, &u.Email, &u.Username, &hash, &u.Role, &u.NasabahID, &u.SessionVersion, &u.Aktif)
	return u, hash, err
}

func (r *UserRepo) CariByIdentifier(ctx context.Context, identifier string) (model.User, string, error) {
	row := r.DB.QueryRowContext(ctx,
		"SELECT "+kolomUser+" FROM users WHERE email = ? OR username = ? LIMIT 1",
		identifier, identifier)
	u, hash, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return u, "", model.ErrNotFound
	}
	if err != nil {
		return u, "", fmt.Errorf("cari user: %w", err)
	}
	return u, hash, nil
}

func (r *UserRepo) GetByID(ctx context.Context, db DBTX, id int64) (model.User, error) {
	row := db.QueryRowContext(ctx, "SELECT "+kolomUser+" FROM users WHERE id = ?", id)
	u, _, err := scanUser(row)
	if errors.Is(err, sql.ErrNoRows) {
		return u, model.ErrNotFound
	}
	if err != nil {
		return u, fmt.Errorf("baca user: %w", err)
	}
	return u, nil
}

func (r *UserRepo) Muat(ctx context.Context, id int64) (model.User, error) {
	return r.GetByID(ctx, r.DB, id)
}

func nomorNasabahBerikutnya(ctx context.Context, db DBTX) (string, error) {
	if _, err := db.ExecContext(ctx,
		`INSERT INTO counters (name, value) VALUES ('nasabah', LAST_INSERT_ID(1))
		 ON DUPLICATE KEY UPDATE value = LAST_INSERT_ID(value + 1)`); err != nil {
		return "", fmt.Errorf("naikkan counter nasabah: %w", err)
	}
	var n int64
	if err := db.QueryRowContext(ctx, `SELECT LAST_INSERT_ID()`).Scan(&n); err != nil {
		return "", fmt.Errorf("baca counter nasabah: %w", err)
	}
	return fmt.Sprintf("NSB-%04d", n), nil
}

func (r *UserRepo) BuatNasabahDenganUser(ctx context.Context, db DBTX, nama, email, passwordHash string) (model.User, error) {
	noInduk, err := nomorNasabahBerikutnya(ctx, db)
	if err != nil {
		return model.User{}, err
	}

	res, err := db.ExecContext(ctx,
		`INSERT INTO nasabah (no_induk, nama) VALUES (?, ?)`, noInduk, nama)
	if err != nil {
		return model.User{}, fmt.Errorf("buat nasabah: %w", err)
	}
	nasabahID, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("id nasabah: %w", err)
	}

	res, err = db.ExecContext(ctx,
		`INSERT INTO users (email, password_hash, role, nasabah_id) VALUES (?, ?, 'nasabah', ?)`,
		email, passwordHash, nasabahID)
	if err != nil {
		return model.User{}, fmt.Errorf("buat user: %w", err)
	}
	userID, err := res.LastInsertId()
	if err != nil {
		return model.User{}, fmt.Errorf("id user: %w", err)
	}

	return model.User{
		ID:        userID,
		Email:     email,
		Role:      model.RoleNasabah,
		NasabahID: &nasabahID,
		Aktif:     true,
	}, nil
}
