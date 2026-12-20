package main

import (
	"bytes"
	"image/color"
	"image/png"
	"math"
	"testing"
	"time"
)

func TestResetsLabel(t *testing.T) {
	now := time.Date(2026, 1, 1, 12, 0, 0, 0, time.UTC) // Thursday
	tests := []struct {
		at       time.Time
		withDate bool
		want     string
	}{
		{time.Time{}, false, "No reset scheduled"},
		{now.Add(-time.Minute), false, "Resets now"},
		{now.Add(20 * time.Second), false, "Resets now"},
		{now.Add(45 * time.Minute), false, "Resets in 45m"},
		{now.Add(time.Hour + 7*time.Minute), false, "Resets in 1h 7m"},
		{now.Add(33 * time.Hour), false, "Resets in 1d 9h"},
		{now.Add(33 * time.Hour), true, "Resets in 1d 9h · Fri 21:00"},
	}
	for _, tt := range tests {
		if got := resetsLabel(tt.at, now, tt.withDate); got != tt.want {
			t.Errorf("resetsLabel(%v, %v) = %q, want %q", tt.at.Sub(now), tt.withDate, got, tt.want)
		}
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

func TestLevelColor(t *testing.T) {
	green, red := levelStops[0].c, levelStops[len(levelStops)-1].c
	for _, pct := range []float64{-10, 0, 25, 50} {
		if c := levelColor(pct); c != green {
			t.Errorf("levelColor(%v) = %v, want green", pct, c)
		}
	}
	for _, pct := range []float64{100, 250} {
		if c := levelColor(pct); c != red {
			t.Errorf("levelColor(%v) = %v, want red", pct, c)
		}
	}
	if c := levelColor(70); c != (color.NRGBA{255, 204, 0, 255}) {
		t.Errorf("levelColor(70) = %v, want systemYellow", c)
	}
	// The hue only moves towards red as usage grows.
	for p := 0.0; p < 100; p++ {
		if hue(levelColor(p+1)) > hue(levelColor(p))+1e-9 {
			t.Fatalf("hue grows between %v%% and %v%%", p, p+1)
		}
	}
}

// hue returns the HSV hue in degrees.
func hue(c color.NRGBA) float64 {
	r, g, b := float64(c.R), float64(c.G), float64(c.B)
	hi, lo := max(r, g, b), min(r, g, b)
	if hi == lo {
		return 0
	}
	var h float64
	switch hi {
	case r:
		h = (g - b) / (hi - lo)
	case g:
		h = 2 + (b-r)/(hi-lo)
	default:
		h = 4 + (r-g)/(hi-lo)
	}
	return math.Mod(h*60+360, 360)
}

func TestIconsAreValidPNG(t *testing.T) {
	icons := map[string][]byte{
		"status": statusIcon(30, 90, false),
		"stale":  statusIcon(30, 90, true),
		"ring":   ringIcon(42),
		"full":   ringIcon(100),
		"blank":  blankIcon(),
	}
	for name, data := range icons {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatalf("%s icon: %v", name, err)
		}
		if b := img.Bounds(); b.Dx() != iconPx || b.Dy() != iconPx {
			t.Errorf("%s icon size = %v", name, b)
		}
	}
}

func TestStatusIconFillGrowsWithUsage(t *testing.T) {
	filled := func(pct float64) int {
		img, _ := png.Decode(bytes.NewReader(statusIcon(pct, 0, false)))
		n := 0
		const y = 11 // middle of the top bar
		for x := range iconPx {
			if c := color.NRGBAModel.Convert(img.At(x, y)).(color.NRGBA); c.A > 200 {
				n++
			}
		}
		return n
	}
	if a, b, c := filled(0), filled(50), filled(100); a != 0 || b <= a || c <= b {
		t.Errorf("opaque pixels in top bar: 0%%=%d 50%%=%d 100%%=%d", a, b, c)
	}
}
