package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type Config struct {
	// CookiesFile: path to a plain-text file with the raw Cookie header value.
	// Use this instead of embedding cookies in JSON to avoid escaping issues.
	CookiesFile string `json:"cookies_file"`

	// Cookies: raw Cookie header string (must be valid JSON — escape " as \")
	Cookies string `json:"cookies"`

	// Individual cookie fields
	SessionKey   string `json:"session_key"`
	SessionKeyLC string `json:"session_key_lc"`

	RefreshInterval int `json:"refresh_interval"` // seconds, default 60

	// resolved at load time, not from JSON
	resolvedCookies string
}

func configDir() string {
	exe, err := os.Executable()
	if err != nil {
		return "."
	}
	return filepath.Dir(exe)
}

func findFile(name string) string {
	// check next to binary first, then cwd
	p := filepath.Join(configDir(), name)
	if _, err := os.Stat(p); err == nil {
		return p
	}
	return name
}

func LoadConfig() (*Config, error) {
	cfgPath := findFile("config.json")

	data, err := os.ReadFile(cfgPath)
	if err != nil {
		// No config.json — try Claude Desktop keychain automatically
		return loadFromKeychain()
	}

	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("invalid config.json — JSON parse error: %v\n\nTip: if your cookies contain special characters, use cookies_file instead:\n  1. Save cookies to cookies.txt (plain text, no quotes)\n  2. Set {\"cookies_file\": \"cookies.txt\"} in config.json", err)
	}

	// Resolve auth: explicit config > auto keychain fallback
	switch {
	case cfg.CookiesFile != "":
		cookiePath := cfg.CookiesFile
		if !filepath.IsAbs(cookiePath) {
			cookiePath = filepath.Join(configDir(), cookiePath)
			if _, err2 := os.Stat(cookiePath); os.IsNotExist(err2) {
				cookiePath = cfg.CookiesFile // try cwd
			}
		}
		raw, err := os.ReadFile(cookiePath)
		if err != nil {
			return nil, fmt.Errorf("cannot read cookies_file %q: %w", cfg.CookiesFile, err)
		}
		cfg.resolvedCookies = strings.TrimSpace(string(raw))

	case cfg.Cookies != "":
		cfg.resolvedCookies = cfg.Cookies

	case cfg.SessionKey != "":
		cfg.resolvedCookies = "sessionKey=" + cfg.SessionKey
		if cfg.SessionKeyLC != "" {
			cfg.resolvedCookies += "; sessionKeyLC=" + cfg.SessionKeyLC
		}

	default:
		// Nothing explicit in config — try Claude Desktop keychain automatically
		keychainCfg, err := loadFromKeychain()
		if err != nil {
			return nil, fmt.Errorf("no auth configured and Claude Desktop keychain unavailable: %w\n\nManual option: add to config.json one of:\n  {\"cookies_file\": \"cookies.txt\"}  — paste Cookie header into cookies.txt\n  {\"session_key\": \"sk-ant-...\"}    — paste sessionKey cookie value", err)
		}
		cfg.resolvedCookies = keychainCfg.resolvedCookies
	}

	if cfg.RefreshInterval <= 0 {
		cfg.RefreshInterval = 60
	}

	return &cfg, nil
}

func loadFromKeychain() (*Config, error) {
	sk, sklc, err := ReadClaudeDesktopCookies()
	if err != nil {
		return nil, err
	}
	cookies := "sessionKey=" + sk
	if sklc != "" {
		cookies += "; sessionKeyLC=" + sklc
	}
	return &Config{
		resolvedCookies: cookies,
		RefreshInterval: 60,
	}, nil
}
