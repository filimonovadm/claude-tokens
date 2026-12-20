package main

//go:generate go build -o claude-tokens .

import (
	"fmt"
	"time"

	"github.com/getlantern/systray"
)

func main() {
	systray.Run(onReady, onExit)
}

func onExit() {}

func onReady() {
	cfg, err := LoadConfig()
	if err != nil {
		systray.SetIcon(GenerateErrorIcon())
		systray.SetTitle("")
		mErr := systray.AddMenuItem("Error: "+err.Error(), "")
		mErr.Disable()
		systray.AddSeparator()
		mQuit := systray.AddMenuItem("Quit", "Quit claude-tokens")
		go func() {
			<-mQuit.ClickedCh
			systray.Quit()
		}()
		return
	}

	systray.SetIcon(GenerateIcon(0, 0))
	systray.SetTitle("")
	systray.SetTooltip("Claude Token Usage")

	// Menu items
	mTitle := systray.AddMenuItem("Claude Token Usage", "")
	mTitle.Disable()
	systray.AddSeparator()

	mSession := systray.AddMenuItem("Current session: loading...", "5-hour rolling window")
	mSession.Disable()
	mWeekly := systray.AddMenuItem("Weekly limit: loading...", "7-day rolling window")
	mWeekly.Disable()

	systray.AddSeparator()
	mLastUpdated := systray.AddMenuItem("Last updated: —", "")
	mLastUpdated.Disable()
	systray.AddSeparator()
	mRefresh := systray.AddMenuItem("Refresh now", "Force refresh data")
	systray.AddSeparator()
	mQuit := systray.AddMenuItem("Quit", "Quit claude-tokens")

	client := newHTTPClient()
	var orgUUID string

	refresh := func() {
		if orgUUID == "" {
			uid, err := fetchOrgUUID(client, cfg)
			if err != nil {
				systray.SetIcon(GenerateErrorIcon())
				mSession.SetTitle("Session: error — " + truncate(err.Error(), 50))
				mWeekly.SetTitle("Weekly: error")
				return
			}
			orgUUID = uid
		}

		usage, err := fetchUsage(client, cfg, orgUUID)
		if err != nil {
			systray.SetIcon(GenerateErrorIcon())
			mSession.SetTitle("Session: error — " + truncate(err.Error(), 50))
			mWeekly.SetTitle("Weekly: error")
			return
		}

		sessionPct := 0.0
		weeklyPct := 0.0
		sessionLabel := "Current session: N/A"
		weeklyLabel := "Weekly limit: N/A"

		if usage.FiveHour != nil {
			sessionPct = clamp(usage.FiveHour.Utilization, 0, 100)
			resetsIn := formatResetsAt(usage.FiveHour.ResetsAt)
			sessionLabel = fmt.Sprintf("Current session: %.0f%%%s", sessionPct, resetsIn)
		}
		if usage.SevenDay != nil {
			weeklyPct = clamp(usage.SevenDay.Utilization, 0, 100)
			resetsIn := formatResetsAt(usage.SevenDay.ResetsAt)
			weeklyLabel = fmt.Sprintf("Weekly limit: %.0f%%%s", weeklyPct, resetsIn)
		}

		systray.SetIcon(GenerateIcon(sessionPct, weeklyPct))
		mSession.SetTitle(sessionLabel)
		mWeekly.SetTitle(weeklyLabel)
		mLastUpdated.SetTitle("Last updated: " + time.Now().Format("15:04:05"))
	}

	// Initial fetch
	go refresh()

	// Periodic refresh
	ticker := time.NewTicker(time.Duration(cfg.RefreshInterval) * time.Second)

	go func() {
		for {
			select {
			case <-ticker.C:
				refresh()
			case <-mRefresh.ClickedCh:
				go refresh()
			case <-mQuit.ClickedCh:
				ticker.Stop()
				systray.Quit()
				return
			}
		}
	}()

}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}

func clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatResetsAt(resetsAt string) string {
	if resetsAt == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, resetsAt)
	if err != nil {
		return ""
	}
	d := time.Until(t)
	if d <= 0 {
		return ""
	}
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	if h > 0 {
		return fmt.Sprintf(" · resets in %dh %dm", h, m)
	}
	return fmt.Sprintf(" · resets in %dm", m)
}
