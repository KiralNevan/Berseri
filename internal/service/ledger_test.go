package service

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/KiralNevan/Berseri/internal/repository"
	"github.com/shopspring/decimal"
)

// ledgerMemoryStore menyimulasikan tabel nasabah, jenis_sampah, setoran, mutasi_saldo,
// counters, dan pengaturan di memori untuk menguji seluruh invariant ledger.
type ledgerMemoryStore struct {
	nasabah  map[int64]model.Nasabah
	jenis    map[int64]model.JenisSampah
	setoran  map[int64]model.Setoran
	mutasi   []model.MutasiSaldo
	counters map[string]int64
	minSaldo decimal.Decimal
	iuranNom decimal.Decimal
	nextSet  int64
	nextMut  int64
}

func newLedgerMemoryStore() *ledgerMemoryStore {
	return &ledgerMemoryStore{
		nasabah:  map[int64]model.Nasabah{},
		jenis:    map[int64]model.JenisSampah{},
		setoran:  map[int64]model.Setoran{},
		counters: map[string]int64{},
		minSaldo: decimal.NewFromInt(10000),
		iuranNom: decimal.NewFromInt(15000),
	}
}

func (m *ledgerMemoryStore) Ambil(_ context.Context) (model.Pengaturan, error) {
	return model.Pengaturan{
		IuranNominal: m.iuranNom,
		MinSaldo:     m.minSaldo,
		MinSetoranKg: decimal.NewFromInt(1),
	}, nil
}

func (m *ledgerMemoryStore) Pratinjau(_ context.Context, _ repository.DBTX, nama string) (int64, error) {
	return m.counters[nama] + 1, nil
}

func (m *ledgerMemoryStore) Berikutnya(_ context.Context, _ repository.DBTX, nama string) (int64, error) {
	m.counters[nama]++
	return m.counters[nama], nil
}

func (m *ledgerMemoryStore) CariByID(_ context.Context, id int64) (model.Nasabah, error) {
	n, ok := m.nasabah[id]
	if !ok {
		return model.Nasabah{}, model.ErrNotFound
	}
	return n, nil
}

func (m *ledgerMemoryStore) GetForUpdate(_ context.Context, _ repository.DBTX, id int64) (model.Nasabah, error) {
	return m.CariByID(context.Background(), id)
}

func (m *ledgerMemoryStore) GetManyForUpdate(_ context.Context, _ repository.DBTX, ids []int64) ([]model.JenisSampah, error) {
	uniq := make([]int64, 0, len(ids))
	seen := map[int64]bool{}
	for _, id := range ids {
		if !seen[id] {
			seen[id] = true
			uniq = append(uniq, id)
		}
	}
	sort.Slice(uniq, func(i, j int) bool { return uniq[i] < uniq[j] })

	var out []model.JenisSampah
	for _, id := range uniq {
		j, ok := m.jenis[id]
		if !ok {
			return nil, model.ErrNotFound
		}
		out = append(out, j)
	}
	return out, nil
}

func (m *ledgerMemoryStore) Insert(_ context.Context, _ repository.DBTX, s model.Setoran) (int64, error) {
	m.nextSet++
	s.ID = m.nextSet
	m.setoran[s.ID] = s
	return s.ID, nil
}

func (m *ledgerMemoryStore) InsertDetail(_ context.Context, _ repository.DBTX, d model.SetoranDetail) error {
	s := m.setoran[d.SetoranID]
	s.Detail = append(s.Detail, d)
	m.setoran[d.SetoranID] = s
	return nil
}

func (m *ledgerMemoryStore) TambahStok(_ context.Context, _ repository.DBTX, jenisID int64, stokKg, nilaiStok decimal.Decimal) error {
	j, ok := m.jenis[jenisID]
	if !ok {
		return model.ErrNotFound
	}
	j.StokKg = stokKg
	j.NilaiStok = nilaiStok
	m.jenis[jenisID] = j
	return nil
}

func (m *ledgerMemoryStore) GetByID(_ context.Context, id int64) (model.Setoran, error) {
	s, ok := m.setoran[id]
	if !ok {
		return model.Setoran{}, model.ErrNotFound
	}
	return s, nil
}

func (m *ledgerMemoryStore) DaftarTerbaru(_ context.Context, _ int) ([]model.Setoran, error) {
	return nil, nil
}

func (m *ledgerMemoryStore) DaftarNasabahAktif(_ context.Context) ([]model.Nasabah, error) {
	return nil, nil
}

func (m *ledgerMemoryStore) DaftarJenisAktif(_ context.Context) ([]model.JenisSampah, error) {
	return nil, nil
}

// Implementasi MutasiWriter & IuranStore & MutasiStore pada memoryMutasiAdapter agar nama method `Insert` tidak bentrok.
type memoryMutasiAdapter struct {
	s *ledgerMemoryStore
}

func (a *memoryMutasiAdapter) Insert(_ context.Context, _ repository.DBTX, mut model.MutasiSaldo) (int64, error) {
	if mut.Tipe == model.MutasiIuranBulanan {
		for _, prev := range a.s.mutasi {
			if prev.NasabahID == mut.NasabahID && prev.Periode == mut.Periode && prev.Tipe == model.MutasiIuranBulanan {
				return 0, repository.ErrIuranSudahAda
			}
		}
	}
	a.s.nextMut++
	mut.ID = a.s.nextMut
	a.s.mutasi = append(a.s.mutasi, mut)
	return mut.ID, nil
}

func (a *memoryMutasiAdapter) UpdateSaldoNasabah(_ context.Context, _ repository.DBTX, nasabahID int64, saldo, tunggakan decimal.Decimal) error {
	n, ok := a.s.nasabah[nasabahID]
	if !ok {
		return model.ErrNotFound
	}
	n.Saldo = saldo
	n.Tunggakan = tunggakan
	a.s.nasabah[nasabahID] = n
	return nil
}

func (a *memoryMutasiAdapter) SudahIuran(_ context.Context, _ repository.DBTX, nasabahID int64, periode string) (bool, error) {
	for _, mut := range a.s.mutasi {
		if mut.NasabahID == nasabahID && mut.Periode == periode && mut.Tipe == model.MutasiIuranBulanan {
			return true, nil
		}
	}
	return false, nil
}

func (a *memoryMutasiAdapter) DaftarNasabahAktifIDs(_ context.Context, _ repository.DBTX) ([]int64, error) {
	var ids []int64
	for id, n := range a.s.nasabah {
		if n.Aktif {
			ids = append(ids, id)
		}
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids, nil
}

func (a *memoryMutasiAdapter) DaftarByNasabah(_ context.Context, nasabahID int64, _ model.FilterMutasi, _ *time.Location) ([]model.MutasiSaldo, int, error) {
	var out []model.MutasiSaldo
	for _, mut := range a.s.mutasi {
		if mut.NasabahID == nasabahID {
			out = append(out, mut)
		}
	}
	return out, len(out), nil
}

func (a *memoryMutasiAdapter) TotalBeratNasabah(_ context.Context, nasabahID int64) (decimal.Decimal, error) {
	total := decimal.Zero
	for _, st := range a.s.setoran {
		if st.NasabahID == nasabahID {
			for _, d := range st.Detail {
				total = total.Add(d.BeratKg)
			}
		}
	}
	return total, nil
}

func (a *memoryMutasiAdapter) SetoranNasabahRentang(_ context.Context, nasabahID int64, mulaiUTC, selesaiUTC time.Time) ([]repository.SetoranBeratTanggal, error) {
	var out []repository.SetoranBeratTanggal
	for _, st := range a.s.setoran {
		if st.NasabahID == nasabahID && !st.Tanggal.Before(mulaiUTC) && st.Tanggal.Before(selesaiUTC) {
			for _, d := range st.Detail {
				out = append(out, repository.SetoranBeratTanggal{Tanggal: st.Tanggal, BeratKg: d.BeratKg})
			}
		}
	}
	return out, nil
}

func (a *memoryMutasiAdapter) AktivitasTerakhirNasabah(_ context.Context, nasabahID int64, limit int) ([]model.AktivitasSetoran, error) {
	var out []model.AktivitasSetoran
	for _, st := range a.s.setoran {
		if st.NasabahID == nasabahID {
			out = append(out, model.AktivitasSetoran{ID: st.ID, NoSetoran: st.NoSetoran, Tanggal: st.Tanggal, TotalNilai: st.TotalNilai})
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out, nil
}

func assertDecEqual(t *testing.T, want string, got decimal.Decimal) {
	t.Helper()
	w := decimal.RequireFromString(want)
	if !got.Equal(w) {
		t.Fatalf("got %s, want %s", got.StringFixed(2), w.StringFixed(2))
	}
}

func setupLedgerServices(store *ledgerMemoryStore) (*SetoranService, *TabunganService, *IuranService, *memoryMutasiAdapter) {
	wib := time.FixedZone("WIB", 7*60*60)
	waktuTetap := func() time.Time { return time.Date(2026, 11, 2, 2, 15, 0, 0, time.UTC) }
	mut := &memoryMutasiAdapter{s: store}

	setoranSvc := &SetoranService{
		Tx:      txStub,
		Setoran: store,
		Nasabah: store,
		Sampah:  store,
		Mutasi:  mut,
		Counter: store,
		Loc:     wib,
		Now:     waktuTetap,
	}
	tabunganSvc := &TabunganService{
		Tx:         txStub,
		Nasabah:    store,
		Mutasi:     mut,
		Pengaturan: store,
		Loc:        wib,
		Now:        waktuTetap,
	}
	iuranSvc := &IuranService{
		Tx:         txStub,
		Nasabah:    store,
		Iuran:      mut,
		Pengaturan: store,
		Now:        waktuTetap,
	}
	return setoranSvc, tabunganSvc, iuranSvc, mut
}

func TestSetoran_PotongTunggakan_U01_U04(t *testing.T) {
	kasus := []struct {
		nama          string
		saldoAwal     string
		tunggakanAwal string
		beratKardus   string
		beratPET      string
		wantTotal     string
		wantPotong    string
		wantMasuk     string
		wantSaldo     string
		wantTunggakan string
		wantMutasiLen int
	}{
		{"U-01 tanpa tunggakan", "15000", "0", "5.5", "4.0", "21150", "0", "21150", "36150", "0", 1},
		{"U-02 setoran > tunggakan", "15000", "10000", "5.5", "4.0", "21150", "10000", "11150", "26150", "0", 2},
		{"U-03 setoran < tunggakan", "0", "10000", "1", "1.057", "5000", "5000", "0", "0", "5000", 2}, // pakai input valid di bawah
		{"U-04 setoran = tunggakan", "7000", "10000", "5", "1", "10000", "10000", "0", "7000", "0", 2},
	}
	// Sesuaikan U-03 agar berat valid 2 desimal: 5 kg KRD (6500)? Lebih mudah pakai 1 kg PET (3500) + 1.15 kg?
	// Untuk 5.000 pas: 1.00 kg KRD (1300) + ... atau ubah harga_beli KRD/PET khusus U-03: 5000 = 5 kg x 1000.
	for _, k := range kasus {
		t.Run(k.nama, func(t *testing.T) {
			store := newLedgerMemoryStore()
			store.nasabah[1] = model.Nasabah{
				ID: 1, NoInduk: "NSB-0001", Nama: "Budi",
				Saldo:     decimal.RequireFromString(k.saldoAwal),
				Tunggakan: decimal.RequireFromString(k.tunggakanAwal),
				Aktif:     true,
			}
			store.jenis[1] = model.JenisSampah{ID: 1, Kode: "KRD", Nama: "Kardus", HargaBeli: decimal.RequireFromString("1300"), Aktif: true}
			store.jenis[2] = model.JenisSampah{ID: 2, Kode: "PET", Nama: "Botol PET", HargaBeli: decimal.RequireFromString("3500"), Aktif: true}

			items := []model.SetoranItem{
				{JenisSampahID: 1, BeratKg: decimal.RequireFromString(k.beratKardus)},
				{JenisSampahID: 2, BeratKg: decimal.RequireFromString(k.beratPET)},
			}
			if k.nama == "U-03 setoran < tunggakan" {
				store.jenis[1] = model.JenisSampah{ID: 1, Kode: "PLC", Nama: "Campur", HargaBeli: decimal.RequireFromString("1000"), Aktif: true}
				items = []model.SetoranItem{{JenisSampahID: 1, BeratKg: decimal.RequireFromString("5")}}
			}

			setoranSvc, _, _, _ := setupLedgerServices(store)
			res, err := setoranSvc.CatatSetoran(context.Background(), model.SetoranInput{
				NasabahID: 1,
				Items:     items,
			}, 1)
			if err != nil {
				t.Fatalf("CatatSetoran: %v", err)
			}

			assertDecEqual(t, k.wantTotal, res.TotalNilai)
			assertDecEqual(t, k.wantPotong, res.PotonganTunggakan)
			assertDecEqual(t, k.wantMasuk, res.SaldoMasuk)
			assertDecEqual(t, k.wantSaldo, res.SaldoSesudah)
			assertDecEqual(t, k.wantTunggakan, res.TunggakanSesudah)
			if len(res.Mutasi) != k.wantMutasiLen {
				t.Fatalf("jumlah mutasi = %d, mau %d", len(res.Mutasi), k.wantMutasiLen)
			}
			if res.NoSetoran != "STR-20261102-0001" {
				t.Fatalf("no_setoran = %q, mau STR-20261102-0001", res.NoSetoran)
			}
		})
	}
}

func TestSetoran_Snapshot_Duplikat_Pembulatan_Counter(t *testing.T) {
	store := newLedgerMemoryStore()
	store.nasabah[1] = model.Nasabah{ID: 1, NoInduk: "NSB-0001", Nama: "Budi", Aktif: true}
	store.jenis[1] = model.JenisSampah{ID: 1, Kode: "KRD", Nama: "Kardus", HargaBeli: decimal.RequireFromString("1305.50"), Aktif: true}

	setoranSvc, _, _, _ := setupLedgerServices(store)

	// T3.3 Pratinjau tidak menaikkan counter.
	prev1, err := setoranSvc.PratinjauNomor(context.Background(), time.Time{})
	if err != nil || prev1 != "STR-20261102-0001" {
		t.Fatalf("pratinjau 1 = %q, err=%v", prev1, err)
	}
	prev2, _ := setoranSvc.PratinjauNomor(context.Background(), time.Time{})
	if prev2 != "STR-20261102-0001" {
		t.Fatalf("pratinjau mengubah counter: %q", prev2)
	}

	// U-26 duplikat jenis digabung + U-24 pembulatan half-up: (0.75 + 0.50) * 1305.50 = 1.25 * 1305.50 = 1631.875 -> 1631.88
	res, err := setoranSvc.CatatSetoran(context.Background(), model.SetoranInput{
		NasabahID: 1,
		Items: []model.SetoranItem{
			{JenisSampahID: 1, BeratKg: decimal.RequireFromString("0.75")},
			{JenisSampahID: 1, BeratKg: decimal.RequireFromString("0.50")},
		},
	}, 1)
	if err != nil {
		t.Fatalf("CatatSetoran: %v", err)
	}
	if len(res.Detail) != 1 {
		t.Fatalf("detail tidak digabung: len=%d", len(res.Detail))
	}
	assertDecEqual(t, "1.25", res.Detail[0].BeratKg)
	assertDecEqual(t, "1631.88", res.TotalNilai)

	// U-19 ubah harga master setelah setoran: snapshot tetap 1305.50.
	j := store.jenis[1]
	j.HargaBeli = decimal.RequireFromString("2000")
	store.jenis[1] = j

	tersimpan, _ := setoranSvc.Detail(context.Background(), res.ID)
	assertDecEqual(t, "1305.50", tersimpan.Detail[0].HargaPerKg)
}

func TestPenarikan_U05_U08(t *testing.T) {
	store := newLedgerMemoryStore()
	store.nasabah[1] = model.Nasabah{ID: 1, Saldo: decimal.RequireFromString("30000"), Aktif: true}
	_, tabunganSvc, _, _ := setupLedgerServices(store)

	// U-08 nominal 0 -> ValidasiError
	_, err := tabunganSvc.Tarik(context.Background(), 1, model.TarikInput{Nominal: decimal.Zero, Metode: "tunai"}, 1)
	var ve *ValidasiError
	if !errors.As(err, &ve) {
		t.Fatalf("expected ValidasiError, got %v", err)
	}

	// U-07 tarik melanggar batas (30.000 - 20.001 < 10.000) -> INSUFFICIENT_BALANCE
	_, err = tabunganSvc.Tarik(context.Background(), 1, model.TarikInput{
		Nominal: decimal.RequireFromString("20001"),
		Metode:  "tunai",
	}, 1)
	var ae *AppError
	if !errors.As(err, &ae) || ae.Code != "INSUFFICIENT_BALANCE" {
		t.Fatalf("expected INSUFFICIENT_BALANCE, got %v", err)
	}
	assertDecEqual(t, "30000", store.nasabah[1].Saldo)

	// U-05 tarik valid (30.000 - 20.000 = 10.000)
	mut, err := tabunganSvc.Tarik(context.Background(), 1, model.TarikInput{
		Nominal: decimal.RequireFromString("20000"),
		Metode:  "e-wallet",
	}, 1)
	if err != nil {
		t.Fatalf("Tarik valid: %v", err)
	}
	assertDecEqual(t, "-20000", mut.Nominal)
	assertDecEqual(t, "10000", store.nasabah[1].Saldo)

	// U-06 tarik tepat batas (20.000 - 10.000 = 10.000)
	store.nasabah[2] = model.Nasabah{ID: 2, Saldo: decimal.RequireFromString("20000"), Aktif: true}
	if _, err := tabunganSvc.Tarik(context.Background(), 2, model.TarikInput{
		Nominal: decimal.RequireFromString("10000"),
		Metode:  "bank",
	}, 1); err != nil {
		t.Fatalf("Tarik tepat batas: %v", err)
	}
	assertDecEqual(t, "10000", store.nasabah[2].Saldo)
}

func TestIuran_U09_U12_U23(t *testing.T) {
	store := newLedgerMemoryStore()
	store.nasabah[1] = model.Nasabah{ID: 1, Saldo: decimal.RequireFromString("20000"), Aktif: true}  // U-09 cukup
	store.nasabah[2] = model.Nasabah{ID: 2, Saldo: decimal.RequireFromString("5000"), Aktif: true}   // U-10 kurang
	store.nasabah[3] = model.Nasabah{ID: 3, Saldo: decimal.Zero, Aktif: true}                        // U-11 saldo 0
	store.nasabah[4] = model.Nasabah{ID: 4, Saldo: decimal.RequireFromString("50000"), Aktif: false} // U-23 nonaktif

	_, _, iuranSvc, _ := setupLedgerServices(store)

	ring1, err := iuranSvc.ProsesBulanan(context.Background(), "2026-11", nil)
	if err != nil {
		t.Fatalf("ProsesBulanan 1: %v", err)
	}
	if ring1.TotalNasabah != 3 || ring1.LunasPotongSaldo != 1 || ring1.MasukTunggakan != 2 || ring1.SudahDiprosesSebelumnya != 0 {
		t.Fatalf("ring1 = %+v", ring1)
	}
	assertDecEqual(t, "5000", store.nasabah[1].Saldo)
	assertDecEqual(t, "0", store.nasabah[1].Tunggakan)
	assertDecEqual(t, "0", store.nasabah[2].Saldo)
	assertDecEqual(t, "10000", store.nasabah[2].Tunggakan)
	assertDecEqual(t, "0", store.nasabah[3].Saldo)
	assertDecEqual(t, "15000", store.nasabah[3].Tunggakan)
	assertDecEqual(t, "50000", store.nasabah[4].Saldo) // nonaktif tidak dipotong

	// U-12 jalankan 2x periode sama -> idempoten
	ring2, err := iuranSvc.ProsesBulanan(context.Background(), "2026-11", nil)
	if err != nil {
		t.Fatalf("ProsesBulanan 2: %v", err)
	}
	if ring2.SudahDiprosesSebelumnya != 3 || !ring2.TotalDipotong.IsZero() {
		t.Fatalf("ring2 tidak idempoten: %+v", ring2)
	}
	assertDecEqual(t, "5000", store.nasabah[1].Saldo)
}

func TestRekonsiliasiSaldo_U20(t *testing.T) {
	store := newLedgerMemoryStore()
	store.nasabah[1] = model.Nasabah{ID: 1, NoInduk: "NSB-0001", Nama: "Budi", Aktif: true}
	store.jenis[1] = model.JenisSampah{ID: 1, Kode: "PET", Nama: "Botol PET", HargaBeli: decimal.RequireFromString("3500"), Aktif: true}

	setoranSvc, tabunganSvc, iuranSvc, _ := setupLedgerServices(store)

	// 1. Setoran 10 kg -> +35.000
	if _, err := setoranSvc.CatatSetoran(context.Background(), model.SetoranInput{
		NasabahID: 1,
		Items:     []model.SetoranItem{{JenisSampahID: 1, BeratKg: decimal.RequireFromString("10")}},
	}, 1); err != nil {
		t.Fatal(err)
	}
	// 2. Iuran bulanan -> -15.000 (saldo 20.000)
	if _, err := iuranSvc.ProsesBulanan(context.Background(), "2026-11", nil); err != nil {
		t.Fatal(err)
	}
	// 3. Iuran bulan berikutnya saldo 20.000 -> -15.000 (saldo 5.000), iuran lagi -> saldo 0, tunggakan 10.000
	if _, err := iuranSvc.ProsesBulanan(context.Background(), "2026-12", nil); err != nil {
		t.Fatal(err)
	}
	if _, err := iuranSvc.ProsesBulanan(context.Background(), "2027-01", nil); err != nil {
		t.Fatal(err)
	}
	// 4. Setoran lagi 10 kg (35.000): potong tunggakan 10.000, masuk saldo 25.000
	if _, err := setoranSvc.CatatSetoran(context.Background(), model.SetoranInput{
		NasabahID: 1,
		Items:     []model.SetoranItem{{JenisSampahID: 1, BeratKg: decimal.RequireFromString("10")}},
	}, 1); err != nil {
		t.Fatal(err)
	}
	// 5. Tarik 10.000 -> sisa 15.000
	if _, err := tabunganSvc.Tarik(context.Background(), 1, model.TarikInput{
		Nominal: decimal.RequireFromString("10000"),
		Metode:  "tunai",
	}, 1); err != nil {
		t.Fatal(err)
	}

	var sumNominal decimal.Decimal
	var lastTunggakan decimal.Decimal
	for _, m := range store.mutasi {
		if m.NasabahID == 1 {
			sumNominal = sumNominal.Add(m.Nominal)
			lastTunggakan = m.TunggakanAkhir
		}
	}

	if !sumNominal.Equal(store.nasabah[1].Saldo) {
		t.Fatalf("rekonsiliasi gagal: SUM(nominal)=%s != saldo=%s", sumNominal.StringFixed(2), store.nasabah[1].Saldo.StringFixed(2))
	}
	if !lastTunggakan.Equal(store.nasabah[1].Tunggakan) {
		t.Fatalf("tunggakan tidak konsisten: mutasi=%s != nasabah=%s", lastTunggakan.StringFixed(2), store.nasabah[1].Tunggakan.StringFixed(2))
	}
	assertDecEqual(t, "15000", store.nasabah[1].Saldo)
	assertDecEqual(t, "0", store.nasabah[1].Tunggakan)
}
