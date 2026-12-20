package main

import (
	"bytes"
	"image/png"
	"testing"
	"time"

	"github.com/filimonovadm/claude-tokens/internal/claude"
)

func TestResetsIn(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		at   time.Time
		want string
	}{
		{time.Time{}, ""},
		{now.Add(-time.Minute), ""},
		{now.Add(20 * time.Second), ""},
		{now.Add(45 * time.Minute), " · resets in 45m"},
		{now.Add(2*time.Hour + 5*time.Minute), " · resets in 2h 5m"},
		{now.Add(3*24*time.Hour + 4*time.Hour), " · resets in 3d 4h"},
	}
	for _, tt := range tests {
		if got := resetsIn(tt.at, now); got != tt.want {
			t.Errorf("resetsIn(%v) = %q, want %q", tt.at.Sub(now), got, tt.want)
		}
	}
}

func TestLimitLabel(t *testing.T) {
	now := time.Now()
	if got, pct := limitLabel("Weekly", nil, now); got != "Weekly: n/a" || pct != 0 {
		t.Errorf("nil limit: %q, %v", got, pct)
	}
	if got, pct := limitLabel("Weekly", &claude.Limit{Utilization: 130}, now); got != "Weekly: 100%" || pct != 100 {
		t.Errorf("clamped limit: %q, %v", got, pct)
	}
}

func TestMenuText(t *testing.T) {
	tests := []struct {
		in   string
		n    int
		want string
	}{
		{"short", 10, "short"},
		{"line one\nline  two", 50, "line one line two"},
		{"abcdefghij", 5, "abcd…"},
		{"привет мир", 4, "при…"}, // must not split a multi-byte rune
	}
	for _, tt := range tests {
		if got := menuText(tt.in, tt.n); got != tt.want {
			t.Errorf("menuText(%q, %d) = %q, want %q", tt.in, tt.n, got, tt.want)
		}
	}
}

func TestUsageColor(t *testing.T) {
	if c := usageColor(0); c.R != 0 || c.G != 200 {
		t.Errorf("0%% should be green, got %v", c)
	}
	if c := usageColor(50); c.R != 255 || c.G != 200 {
		t.Errorf("50%% should be yellow, got %v", c)
	}
	if c := usageColor(100); c.R != 220 || c.G != 0 {
		t.Errorf("100%% should be red, got %v", c)
	}
	if usageColor(-10) != usageColor(0) || usageColor(250) != usageColor(100) {
		t.Error("out-of-range values must be clamped")
	}
}

func TestIconsAreValidPNG(t *testing.T) {
	for name, data := range map[string][]byte{"usage": usageIcon(30, 90), "error": errorIcon()} {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s icon: %v", name, err)
		}
		if b := img.Bounds(); b.Dx() != iconSize || b.Dy() != iconSize {
			t.Errorf("%s icon size = %v", name, b)
		}
	}
}
