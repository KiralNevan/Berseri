package service

import (
	"context"
	"fmt"
	"time"

	"github.com/KiralNevan/Berseri/internal/repository"
)

// CounterReader menyediakan pratinjau dan increment atomik counter dokumen.
type CounterReader interface {
	Pratinjau(ctx context.Context, db repository.DBTX, nama string) (int64, error)
	Berikutnya(ctx context.Context, db repository.DBTX, nama string) (int64, error)
}

func lokasiOrWIB(loc *time.Location) *time.Location {
	if loc != nil {
		return loc
	}
	return time.FixedZone("WIB", 7*60*60)
}

// KunciCounterSetoran menghasilkan nama counter harian: "setoran:YYYYMMDD" (DATABASE.md §5.2).
func KunciCounterSetoran(tanggal time.Time, loc *time.Location) string {
	return "setoran:" + tanggal.In(lokasiOrWIB(loc)).Format("20060102")
}

// FormatNomorSetoran memformat nomor dokumen setoran: "STR-YYYYMMDD-NNNN".
func FormatNomorSetoran(tanggal time.Time, loc *time.Location, urut int64) string {
	return fmt.Sprintf("STR-%s-%04d", tanggal.In(lokasiOrWIB(loc)).Format("20060102"), urut)
}
