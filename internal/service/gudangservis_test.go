package service

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

type fakeStore struct {
	stok      map[int64]model.StokGudang
	counters  map[string]int64
	pemilahan []model.Pemilahan
	pemDetail []model.PemilahanDetail
	penjualan []model.Penjualan
	penDetail []model.PenjualanDetail

	lockCalls      [][]int64 // riwayat id yang dikunci (untuk cek urutan)
	gagalSetStokID int64     // bila != 0, SetStok untuk id ini error
}

type snapshot struct {
	stok      map[int64]model.StokGudang
	counters  map[string]int64
	pemilahan []model.Pemilahan
	pemDetail []model.PemilahanDetail
	penjualan []model.Penjualan
	penDetail []model.PenjualanDetail
}

func (f *fakeStore) ambil() snapshot {
	s := snapshot{stok: map[int64]model.StokGudang{}, counters: map[string]int64{}}
	for k, v := range f.stok {
		s.stok[k] = v
	}
	for k, v := range f.counters {
		s.counters[k] = v
	}
	s.pemilahan = append(s.pemilahan, f.pemilahan...)
	s.pemDetail = append(s.pemDetail, f.pemDetail...)
	s.penjualan = append(s.penjualan, f.penjualan...)
	s.penDetail = append(s.penDetail, f.penDetail...)
	return s
}

func (f *fakeStore) pulihkan(s snapshot) {
	f.stok, f.counters = s.stok, s.counters
	f.pemilahan, f.pemDetail, f.penjualan, f.penDetail = s.pemilahan, s.pemDetail, s.penjualan, s.penDetail
}

// tx meniru WithTx: bila fn error, semua perubahan dikembalikan.
func (f *fakeStore) tx(ctx context.Context, fn func(db repository.DBTX) error) error {
	snap := f.ambil()
	if err := fn(nil); err != nil {
		f.pulihkan(snap)
		return err
	}
	return nil
}

func (f *fakeStore) LockStok(_ context.Context, _ repository.DBTX, ids []int64) ([]model.StokGudang, error) {
	f.lockCalls = append(f.lockCalls, append([]int64(nil), ids...))
	var out []model.StokGudang
	for _, id := range ids {
		if s, ok := f.stok[id]; ok {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f *fakeStore) ListStok(_ context.Context, _ repository.DBTX, _, kategori string) ([]model.StokGudang, error) {
	var out []model.StokGudang
	for _, s := range f.stok {
		if kategori == "" || s.Kategori == kategori {
			out = append(out, s)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (f *fakeStore) SetStok(_ context.Context, _ repository.DBTX, id int64, stokKg, nilai decimal.Decimal) error {
	if f.gagalSetStokID == id {
		return errors.New("disk penuh")
	}
	s := f.stok[id]
	s.StokKg, s.NilaiStok = stokKg, nilai
	f.stok[id] = s
	return nil
}

func (f *fakeStore) NomorBerikutnya(_ context.Context, _ repository.DBTX, nama string) (int64, error) {
	f.counters[nama]++
	return f.counters[nama], nil
}

func (f *fakeStore) InsertPemilahan(_ context.Context, _ repository.DBTX, p model.Pemilahan) (int64, error) {
	p.ID = int64(len(f.pemilahan) + 1)
	f.pemilahan = append(f.pemilahan, p)
	return p.ID, nil
}
func (f *fakeStore) InsertPemilahanDetail(_ context.Context, _ repository.DBTX, d model.PemilahanDetail) error {
	f.pemDetail = append(f.pemDetail, d)
	return nil
}
func (f *fakeStore) CountPemilahan(context.Context, repository.DBTX) (int, error) {
	return len(f.pemilahan), nil
}
func (f *fakeStore) ListPemilahan(context.Context, repository.DBTX, int, int) ([]model.Pemilahan, error) {
	return f.pemilahan, nil
}
func (f *fakeStore) InsertPenjualan(_ context.Context, _ repository.DBTX, p model.Penjualan) (int64, error) {
	p.ID = int64(len(f.penjualan) + 1)
	f.penjualan = append(f.penjualan, p)
	return p.ID, nil
}
func (f *fakeStore) InsertPenjualanDetail(_ context.Context, _ repository.DBTX, d model.PenjualanDetail) error {
	f.penDetail = append(f.penDetail, d)
	return nil
}
func (f *fakeStore) CountPenjualan(context.Context, repository.DBTX) (int, error) {
	return len(f.penjualan), nil
}
func (f *fakeStore) ListPenjualan(context.Context, repository.DBTX, int, int) ([]model.Penjualan, error) {
	return f.penjualan, nil
}
func (f *fakeStore) GetPenjualan(_ context.Context, _ repository.DBTX, id int64) (model.Penjualan, error) {
	for _, p := range f.penjualan {
		if p.ID == id {
			return p, nil
		}
	}
	return model.Penjualan{}, model.ErrNotFound
}

// stokAwal: campur 100 kg (Rp100.000); PET 120 kg (Rp156.000, avg 1.300);
// HDPE 10 kg (Rp12.000); PP kosong.
func stokAwal() *fakeStore {
	return &fakeStore{
		counters: map[string]int64{},
		stok: map[int64]model.StokGudang{
			1: {ID: 1, Kode: "PLC", Nama: "Plastik Campur", Kategori: "campur", StokKg: dec("100"), NilaiStok: dec("100000")},
			2: {ID: 2, Kode: "PET", Nama: "Botol PET", Kategori: "terpilah", HargaJual: dec("1800"), StokKg: dec("120"), NilaiStok: dec("156000")},
			3: {ID: 3, Kode: "HDP", Nama: "HDPE", Kategori: "terpilah", HargaJual: dec("1500"), StokKg: dec("10"), NilaiStok: dec("12000")},
			4: {ID: 4, Kode: "PP", Nama: "Plastik PP", Kategori: "terpilah", HargaJual: dec("1200")},
		},
	}
}

func waktuTetap() time.Time { return time.Date(2026, 11, 18, 3, 0, 0, 0, time.UTC) }

func layananPemilahan(f *fakeStore) *PemilahanService {
	return &PemilahanService{Tx: f.tx, Store: f, Now: waktuTetap}
}
func layananPenjualan(f *fakeStore) *PenjualanService {
	return &PenjualanService{Tx: f.tx, Store: f, Now: waktuTetap}
}

func cekStok(t *testing.T, f *fakeStore, id int64, kg, nilai string) {
	t.Helper()
	s := f.stok[id]
	if !s.StokKg.Equal(dec(kg)) || !s.NilaiStok.Equal(dec(nilai)) {
		t.Errorf("stok id %d = %s kg / %s, harapan %s kg / %s", id, s.StokKg, s.NilaiStok, kg, nilai)
	}
}

// ---------------------------------------------------------------- pemilahan

func inputPemilahanSvc() model.PemilahanInput {
	return model.PemilahanInput{
		JenisCampurID: 1,
		BeratCampurKg: dec("50"),
		BeratResiduKg: dec("5"),
		Keterangan:    "pilah rutin",
		Hasil: []model.PemilahanHasilInput{
			{JenisID: 4, BeratKg: dec("10")}, // sengaja tidak urut id
			{JenisID: 2, BeratKg: dec("20")},
			{JenisID: 3, BeratKg: dec("15")},
		},
	}
}

func TestPemilahanService_Sukses(t *testing.T) {
	f := stokAwal()
	got, err := layananPemilahan(f).Catat(context.Background(), inputPemilahanSvc(), 7)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if got.ID != 1 || !got.NilaiCampur.Equal(dec("50000")) || len(got.Detail) != 3 {
		t.Errorf("hasil salah: %+v", got)
	}
	if got.CreatedBy == nil || *got.CreatedBy != 7 {
		t.Errorf("created_by harus 7")
	}
	// campur: 100-50 = 50 kg, 100000-50000 = 50000
	cekStok(t, f, 1, "50", "50000")
	// PP (id 4) 0+10 kg, alokasi 10/45*50000 = 11111.11 (item terakhir menyerap sisa:
	// urutan input 4,2,3 -> id 3 mengambil sisa)
	total := decimal.Zero
	for _, d := range f.pemDetail {
		total = total.Add(d.NilaiAlokasi)
	}
	if !total.Equal(dec("50000")) {
		t.Errorf("total alokasi %s, harapan 50000", total)
	}
	if !f.stok[2].StokKg.Equal(dec("140")) {
		t.Errorf("stok PET %s, harapan 140", f.stok[2].StokKg)
	}
	// Invarian: total nilai seluruh gudang tidak berubah (hanya berpindah jenis).
	semua := decimal.Zero
	for _, s := range f.stok {
		semua = semua.Add(s.NilaiStok)
	}
	if !semua.Equal(dec("268000")) { // 100000 + 156000 + 12000
		t.Errorf("total nilai gudang %s, harapan 268000 (nilai hanya berpindah)", semua)
	}
}

func TestPemilahanService_KunciUrutIdAsc(t *testing.T) {
	f := stokAwal()
	if _, err := layananPemilahan(f).Catat(context.Background(), inputPemilahanSvc(), 7); err != nil {
		t.Fatal(err)
	}
	if len(f.lockCalls) != 1 {
		t.Fatalf("LockStok dipanggil %d kali, harapan 1", len(f.lockCalls))
	}
	want := []int64{1, 2, 3, 4}
	for i, id := range f.lockCalls[0] {
		if id != want[i] {
			t.Fatalf("urutan kunci %v, harapan %v (id ASC)", f.lockCalls[0], want)
		}
	}
}

func TestPemilahanService_GagalValidasiTidakMengubahApaPun(t *testing.T) {
	f := stokAwal()
	in := inputPemilahanSvc()
	in.BeratCampurKg = dec("500") // melebihi stok
	_, err := layananPemilahan(f).Catat(context.Background(), in, 7)
	if _, ok := PesanGudang(err); !ok || !errors.Is(err, ErrPemilahanStokKurang) {
		t.Fatalf("harapan ErrPemilahanStokKurang (422), dapat %v", err)
	}
	if len(f.pemilahan) != 0 || len(f.pemDetail) != 0 {
		t.Errorf("tidak boleh ada data tersimpan")
	}
	cekStok(t, f, 1, "100", "100000")
}

func TestPemilahanService_RollbackBilaSimpanGagalDiTengah(t *testing.T) {
	f := stokAwal()
	f.gagalSetStokID = 3 // gagal saat mengubah stok HDPE (setelah header & detail tersimpan)
	_, err := layananPemilahan(f).Catat(context.Background(), inputPemilahanSvc(), 7)
	if err == nil {
		t.Fatal("harapan error")
	}
	if _, ok := PesanGudang(err); ok {
		t.Errorf("error infrastruktur tidak boleh dianggap error validasi (422)")
	}
	if len(f.pemilahan) != 0 || len(f.pemDetail) != 0 {
		t.Errorf("rollback gagal: header/detail masih ada")
	}
	cekStok(t, f, 1, "100", "100000")
	cekStok(t, f, 2, "120", "156000")
}

// ---------------------------------------------------------------- penjualan

func inputPenjualanSvc() model.PenjualanInput {
	return model.PenjualanInput{
		NamaPengepul: "CV Maju Jaya",
		Tanggal:      waktuTetap(),
		Baris: []model.PenjualanBarisInput{
			{JenisID: 2, BeratKg: dec("116"), HargaJualKg: decimal.NewNullDecimal(dec("1800"))},
		},
	}
}

func TestPenjualanService_Sukses_U17(t *testing.T) {
	f := stokAwal()
	got, err := layananPenjualan(f).Catat(context.Background(), inputPenjualanSvc(), 7)
	if err != nil {
		t.Fatalf("tidak boleh error: %v", err)
	}
	if got.NoFaktur != "INV-20261118-0001" {
		t.Errorf("faktur %s", got.NoFaktur)
	}
	if !got.TotalNilai.Equal(dec("208800")) || !got.TotalHPP.Equal(dec("150800")) || !got.TotalLaba.Equal(dec("58000")) {
		t.Errorf("total %s / %s / %s", got.TotalNilai, got.TotalHPP, got.TotalLaba)
	}
	cekStok(t, f, 2, "4", "5200") // sesuai TESTING.md §3.4
	d := f.penDetail[0]
	if !d.HargaBeliRata2.Equal(dec("1300")) || !d.HPP.Equal(dec("150800")) {
		t.Errorf("snapshot detail salah: %+v", d)
	}
}

func TestPenjualanService_NomorFakturUrutPerHari(t *testing.T) {
	f := stokAwal()
	svc := layananPenjualan(f)
	for i, want := range []string{"INV-20261118-0001", "INV-20261118-0002"} {
		in := inputPenjualanSvc()
		in.Baris[0].BeratKg = dec("1")
		got, err := svc.Catat(context.Background(), in, 7)
		if err != nil || got.NoFaktur != want {
			t.Fatalf("penjualan %d: faktur %q err %v, harapan %q", i+1, got.NoFaktur, err, want)
		}
	}
	// hari berbeda -> nomor urut mulai lagi dari 0001
	in := inputPenjualanSvc()
	in.Tanggal = time.Date(2026, 11, 19, 3, 0, 0, 0, time.UTC)
	in.Baris[0].BeratKg = dec("1")
	got, err := svc.Catat(context.Background(), in, 7)
	if err != nil || got.NoFaktur != "INV-20261119-0001" {
		t.Errorf("faktur %q err %v", got.NoFaktur, err)
	}
}

func TestPenjualanService_StokKurangTidakMengubahApaPun(t *testing.T) {
	f := stokAwal()
	in := inputPenjualanSvc()
	in.Baris[0].BeratKg = dec("121")
	_, err := layananPenjualan(f).Catat(context.Background(), in, 7)
	if !errors.Is(err, ErrPenjualanStokKurang) {
		t.Fatalf("harapan stok kurang, dapat %v", err)
	}
	if _, ok := PesanGudang(err); !ok {
		t.Errorf("harus dikenali sebagai error 422")
	}
	if len(f.penjualan) != 0 || len(f.counters) != 0 {
		t.Errorf("tidak boleh ada faktur maupun counter yang bertambah")
	}
	cekStok(t, f, 2, "120", "156000")
}

func TestPenjualanService_RollbackMengembalikanCounterDanStok(t *testing.T) {
	f := stokAwal()
	f.gagalSetStokID = 2
	_, err := layananPenjualan(f).Catat(context.Background(), inputPenjualanSvc(), 7)
	if err == nil {
		t.Fatal("harapan error")
	}
	if len(f.penjualan) != 0 || len(f.penDetail) != 0 {
		t.Errorf("rollback gagal: faktur masih ada")
	}
	if f.counters["faktur:20261118"] != 0 {
		t.Errorf("counter harus kembali 0 (tidak ada nomor bolong), dapat %d", f.counters["faktur:20261118"])
	}
	cekStok(t, f, 2, "120", "156000")
	// Setelah gagal, penjualan berikutnya tetap mendapat nomor 0001.
	f.gagalSetStokID = 0
	got, err := layananPenjualan(f).Catat(context.Background(), inputPenjualanSvc(), 7)
	if err != nil || got.NoFaktur != "INV-20261118-0001" {
		t.Errorf("faktur %q err %v", got.NoFaktur, err)
	}
}

func TestPenjualanService_Detail_TidakAdaMengembalikanNotFound(t *testing.T) {
	f := stokAwal()
	_, err := layananPenjualan(f).Detail(context.Background(), 99)
	if !errors.Is(err, model.ErrNotFound) {
		t.Errorf("harapan ErrNotFound, dapat %v", err)
	}
}

// ---------------------------------------------------------------- stok & util

func TestStokService_DaftarDanKPI(t *testing.T) {
	f := stokAwal()
	svc := &StokService{Store: f}
	h, err := svc.Daftar(context.Background(), "", "")
	if err != nil {
		t.Fatal(err)
	}
	if h.JumlahJenis != 4 || !h.TotalKg.Equal(dec("230")) || !h.TotalNilai.Equal(dec("268000")) {
		t.Errorf("KPI salah: %d jenis, %s kg, %s", h.JumlahJenis, h.TotalKg, h.TotalNilai)
	}
	// kategori tidak dikenal dianggap "semua"
	h, _ = svc.Daftar(context.Background(), "", "ngawur")
	if h.JumlahJenis != 4 {
		t.Errorf("kategori ngawur harus dianggap semua, dapat %d jenis", h.JumlahJenis)
	}
	h, _ = svc.Daftar(context.Background(), "", "campur")
	if h.JumlahJenis != 1 {
		t.Errorf("filter campur: %d jenis, harapan 1", h.JumlahJenis)
	}
}

func TestStokService_PilihanMemisahkanKategori(t *testing.T) {
	c, tp, err := (&StokService{Store: stokAwal()}).Pilihan(context.Background())
	if err != nil || len(c) != 1 || len(tp) != 3 {
		t.Errorf("campur=%d terpilah=%d err=%v", len(c), len(tp), err)
	}
}

func TestHitungPaging(t *testing.T) {
	kasus := []struct{ halaman, total, offset, totalHal, aktif int }{
		{1, 0, 0, 1, 1},
		{1, 25, 0, 3, 1},
		{3, 25, 20, 3, 3},
		{99, 25, 20, 3, 3}, // melebihi -> halaman terakhir
		{0, 25, 0, 3, 1},   // <1 -> halaman 1
	}
	for _, k := range kasus {
		off, p := hitungPaging(k.halaman, k.total)
		if off != k.offset || p.TotalHalaman != k.totalHal || p.Halaman != k.aktif {
			t.Errorf("hitungPaging(%d,%d) = %d,%+v", k.halaman, k.total, off, p)
		}
	}
}

func TestPesanGudang(t *testing.T) {
	if pesan, ok := PesanGudang(fmt.Errorf("%w untuk Botol PET", ErrPenjualanStokKurang)); !ok || pesan != "Stok tidak mencukupi untuk Botol PET" {
		t.Errorf("pesan %q ok=%v", pesan, ok)
	}
	if _, ok := PesanGudang(errors.New("koneksi putus")); ok {
		t.Errorf("error acak tidak boleh dianggap aturan bisnis")
	}
	if _, ok := PesanGudang(nil); ok {
		t.Errorf("nil bukan error")
	}
}

func TestGudang_InvarianLabaHeaderDanStokTidakNegatif(t *testing.T) {
	ctx := context.Background()
	f := stokAwal()

	if _, err := layananPemilahan(f).Catat(ctx, inputPemilahanSvc(), 7); err != nil {
		t.Fatalf("pemilahan: %v", err)
	}

	in := model.PenjualanInput{
		NamaPengepul: "CV Maju Jaya",
		Tanggal:      waktuTetap(),
		Baris: []model.PenjualanBarisInput{
			{JenisID: 2, BeratKg: dec("33.333"), HargaJualKg: decimal.NewNullDecimal(dec("1800"))},
			{JenisID: 3, BeratKg: dec("7.5"), HargaJualKg: decimal.NewNullDecimal(dec("1500"))},
			{JenisID: 4, BeratKg: dec("10"), HargaJualKg: decimal.NewNullDecimal(dec("1200"))}, // habiskan stok PP
		},
	}
	p, err := layananPenjualan(f).Catat(ctx, in, 7)
	if err != nil {
		t.Fatalf("penjualan: %v", err)
	}
	if len(f.penDetail) != 3 {
		t.Fatalf("detail = %d, harapan 3", len(f.penDetail))
	}

	var nilai, hpp, laba decimal.Decimal
	for _, d := range f.penDetail {
		nilai = nilai.Add(d.Subtotal)
		hpp = hpp.Add(d.HPP)
		laba = laba.Add(d.Laba)
	}
	if !p.TotalNilai.Equal(nilai) || !p.TotalHPP.Equal(hpp) || !p.TotalLaba.Equal(laba) {
		t.Errorf("header %s/%s/%s != jumlah detail %s/%s/%s",
			p.TotalNilai, p.TotalHPP, p.TotalLaba, nilai, hpp, laba)
	}
	for id, s := range f.stok {
		if s.StokKg.IsNegative() || s.NilaiStok.IsNegative() {
			t.Errorf("stok id %d negatif: %s kg / %s", id, s.StokKg, s.NilaiStok)
		}
	}
}
