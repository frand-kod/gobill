package reports

// Dashboard widgets: expiring-customer rows, the usage card and the activity cards.

import (
	"context"
	"database/sql"
	"errors"
	"log/slog"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/frand-kod/gobill/internal/web/core"
	"github.com/frand-kod/gobill/internal/web/view"

	"github.com/frand-kod/gobill/internal/db"
)

// dashWidgets holds the cards below the dashboard tiles and charts (old PHP widgets W4, W5, W6, W7, W8/W9).
type dashWidgets struct {
	Expiring []expiringRow // active, ending in the next 7 days, soonest first
	Recent   []expiringRow // ended in the last 7 days and not renewed, newest first
	Usage    usageCard
	Logs     []logRow // the newest dashLogLimit entries
	// the card's query failed (logged): the card shows "Data could not be loaded" and the rest of the page renders
	ExpiringErr, RecentErr, UsageErr, LogsErr bool
}

// usageCard is the Usage card: the same data over the last 7 and the last 30 days.
type usageCard struct {
	Week, Month UsageWin
}

// UsageWin is one window of the Usage card. Empty means no RADIUS usage in the window at all.
type UsageWin struct {
	Total, Down, Up     string
	TotalNum, TotalUnit string // Total split for the big number
	Bars                []core.DayBar
	Top                 []usageTop
	Empty               bool
}

// usageTop is one of the heaviest users; Href is "" when no customer has that username.
type usageTop struct {
	Name, Href, Total string
	Pct               int // share of the heaviest user's total, for the thin bar
}

// expiringRow is one row of the Expiring and Recent lists.
type expiringRow struct {
	CustomerID int64
	Username   string
	Fullname   string
	Plan       string
	Expires    string // full date and time, the tooltip of When
	When       string // "3 hours 20 minutes left" for Expiring, "2 days ago" for Recent
	Phone      string
	Balance    string // money, shown in the username popover
	LastSeen   string // last RADIUS session update, "" when the customer never connected
	WA         string // wa.me link, "" when the phone is missing or too short
	Initials   string // up to two capitals for the avatar
	Days       int    // calendar days from today in the app zone: ahead for Expiring, back for Recent (0 = today)
}

// dayIndex is the calendar day of t in loc, counted in days since 1970-01-01 (DST does not skew it).
func dayIndex(t time.Time, loc *time.Location) int64 {
	y, m, d := t.In(loc).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400
}

// WidgetData gathers the dashboard cards.
func (s *Handlers) WidgetData(ctx context.Context, now time.Time) (w dashWidgets, err error) {
	settings, err := s.LoadSettings(ctx)
	if err != nil {
		return
	}
	loc := s.Location()
	today := dayIndex(now, loc)
	y, m, d := now.In(loc).Date()
	// the lists cover whole calendar days: today and the six after it (expiring), the six before it (recent)
	nextWeek := time.Date(y, m, d+7, 0, 0, 0, 0, loc).Unix() - 1
	weekStart := time.Date(y, m, d-6, 0, 0, 0, 0, loc).Unix()
	words := s.PTexts()
	// each card's query is independent: a failure sets its Err flag and leaves its rows empty
	soon, err := s.Queries.ListExpiringSubscriptions(ctx, db.ListExpiringSubscriptionsParams{
		Since: now.Unix(), Until: nextWeek, PageLimit: DashListLimit})
	if err != nil {
		slog.Error("dashboard expiring", "err", err)
		w.ExpiringErr = true
	}
	for _, r := range soon {
		x := s.expiringRow(settings, r.CustomerID, r.Username, r.Fullname, r.Phone, r.PlanName, r.Balance, r.LastSeenAt, r.ExpiresAt)
		x.Days = int(dayIndex(time.Unix(r.ExpiresAt, 0), loc) - today)
		x.When = words.Span(r.ExpiresAt-now.Unix()) + " " + words.Left
		w.Expiring = append(w.Expiring, x)
	}
	ended, err := s.Queries.ListRecentlyExpiredSubscriptions(ctx, db.ListRecentlyExpiredSubscriptionsParams{
		Since: weekStart, Until: now.Unix(), PageLimit: DashListLimit})
	if err != nil {
		slog.Error("dashboard recent", "err", err)
		w.RecentErr = true
	}
	for _, r := range ended {
		x := s.expiringRow(settings, r.CustomerID, r.Username, r.Fullname, r.Phone, r.PlanName, r.Balance, r.LastSeenAt, r.ExpiresAt)
		x.Days = int(today - dayIndex(time.Unix(r.ExpiresAt, 0), loc))
		x.When = words.Span(now.Unix()-r.ExpiresAt) + " " + s.T("ago")
		w.Recent = append(w.Recent, x)
	}
	week, errWeek := s.usageWindow(ctx, now, loc, 7)
	month, errMonth := s.usageWindow(ctx, now, loc, 30)
	if err = errors.Join(errWeek, errMonth); err != nil {
		slog.Error("dashboard usage", "err", err)
		w.UsageErr = true
	} else {
		w.Usage = usageCard{Week: week, Month: month}
	}
	logs, err := s.Queries.ListActivityLogs(ctx, db.ListActivityLogsParams{Limit: dashLogLimit})
	if err != nil {
		slog.Error("dashboard activity log", "err", err)
		w.LogsErr = true
	}
	for _, r := range logs {
		when := words.Span(now.Unix()-r.CreatedAt) + " " + s.T("ago")
		w.Logs = append(w.Logs, logRow{Label: s.ActionLabel(r.Action), Actor: s.ActorLabel(ctx, r.ActorType, r.ActorID), Description: r.Description, When: when})
	}
	// card errors are flagged above, not returned: only the settings read (before any card) fails the page
	return w, nil
}

// DashListLimit caps the Expiring and Recent lists; the tab counts are the rows shown.
const DashListLimit = 50

// dashLogLimit is how many activity log rows the dashboard card shows; the See all link opens the rest.
const dashLogLimit = 5

// logRow is one row of the Activity Log card: the translated action, who did it, the description and when it happened ago.
type logRow struct {
	Label, Actor, Description, When string
}

// usageTopN is how many heaviest users the Usage card lists.
const usageTopN = 3

// usageWindow reads the RADIUS octets of all users over the last n days (radius_usage_daily).
func (s *Handlers) usageWindow(ctx context.Context, now time.Time, loc *time.Location, n int) (UsageWin, error) {
	today := core.DayStart(now.Unix(), loc)
	return s.usageRange(ctx, today.AddDate(0, 0, -(n-1)), today, loc, usageTopN)
}

// usageRange reads the RADIUS octets of all users from the local day from to the local day to, both included
// (radius_usage_daily only, never radius_sessions): the totals, a bar per day and the top heaviest users.
func (s *Handlers) usageRange(ctx context.Context, from, to time.Time, loc *time.Location, top int) (UsageWin, error) {
	since, until := from.Format("2006-01-02"), to.Format("2006-01-02")
	n := int(dayIndex(to, loc)-dayIndex(from, loc)) + 1
	sums, err := s.Queries.SumRadiusUsageDailyByDay(ctx, db.SumRadiusUsageDailyByDayParams{Since: since, Until: until})
	if err != nil {
		return UsageWin{}, err
	}
	if len(sums) == 0 {
		return UsageWin{Empty: true}, nil
	}
	totals := make([]core.DayTotal, len(sums))
	var down, up int64
	for i, x := range sums {
		totals[i] = core.DayTotal{Day: x.Day, Input: x.Input, Output: x.Output}
		down += x.Output
		up += x.Input
	}
	num, unit := view.HumanBytesParts(down + up)
	w := UsageWin{Total: num + " " + unit, TotalNum: num, TotalUnit: unit, Down: view.HumanBytes(down), Up: view.HumanBytes(up),
		Bars: core.ChartBars(core.DailyRange(totals, from, n))}
	rows, err := s.Queries.TopRadiusUsageDaily(ctx, db.TopRadiusUsageDailyParams{Since: since, Until: until, RowLimit: int64(top)})
	if err != nil {
		return UsageWin{}, err
	}
	// the query orders by total, so the first row is the heaviest user and fills the thin bars
	peak := int64(1)
	if len(rows) > 0 {
		peak = max(peak, rows[0].Input+rows[0].Output)
	}
	for _, t := range rows {
		sum := t.Input + t.Output
		u := usageTop{Name: t.Username, Total: view.HumanBytes(sum), Pct: int(sum * 100 / peak)}
		c, err := s.Queries.GetCustomerByUsername(ctx, t.Username)
		switch {
		case err == nil:
			u.Href = "/admin/customers/" + strconv.FormatInt(c.ID, 10)
		case !errors.Is(err, sql.ErrNoRows):
			return UsageWin{}, err
		}
		w.Top = append(w.Top, u)
	}
	return w, nil
}

// expiringRow builds one dashboard row; the WhatsApp reminder link is set only when the phone number allows one.
func (s *Handlers) expiringRow(settings map[string]string, customerID int64, username, fullname, phone, plan string, balance, lastSeen, expiresAt int64) expiringRow {
	x := expiringRow{CustomerID: customerID, Username: username, Fullname: fullname, Phone: phone, Plan: plan, Expires: s.TS(expiresAt),
		Balance: view.Money(balance)}
	x.Initials = initials(fullname, username)
	if lastSeen > 0 {
		x.LastSeen = s.TS(lastSeen)
	}
	if l := view.WaLink(phone, settings["country_code_phone"]); l != "" {
		x.WA = l + "?text=" + url.QueryEscape(s.T("Hello, your internet plan is about to end. Please renew to stay online."))
	}
	return x
}

// initials is the first letters of the first two words of name (the username when name is blank), upper case.
func initials(name, fallback string) string {
	w := strings.Fields(name)
	if len(w) == 0 {
		w = strings.Fields(fallback)
	}
	var out []rune
	for _, x := range w[:min(len(w), 2)] {
		out = append(out, []rune(x)[0])
	}
	return strings.ToUpper(string(out))
}
