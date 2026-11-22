package middleware

import (
	"log/slog"
	"net/http"
)

func Recover(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				slog.ErrorContext(r.Context(), "panic ditangkap",
					"request_id", ReqID(r.Context()),
					"method", r.Method,
					"path", r.URL.Path,
					"panic", rec,
				)
				tampilGagal(w, r, http.StatusInternalServerError,
					"Terjadi kesalahan pada server. Coba lagi beberapa saat lagi.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}
