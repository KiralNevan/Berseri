package handler

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/model"
)

func kapital(s string) string {
	r, n := utf8.DecodeRuneInString(s)
	if r == utf8.RuneError {
		return s
	}
	return string(unicode.ToUpper(r)) + s[n:]
}

func halamanDariQuery(r *http.Request) int {
	n, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("page")))
	if err != nil || n < 1 {
		return 1
	}
	return n
}

const minBaris = 3

type StokPilihan interface {
	Pilihan(ctx context.Context) (campur, terpilah []model.StokGudang, err error)
}
