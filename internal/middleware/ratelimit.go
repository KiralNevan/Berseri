package middleware

import (
	"net"
	"net/http"
	"strings"
	"sync"
	"time"
)

type Pembatas struct {
	mu        sync.Mutex
	percobaan map[string][]time.Time
	maks      int
	jendela   time.Duration
}

func BuatPembatas(maks int, jendela time.Duration) *Pembatas {
	return &Pembatas{percobaan: make(map[string][]time.Time), maks: maks, jendela: jendela}
}

func (p *Pembatas) Izinkan(kunci string) bool {
	p.mu.Lock()
	defer p.mu.Unlock()

	sekarang := time.Now()
	batas := sekarang.Add(-p.jendela)

	lama := p.percobaan[kunci]
	sisa := lama[:0]
	for _, t := range lama {
		if t.After(batas) {
			sisa = append(sisa, t)
		}
	}

	if len(sisa) >= p.maks {
		p.percobaan[kunci] = sisa
		return false
	}
	p.percobaan[kunci] = append(sisa, sekarang)
	return true
}

func RateLimit(p *Pembatas, kunciDari func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if !p.Izinkan(kunciDari(r)) {
				tampilGagal(w, r, http.StatusTooManyRequests,
					"Terlalu banyak percobaan. Coba lagi beberapa saat lagi.")
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func AlamatIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return strings.TrimSpace(r.RemoteAddr)
	}
	return host
}
