package handler

import (
	"bytes"
	"html/template"
	"log/slog"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/shopspring/decimal"
)

type Renderer struct {
	Dir   string
	Loc   *time.Location
	funcs template.FuncMap
}

func NewRenderer(dir string, loc *time.Location) *Renderer {
	if loc == nil {
		loc = time.UTC
	}
	r := &Renderer{Dir: dir, Loc: loc}
	r.funcs = template.FuncMap{
		"rupiah":          func(v any) string { return formatRupiah(v, 0) },
		"rupiah2":         func(v any) string { return formatRupiah(v, 2) },
		"kg":              formatKg,
		"tanggal":         r.formatTanggal,
		"tanggal_panjang": r.formatTanggalPanjang,
		"persen":          formatPersen,
		"add":             func(a, b int) int { return a + b },
		"seq":             seq,
	}
	return r
}

func (r *Renderer) Tampil(w http.ResponseWriter, req *http.Request, page string, status int, data any) {
	layout := "layout.html"
	layoutName := "layout"
	if strings.HasPrefix(page, "auth/") {
		layout = "auth_layout.html"
		layoutName = "auth_layout"
	}

	files := []string{filepath.Join(r.Dir, layout)}
	if partials, err := filepath.Glob(filepath.Join(r.Dir, "partials", "*.html")); err == nil {
		files = append(files, partials...)
	}
	files = append(files, filepath.Join(r.Dir, filepath.FromSlash(page)))

	t, err := template.New(layoutName).Funcs(r.funcs).ParseFiles(files...)
	if err != nil {
		slog.ErrorContext(req.Context(), "parse template gagal", "page", page, "error", err)
		http.Error(w, "Terjadi kesalahan pada server.", http.StatusInternalServerError)
		return
	}

	var buf bytes.Buffer
	if err := t.ExecuteTemplate(&buf, layoutName, data); err != nil {
		slog.ErrorContext(req.Context(), "render template gagal", "page", page, "error", err)
		http.Error(w, "Terjadi kesalahan pada server.", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}

func formatRupiah(v any, places int32) string {
	d, ok := keDecimal(v)
	if !ok {
		return "—"
	}
	tanda := ""
	if d.IsNegative() {
		tanda = "−"
		d = d.Abs()
	}
	return tanda + "Rp " + formatAngka(d, places)
}

func formatKg(v any) string {
	d, ok := keDecimal(v)
	if !ok {
		return "—"
	}
	return formatRingkas(d, 2) + " kg"
}

func formatPersen(v any) string {
	d, ok := keDecimal(v)
	if !ok {
		return "—"
	}
	return formatRingkas(d.Round(2), 2) + "%"
}

func formatRingkas(d decimal.Decimal, places int32) string {
	s := formatAngka(d, places)

	negatif := strings.HasPrefix(s, "−")
	s = strings.TrimPrefix(s, "−")

	if strings.Contains(s, ",") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ",")
	}
	if negatif {
		s = "−" + s
	}
	return s
}

func formatAngka(d decimal.Decimal, places int32) string {
	s := d.StringFixed(places)

	negatif := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")

	bulat, pecahan, _ := strings.Cut(s, ".")
	hasil := groupRibuan(bulat)
	if places > 0 && pecahan != "" {
		hasil += "," + pecahan
	}
	if negatif {
		hasil = "−" + hasil
	}
	return hasil
}

func groupRibuan(s string) string {
	n := len(s)
	if n <= 3 {
		return s
	}
	var b strings.Builder
	awal := n % 3
	if awal > 0 {
		b.WriteString(s[:awal])
		b.WriteByte('.')
	}
	for i := awal; i < n; i += 3 {
		b.WriteString(s[i : i+3])
		if i+3 < n {
			b.WriteByte('.')
		}
	}
	return b.String()
}

func keDecimal(v any) (decimal.Decimal, bool) {
	switch x := v.(type) {
	case decimal.Decimal:
		return x, true
	case *decimal.Decimal:
		if x == nil {
			return decimal.Zero, false
		}
		return *x, true
	case string:
		d, err := decimal.NewFromString(strings.TrimSpace(x))
		if err != nil {
			return decimal.Zero, false
		}
		return d, true
	case int:
		return decimal.NewFromInt(int64(x)), true
	case int32:
		return decimal.NewFromInt(int64(x)), true
	case int64:
		return decimal.NewFromInt(x), true
	case uint:
		return decimal.NewFromInt(int64(x)), true
	case uint64:
		return decimal.NewFromInt(int64(x)), true
	default:
		return decimal.Zero, false
	}
}

var namaBulan = [...]string{
	"Jan", "Feb", "Mar", "Apr", "Mei", "Jun",
	"Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

func (r *Renderer) formatTanggal(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	t = t.In(r.Loc)
	return padded(t.Day()) + " " + namaBulan[int(t.Month())-1] + " " + itoa(t.Year())
}

func (r *Renderer) formatTanggalPanjang(t time.Time) string {
	if t.IsZero() {
		return "—"
	}
	t = t.In(r.Loc)
	return r.formatTanggal(t) + " " + padded(t.Hour()) + ":" + padded(t.Minute())
}

func padded(n int) string {
	if n < 10 {
		return "0" + itoa(n)
	}
	return itoa(n)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func seq(from, to int) []int {
	if to < from {
		return nil
	}
	out := make([]int, 0, to-from+1)
	for i := from; i <= to; i++ {
		out = append(out, i)
	}
	return out
}
