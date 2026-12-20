package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/systray"

	"github.com/filimonovadm/claude-tokens/internal/claude"
)

// limitRow is a usage value with its reset time on a second, dimmed line.
type limitRow struct {
	name          string
	value, resets *systray.MenuItem
}

func newLimitRow(name, tooltip string) *limitRow {
	r := &limitRow{
		name:   name,
		value:  systray.AddMenuItem(name+"  …", tooltip),
		resets: systray.AddMenuItem("Loading", ""),
	}
	r.value.SetIcon(ringIcon(0))
	r.resets.SetIcon(blankIcon()) // aligns the second line with the text above
	r.resets.Disable()
	return r
}

func (r *limitRow) show(l *claude.Limit, now time.Time, withDate bool) float64 {
	if l == nil {
		r.value.SetTitle(r.name + "  n/a")
		r.value.SetIcon(ringIcon(0))
		r.resets.SetTitle("No data")
		return 0
	}
	pct := clampPct(l.Utilization)
	r.value.SetTitle(fmt.Sprintf("%s  %.0f%%", r.name, pct))
	r.value.SetIcon(ringIcon(pct))
	r.resets.SetTitle(resetsLabel(l.ResetsAt, now, withDate))
	return pct
}

type menu struct {
	session, weekly *limitRow
	status          *systray.MenuItem
	refresh, quit   *systray.MenuItem

	sessionPct, weeklyPct float64
}

func newMenu() *menu {
	systray.SetIcon(statusIcon(0, 0, false))

	header := systray.AddMenuItem("Claude usage", "")
	header.Disable()
	systray.AddSeparator()

	m := &menu{
		session: newLimitRow("Session", "5-hour rolling window. Click to refresh."),
	}
	systray.AddSeparator()
	m.weekly = newLimitRow("Weekly", "7-day rolling window. Click to refresh.")
	systray.AddSeparator()

	m.status = systray.AddMenuItem("Not updated yet", "")
	m.status.Disable()
	m.refresh = systray.AddMenuItem("Refresh now", "")
	systray.AddSeparator()
	m.quit = systray.AddMenuItem("Quit claude-tokens", "")
	return m
}

func (m *menu) showUsage(u *claude.Usage, now time.Time) {
	m.sessionPct = m.session.show(u.FiveHour, now, false)
	m.weeklyPct = m.weekly.show(u.SevenDay, now, true)
	systray.SetIcon(statusIcon(m.sessionPct, m.weeklyPct, false))
	m.status.SetTitle("Updated at " + now.Format("15:04"))
}

// showError keeps the last values on screen, dims the icon and explains why.
func (m *menu) showError(err error) {
	systray.SetIcon(statusIcon(m.sessionPct, m.weeklyPct, true))
	m.status.SetTitle("Couldn't update: " + menuText(err.Error(), 60))
}

// resetsLabel reads "Resets in 1h 7m"; withDate appends the local reset
// time, which matters for the weekly window ("Resets in 1d 9h · Mon 18:50").
func resetsLabel(at, now time.Time, withDate bool) string {
	if at.IsZero() {
		return "No reset scheduled"
	}
	d := at.Sub(now).Round(time.Minute)
	if d <= 0 {
		return "Resets now"
	}
	h, m := int(d.Hours()), int(d.Minutes())%60
	var in string
	switch {
	case h >= 24:
		in = fmt.Sprintf("%dd %dh", h/24, h%24)
	case h > 0:
		in = fmt.Sprintf("%dh %dm", h, m)
	default:
		in = fmt.Sprintf("%dm", m)
	}
	label := "Resets in " + in
	if withDate {
		label += " · " + at.In(now.Location()).Format("Mon 15:04")
	}
	return label
}

// menuText flattens s to one line and truncates it to n runes.
func menuText(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
