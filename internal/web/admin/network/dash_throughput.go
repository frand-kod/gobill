package network

import (
	"context"

	"github.com/frand-kod/gobill/internal/db"
	"github.com/frand-kod/gobill/internal/web/core"
)

// Throughput is the summed live rate of all open sessions as text ("1.2 Mbps"), for the dashboard tile.
// ok is false when no session has a rate yet (rates need two samples, the live page or this call feeds them).
func (s *Handlers) Throughput(ctx context.Context) (down, up string, ok bool, err error) {
	open, err := s.Queries.SearchOpenRadiusSessions(ctx, db.SearchOpenRadiusSessionsParams{PageLimit: -1})
	if err != nil {
		return "", "", false, err
	}
	s.Live.Refresh(open)
	var d, u float64
	for _, x := range open {
		if dn, up, have := s.Live.Rate(x.ID); have {
			d, u, ok = d+dn, u+up, true
		}
	}
	return core.RateText(d), core.RateText(u), ok, nil
}
