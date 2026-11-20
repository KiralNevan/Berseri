package handler

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/KiralNevan/Berseri/internal/model"
	"github.com/shopspring/decimal"
)

// Batas jumlah baris per form (aturan "items 1-50" di API.md).
const maksBarisGudang = 50

// lokasiWIBForm mengembalikan zona WIB (UTC+7).
func lokasiWIBForm() *time.Location {
	return time.FixedZone("WIB", 7*60*60)
}

// gudangDesimal mengubah teks form menjadi decimal.
// Menerima koma atau titik sebagai pemisah desimal ("1,5" = "1.5"),
// dan menolak lebih dari 2 angka di belakang koma.
func gudangDesimal(s string) (decimal.Decimal, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), ",", ".")
	if s == "" {
		return decimal.Zero, errors.New("angka wajib diisi")
	}
	d, err := decimal.NewFromString(s)
	if err != nil {
		return decimal.Zero, errors.New("format angka tidak valid")
	}
	if !d.Round(2).Equal(d) {
		return decimal.Zero, errors.New("maksimal 2 angka di belakang koma")
	}
	return d, nil
}

// gudangID mengubah teks menjadi id positif.
func gudangID(s string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(s), 10, 64)
	if err != nil || id <= 0 {
		return 0, errors.New("pilihan jenis sampah tidak valid")
	}
	return id, nil
}

// ---------------------------------------------------------------- pemilahan

// pemilahanDariForm membaca form POST /admin/pemilahan.
// Selalu mengembalikan PemilahanForm (isian mentah) supaya form bisa
// ditampilkan ulang dengan nilai lama walaupun ada error.
//
// Field: jenis_sampah_campur_id, berat_campur_kg, berat_residu_kg,
// jenis_sampah_id (berulang), berat_hasil_kg (berulang), keterangan.
func pemilahanDariForm(r *http.Request) (model.PemilahanForm, model.PemilahanInput, error) {
	var form model.PemilahanForm
	var in model.PemilahanInput

	if err := r.ParseForm(); err != nil {
		return form, in, errors.New("form tidak dapat dibaca")
	}

	form.JenisCampurID = r.PostFormValue("jenis_sampah_campur_id")
	form.BeratCampurKg = r.PostFormValue("berat_campur_kg")
	form.BeratResiduKg = r.PostFormValue("berat_residu_kg")
	form.Keterangan = strings.TrimSpace(r.PostFormValue("keterangan"))

	ids := r.PostForm["jenis_sampah_id"]
	berats := r.PostForm["berat_hasil_kg"]
	if len(ids) != len(berats) {
		return form, in, errors.New("data baris hasil tidak lengkap")
	}
	if len(ids) > maksBarisGudang {
		return form, in, fmt.Errorf("maksimal %d jenis hasil", maksBarisGudang)
	}
	for i := range ids {
		form.Hasil = append(form.Hasil, model.PemilahanHasilForm{JenisID: ids[i], BeratKg: berats[i]})
	}

	var err error
	if in.JenisCampurID, err = gudangID(form.JenisCampurID); err != nil {
		return form, in, errors.New("pilih jenis sampah campur yang diproses")
	}
	if in.BeratCampurKg, err = gudangDesimal(form.BeratCampurKg); err != nil {
		return form, in, fmt.Errorf("berat yang diproses: %w", err)
	}
	// Residu boleh kosong = 0.
	if strings.TrimSpace(form.BeratResiduKg) == "" {
		in.BeratResiduKg = decimal.Zero
	} else if in.BeratResiduKg, err = gudangDesimal(form.BeratResiduKg); err != nil {
		return form, in, fmt.Errorf("berat residu: %w", err)
	}
	if utf8.RuneCountInString(form.Keterangan) > 255 {
		return form, in, errors.New("keterangan maksimal 255 karakter")
	}
	in.Keterangan = form.Keterangan

	for i, h := range form.Hasil {
		jenisKosong := strings.TrimSpace(h.JenisID) == ""
		beratKosong := strings.TrimSpace(h.BeratKg) == ""
		if jenisKosong && beratKosong {
			continue // baris kosong dilewati
		}
		if jenisKosong || beratKosong {
			return form, in, fmt.Errorf("baris hasil %d belum lengkap", i+1)
		}
		id, err := gudangID(h.JenisID)
		if err != nil {
			return form, in, fmt.Errorf("baris hasil %d: %w", i+1, err)
		}
		berat, err := gudangDesimal(h.BeratKg)
		if err != nil {
			return form, in, fmt.Errorf("baris hasil %d: %w", i+1, err)
		}
		in.Hasil = append(in.Hasil, model.PemilahanHasilInput{JenisID: id, BeratKg: berat})
	}
	return form, in, nil
}

// ---------------------------------------------------------------- penjualan

// penjualanDariForm membaca form POST /admin/penjualan.
// `now` disuntikkan (bukan time.Now()) supaya mudah dites.
//
// Field: nama_pengepul, tanggal, jenis_sampah_id (berulang),
// berat_kg (berulang), harga_jual_kg (berulang, boleh kosong).
func penjualanDariForm(r *http.Request, now time.Time) (model.PenjualanForm, model.PenjualanInput, error) {
	var form model.PenjualanForm
	var in model.PenjualanInput

	if err := r.ParseForm(); err != nil {
		return form, in, errors.New("form tidak dapat dibaca")
	}

	form.NamaPengepul = strings.TrimSpace(r.PostFormValue("nama_pengepul"))
	form.Tanggal = strings.TrimSpace(r.PostFormValue("tanggal"))

	ids := r.PostForm["jenis_sampah_id"]
	berats := r.PostForm["berat_kg"]
	hargas := r.PostForm["harga_jual_kg"]
	if len(ids) != len(berats) || (len(hargas) != 0 && len(hargas) != len(ids)) {
		return form, in, errors.New("data baris penjualan tidak lengkap")
	}
	if len(ids) > maksBarisGudang {
		return form, in, fmt.Errorf("maksimal %d baris penjualan", maksBarisGudang)
	}
	for i := range ids {
		b := model.PenjualanBarisForm{JenisID: ids[i], BeratKg: berats[i]}
		if len(hargas) > 0 {
			b.HargaJualKg = hargas[i]
		}
		form.Baris = append(form.Baris, b)
	}

	n := utf8.RuneCountInString(form.NamaPengepul)
	if n < 1 || n > 100 {
		return form, in, errors.New("nama pengepul wajib diisi (maksimal 100 karakter)")
	}
	in.NamaPengepul = form.NamaPengepul

	tgl, err := gudangTanggal(form.Tanggal, now)
	if err != nil {
		return form, in, err
	}
	in.Tanggal = tgl

	for i, b := range form.Baris {
		jenisKosong := strings.TrimSpace(b.JenisID) == ""
		beratKosong := strings.TrimSpace(b.BeratKg) == ""
		if jenisKosong && beratKosong {
			continue
		}
		if jenisKosong || beratKosong {
			return form, in, fmt.Errorf("baris %d belum lengkap", i+1)
		}
		id, err := gudangID(b.JenisID)
		if err != nil {
			return form, in, fmt.Errorf("baris %d: %w", i+1, err)
		}
		berat, err := gudangDesimal(b.BeratKg)
		if err != nil {
			return form, in, fmt.Errorf("baris %d berat: %w", i+1, err)
		}
		baris := model.PenjualanBarisInput{JenisID: id, BeratKg: berat}
		if strings.TrimSpace(b.HargaJualKg) != "" {
			harga, err := gudangDesimal(b.HargaJualKg)
			if err != nil {
				return form, in, fmt.Errorf("baris %d harga jual: %w", i+1, err)
			}
			baris.HargaJualKg = decimal.NewNullDecimal(harga)
		}
		in.Baris = append(in.Baris, baris)
	}
	return form, in, nil
}

// gudangTanggal mengubah "YYYY-MM-DD" menjadi waktu transaksi.
// Kosong -> sekarang. Tanggal diisi -> tanggal itu dengan jam sekarang (WIB),
// agar urutan transaksi di hari yang sama tetap masuk akal.
// Tanggal tidak boleh lebih dari 7 hari ke depan.
func gudangTanggal(s string, now time.Time) (time.Time, error) {
	wib := lokasiWIBForm()
	now = now.In(wib)
	if s == "" {
		return now, nil
	}
	t, err := time.ParseInLocation("2006-01-02", s, wib)
	if err != nil {
		return time.Time{}, errors.New("format tanggal harus YYYY-MM-DD")
	}
	if t.After(now.AddDate(0, 0, 7)) {
		return time.Time{}, errors.New("tanggal tidak boleh lebih dari 7 hari ke depan")
	}
	return time.Date(t.Year(), t.Month(), t.Day(),
		now.Hour(), now.Minute(), now.Second(), 0, wib), nil
}
