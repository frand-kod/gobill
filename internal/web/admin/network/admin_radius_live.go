package network

// Live online sessions: the speed bars, the summary tiles, the filter chips and the JSON the page polls.
// The rates come from RADIUS Interim-Update: the counters of each open session are read on every refresh
// and kept in memory. Nothing here is stored in the database.

import (
	"context"
	"encoding/json"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/frand-kod/gobill/internal/db"
	"github.com/frand-kod/gobill/internal/web/core"
	"github.com/frand-kod/gobill/internal/web/view"
)

const livePath = "/admin/radius/sessions"

// liveTiles are the summary numbers. They cover all open sessions, not only the rows on the page.
type liveTiles struct {
	Online     int     `json:"online"`
	ActiveSubs int64   `json:"active_subs"`
	AtLimit    int     `json:"at_limit"`
	Down       float64 `json:"-"`
	Up         float64 `json:"-"`
	DownText   string  `json:"down_text"`
	UpText     string  `json:"up_text"`
}

// LiveView is one refresh of the live page: the tiles and one page of rows.
type LiveView struct {
	Tiles liveTiles      `json:"tiles"`
	Rows  []core.SessRow `json:"rows"`
	Total int64          `json:"total"`
	Page  int            `json:"page"`
	Per   int            `json:"per"`
	Chips []liveChip     `json:"-"`
	Nav   view.PageNav   `json:"-"`
}

// liveChip is one filter link of the toolbar. Counted chips show Count.
type liveChip struct {
	Label   string
	Href    string
	Count   int
	Counted bool
	Active  bool
}

// liveFilter is the search and the one chip the page is filtered by. The query string carries them.
type liveFilter struct {
	Q     string
	NAS   string // NAS IP
	Kind  string // "hotspot" or "pppoe"; "" for both
	Stale bool
}

// liveData is the live page: the view plus the filter and the state the script starts from.
type liveData struct {
	Q      string
	Filter liveFilter
	State  string       // JSON of the tiles, for the first script refresh
	Blank  core.SessRow // an empty row: the template the script clones for new sessions
	LiveView
}

// atLimit is true when a session's current download is 90% of its plan's download limit or more.
// A session without a known limit never counts.
func atLimit(down float64, ok bool, plan core.PlanSpeed) bool {
	return ok && plan.MaxDown > 0 && down*10 >= plan.MaxDown*9
}

// sortByDown orders sessions by current download, fastest first. Sessions without a rate go last.
// The sort is stable, so sessions with equal rates keep the order they came in.
func sortByDown(ss []db.RadiusSession, down func(db.RadiusSession) (float64, bool)) {
	sort.SliceStable(ss, func(i, j int) bool {
		di, oki := down(ss[i])
		dj, okj := down(ss[j])
		if oki != okj {
			return oki
		}
		return di > dj
	})
}

// liveKinds maps each login (username and pppoe_username) to "hotspot" or "pppoe", from the type of its active
// subscription. The rows come newest expiry first, so the first row of a login is the one that counts, as in PlanSpeeds.
func liveKinds(planRows []db.ListActivePlanRatesRow) map[string]string {
	m := map[string]string{}
	for _, p := range planRows {
		k := strings.ToLower(p.PlanType)
		for _, login := range []string{p.Username, p.PppoeUsername} {
			if _, dup := m[login]; login != "" && !dup {
				m[login] = k
			}
		}
	}
	return m
}

// keep is true when a session passes the chip filter.
func (f liveFilter) keep(x db.RadiusSession, kinds map[string]string, now int64) bool {
	if f.NAS != "" && x.NasIp != f.NAS {
		return false
	}
	if f.Kind != "" && kinds[x.Username] != f.Kind {
		return false
	}
	return !f.Stale || core.IsStale(x, now)
}

// values is the query string of the filter. The page is left out, so a new filter starts on page 1.
func (f liveFilter) values() url.Values {
	v := url.Values{}
	if f.Q != "" {
		v.Set("q", f.Q)
	}
	if f.NAS != "" {
		v.Set("nas", f.NAS)
	}
	if f.Kind != "" {
		v.Set("type", f.Kind)
	}
	if f.Stale {
		v.Set("stale", "1")
	}
	return v
}

// liveChips are the filter links: All, one per NAS, Hotspot, PPPoE and Stale. The counts are of the search
// result, before the chip filter. A chip keeps the search and drops the other chip.
func liveChips(f liveFilter, matched []db.RadiusSession, now int64) []liveChip {
	href := func(k, v string) string {
		q := url.Values{}
		if f.Q != "" {
			q.Set("q", f.Q)
		}
		if k != "" {
			q.Set(k, v)
		}
		if len(q) == 0 {
			return livePath
		}
		return livePath + "?" + q.Encode()
	}
	nas := map[string]int{}
	stale := 0
	for _, x := range matched {
		nas[x.NasIp]++
		if core.IsStale(x, now) {
			stale++
		}
	}
	ips := make([]string, 0, len(nas))
	for ip := range nas {
		ips = append(ips, ip)
	}
	sort.Strings(ips)
	out := []liveChip{{Label: "All", Href: href("", ""), Active: f == liveFilter{Q: f.Q}}}
	for _, ip := range ips {
		out = append(out, liveChip{Label: ip, Href: href("nas", ip), Count: nas[ip], Counted: true, Active: f.NAS == ip})
	}
	return append(out,
		liveChip{Label: "Hotspot", Href: href("type", "hotspot"), Active: f.Kind == "hotspot"},
		liveChip{Label: "PPPoE", Href: href("type", "pppoe"), Active: f.Kind == "pppoe"},
		liveChip{Label: "Stale", Href: href("stale", "1"), Count: stale, Counted: true, Active: f.Stale})
}

// liveTilesOf counts the summary numbers over all open sessions.
func (s *Handlers) liveTilesOf(ctx context.Context, open []db.RadiusSession, plans map[string]core.PlanSpeed) (liveTiles, error) {
	var t liveTiles
	var err error
	t.Online = len(open)
	if t.ActiveSubs, err = s.Queries.CountSubscriptionsByStatus(ctx, "active"); err != nil {
		return t, err
	}
	for _, x := range open {
		down, up, ok := s.Live.Rate(x.ID)
		if ok {
			t.Down += down
			t.Up += up
		}
		if atLimit(down, ok, plans[x.Username]) {
			t.AtLimit++
		}
	}
	t.DownText, t.UpText = core.RateText(t.Down), core.RateText(t.Up)
	return t, nil
}

// liveRows turns one page of open sessions into rows with their plan, speed and limit.
func (s *Handlers) liveRows(ss []db.RadiusSession, now int64, plans map[string]core.PlanSpeed) []core.SessRow {
	rows := s.SessRows(ss, now)
	logins := map[string]int{}
	for i, x := range ss {
		plan := plans[x.Username]
		down, up, ok := s.Live.Rate(x.ID)
		var m core.SpeedMeter
		rows[i].Plan = plan.Name
		rows[i].Speed, m = core.SpeedOf(down, up, ok, plan)
		rows[i].Bars = m.Bars()
		rows[i].Rate = "—"
		if ok {
			rows[i].Rate = core.RateText(down)
		}
		rows[i].LimitText = plan.DownLabel
		if ok && plan.MaxDown > 0 {
			rows[i].Pct = min(int(math.Round(down/plan.MaxDown*100)), 100)
		}
		rows[i].AtLimit = atLimit(down, ok, plan)
		logins[x.Username]++
	}
	for i := range rows {
		rows[i].Multi = logins[rows[i].User]
	}
	return rows
}

// liveParams reads the filter from the query string. An unknown type is ignored.
func liveParams(r *http.Request) (liveFilter, view.Pager) {
	q, pg := view.Paging(r)
	g := r.URL.Query()
	f := liveFilter{Q: q, NAS: g.Get("nas"), Stale: g.Get("stale") == "1"}
	if k := g.Get("type"); k == "hotspot" || k == "pppoe" {
		f.Kind = k
	}
	return f, pg
}

// liveLoad builds the live view for a request. The filter, the sort and the page come from the query string.
func (s *Handlers) liveLoad(r *http.Request) (LiveView, liveFilter, error) {
	ctx := r.Context()
	f, pg := liveParams(r)
	now := time.Now().Unix()
	// All open sessions: they feed the tiles and the rate samples. The list is filtered, sorted and paged below.
	open, err := s.Queries.SearchOpenRadiusSessions(ctx, db.SearchOpenRadiusSessionsParams{PageLimit: -1})
	if err != nil {
		return LiveView{}, f, err
	}
	planRows, err := s.Queries.ListActivePlanRates(ctx)
	if err != nil {
		return LiveView{}, f, err
	}
	plans := core.PlanSpeeds(planRows)
	s.Live.Refresh(open)
	var v LiveView
	if v.Tiles, err = s.liveTilesOf(ctx, open, plans); err != nil {
		return LiveView{}, f, err
	}
	matched := open
	if f.Q != "" {
		if matched, err = s.Queries.SearchOpenRadiusSessions(ctx, db.SearchOpenRadiusSessionsParams{Q: f.Q, PageLimit: -1}); err != nil {
			return LiveView{}, f, err
		}
	}
	v.Chips = liveChips(f, matched, now)
	kinds := liveKinds(planRows)
	ss := make([]db.RadiusSession, 0, len(matched))
	for _, x := range matched {
		if f.keep(x, kinds, now) {
			ss = append(ss, x)
		}
	}
	sortByDown(ss, func(x db.RadiusSession) (float64, bool) {
		down, _, ok := s.Live.Rate(x.ID)
		return down, ok
	})
	total := int64(len(ss))
	start := min(pg.Offset(), total)
	end := min(start+int64(pg.Per), total)
	page := ss[start:end]
	v.Rows = s.liveRows(page, now, plans)
	v.Nav = view.NewPageNav(pg, total, len(v.Rows), end < total, func(page, per int) string {
		return view.PageHref(livePath, f.values(), page, per)
	})
	v.Total, v.Page, v.Per = total, pg.Page, pg.Per
	return v, f, nil
}

func (s *Handlers) radiusSessions(w http.ResponseWriter, r *http.Request) {
	v, f, err := s.liveLoad(r)
	if err != nil {
		s.Fail(w, "list radius sessions", err)
		return
	}
	state, _ := json.Marshal(struct {
		Tiles liveTiles `json:"tiles"`
	}{v.Tiles})
	d := liveData{Q: f.Q, Filter: f, State: string(state), Blank: core.SessRow{Bars: core.SpeedMeter{}.Bars()}, LiveView: v}
	s.Render(w, r, http.StatusOK, "radius_sessions", core.Page{Title: "Online Sessions",
		Flash: s.Sessions.PopString(r.Context(), "flash"), Error: s.Sessions.PopString(r.Context(), "error"), Data: d})
}

// radiusSessionsJSON is the live view as JSON, polled by the page. It needs the same login and takes the same filter.
func (s *Handlers) radiusSessionsJSON(w http.ResponseWriter, r *http.Request) {
	v, _, err := s.liveLoad(r)
	if err != nil {
		slog.Error("live sessions", "err", err)
		http.Error(w, "live sessions unavailable", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		slog.Error("live sessions json", "err", err)
	}
}
