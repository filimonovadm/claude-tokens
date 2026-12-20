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

// run is the only goroutine that fetches data and updates the menu, so
// refreshes never overlap.
func run(client *claude.Client, m *menu, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		usage, err := client.Usage(ctx)
		cancel()
		if err != nil {
			log.Printf("refresh failed: %v", err)
			m.showError(err)
		} else {
			m.showUsage(usage, time.Now())
		}

		select {
		case <-ticker.C:
		case <-m.refresh.ClickedCh:
			ticker.Reset(interval)
		case <-m.quit.ClickedCh:
			systray.Quit()
			return
		}
	}
}

func showFatal(err error) {
	log.Print(err)
	systray.SetIcon(errorIcon())
	item := systray.AddMenuItem("Error: "+menuText(err.Error(), 80), "")
	item.Disable()
	systray.AddSeparator()
	quit := systray.AddMenuItem("Quit", "")
	go func() {
		<-quit.ClickedCh
		systray.Quit()
	}()
}
