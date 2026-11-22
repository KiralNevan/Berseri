package middleware

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"log/slog"
	"net/http"
	"time"
)

type reqIDKey struct{}

func ReqID(ctx context.Context) string {
	id, _ := ctx.Value(reqIDKey{}).(string)
	return id
}

func buatReqID() string {
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "unknown"
	}
	return hex.EncodeToString(b)
}

type statusWriter struct {
	http.ResponseWriter
	status  int
	ditulis bool
}

func (w *statusWriter) WriteHeader(status int) {
	if !w.ditulis {
		w.status = status
		w.ditulis = true
	}
	w.ResponseWriter.WriteHeader(status)
}

func (w *statusWriter) Write(b []byte) (int, error) {
	if !w.ditulis {
		w.status = http.StatusOK
		w.ditulis = true
	}
	return w.ResponseWriter.Write(b)
}

func Logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := buatReqID()
		r = r.WithContext(context.WithValue(r.Context(), reqIDKey{}, id))

		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		mulai := time.Now()

		next.ServeHTTP(sw, r)

		slog.InfoContext(r.Context(), "request",
			"request_id", id,
			"method", r.Method,
			"path", r.URL.Path,
			"status", sw.status,
			"durasi_ms", time.Since(mulai).Milliseconds(),
		)
	})
}
