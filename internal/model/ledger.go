package model

import (
	"html/template"
	"time"

	"github.com/shopspring/decimal"
)

// Tipe mutasi saldo (harus cocok dengan ENUM di tabel `mutasi_saldo`).
const (
	MutasiSetoran        = "setoran"
	MutasiTarik          = "tarik"
	MutasiIuranBulanan   = "iuran_bulanan"
	MutasiBayarTunggakan = "bayar_tunggakan"
)

// Metode penarikan saldo (CHECK constraint di tabel `mutasi_saldo`).
const (
	MetodeTunai   = "tunai"
	MetodeBank    = "bank"
	MetodeEWallet = "e-wallet"
)

// Setoran adalah header transaksi setoran sampah nasabah (tabel `setoran`).
type Setoran struct {
	ID                int64
	NasabahID         int64
	NasabahNoInduk    string
	NasabahNama       string
	NoSetoran         string
	TotalNilai        decimal.Decimal
	PotonganTunggakan decimal.Decimal
	SaldoMasuk        decimal.Decimal
	SaldoSebelum      decimal.Decimal
	SaldoSesudah      decimal.Decimal
	TunggakanSebelum  decimal.Decimal
	TunggakanSesudah  decimal.Decimal
	Catatan           string
	Tanggal           time.Time
	CreatedBy         *int64
	Detail            []SetoranDetail
	Mutasi            []MutasiSaldo
}

// SetoranDetail adalah satu baris snapshot jenis sampah pada setoran (`setoran_detail`).
type SetoranDetail struct {
	ID         int64
	SetoranID  int64
	JenisID    int64
	JenisKode  string
	JenisNama  string
	BeratKg    decimal.Decimal
	HargaPerKg decimal.Decimal
	Subtotal   decimal.Decimal
}

// SetoranItem adalah satu baris input setoran yang sudah tervalidasi.
type SetoranItem struct {
	JenisSampahID int64
	BeratKg       decimal.Decimal
}

// SetoranInput adalah input tervalidasi untuk mencatat setoran baru.
type SetoranInput struct {
	NasabahID int64
	Tanggal   time.Time
	Items     []SetoranItem
	Catatan   string
}

// JenisIDs mengembalikan daftar ID jenis sampah yang terlibat pada input setoran.
func (in SetoranInput) JenisIDs() []int64 {
	ids := make([]int64, 0, len(in.Items))
	for _, it := range in.Items {
		ids = append(ids, it.JenisSampahID)
	}
	return ids
}

// SetoranBarisForm adalah satu baris input mentah dari form HTML setoran.
type SetoranBarisForm struct {
	JenisID string
	BeratKg string
}

// SetoranForm menyimpan nilai mentah form setoran agar bisa dirender ulang saat error 422.
type SetoranForm struct {
	NasabahID string
	Tanggal   string
	Catatan   string
	Baris     []SetoranBarisForm
}

// SetoranRingkasan menyimpan ringkasan perhitungan server untuk ditampilkan di panel kanan form.
type SetoranRingkasan struct {
	TotalNilai        decimal.Decimal
	PotonganTunggakan decimal.Decimal
	SaldoMasuk        decimal.Decimal
	SaldoSebelum      decimal.Decimal
	SaldoSesudah      decimal.Decimal
	TunggakanSebelum  decimal.Decimal
	TunggakanSesudah  decimal.Decimal
}

// MutasiSaldo merepresentasikan satu baris ledger buku tabungan (`mutasi_saldo`).
type MutasiSaldo struct {
	ID             int64
	NasabahID      int64
	Tipe           string
	Nominal        decimal.Decimal
	SaldoAkhir     decimal.Decimal
	TunggakanAkhir decimal.Decimal
	Periode        string
	Metode         string
	RefType        string
	RefID          *int64
	Keterangan     string
	CreatedAt      time.Time
}

// LabelTipe mengubah kode tipe mutasi menjadi teks ramah pengguna.
func (m MutasiSaldo) LabelTipe() string {
	switch m.Tipe {
	case MutasiSetoran:
		return "Setoran"
	case MutasiTarik:
		return "Penarikan"
	case MutasiIuranBulanan:
		return "Iuran bulanan"
	case MutasiBayarTunggakan:
		return "Bayar tunggakan"
	default:
		return m.Tipe
	}
}

// LabelMetode mengubah kode metode menjadi teks tampilan.
func (m MutasiSaldo) LabelMetode() string {
	switch m.Metode {
	case MetodeTunai:
		return "Tunai"
	case MetodeBank:
		return "Transfer Bank"
	case MetodeEWallet:
		return "E-Wallet"
	default:
		return m.Metode
	}
}

// FilterMutasi adalah parameter filter buku tabungan (query string).
type FilterMutasi struct {
	Bulan string // YYYY-MM, kosong = semua
	Tipe  string // setoran|tarik|iuran_bulanan|bayar_tunggakan, kosong = semua
	Page  int
	Limit int
}

// HalamanMutasi adalah hasil paginasi riwayat mutasi saldo.
type HalamanMutasi struct {
	Data  []MutasiSaldo
	Total int
	Page  int
	Limit int
}

// TotalHalaman menghitung jumlah halaman minimal 1.
func (h HalamanMutasi) TotalHalaman() int {
	if h.Limit <= 0 || h.Total == 0 {
		return 1
	}
	return (h.Total + h.Limit - 1) / h.Limit
}

// TarikInput adalah input tervalidasi untuk penarikan saldo.
type TarikInput struct {
	Nominal    decimal.Decimal
	Metode     string
	Keterangan string
}

// TarikForm adalah isian mentah form penarikan agar dipertahankan saat 422.
type TarikForm struct {
	Nominal    string
	Metode     string
	Keterangan string
}

// IuranRingkasan adalah hasil eksekusi proses iuran bulanan idempoten (API.md §11.1).
type IuranRingkasan struct {
	Periode                 string          `json:"periode"`
	TotalNasabah            int             `json:"total_nasabah"`
	LunasPotongSaldo        int             `json:"lunas_potong_saldo"`
	MasukTunggakan          int             `json:"masuk_tunggakan"`
	SudahDiprosesSebelumnya int             `json:"sudah_diproses_sebelumnya"`
	TotalDipotong           decimal.Decimal `json:"total_dipotong"`
	TotalTunggakanBaru      decimal.Decimal `json:"total_tunggakan_baru"`
}

// KontribusiBulan adalah satu titik grafik kontribusi sampah nasabah per bulan (kg).
type KontribusiBulan struct {
	Bulan int
	Label string
	Berat decimal.Decimal
}

// AktivitasSetoran adalah ringkasan satu setoran terakhir untuk beranda nasabah.
type AktivitasSetoran struct {
	ID                int64
	NoSetoran         string
	Tanggal           time.Time
	RingkasJenis      string
	TotalBeratKg      decimal.Decimal
	TotalNilai        decimal.Decimal
	PotonganTunggakan decimal.Decimal
	SaldoMasuk        decimal.Decimal
}

// NasabahBerandaView adalah data halaman /nasabah/beranda (T3.9, DESIGN.md §6.3).
type NasabahBerandaView struct {
	PageData
	Nasabah         Nasabah
	TanggalHariIni  time.Time
	TotalSampahKg   decimal.Decimal
	Tahun           int
	DaftarTahun     []int
	SeriKontribusi  []KontribusiBulan
	ChartKontribusi template.JS
	Aktivitas       []AktivitasSetoran
}
