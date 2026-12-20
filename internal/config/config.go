// Package config loads the optional config.json and decides where the
// claude.ai session cookie comes from.
package config

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/filimonovadm/claude-tokens/internal/claude"
	"github.com/filimonovadm/claude-tokens/internal/cookies"
)

const (
	fileName               = "config.json"
	defaultRefreshInterval = 60 * time.Second
	minRefreshInterval     = 10 * time.Second
)

// Config is the content of config.json. Every field is optional; with no
// auth fields set the session is read from Claude Desktop.
type Config struct {
	// CookiesFile is a file holding a raw Cookie header value. A relative
	// path is resolved against the directory of config.json.
	CookiesFile string `json:"cookies_file"`
	// Cookies is a raw Cookie header value.
	Cookies string `json:"cookies"`
	// SessionKey and SessionKeyLC are individual cookie values.
	SessionKey   string `json:"session_key"`
	SessionKeyLC string `json:"session_key_lc"`
	// RefreshInterval is the polling interval in seconds.
	RefreshInterval int `json:"refresh_interval"`

	dir string // directory of the loaded config.json
}

// SearchPaths lists where config.json is looked for, in order.
func SearchPaths() []string {
	var paths []string
	if dir, err := os.UserConfigDir(); err == nil { // ~/Library/Application Support on macOS
		paths = append(paths, filepath.Join(dir, "claude-tokens", fileName))
	}
	if exe, err := os.Executable(); err == nil {
		paths = append(paths, filepath.Join(filepath.Dir(exe), fileName))
	}
	return paths
}

// Load reads the first config.json found in paths. If none exists it
// returns the defaults; the returned path is then empty.
func Load(paths []string) (*Config, string, error) {
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return nil, p, err
		}
		cfg := &Config{dir: filepath.Dir(p)}
		if err := json.Unmarshal(data, cfg); err != nil {
			return nil, p, fmt.Errorf("parse %s: %w", p, err)
		}
		return cfg, p, nil
	}
	return &Config{}, "", nil
}

// Interval returns the polling interval, applying the default and a floor.
func (c *Config) Interval() time.Duration {
	if c.RefreshInterval <= 0 {
		return defaultRefreshInterval
	}
	return max(time.Duration(c.RefreshInterval)*time.Second, minRefreshInterval)
}

// CookieSource returns the configured way of obtaining the Cookie header.
func (c *Config) CookieSource() claude.CookieSource {
	switch {
	case c.CookiesFile != "":
		path := c.CookiesFile
		if !filepath.IsAbs(path) {
			path = filepath.Join(c.dir, path)
		}
		// Re-read on every call so an updated file is picked up without a restart.
		return func(context.Context) (string, error) {
			raw, err := os.ReadFile(path)
			if err != nil {
				return "", fmt.Errorf("read cookies_file: %w", err)
			}
			return strings.TrimSpace(string(raw)), nil
		}
	case c.Cookies != "":
		return static(c.Cookies)
	case c.SessionKey != "":
		return static(joinCookies(map[string]string{
			"sessionKey":   c.SessionKey,
			"sessionKeyLC": c.SessionKeyLC,
		}))
	default:
		return claudeDesktop
	}
}

func static(v string) claude.CookieSource {
	return func(context.Context) (string, error) { return v, nil }
}

func claudeDesktop(ctx context.Context) (string, error) {
	store, err := cookies.ClaudeDesktop()
	if err != nil {
		return "", err
	}
	vals, err := store.Read(ctx, "claude.ai", "sessionKey", "sessionKeyLC")
	if err != nil {
		return "", fmt.Errorf("read Claude Desktop session: %w", err)
	}
	if vals["sessionKey"] == "" {
		return "", errors.New("not signed in to Claude Desktop (no sessionKey cookie)")
	}
	return joinCookies(vals), nil
}

// joinCookies builds a Cookie header in a stable order, skipping empty values.
func joinCookies(vals map[string]string) string {
	var parts []string
	for _, name := range []string{"sessionKey", "sessionKeyLC"} {
		if v := vals[name]; v != "" {
			parts = append(parts, name+"="+v)
		}
	}
	return strings.Join(parts, "; ")
}
