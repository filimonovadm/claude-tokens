package main

import (
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"fyne.io/systray"

	"github.com/filimonovadm/claude-tokens/internal/claude"
)

type menu struct {
	session, weekly, updated *systray.MenuItem
	refresh, quit            *systray.MenuItem
}

func newMenu() *menu {
	systray.SetIcon(usageIcon(0, 0))

	title := systray.AddMenuItem("Claude usage limits", "")
	title.Disable()
	systray.AddSeparator()

	m := &menu{
		session: systray.AddMenuItem("Current session: loading…", "5-hour rolling window"),
		weekly:  systray.AddMenuItem("Weekly limit: loading…", "7-day rolling window"),
	}
	m.session.Disable()
	m.weekly.Disable()

	systray.AddSeparator()
	m.updated = systray.AddMenuItem("Last updated: —", "")
	m.updated.Disable()
	systray.AddSeparator()
	m.refresh = systray.AddMenuItem("Refresh now", "")
	systray.AddSeparator()
	m.quit = systray.AddMenuItem("Quit", "")
	return m
}

func (m *menu) showUsage(u *claude.Usage, now time.Time) {
	session, sessionPct := limitLabel("Current session", u.FiveHour, now)
	weekly, weeklyPct := limitLabel("Weekly limit", u.SevenDay, now)

	systray.SetIcon(usageIcon(sessionPct, weeklyPct))
	m.session.SetTitle(session)
	m.weekly.SetTitle(weekly)
	m.updated.SetTitle("Last updated: " + now.Format("15:04:05"))
}

// showError keeps the last known values visible in the "updated" line so a
// transient network error does not wipe the menu.
func (m *menu) showError(err error) {
	systray.SetIcon(errorIcon())
	m.updated.SetTitle("Error: " + menuText(err.Error(), 70))
}

func limitLabel(name string, l *claude.Limit, now time.Time) (string, float64) {
	if l == nil {
		return name + ": n/a", 0
	}
	pct := min(max(l.Utilization, 0), 100)
	return fmt.Sprintf("%s: %.0f%%%s", name, pct, resetsIn(l.ResetsAt, now)), pct
}

func resetsIn(at, now time.Time) string {
	d := at.Sub(now).Round(time.Minute)
	if at.IsZero() || d <= 0 {
		return ""
	}
	h, m := int(d.Hours()), int(d.Minutes())%60
	switch {
	case h >= 24:
		return fmt.Sprintf(" · resets in %dd %dh", h/24, h%24)
	case h > 0:
		return fmt.Sprintf(" · resets in %dh %dm", h, m)
	default:
		return fmt.Sprintf(" · resets in %dm", m)
	}
}

// menuText flattens s to one line and truncates it to n runes.
func menuText(s string, n int) string {
	s = strings.Join(strings.Fields(s), " ")
	if utf8.RuneCountInString(s) <= n {
		return s
	}
	return string([]rune(s)[:n-1]) + "…"
}
