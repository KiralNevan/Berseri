package middleware

import (
	"net/http"
	"net/url"
)

func WajibLogin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !SudahLogin(r.Context()) {
			tujuan := "/login"
			if p := PathInternal(r.URL.RequestURI()); p != "" {
				tujuan += "?next=" + url.QueryEscape(p)
			}
			http.Redirect(w, r, tujuan, http.StatusSeeOther)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func WajibRole(role string, next http.Handler) http.Handler {
	return WajibLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if UserDari(r.Context()).Role != role {
			http.Error(w, "Akses ditolak.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	}))
}
