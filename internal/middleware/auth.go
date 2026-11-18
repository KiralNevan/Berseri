package middleware

import (
	"context"
	"net/url"
	"strings"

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
