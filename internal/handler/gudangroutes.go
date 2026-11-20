package handler

import "net/http"

type StokLengkap interface {
	StokLayanan
	StokPilihan
}

type GudangHandlers struct {
	Pemilahan *PemilahanHandler
	Penjualan *PenjualanHandler
	Stok      *StokHandler
}

func NewGudangHandlers(r *Renderer, pem PemilahanLayanan, pen PenjualanLayanan, stok StokLengkap) *GudangHandlers {
	return &GudangHandlers{
		Pemilahan: &PemilahanHandler{R: r, Svc: pem, Stok: stok},
		Penjualan: &PenjualanHandler{R: r, Svc: pen, Stok: stok},
		Stok:      &StokHandler{R: r, Svc: stok},
	}
}

func (g *GudangHandlers) Daftarkan(mux *http.ServeMux, admin func(http.Handler) http.Handler) {
	mux.Handle("GET /admin/pemilahan", admin(http.HandlerFunc(g.Pemilahan.Form)))
	mux.Handle("POST /admin/pemilahan", admin(http.HandlerFunc(g.Pemilahan.Simpan)))

	mux.Handle("GET /admin/penjualan", admin(http.HandlerFunc(g.Penjualan.Form)))
	mux.Handle("POST /admin/penjualan", admin(http.HandlerFunc(g.Penjualan.Simpan)))
	mux.Handle("GET /admin/penjualan/{id}", admin(http.HandlerFunc(g.Penjualan.Detail)))

	mux.Handle("GET /admin/stok", admin(http.HandlerFunc(g.Stok.Tampil)))
}
