package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// usageColor returns a color between green and red based on percentage (0-100).
func usageColor(pct float64) color.RGBA {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	t := pct / 100.0

	var r, g uint8
	if t <= 0.5 {
		// green -> yellow
		r = uint8(math.Round(t * 2 * 255))
		g = 200
	} else {
		// yellow -> red
		r = 220
		g = uint8(math.Round((1 - (t-0.5)*2) * 200))
	}
	return color.RGBA{R: r, G: g, B: 0, A: 255}
}

// GenerateIcon creates a 44x22 @2x PNG with two horizontal progress bars.
// Top bar = session, bottom bar = weekly.
// Width is 44px to fit two 22px bars side by side, or use 22x44 (two bars stacked).
// For menu bar icon: 22x22 px (44x44 @2x for retina), two stacked bars.
func GenerateIcon(sessionPct, weeklyPct float64) []byte {
	// Icon dimensions (logical: 22x22, physical: 44x44 for @2x retina)
	const (
		physW = 44
		physH = 44
	)

	img := image.NewNRGBA(image.Rect(0, 0, physW, physH))

	// Background: transparent
	for y := 0; y < physH; y++ {
		for x := 0; x < physW; x++ {
			img.SetNRGBA(x, y, color.NRGBA{0, 0, 0, 0})
		}
	}

	drawBar := func(yStart int, pct float64, label string) {
		_ = label
		barH := 14 // bar height in physical pixels
		barY := yStart
		trackColor := color.NRGBA{80, 80, 80, 180}
		fillColor := usageColor(pct)
		fillW := int(math.Round(float64(physW) * pct / 100.0))

		for y := barY; y < barY+barH; y++ {
			for x := 0; x < physW; x++ {
				if y == barY || y == barY+barH-1 {
					// top/bottom border
					img.SetNRGBA(x, y, color.NRGBA{100, 100, 100, 200})
					continue
				}
				if x < fillW {
					img.SetNRGBA(x, y, color.NRGBA{fillColor.R, fillColor.G, fillColor.B, 230})
				} else {
					img.SetNRGBA(x, y, trackColor)
				}
			}
		}
	}

	// Session bar: top half
	drawBar(4, sessionPct, "S")
	// Weekly bar: bottom half
	drawBar(26, weeklyPct, "W")

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}

// GenerateErrorIcon creates a small red "!" icon for error states.
func GenerateErrorIcon() []byte {
	const (
		physW = 44
		physH = 44
	)
	img := image.NewNRGBA(image.Rect(0, 0, physW, physH))
	red := color.NRGBA{200, 50, 50, 220}

	// Draw a simple "!" shape
	for y := 0; y < physH; y++ {
		for x := 0; x < physW; x++ {
			cx := physW / 2
			dx := x - cx
			if dx < -3 || dx > 3 {
				continue
			}
			// exclamation body
			if y >= 6 && y <= 28 {
				img.SetNRGBA(x, y, red)
			}
			// dot
			if y >= 34 && y <= 40 {
				img.SetNRGBA(x, y, red)
			}
		}
	}

	var buf bytes.Buffer
	_ = png.Encode(&buf, img)
	return buf.Bytes()
}
