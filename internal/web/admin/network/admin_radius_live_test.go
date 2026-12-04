package network

import (
	"testing"

	"github.com/frand-kod/gobill/internal/db"
	"github.com/frand-kod/gobill/internal/web/core"
)

// A session is at its plan limit from 90% of the download limit; a plan without a limit never counts.
// Sessions sort by current download, fastest first, and the ones without a rate go last.
func TestAtLimitAndSortOrder(t *testing.T) {
	plan := core.PlanSpeed{MaxDown: 10e6}
	for _, c := range []struct {
		down float64
		ok   bool
		plan core.PlanSpeed
		want bool
	}{
		{9e6, true, plan, true},
		{8.9e6, true, plan, false},
		{12e6, true, plan, true},
		{9e6, false, plan, false},
		{20e6, true, core.PlanSpeed{}, false},
	} {
		if got := atLimit(c.down, c.ok, c.plan); got != c.want {
			t.Errorf("atLimit(%v, %v, %+v) = %v, want %v", c.down, c.ok, c.plan, got, c.want)
		}
	}

	ss := []db.RadiusSession{{ID: 1}, {ID: 2}, {ID: 3}, {ID: 4}}
	rate := map[int64]float64{1: 2e6, 2: 0, 3: 5e6} // session 4 has no sample yet
	sortByDown(ss, func(x db.RadiusSession) (float64, bool) {
		d, ok := rate[x.ID]
		return d, ok && x.ID != 4
	})
	for i, want := range []int64{3, 1, 2, 4} {
		if ss[i].ID != want {
			t.Fatalf("order %v, want 3 1 2 4", ss)
		}
	}
}

// The Hotspot / PPPoE chip uses the subscription type of the newest active plan, for both login names.
func TestLiveKindsFromSubscriptionType(t *testing.T) {
	m := liveKinds([]db.ListActivePlanRatesRow{
		{Username: "asep", PppoeUsername: "asep-ppp", PlanType: "PPPoE"},
		{Username: "asep", PlanType: "Hotspot"},
		{Username: "budi", PlanType: "Hotspot"},
	})
	if m["asep"] != "pppoe" || m["asep-ppp"] != "pppoe" || m["budi"] != "hotspot" || m["nobody"] != "" {
		t.Fatalf("kinds %v", m)
	}
}
