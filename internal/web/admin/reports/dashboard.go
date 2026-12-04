package reports

// Admin dashboard page and its data, and the admin bell (notices shown on every admin page).

import (
	"context"
	"log/slog"
	"net/http"
	"strconv"
	"time"

	"github.com/frand-kod/gobill/internal/web/admin/network"
	"github.com/frand-kod/gobill/internal/web/core"
	"github.com/frand-kod/gobill/internal/web/view"

	"github.com/frand-kod/gobill/internal/db"
	moneyfmt "github.com/frand-kod/gobill/internal/money"
)

// ---- dashboard ----

type dashData struct {
	Warn                     string
	IncomeToday, IncomeMonth int64
	ResetDay                 int // the income month starts on this day (reset_day, 2 to 28); 0 = the calendar month
	ActiveSubs, ExpiredSubs  int64
	Customers                int64
	NoPlan                   int64 // customers with no subscription at all: Customers - active - expired, at least 0
	OnlineNow                int64 // open RADIUS sessions, the tile links to the live page
	Year                     int
	ServerTime               string // "02-01-2006 15:04 WIB", the app zone
	Labels, Sales            string // JSON arrays for the Sales chart (last salesMonths months)
	NewThisMonth             int64  // customers registered in the current calendar month
	DeltaDir                 int    // income vs the same span of the previous period: 1 up, -1 down, 0 equal or no previous data
	DeltaPct                 int64  // abs percent change, shown only when HasDelta
	HasDelta                 bool   // false when the previous span had no income
	Down, Up                 string // live throughput, "" when no rate is known yet
	MoneyPrefix, MoneySep    string // money's currency prefix and group separator, for the chart axis
	ListLimit                int    // DashListLimit: the Customers tabs show "N+" at this many rows
	Network                  network.NetCard
	NetErr                   bool // the network card query failed: the tile shows "Data could not be loaded"
	dashWidgets
}

const (
	salesMonths     = 6
	lowVoucherStock = 5                // plans with fewer unused vouchers than this are flagged
	expiryJobStale  = 15 * time.Minute // the expiry job writes expiry_last_run every minute
	// noticeCacheFor: the bell counts are reused this long, so admin pages do not each rerun the lists.
	// ponytail: one global 30 s cache; a per-admin or pushed count is the upgrade if a 30 s lag matters.
	noticeCacheFor = 30 * time.Second
)

func (s *Handlers) dashboard(w http.ResponseWriter, r *http.Request) {
	d, err := s.DashboardData(r.Context(), time.Now())
	if err != nil {
		s.Fail(w, "dashboard", err)
		return
	}
	if a := core.AdminFrom(r); a != nil && (a.Role == "SuperAdmin" || a.Role == "Admin") && d.OnlineNow > 0 {
		// a failing or empty throughput only hides the sub line
		if dn, up, ok, err := s.net.Throughput(r.Context()); err != nil {
			slog.Error("dashboard throughput", "err", err)
		} else if ok {
			d.Down, d.Up = dn, up
		}
	}
	if s.ClockWarning != nil {
		d.Warn = s.ClockWarning()
	}
	s.Render(w, r, http.StatusOK, "dashboard", core.Page{
		Title: "Dashboard",
		Data:  d,
		Flash: s.Sessions.PopString(r.Context(), "flash"),
	})
}

// cycleStart is the first day of the income period containing now: the 1st of the month, or reset_day
// (2 to 28) when set, as PHP dashboard.php:29-35. resetDay is 0 for the calendar month. The dashboard and the
// Period Report both start here, so their numbers match.
func (s *Handlers) cycleStart(ctx context.Context, now time.Time) (start time.Time, resetDay int) {
	loc := s.Location()
	now = now.In(loc)
	start = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	if st, err := s.LoadSettings(ctx); err == nil {
		if rd, _ := strconv.Atoi(st["reset_day"]); rd > 1 && rd <= 28 {
			resetDay = rd
			start = start.AddDate(0, 0, rd-1)
			if now.Day() < rd {
				start = start.AddDate(0, -1, 0)
			}
		}
	}
	return
}

// prevSpan is the span of the previous income period that matches the elapsed part of the current one:
// it starts one month before start and is as long as now-start, capped at the current start (a shorter month).
func prevSpan(start, now time.Time) (from, to time.Time) {
	from = start.AddDate(0, -1, 0)
	to = from.Add(now.Sub(start))
	if to.After(start) {
		to = start
	}
	return
}

// incomeDelta compares the income so far with the previous period's. ok is false when prev is 0 (no percent).
func incomeDelta(cur, prev int64) (dir int, pct int64, ok bool) {
	if prev <= 0 {
		return 0, 0, false
	}
	switch {
	case cur > prev:
		dir = 1
	case cur < prev:
		dir = -1
	}
	d := cur - prev
	if d < 0 {
		d = -d
	}
	return dir, d * 100 / prev, true
}

// DashboardData gathers the tiles and the per-month sales of the last 6 months in the app location.
func (s *Handlers) DashboardData(ctx context.Context, now time.Time) (d dashData, err error) {
	loc := s.Location()
	now = now.In(loc)
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
	month := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, loc)
	start, rd := s.cycleStart(ctx, now)
	d.ResetDay = rd
	sum := func(from, to time.Time) (int64, error) {
		return s.Queries.SumTransactionsBetween(ctx, db.SumTransactionsBetweenParams{FromTs: from.Unix(), ToTs: to.Unix()})
	}
	if d.IncomeToday, err = sum(day, day.AddDate(0, 0, 1)); err != nil {
		return
	}
	if d.IncomeMonth, err = sum(start, day.AddDate(0, 0, 1)); err != nil {
		return
	}
	if d.ActiveSubs, err = s.Queries.CountActiveCustomers(ctx); err != nil {
		return
	}
	if d.ExpiredSubs, err = s.Queries.CountExpiredCustomers(ctx); err != nil {
		return
	}
	if d.Customers, err = s.Queries.CountCustomers(ctx); err != nil {
		return
	}
	if d.OnlineNow, err = s.Queries.CountOpenRadiusSessions(ctx, ""); err != nil {
		return
	}
	pf, pt := prevSpan(start, now)
	prev, err := sum(pf, pt)
	if err != nil {
		return
	}
	d.DeltaDir, d.DeltaPct, d.HasDelta = incomeDelta(d.IncomeMonth, prev)
	d.NoPlan = max(0, d.Customers-d.ActiveSubs-d.ExpiredSubs)
	d.Year = now.Year()
	d.ServerTime = now.Format("02-01-2006 15:04 MST")
	d.ListLimit = DashListLimit
	d.MoneyPrefix, d.MoneySep = moneyfmt.Prefix, view.GroupSep()
	labels, sales := make([]string, salesMonths), make([]int64, salesMonths)
	// rolling window: the last months, oldest first, ending with the current month
	for m := 0; m < salesMonths; m++ {
		from := month.AddDate(0, m-(salesMonths-1), 0)
		labels[m] = s.T(from.Month().String()[:3]) + from.Format(" 06")
		if sales[m], err = sum(from, from.AddDate(0, 1, 0)); err != nil {
			return
		}
	}
	d.NewThisMonth, err = s.Queries.CountCustomersBetween(ctx, db.CountCustomersBetweenParams{CreatedAt: month.Unix(), CreatedAt_2: month.AddDate(0, 1, 0).Unix()})
	if err != nil {
		return
	}
	d.Labels, d.Sales = jsonStr(labels), jsonStr(sales)
	// a failing card is logged and blanked (its template shows "Data could not be loaded"); the page still renders
	if d.dashWidgets, err = s.WidgetData(ctx, now); err != nil {
		return
	}
	if d.Network, err = s.net.NetworkCard(ctx, now); err != nil {
		slog.Error("dashboard network card", "err", err)
		d.NetErr, err = true, nil
	}
	return
}

// BellItems returns the bell notices before the role filter. The counts are cached on the Server for
// noticeCacheFor, so admin pages do not each rerun the queries.
func (s *Handlers) BellItems(ctx context.Context, now time.Time) ([]core.AttnItem, error) {
	s.noticeMu.Lock()
	defer s.noticeMu.Unlock()
	if !s.noticeAt.IsZero() && now.Sub(s.noticeAt) < noticeCacheFor {
		return s.noticeItems, nil
	}
	items, err := s.noticeCounts(ctx, now)
	if err != nil {
		return nil, err
	}
	s.noticeAt, s.noticeItems = now, items
	return items, nil
}

// noticeCounts runs the queries behind the bell. An item appears only when its count is above zero.
func (s *Handlers) noticeCounts(ctx context.Context, now time.Time) ([]core.AttnItem, error) {
	loc := s.Location()
	now = now.In(loc)
	y, m, d := now.Date()
	midnight := time.Date(y, m, d, 0, 0, 0, 0, loc)
	endToday := midnight.AddDate(0, 0, 1).Unix() - 1
	// "expired in the last 3 days": today and the two calendar days before it
	threeDaysAgo := midnight.AddDate(0, 0, -2).Unix()
	settings, err := s.LoadSettings(ctx)
	if err != nil {
		return nil, err
	}
	net, err := s.net.NetworkCard(ctx, now)
	if err != nil {
		return nil, err
	}
	// ponytail: both lists are capped at DashListLimit rows by their queries, so the counts top out there; a COUNT query is the upgrade.
	ending, err := s.Queries.ListExpiringSubscriptions(ctx, db.ListExpiringSubscriptionsParams{Since: now.Unix(), Until: endToday, PageLimit: DashListLimit})
	if err != nil {
		return nil, err
	}
	ended, err := s.Queries.ListRecentlyExpiredSubscriptions(ctx, db.ListRecentlyExpiredSubscriptionsParams{Since: threeDaysAgo, Until: now.Unix(), PageLimit: DashListLimit})
	if err != nil {
		return nil, err
	}
	vouchers, err := s.Queries.VoucherStockByPlan(ctx)
	if err != nil {
		return nil, err
	}
	var out []core.AttnItem
	if net.Offline > 0 {
		out = append(out, core.AttnItem{Kind: "Router/NAS offline", Count: net.Offline, Href: "/admin/routers", Err: true, Mgr: true})
	}
	if last := settings["expiry_last_run"]; last != "" {
		if t, err := time.ParseInLocation(time.DateTime, last, loc); err == nil && (now.Before(t) || now.Sub(t) > expiryJobStale) {
			out = append(out, core.AttnItem{Kind: "Expiry job stalled", Count: 1, Href: "/admin/status", Err: true, Mgr: true})
		}
	}
	// the queries return only rows in these windows, so their lengths are the counts
	if n := len(ending); n > 0 {
		out = append(out, core.AttnItem{Kind: "Plans ending today", Count: n, Href: "/admin#customers-expiring-0"})
	}
	if n := len(ended); n > 0 {
		out = append(out, core.AttnItem{Kind: "Expired in the last 3 days, not renewed", Count: n, Href: "/admin#customers-expired-3"})
	}
	var low int
	var lowPlan int64
	for _, v := range vouchers {
		if v.Unused < lowVoucherStock && v.Unused+v.Used > 0 {
			low++
			lowPlan = v.ID
		}
	}
	if low > 0 {
		href := "/admin/vouchers"
		if low == 1 {
			href = "/admin/vouchers?plan=" + strconv.FormatInt(lowPlan, 10)
		}
		out = append(out, core.AttnItem{Kind: "Voucher stock low", Count: low, Href: href})
	}
	return out, nil
}

// AttentionFor drops the manager-only items unless the admin is an Admin or SuperAdmin.
func AttentionFor(items []core.AttnItem, a *db.Admin) []core.AttnItem {
	mgr := a != nil && (a.Role == "SuperAdmin" || a.Role == "Admin")
	var out []core.AttnItem
	for _, it := range items {
		if !it.Mgr || mgr {
			out = append(out, it)
		}
	}
	return out
}
