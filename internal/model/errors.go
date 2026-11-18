package model

import "errors"

var (
	ErrNotFound = errors.New("data tidak ditemukan")
	ErrConflict = errors.New("data tidak dapat diproses karena sudah dipakai")
)
