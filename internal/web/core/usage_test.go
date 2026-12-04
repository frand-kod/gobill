package core

import (
	"testing"
	"time"
)

// Every day of the window is present, days without rows are zero, and the NAS counters split as
// input = upload from the customer, output = download to the customer.
func TestDailyUsageFillsEveryDayAndSplitsDirections(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 12, 4, 15, 0, 0, 0, loc).Unix()
	rows := []DayTotal{
		{Day: "2026-12-04", Input: 100, Output: 900},
		{Day: "2026-12-01", Input: 5, Output: 7},
		{Day: "2026-11-01", Input: 1, Output: 1}, // before the window: ignored
	}
	days := DailyUsage(rows, 7, now, loc)
	if len(days) != 7 || days[0].Label != "2026-11-28" || days[6].Label != "2026-12-04" || !days[6].Today {
		t.Fatalf("window: %d days, from %q to %q", len(days), days[0].Label, days[6].Label)
	}
	for i, d := range days {
		want := map[string]DayUse{"2026-12-01": {Down: 7, Up: 5}, "2026-12-04": {Down: 900, Up: 100}}[d.Label]
		if d.Down != want.Down || d.Up != want.Up {
			t.Errorf("day %d (%s): down %d up %d, want down %d up %d", i, d.Label, d.Down, d.Up, want.Down, want.Up)
		}
	}
	win := useWindow(days, DailyRange(nil, time.Date(2026, 11, 21, 0, 0, 0, 0, loc), 7))
	if win.Avg.HasPct {
		t.Error("no usage in the previous window: the change must be omitted")
	}
	if len(win.Bars) != 7 || win.Bars[6].Down != "900 B" || win.Bars[6].Up != "100 B" {
		t.Errorf("bars: %+v", win.Bars)
	}
}
