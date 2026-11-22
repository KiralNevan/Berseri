package handler

// Tes anggota B: render semua template data master (T6.3) dan alur HTTP
// nasabah, jenis sampah, profil, dan layanan memakai service palsu (tanpa DB).

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/middleware"
	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/service"
)

// ---------------------------------------------------------------- data contoh

func nasabahContoh() model.Nasabah {
	return model.Nasabah{
		ID: 7, NoInduk: "NSB-0007", Nama: "Budi <script>", Alamat: "RT 01/RW 02", NoTelp: "0812-3456",
		Saldo: dec("26150"), Tunggakan: dec("15000"), Aktif: true,
		CreatedAt: time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
		UpdatedAt: time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC),
	}
}

func jenisContoh() []model.JenisSampah {
	return []model.JenisSampah{
		{ID: 1, Kode: "KRD", Nama: "Kardus", Kategori: model.KategoriTerpilah,
			HargaBeli: dec("1300"), HargaJual: dec("1800"), StokKg: dec("12.5"), NilaiStok: dec("16250"), Aktif: true},
		{ID: 6, Kode: "PLC", Nama: "Plastik Campur", Kategori: model.KategoriCampur,
			HargaBeli: dec("1000"), HargaJual: dec("0"), StokKg: dec("0"), NilaiStok: dec("0"), Aktif: false},
	}
}

func userNasabah() model.User {
	id := int64(7)
	return model.User{ID: 3, Email: "budi@example.com", Role: model.RoleNasabah, NasabahID: &id, Aktif: true}
}

// ---------------------------------------------------------------- service palsu

type fakeNasabahSvc struct {
	errTambah, errUbah, errHapus, errProfil error

	tambahIn     model.NasabahInput
	tambahAkun   model.AkunNasabahInput
	ubahID       int64
	ubahIn       model.NasabahInput
	profilUser   model.User
	profilIn     model.ProfilInput
	adminIDPakai int64
	dipanggil    bool
}

func (f *fakeNasabahSvc) Daftar(_ context.Context, fl model.FilterNasabah) (model.HalamanNasabah, error) {
	page, limit := fl.Page, fl.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	return model.HalamanNasabah{Data: []model.Nasabah{nasabahContoh()}, Total: 45, Page: page, Limit: limit}, nil
}
func (f *fakeNasabahSvc) Detail(_ context.Context, id int64) (model.Nasabah, error) {
	if id != 7 {
		return model.Nasabah{}, model.ErrNotFound
	}
	return nasabahContoh(), nil
}
func (f *fakeNasabahSvc) DetailLengkap(ctx context.Context, id int64) (model.NasabahDetail, error) {
	n, err := f.Detail(ctx, id)
	return model.NasabahDetail{Nasabah: n, EmailAkun: "budi@example.com"}, err
}
func (f *fakeNasabahSvc) TambahDenganAkun(_ context.Context, in model.NasabahInput, akun model.AkunNasabahInput, adminID int64) (model.Nasabah, error) {
	f.dipanggil, f.tambahIn, f.tambahAkun, f.adminIDPakai = true, in, akun, adminID
	return nasabahContoh(), f.errTambah
}
func (f *fakeNasabahSvc) Ubah(_ context.Context, id int64, in model.NasabahInput, adminID int64) error {
	f.dipanggil, f.ubahID, f.ubahIn, f.adminIDPakai = true, id, in, adminID
	return f.errUbah
}
func (f *fakeNasabahSvc) Hapus(_ context.Context, id int64, adminID int64) error {
	f.dipanggil, f.adminIDPakai = true, adminID
	return f.errHapus
}
func (f *fakeNasabahSvc) Profil(_ context.Context, u model.User) (model.NasabahDetail, error) {
	f.profilUser = u
	return model.NasabahDetail{Nasabah: nasabahContoh(), EmailAkun: u.Email}, f.errProfil
}
func (f *fakeNasabahSvc) UbahProfil(_ context.Context, u model.User, in model.ProfilInput) error {
	f.dipanggil, f.profilUser, f.profilIn = true, u, in
	return f.errUbah
}

type fakeJenisSvc struct {
	errTambah, errUbah, errHapus error
	filter                       model.FilterJenis
	tambahIn, ubahIn             model.JenisInput
	dipanggil                    bool
}

func (f *fakeJenisSvc) Daftar(_ context.Context, fl model.FilterJenis) ([]model.JenisSampah, error) {
	f.filter = fl
	return jenisContoh(), nil
}
func (f *fakeJenisSvc) DaftarAktif(context.Context) ([]model.JenisSampah, error) {
	return jenisContoh()[:1], nil
}
func (f *fakeJenisSvc) Detail(_ context.Context, id int64) (model.JenisSampah, error) {
	if id != 1 {
		return model.JenisSampah{}, model.ErrNotFound
	}
	return jenisContoh()[0], nil
}
func (f *fakeJenisSvc) Tambah(_ context.Context, in model.JenisInput, _ int64) (model.JenisSampah, error) {
	f.dipanggil, f.tambahIn = true, in
	return jenisContoh()[0], f.errTambah
}
func (f *fakeJenisSvc) Ubah(_ context.Context, _ int64, in model.JenisInput, _ int64) error {
	f.dipanggil, f.ubahIn = true, in
	return f.errUbah
}
func (f *fakeJenisSvc) Hapus(context.Context, int64, int64) error {
	f.dipanggil = true
	return f.errHapus
}

type fakePengaturanBaca struct{}

func (fakePengaturanBaca) Ambil(context.Context) (model.Pengaturan, error) {
	return model.Pengaturan{
		IuranNominal: dec("15000"), MinSaldo: dec("10000"), MinSetoranKg: dec("1"),
		NamaBankSampah: "Bank Sampah Berseri", AlamatBankSampah: "Sekretariat RW",
	}, nil
}

// ---------------------------------------------------------------- perangkat tes

type masterTes struct {
	mux     *http.ServeMux
	nasabah *fakeNasabahSvc
	jenis   *fakeJenisSvc
}

func siapkanMaster() masterTes {
	r := newTestRenderer()
	t := masterTes{mux: http.NewServeMux(), nasabah: &fakeNasabahSvc{}, jenis: &fakeJenisSvc{}}
	(&NasabahAdminHandler{R: r, Svc: t.nasabah}).Routes(t.mux)
	(&SampahAdminHandler{R: r, Svc: t.jenis}).Routes(t.mux)
	(&NasabahMandiriHandler{R: r, Svc: t.nasabah, Jenis: t.jenis, Pengaturan: fakePengaturanBaca{}}).Routes(t.mux)
	return t
}

// kirim menjalankan request sebagai user u (ID 0 = belum login).
func (m masterTes) kirim(u model.User, method, target string, form url.Values) *httptest.ResponseRecorder {
	var req *http.Request
	if form != nil {
		req = httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	} else {
		req = httptest.NewRequest(method, target, nil)
	}
	if u.ID != 0 {
		req = req.WithContext(middleware.DenganUser(req.Context(), u))
	}
	rec := httptest.NewRecorder()
	m.mux.ServeHTTP(rec, req)
	return rec
}

func harusStatus(t *testing.T, rec *httptest.ResponseRecorder, status int) {
	t.Helper()
	if rec.Code != status {
		t.Fatalf("status = %d, harapkan %d\n%s", rec.Code, status, rec.Body.String())
	}
}

func harusRedirect(t *testing.T, rec *httptest.ResponseRecorder, lokasi string) {
	t.Helper()
	harusStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); got != lokasi {
		t.Fatalf("Location = %q, harapkan %q", got, lokasi)
	}
}

// ---------------------------------------------------------------- T6.3: semua halaman master ter-render

func TestRenderHalamanMaster(t *testing.T) {
	m := siapkanMaster()
	kasus := []struct {
		nama   string
		user   model.User
		target string
		memuat []string
	}{
		{"daftar nasabah", userAdmin(), "/admin/nasabah?q=budi&status=aktif&page=2",
			[]string{"NSB-0007", "Rp 26.150", "Halaman 2 dari 3", "page=1", "page=3", "q=budi", "Aktif"}},
		{"form tambah nasabah", userAdmin(), "/admin/nasabah/form",
			[]string{`action="/admin/nasabah"`, `name="email"`, `name="password"`, "checked"}},
		{"detail nasabah", userAdmin(), "/admin/nasabah/7",
			[]string{"NSB-0007", "Rp 15.000", "budi@example.com", "Belum ada transaksi", `/admin/nasabah/7/hapus`, "data-confirm"}},
		{"form edit nasabah", userAdmin(), "/admin/nasabah/7/edit",
			[]string{`action="/admin/nasabah/7/edit"`, "NSB-0007", "RT 01/RW 02"}},
		{"daftar jenis", userAdmin(), "/admin/jenis?kategori=campur",
			[]string{"KRD", "Rp 1.300,00", "12,5 kg", "Plastik Campur", "Nonaktif", `/admin/jenis/1/hapus`}},
		{"form tambah jenis", userAdmin(), "/admin/jenis/form",
			[]string{`action="/admin/jenis"`, `name="kode"`, `value="terpilah" selected`}},
		{"form edit jenis", userAdmin(), "/admin/jenis/1/edit",
			[]string{`action="/admin/jenis/1/edit"`, `value="KRD" readonly`, `value="1300.00"`}},
		{"profil nasabah", userNasabah(), "/nasabah/profil",
			[]string{"NSB-0007", "budi@example.com", `action="/nasabah/profil"`}},
		{"layanan nasabah", userNasabah(), "/nasabah/layanan",
			[]string{"Bank Sampah Berseri", "Kardus", "Rp 1.300,00", "1 kg", "Rp 10.000"}},
	}
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			rec := m.kirim(k.user, http.MethodGet, k.target, nil)
			harusStatus(t, rec, http.StatusOK)
			body := rec.Body.String()
			harusMemuat(t, body, k.memuat...)
			// Data pengguna selalu di-escape html/template.
			if strings.Contains(body, "<script>") {
				t.Error("nama nasabah tidak di-escape")
			}
		})
	}
}

func TestRenderHalamanMasterKosong(t *testing.T) {
	r := newTestRenderer()
	pd := model.PageData{User: userAdmin()}

	rec := httptest.NewRecorder()
	r.Tampil(rec, httptest.NewRequest(http.MethodGet, "/", nil), "admin/nasabah/list.html", http.StatusOK,
		nasabahListView{PageData: pd, Halaman: model.HalamanNasabah{Page: 1, Limit: 20}})
	harusStatus(t, rec, http.StatusOK)
	harusMemuat(t, rec.Body.String(), "Belum ada nasabah")

	rec = httptest.NewRecorder()
	r.Tampil(rec, httptest.NewRequest(http.MethodGet, "/", nil), "admin/jenis/list.html", http.StatusOK,
		jenisListView{PageData: pd, Filter: model.FilterJenis{Q: "zzz"}})
	harusStatus(t, rec, http.StatusOK)
	harusMemuat(t, rec.Body.String(), "Tidak ada jenis sampah yang cocok")

	rec = httptest.NewRecorder()
	r.Tampil(rec, httptest.NewRequest(http.MethodGet, "/", nil), "nasabah/layanan.html", http.StatusOK,
		layananView{PageData: model.PageData{User: userNasabah()}})
	harusStatus(t, rec, http.StatusOK)
	harusMemuat(t, rec.Body.String(), "Belum ada jenis sampah yang diterima")
}

// Halaman layanan untuk nasabah tidak boleh membocorkan harga jual/stok/HPP.
func TestLayananTanpaHargaJualDanStok(t *testing.T) {
	rec := siapkanMaster().kirim(userNasabah(), http.MethodGet, "/nasabah/layanan", nil)
	harusStatus(t, rec, http.StatusOK)
	body := rec.Body.String()
	for _, terlarang := range []string{"Rp 1.800", "12,5 kg", "16.250", "Harga jual"} {
		if strings.Contains(body, terlarang) {
			t.Errorf("halaman layanan memuat %q", terlarang)
		}
	}
}

// ---------------------------------------------------------------- hak akses

func TestMasterHakAkses(t *testing.T) {
	m := siapkanMaster()

	rec := m.kirim(model.User{}, http.MethodGet, "/admin/nasabah", nil)
	harusStatus(t, rec, http.StatusSeeOther)
	if got := rec.Header().Get("Location"); !strings.HasPrefix(got, "/login") {
		t.Fatalf("belum login harus ke /login, dapat %q", got)
	}

	for _, target := range []string{"/admin/nasabah", "/admin/jenis", "/admin/nasabah/7"} {
		rec = m.kirim(userNasabah(), http.MethodGet, target, nil)
		harusStatus(t, rec, http.StatusForbidden)
	}
	rec = m.kirim(userNasabah(), http.MethodPost, "/admin/nasabah/7/hapus", url.Values{})
	harusStatus(t, rec, http.StatusForbidden)
	if m.nasabah.dipanggil {
		t.Fatal("nasabah tidak boleh bisa menghapus lewat POST langsung")
	}

	rec = m.kirim(userAdmin(), http.MethodGet, "/nasabah/profil", nil)
	harusStatus(t, rec, http.StatusForbidden)
}

// ---------------------------------------------------------------- nasabah (admin)

func TestNasabahSimpanSukses(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah", url.Values{
		"nama": {"Siti"}, "no_telp": {"0812345678"}, "is_active": {"1"},
		"email": {"siti@example.com"}, "password": {"rahasia123"},
		// Field berikut tidak boleh terbaca (mass assignment).
		"saldo": {"999999"}, "no_induk": {"NSB-9999"},
	})
	harusRedirect(t, rec, "/admin/nasabah?ok=created")

	if m.nasabah.tambahIn != (model.NasabahInput{Nama: "Siti", NoTelp: "0812345678", Aktif: true}) {
		t.Errorf("input ke service salah: %+v", m.nasabah.tambahIn)
	}
	if m.nasabah.tambahAkun.Email != "siti@example.com" || m.nasabah.adminIDPakai != userAdmin().ID {
		t.Errorf("akun/admin salah: %+v admin=%d", m.nasabah.tambahAkun, m.nasabah.adminIDPakai)
	}
}

func TestNasabahSimpanTidakValid422(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah", url.Values{
		"nama": {""}, "alamat": {"Jl. Melati"}, "no_telp": {"12"},
		"email": {"siti@example.com"}, "password": {"pendek"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	body := rec.Body.String()
	harusMemuat(t, body, "Nama wajib diisi.", "Nomor telepon 6–20 karakter.", "Kata sandi 8–72",
		"Jl. Melati", `value="siti@example.com"`)
	if strings.Contains(body, "pendek") {
		t.Error("password tidak boleh dikirim balik ke form")
	}
	if m.nasabah.dipanggil {
		t.Error("service tidak boleh dipanggil bila validasi gagal")
	}
}

func TestNasabahSimpanEmailDobel422(t *testing.T) {
	m := siapkanMaster()
	m.nasabah.errTambah = &service.ValidasiError{Field: "email", Pesan: "Email sudah terdaftar."}
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah", url.Values{
		"nama": {"Siti"}, "email": {"siti@example.com"}, "password": {"rahasia123"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Email sudah terdaftar.", `value="Siti"`)
}

func TestNasabahUpdate(t *testing.T) {
	m := siapkanMaster()
	// Checkbox status tidak dicentang → nonaktif.
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah/7/edit", url.Values{
		"nama": {"Budi Santoso"}, "alamat": {"RT 03"},
	})
	harusRedirect(t, rec, "/admin/nasabah/7?ok=updated")
	if m.nasabah.ubahID != 7 || m.nasabah.ubahIn.Aktif || m.nasabah.ubahIn.Nama != "Budi Santoso" {
		t.Errorf("ubah salah: id=%d in=%+v", m.nasabah.ubahID, m.nasabah.ubahIn)
	}

	rec = m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah/7/edit", url.Values{"nama": {"  "}})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Nama wajib diisi.", "NSB-0007")
}

func TestNasabahIDTidakAda404(t *testing.T) {
	m := siapkanMaster()
	for _, target := range []string{"/admin/nasabah/99", "/admin/nasabah/abc", "/admin/nasabah/0/edit"} {
		rec := m.kirim(userAdmin(), http.MethodGet, target, nil)
		harusStatus(t, rec, http.StatusNotFound)
	}
}

func TestNasabahHapus(t *testing.T) {
	m := siapkanMaster()
	harusRedirect(t, m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah/7/hapus", url.Values{}),
		"/admin/nasabah?ok=deleted")

	m.nasabah.errHapus = model.ErrConflict
	harusRedirect(t, m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah/7/hapus", url.Values{}),
		"/admin/nasabah/7?err=conflict")

	m.nasabah.errHapus = model.ErrNotFound
	harusStatus(t, m.kirim(userAdmin(), http.MethodPost, "/admin/nasabah/7/hapus", url.Values{}),
		http.StatusNotFound)
}

// ---------------------------------------------------------------- profil (nasabah)

func TestProfilMemakaiIDDariSesi(t *testing.T) {
	m := siapkanMaster()
	u := userNasabah()
	rec := m.kirim(u, http.MethodPost, "/nasabah/profil", url.Values{
		"nama": {"Budi Baru"}, "alamat": {"RT 05"}, "no_telp": {"08123456"},
		// Upaya mengubah milik orang lain / status lewat form harus diabaikan.
		"nasabah_id": {"1"}, "id": {"1"}, "is_active": {"0"},
	})
	harusRedirect(t, rec, "/nasabah/profil?ok=profile")
	if m.nasabah.profilUser.ID != u.ID || *m.nasabah.profilUser.NasabahID != 7 {
		t.Errorf("profil harus memakai user dari sesi, dapat %+v", m.nasabah.profilUser)
	}
	if m.nasabah.profilIn != (model.ProfilInput{Nama: "Budi Baru", Alamat: "RT 05", NoTelp: "08123456"}) {
		t.Errorf("input profil salah: %+v", m.nasabah.profilIn)
	}
}

func TestProfilTidakValid422(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userNasabah(), http.MethodPost, "/nasabah/profil", url.Values{
		"nama": {""}, "no_telp": {"abc"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Nama wajib diisi.", `value="abc"`)
	if m.nasabah.dipanggil {
		t.Error("UbahProfil tidak boleh dipanggil bila validasi gagal")
	}
}

// ---------------------------------------------------------------- jenis sampah (admin)

func TestJenisSimpan(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/jenis", url.Values{
		"kode": {"alu"}, "nama": {"Aluminium"}, "kategori": {"terpilah"},
		"harga_beli": {"8000"}, "harga_jual": {"9500.50"}, "is_active": {"1"},
		"stok_kg": {"999"}, "nilai_stok": {"999"},
	})
	harusRedirect(t, rec, "/admin/jenis?ok=created")
	harap := model.JenisInput{Kode: "alu", Nama: "Aluminium", Kategori: "terpilah",
		HargaBeli: "8000", HargaJual: "9500.50", Aktif: true}
	if m.jenis.tambahIn != harap {
		t.Errorf("input salah: %+v", m.jenis.tambahIn)
	}
}

func TestJenisSimpanTidakValid422(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/jenis", url.Values{
		"kode": {"A B"}, "nama": {""}, "kategori": {"lain"}, "harga_beli": {"-1"}, "harga_jual": {"1.234"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Kode hanya boleh huruf dan angka", "Nama wajib diisi.",
		"Pilih kategori", "tidak boleh negatif", "maksimal 2 angka desimal", `value="A B"`)
	if m.jenis.dipanggil {
		t.Error("service tidak boleh dipanggil bila validasi gagal")
	}

	m.jenis.errTambah = &service.ValidasiError{Field: "kode", Pesan: "Kode sudah dipakai jenis lain."}
	rec = m.kirim(userAdmin(), http.MethodPost, "/admin/jenis", url.Values{
		"kode": {"KRD"}, "nama": {"Kardus"}, "kategori": {"terpilah"}, "harga_beli": {"1"}, "harga_jual": {"1"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Kode sudah dipakai jenis lain.")
}

func TestJenisUpdateDanHapus(t *testing.T) {
	m := siapkanMaster()
	rec := m.kirim(userAdmin(), http.MethodPost, "/admin/jenis/1/edit", url.Values{
		"kode": {"GANTI"}, "nama": {"Kardus Bekas"}, "kategori": {"terpilah"},
		"harga_beli": {"1400"}, "harga_jual": {"1900"},
	})
	harusRedirect(t, rec, "/admin/jenis?ok=updated")
	if m.jenis.ubahIn.Kode != "" || m.jenis.ubahIn.Aktif {
		t.Errorf("kode tidak boleh terbaca saat edit; status tak dicentang = nonaktif: %+v", m.jenis.ubahIn)
	}

	m.jenis.errUbah = &service.ValidasiError{Field: "kategori", Pesan: "Kategori tidak dapat diubah karena jenis ini sudah dipakai transaksi."}
	rec = m.kirim(userAdmin(), http.MethodPost, "/admin/jenis/1/edit", url.Values{
		"nama": {"Kardus"}, "kategori": {"campur"}, "harga_beli": {"1"}, "harga_jual": {"1"},
	})
	harusStatus(t, rec, http.StatusUnprocessableEntity)
	harusMemuat(t, rec.Body.String(), "Kategori tidak dapat diubah", `value="KRD" readonly`)

	harusRedirect(t, m.kirim(userAdmin(), http.MethodPost, "/admin/jenis/1/hapus", url.Values{}),
		"/admin/jenis?ok=deleted")
	m.jenis.errHapus = model.ErrConflict
	harusRedirect(t, m.kirim(userAdmin(), http.MethodPost, "/admin/jenis/1/hapus", url.Values{}),
		"/admin/jenis?err=conflict")
}

func TestJenisFilterDiteruskan(t *testing.T) {
	m := siapkanMaster()
	harusStatus(t, m.kirim(userAdmin(), http.MethodGet, "/admin/jenis?kategori=campur&q=plas&active=0", nil), http.StatusOK)
	if m.jenis.filter != (model.FilterJenis{Kategori: "campur", Q: "plas", Aktif: "0"}) {
		t.Errorf("filter salah: %+v", m.jenis.filter)
	}
}
