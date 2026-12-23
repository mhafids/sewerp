package workingdays

import (
	"testing"
	"time"
)

func date(t *testing.T, s string) time.Time {
	t.Helper()
	d, err := time.ParseInLocation(dateLayout, s, Jakarta)
	if err != nil {
		t.Fatalf("parse date %s: %v", s, err)
	}
	return d
}

func defaultCalendar() Calendar {
	cal := NewCalendar()
	cal.Weekend[0] = true // Minggu
	cal.Weekend[6] = true // Sabtu
	return cal
}

func TestCalendar_DefaultWeekendAndHoliday(t *testing.T) {
	cal := defaultCalendar()
	cal.Holidays["2026-08-17"] = true // Senin, libur nasional

	if cal.IsWorkingDay(date(t, "2026-08-15")) {
		t.Fatal("Sabtu harusnya akhir pekan")
	}
	if cal.IsWorkingDay(date(t, "2026-08-16")) {
		t.Fatal("Minggu harusnya akhir pekan")
	}
	if cal.IsWorkingDay(date(t, "2026-08-17")) {
		t.Fatal("libur nasional harusnya bukan hari kerja")
	}
	if !cal.IsWorkingDay(date(t, "2026-08-18")) {
		t.Fatal("Selasa 18 Agustus 2026 harusnya hari kerja")
	}
}

func TestCalendar_SaturdayCountsWhenNotWeekend(t *testing.T) {
	cal := NewCalendar()
	cal.Weekend[0] = true // hanya Minggu

	if !cal.IsWorkingDay(date(t, "2026-08-15")) {
		t.Fatal("Sabtu harus dihitung hari kerja bila tidak dikonfigurasi weekend")
	}
	// Jumat -> Sabtu (bukan Senin).
	if got := cal.NextWorkingDayAfter(date(t, "2026-08-14")).Format(dateLayout); got != "2026-08-15" {
		t.Errorf("next working day = %s, ingin 2026-08-15", got)
	}
}

func TestCalendar_NextWorkingDayAfter(t *testing.T) {
	cal := defaultCalendar()
	cal.Holidays["2026-08-17"] = true

	// Jumat 14 -> Sabtu/Minggu weekend, Senin libur -> Selasa 18.
	if got := cal.NextWorkingDayAfter(date(t, "2026-08-14")).Format(dateLayout); got != "2026-08-18" {
		t.Errorf("Jumat -> %s, ingin 2026-08-18", got)
	}
	// Pembayaran di hari Sabtu tetap mulai hari kerja berikutnya (Selasa).
	if got := cal.NextWorkingDayAfter(date(t, "2026-08-15")).Format(dateLayout); got != "2026-08-18" {
		t.Errorf("Sabtu -> %s, ingin 2026-08-18", got)
	}
	// Pembayaran di hari libur (Senin) -> Selasa.
	if got := cal.NextWorkingDayAfter(date(t, "2026-08-17")).Format(dateLayout); got != "2026-08-18" {
		t.Errorf("libur -> %s, ingin 2026-08-18", got)
	}
	// Hari kerja biasa -> hari kerja berikutnya.
	if got := cal.NextWorkingDayAfter(date(t, "2026-08-18")).Format(dateLayout); got != "2026-08-19" {
		t.Errorf("Selasa -> %s, ingin 2026-08-19", got)
	}
}

func TestCalendar_AddWorkingDays(t *testing.T) {
	cal := defaultCalendar()
	cal.Holidays["2026-08-19"] = true // Rabu libur

	// Mulai Senin 17? 17 libur. Pakai Senin 10 Agustus 2026.
	// Sen(1) Sel(2) Rab(3) Kam(4) Jum(5) => 14 Agustus.
	if got := cal.AddWorkingDays(date(t, "2026-08-10"), 5).Format(dateLayout); got != "2026-08-14" {
		t.Errorf("5 hari kerja dari 10 Agustus = %s, ingin 2026-08-14", got)
	}
	// Libur Rabu 19 menggeser hari ke-5 dari Senin 17? 17 bukan libur di test ini.
	// Senin 17(1) Selasa 18(2) Rabu libur, Kamis 20(3) Jumat 21(4) Senin 24(5).
	if got := cal.AddWorkingDays(date(t, "2026-08-17"), 5).Format(dateLayout); got != "2026-08-24" {
		t.Errorf("5 hari kerja dari 17 Agustus (dengan libur 19) = %s, ingin 2026-08-24", got)
	}
	// N <= 0 mengembalikan tanggal awal.
	if got := cal.AddWorkingDays(date(t, "2026-08-10"), 0).Format(dateLayout); got != "2026-08-10" {
		t.Errorf("0 hari = %s, ingin 2026-08-10", got)
	}
}

func TestCalendar_WorkingDaysBetween(t *testing.T) {
	cal := defaultCalendar()
	cal.Holidays["2026-08-17"] = true

	// [Jumat 14, Selasa 18): Jumat kerja, Sabtu/Minggu weekend, Senin libur = 1.
	if got := cal.WorkingDaysBetween(date(t, "2026-08-14"), date(t, "2026-08-18")); got != 1 {
		t.Errorf("working days = %d, ingin 1", got)
	}
	// Rentang terbalik = 0.
	if got := cal.WorkingDaysBetween(date(t, "2026-08-18"), date(t, "2026-08-14")); got != 0 {
		t.Errorf("working days terbalik = %d, ingin 0", got)
	}
}

func TestCalendar_JakartaTimezoneBoundary(t *testing.T) {
	cal := defaultCalendar()
	cal.Holidays["2026-08-17"] = true
	// 2026-08-17 00:30 WIB = 2026-08-16 17:30 UTC; di Jakarta sudah Senin libur.
	ts := time.Date(2026, 8, 16, 17, 30, 0, 0, time.UTC)
	if got := DateKey(ts); got != "2026-08-17" {
		t.Errorf("DateKey = %s, ingin 2026-08-17", got)
	}
	if cal.IsWorkingDay(ts) {
		t.Fatal("00:30 WIB Senin libur harusnya bukan hari kerja")
	}
}
