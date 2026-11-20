package middleware

import "net/http"

var Gagal func(w http.ResponseWriter, r *http.Request, status int, pesan string)

func tampilGagal(w http.ResponseWriter, r *http.Request, status int, pesan string) {
	if Gagal != nil {
		Gagal(w, r, status, pesan)
		return
	}
	http.Error(w, pesan, status)
}
