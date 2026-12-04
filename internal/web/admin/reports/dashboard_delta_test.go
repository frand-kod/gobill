package reports

import (
	"testing"
	"time"
)

func TestIncomeDelta(t *testing.T) {
	for _, c := range []struct {
		cur, prev int64
		dir       int
		pct       int64
		ok        bool
	}{
		{114, 100, 1, 14, true}, {50, 100, -1, 50, true}, {100, 100, 0, 0, true}, {500, 0, 0, 0, false}, {0, 200, -1, 100, true},
	} {
		dir, pct, ok := incomeDelta(c.cur, c.prev)
		if dir != c.dir || pct != c.pct || ok != c.ok {
			t.Errorf("incomeDelta(%d,%d) = %d,%d,%v", c.cur, c.prev, dir, pct, ok)
		}
	}
}

func TestPrevSpan(t *testing.T) {
	loc := time.UTC
	d := func(m time.Month, day, h int) time.Time { return time.Date(2026, m, day, h, 0, 0, 0, loc) }
	for _, c := range []struct{ start, now, from, to time.Time }{
		{d(3, 1, 0), d(3, 11, 12), d(2, 1, 0), d(2, 11, 12)}, // calendar month
		{d(3, 10, 0), d(3, 15, 0), d(2, 10, 0), d(2, 15, 0)}, // reset_day 10
		{d(3, 1, 0), d(3, 31, 0), d(2, 1, 0), d(3, 1, 0)},    // longer than February: capped at the current start
	} {
		from, to := prevSpan(c.start, c.now)
		if !from.Equal(c.from) || !to.Equal(c.to) {
			t.Errorf("prevSpan(%v,%v) = %v..%v, want %v..%v", c.start, c.now, from, to, c.from, c.to)
		}
	}
}
