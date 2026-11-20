package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const CookieName = "berseri_session"

const TTL = 7 * 24 * time.Hour

type Data struct {
	UserID         int64
	Role           string
	SessionVersion int
	Exp            time.Time
}

var (
	ErrFormat    = errors.New("format sesi tidak valid")
	ErrSignature = errors.New("tanda tangan sesi tidak valid")
	ErrExpired   = errors.New("sesi sudah kedaluwarsa")
)

func Buat(secret string, userID int64, role string, sessionVersion int, ttl time.Duration) (nilai string, exp time.Time, err error) {
	exp = time.Now().Add(ttl)

	nonce := make([]byte, 12)
	if _, err := rand.Read(nonce); err != nil {
		return "", time.Time{}, fmt.Errorf("buat nonce sesi: %w", err)
	}

	payload := fmt.Sprintf("%d|%s|%d|%d|%s",
		userID, role, sessionVersion, exp.Unix(), hex.EncodeToString(nonce))
	tanda := tandaTangani(secret, payload)

	nilai = base64.RawURLEncoding.EncodeToString([]byte(payload)) +
		"." + base64.RawURLEncoding.EncodeToString(tanda)
	return nilai, exp, nil
}

func Verifikasi(secret, nilai string) (Data, error) {
	bagian := strings.SplitN(nilai, ".", 2)
	if len(bagian) != 2 {
		return Data{}, ErrFormat
	}

	payload, err := base64.RawURLEncoding.DecodeString(bagian[0])
	if err != nil {
		return Data{}, ErrFormat
	}
	tanda, err := base64.RawURLEncoding.DecodeString(bagian[1])
	if err != nil {
		return Data{}, ErrFormat
	}
	if !hmac.Equal(tanda, tandaTangani(secret, string(payload))) {
		return Data{}, ErrSignature
	}

	kolom := strings.Split(string(payload), "|")
	if len(kolom) != 5 {
		return Data{}, ErrFormat
	}

	userID, err := strconv.ParseInt(kolom[0], 10, 64)
	if err != nil {
		return Data{}, ErrFormat
	}
	sessionVersion, err := strconv.Atoi(kolom[2])
	if err != nil {
		return Data{}, ErrFormat
	}
	expUnix, err := strconv.ParseInt(kolom[3], 10, 64)
	if err != nil {
		return Data{}, ErrFormat
	}

	exp := time.Unix(expUnix, 0)
	if time.Now().After(exp) {
		return Data{}, ErrExpired
	}

	return Data{UserID: userID, Role: kolom[1], SessionVersion: sessionVersion, Exp: exp}, nil
}

func tandaTangani(secret, payload string) []byte {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(payload))
	return mac.Sum(nil)
}

func Cookie(nilai string, exp time.Time, secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    nilai,
		Path:     "/",
		Expires:  exp,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}

func CookieHapus(secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	}
}
