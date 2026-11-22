package middleware

import (
	"context"
	"net/http"
	"net/url"
	"strings"

	"github.com/KiralNevan/Berseri/internal/auth"
	"github.com/KiralNevan/Berseri/internal/model"
)

type userContextKey struct{}

func DenganUser(ctx context.Context, u model.User) context.Context {
	return context.WithValue(ctx, userContextKey{}, u)
}

func UserDari(ctx context.Context) model.User {
	u, _ := ctx.Value(userContextKey{}).(model.User)
	return u
}

func SudahLogin(ctx context.Context) bool {
	return UserDari(ctx).ID != 0
}

func PathInternal(s string) string {
	s = strings.TrimSpace(s)
	if s == "" || !strings.HasPrefix(s, "/") || strings.HasPrefix(s, "//") {
		return ""
	}
	if strings.ContainsAny(s, "\\\r\n\t") {
		return ""
	}
	u, err := url.Parse(s)
	if err != nil || u.IsAbs() || u.Host != "" {
		return ""
	}
	return s
}

type PemuatPengguna interface {
	Muat(ctx context.Context, userID int64) (model.User, error)
}

type SesiConfig struct {
	Secret string
}

func MuatSesi(cfg SesiConfig, pemuat PemuatPengguna) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if c, err := r.Cookie(auth.CookieName); err == nil {
				if data, err := auth.Verifikasi(cfg.Secret, c.Value); err == nil {
					if u, err := pemuat.Muat(r.Context(), data.UserID); err == nil {
						if u.Aktif && u.SessionVersion == data.SessionVersion {
							r = r.WithContext(DenganUser(r.Context(), u))
						}
					}
				}
			}
			next.ServeHTTP(w, r)
		})
	}
}
