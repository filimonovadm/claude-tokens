package config

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func cookie(t *testing.T, c *Config) string {
	t.Helper()
	v, err := c.CookieSource()(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLoadNoFileGivesDefaults(t *testing.T) {
	cfg, path, err := Load([]string{filepath.Join(t.TempDir(), "missing.json")})
	if err != nil || path != "" {
		t.Fatalf("Load = %q, %v", path, err)
	}
	if cfg.Interval() != defaultRefreshInterval {
		t.Fatalf("Interval = %v", cfg.Interval())
	}
}

func TestLoadFirstFoundWins(t *testing.T) {
	dir := t.TempDir()
	first := filepath.Join(dir, "a", "config.json")
	second := filepath.Join(dir, "b", "config.json")
	writeFile(t, second, `{"refresh_interval": 120}`)
	writeFile(t, first, `{"refresh_interval": 30}`)

	cfg, path, err := Load([]string{first, second})
	if err != nil {
		t.Fatal(err)
	}
	if path != first || cfg.Interval() != 30*time.Second {
		t.Fatalf("got %s, %v", path, cfg.Interval())
	}
}

func TestLoadInvalidJSON(t *testing.T) {
	p := filepath.Join(t.TempDir(), "config.json")
	writeFile(t, p, `{"cookies": "a"b"}`)
	if _, _, err := Load([]string{p}); err == nil {
		t.Fatal("expected a parse error")
	}
}

func TestInterval(t *testing.T) {
	for in, want := range map[int]time.Duration{
		0:   defaultRefreshInterval,
		-5:  defaultRefreshInterval,
		1:   minRefreshInterval,
		300: 5 * time.Minute,
	} {
		if got := (&Config{RefreshInterval: in}).Interval(); got != want {
			t.Errorf("Interval(%d) = %v, want %v", in, got, want)
		}
	}
}

func TestCookieSources(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	writeFile(t, filepath.Join(dir, "cookies.txt"), "  sessionKey=fromfile; other=1\n")
	writeFile(t, cfgPath, `{"cookies_file": "cookies.txt"}`)

	cfg, _, err := Load([]string{cfgPath})
	if err != nil {
		t.Fatal(err)
	}
	if got := cookie(t, cfg); got != "sessionKey=fromfile; other=1" {
		t.Errorf("cookies_file relative to config dir: %q", got)
	}

	// The file is re-read, so a refreshed cookie is picked up.
	writeFile(t, filepath.Join(dir, "cookies.txt"), "sessionKey=updated")
	if got := cookie(t, cfg); got != "sessionKey=updated" {
		t.Errorf("cookies_file re-read: %q", got)
	}

	if got := cookie(t, &Config{Cookies: "a=1; b=2"}); got != "a=1; b=2" {
		t.Errorf("cookies: %q", got)
	}
	if got := cookie(t, &Config{SessionKey: "k"}); got != "sessionKey=k" {
		t.Errorf("session_key: %q", got)
	}
	if got := cookie(t, &Config{SessionKey: "k", SessionKeyLC: "lc"}); got != "sessionKey=k; sessionKeyLC=lc" {
		t.Errorf("session_key + session_key_lc: %q", got)
	}
}

func TestCookiesFileMissing(t *testing.T) {
	cfg := &Config{CookiesFile: filepath.Join(t.TempDir(), "nope.txt")}
	if _, err := cfg.CookieSource()(context.Background()); err == nil {
		t.Fatal("expected an error for a missing cookies_file")
	}
}
