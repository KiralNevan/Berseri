package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/auth"
	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// AuthLayanan adalah kontrak yang dibutuhkan AuthHandler dari
// internal/service.AuthService.
type AuthLayanan interface {
	Login(ctx context.Context, identifier, password string) (model.User, error)
	Register(ctx context.Context, in model.RegisterInput) (model.User, error)
}

// AuthHandler menangani /login, /register, /logout (API.md §2 baris 2-6).
// PembatasLogin/PembatasRegister membungkus khusus POST sesuai SECURITY.md
// §4.1 (login 5/menit/IP, register 3/jam/IP); disuntik dari main.go supaya
// handler ini tetap mudah dites tanpa bergantung pada state global.
type AuthHandler struct {
	R      *Renderer
	Svc    AuthLayanan
	Secret string // SESSION_SECRET
	Secure bool   // COOKIE_SECURE

	PembatasLogin    func(http.Handler) http.Handler
	PembatasRegister func(http.Handler) http.Handler
}

type authView struct {
	model.PageData
	LoginForm    model.LoginForm
	RegisterForm model.RegisterForm
	Error        string
	ErrorField   string
}

// Routes mendaftarkan seluruh route publik autentikasi.
func (h *AuthHandler) Routes(mux *http.ServeMux) {
	mux.HandleFunc("GET /login", h.FormLogin)
	mux.HandleFunc("GET /register", h.FormRegister)
	mux.HandleFunc("POST /logout", h.Logout)

	loginPOST := http.HandlerFunc(h.Login)
	registerPOST := http.HandlerFunc(h.Register)
	if h.PembatasLogin != nil {
		mux.Handle("POST /login", h.PembatasLogin(loginPOST))
	} else {
		mux.Handle("POST /login", loginPOST)
	}
	if h.PembatasRegister != nil {
		mux.Handle("POST /register", h.PembatasRegister(registerPOST))
	} else {
		mux.Handle("POST /register", registerPOST)
	}
}

func tujuanBeranda(u model.User) string {
	if u.Role == model.RoleAdmin {
		return "/admin"
	}
	return "/nasabah/beranda"
}

// FormLogin menampilkan GET /login. Sudah login -> redirect ke beranda
// role-nya (API.md §3.1, test I-18).
func (h *AuthHandler) FormLogin(w http.ResponseWriter, r *http.Request) {
	if middleware.SudahLogin(r.Context()) {
		http.Redirect(w, r, tujuanBeranda(middleware.UserDari(r.Context())), http.StatusSeeOther)
		return
	}
	next := middleware.PathInternal(r.URL.Query().Get("next"))
	h.tampilLogin(w, r, http.StatusOK, model.LoginForm{Next: next}, "")
}

// Login memproses POST /login (API.md §3.2).
func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	form, in, err := loginDariForm(r)
	if err != nil {
		h.tampilLogin(w, r, http.StatusUnprocessableEntity, form, kapital(err.Error()))
		return
	}

	u, err := h.Svc.Login(r.Context(), in.Identifier, in.Password)
	if err != nil {
		var ae *service.AppError
		if errors.As(err, &ae) {
			h.tampilLogin(w, r, ae.Status, form, ae.Pesan)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}

	token, exp, err := auth.Buat(h.Secret, u.ID, u.Role, u.SessionVersion, auth.TTL)
	if err != nil {
		h.R.Gagal(w, r, err)
		return
	}
	http.SetCookie(w, auth.Cookie(token, exp, h.Secure))

	tujuan := tujuanBeranda(u)
	if in.Next != "" {
		tujuan = in.Next
	}
	http.Redirect(w, r, tujuan, http.StatusSeeOther)
}

// FormRegister menampilkan GET /register. Sudah login -> redirect ke beranda role-nya.
func (h *AuthHandler) FormRegister(w http.ResponseWriter, r *http.Request) {
	if middleware.SudahLogin(r.Context()) {
		http.Redirect(w, r, tujuanBeranda(middleware.UserDari(r.Context())), http.StatusSeeOther)
		return
	}
	h.tampilRegister(w, r, http.StatusOK, model.RegisterForm{}, "", "")
}

// Register memproses POST /register (API.md §3.3).
func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	form, in, err := registerDariForm(r)
	if err != nil {
		h.tampilRegister(w, r, http.StatusUnprocessableEntity, form, "", kapital(err.Error()))
		return
	}

	if _, err := h.Svc.Register(r.Context(), in); err != nil {
		var ve *service.ValidasiError
		if errors.As(err, &ve) {
			h.tampilRegister(w, r, http.StatusUnprocessableEntity, form, ve.Field, ve.Pesan)
			return
		}
		h.R.Gagal(w, r, err)
		return
	}
	http.Redirect(w, r, "/login?ok=registered", http.StatusSeeOther)
}

// Logout memproses POST /logout: hapus cookie, 303 ke /login?ok=logout (API.md §3.4).
func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, auth.CookieHapus(h.Secure))
	http.Redirect(w, r, "/login?ok=logout", http.StatusSeeOther)
}

func (h *AuthHandler) tampilLogin(w http.ResponseWriter, r *http.Request, status int, form model.LoginForm, pesan string) {
	h.R.Tampil(w, r, "auth/login.html", status, authView{
		PageData:  model.PageData{Title: "Masuk", Flash: FlashDari(r)},
		LoginForm: form,
		Error:     pesan,
	})
}

func (h *AuthHandler) tampilRegister(w http.ResponseWriter, r *http.Request, status int, form model.RegisterForm, field, pesan string) {
	h.R.Tampil(w, r, "auth/register.html", status, authView{
		PageData:     model.PageData{Title: "Daftar", Flash: FlashDari(r)},
		RegisterForm: form,
		Error:        pesan,
		ErrorField:   field,
	})
}

// loginDariForm membaca form POST /login. Field: identifier, password, next.
func loginDariForm(r *http.Request) (model.LoginForm, model.LoginInput, error) {
	var form model.LoginForm
	var in model.LoginInput

	if err := r.ParseForm(); err != nil {
		return form, in, errors.New("form tidak dapat dibaca")
	}

	form.Identifier = strings.TrimSpace(r.PostFormValue("identifier"))
	form.Next = middleware.PathInternal(r.PostFormValue("next"))
	if form.Next == "" {
		form.Next = middleware.PathInternal(r.URL.Query().Get("next"))
	}

	if form.Identifier == "" {
		return form, in, errors.New("email/username wajib diisi")
	}
	password := r.PostFormValue("password")
	if password == "" {
		return form, in, errors.New("kata sandi wajib diisi")
	}

	in.Identifier = form.Identifier
	in.Password = password
	in.Next = form.Next
	return form, in, nil
}

// registerDariForm membaca form POST /register.
// Field: email, password, password_confirm, nama (opsional).
func registerDariForm(r *http.Request) (model.RegisterForm, model.RegisterInput, error) {
	var form model.RegisterForm
	var in model.RegisterInput

	if err := r.ParseForm(); err != nil {
		return form, in, errors.New("form tidak dapat dibaca")
	}

	form.Email = strings.TrimSpace(r.PostFormValue("email"))
	form.Nama = strings.TrimSpace(r.PostFormValue("nama"))

	if form.Email == "" {
		return form, in, errors.New("email wajib diisi")
	}
	password := r.PostFormValue("password")
	confirm := r.PostFormValue("password_confirm")
	if password == "" {
		return form, in, errors.New("kata sandi wajib diisi")
	}
	if password != confirm {
		return form, in, errors.New("konfirmasi kata sandi tidak sama")
	}
	if utf8.RuneCountInString(form.Nama) > 100 {
		return form, in, errors.New("nama maksimal 100 karakter")
	}

	in.Email = form.Email
	in.Nama = form.Nama
	in.Password = password
	return form, in, nil
}
