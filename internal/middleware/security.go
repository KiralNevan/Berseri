package middleware

import (
	"net/http"
	"net/url"
	"strings"
)

const maksBodyBytes = 1 << 20

const csp = "default-src 'self'; script-src 'self'; style-src 'self'; " +
	"img-src 'self' data:; font-src 'self'; connect-src 'self'; " +
	"frame-ancestors 'none'; base-uri 'self'; form-action 'self'"

func Keamanan(baseURL string, cookieSecure bool) func(http.Handler) http.Handler {
	hostDipercaya := ""
	if u, err := url.Parse(baseURL); err == nil {
		hostDipercaya = u.Host
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "same-origin")
			h.Set("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
			h.Set("Content-Security-Policy", csp)
			if cookieSecure {
				h.Set("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
			}

			r.Body = http.MaxBytesReader(w, r.Body, maksBodyBytes)

			if r.Method == http.MethodPost && !strings.HasPrefix(r.URL.Path, "/cron/") {
				if !asalDipercaya(r, hostDipercaya) {
					tampilGagal(w, r, http.StatusForbidden, "Permintaan ditolak: asal tidak dikenali.")
					return
				}
			}

			next.ServeHTTP(w, r)
		})
	}
}

func asalDipercaya(r *http.Request, hostDipercaya string) bool {
	if hostDipercaya == "" {
		return true
	}
	if asal := r.Header.Get("Origin"); asal != "" {
		u, err := url.Parse(asal)
		return err == nil && u.Host == hostDipercaya
	}
	if ref := r.Header.Get("Referer"); ref != "" {
		u, err := url.Parse(ref)
		return err == nil && u.Host == hostDipercaya
	}
	return true
}
