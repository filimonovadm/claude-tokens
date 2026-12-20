// Command claude-tokens shows Claude usage limits in the macOS menu bar.
package main

import (
	"context"
	"log"
	"time"

	"fyne.io/systray"

	"github.com/filimonovadm/claude-tokens/internal/claude"
	"github.com/filimonovadm/claude-tokens/internal/config"
)

// version is set at build time: -ldflags "-X main.version=..."
var version = "dev"

func main() {
	log.SetFlags(log.LstdFlags | log.Lmsgprefix)
	log.SetPrefix("claude-tokens: ")
	systray.Run(onReady, func() {})
}

func onReady() {
	systray.SetTooltip("Claude usage limits")

	cfg, path, err := config.Load(config.SearchPaths())
	if err != nil {
		showFatal(err)
		return
	}
	if path != "" {
		log.Printf("using config %s", path)
	}

	client := claude.New(cfg.CookieSource(), "claude-tokens/"+version)
	m := newMenu()
	go run(client, m, cfg.Interval())
}

// staleAfter is how old the data may be when the menu opens before it is
// fetched again.
const staleAfter = 30 * time.Second

// run is the only goroutine that fetches data and updates the menu, so
// refreshes never overlap.
func run(client *claude.Client, m *menu, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		usage, err := client.Usage(ctx)
		cancel()
		fetched := time.Now()
		if err != nil {
			log.Printf("refresh failed: %v", err)
			m.showError(err)
		} else {
			m.showUsage(usage, fetched)
		}

		if !waitForRefresh(m, ticker, interval, fetched) {
			systray.Quit()
			return
		}
	}
}

// waitForRefresh blocks until the next refresh is due and reports false
// when the user quits.
func waitForRefresh(m *menu, ticker *time.Ticker, interval time.Duration, fetched time.Time) bool {
	for {
		select {
		case <-ticker.C:
			return true
		case <-systray.TrayOpenedCh:
			if time.Since(fetched) < staleAfter {
				continue
			}
		case <-m.refresh.ClickedCh:
		case <-m.session.value.ClickedCh:
		case <-m.weekly.value.ClickedCh:
		case <-m.quit.ClickedCh:
			return false
		}
		// The menu was opened with stale data, or an item was clicked.
		ticker.Reset(interval)
		return true
	}
}

func showFatal(err error) {
	log.Print(err)
	systray.SetIcon(statusIcon(0, 0, true))
	item := systray.AddMenuItem("Error: "+menuText(err.Error(), 80), "")
	item.Disable()
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "")
	go func() {
		<-quit.ClickedCh
		systray.Quit()
	}()
}
