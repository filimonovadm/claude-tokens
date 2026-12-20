package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// Menu bar icons are 22×22 pt; we render at 2× for Retina displays.
const iconSize = 44

var (
	trackColor  = color.NRGBA{80, 80, 80, 180}
	borderColor = color.NRGBA{100, 100, 100, 200}
	errorColor  = color.NRGBA{200, 50, 50, 220}
)

// usageColor maps 0–100 % to a green → yellow → red gradient.
func usageColor(pct float64) color.NRGBA {
	t := min(max(pct, 0), 100) / 100
	if t <= 0.5 {
		return color.NRGBA{R: uint8(math.Round(t * 2 * 255)), G: 200, A: 230}
	}
	return color.NRGBA{R: 220, G: uint8(math.Round((1 - (t-0.5)*2) * 200)), A: 230}
}

// usageIcon draws two stacked progress bars: session on top, weekly below.
func usageIcon(sessionPct, weeklyPct float64) []byte {
	img := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	drawBar(img, 4, sessionPct)
	drawBar(img, 26, weeklyPct)
	return encodePNG(img)
}

func drawBar(img *image.NRGBA, top int, pct float64) {
	const height = 14
	fill := usageColor(pct)
	fillW := int(math.Round(iconSize * min(max(pct, 0), 100) / 100))

	for y := top; y < top+height; y++ {
		for x := 0; x < iconSize; x++ {
			switch {
			case y == top || y == top+height-1:
				img.SetNRGBA(x, y, borderColor)
			case x < fillW:
				img.SetNRGBA(x, y, fill)
			default:
				img.SetNRGBA(x, y, trackColor)
			}
		}
	}
}

// errorIcon draws a red exclamation mark.
func errorIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	const cx = iconSize / 2
	for y := 0; y < iconSize; y++ {
		if (y < 6 || y > 28) && (y < 34 || y > 40) {
			continue
		}
		for x := cx - 3; x <= cx+3; x++ {
			img.SetNRGBA(x, y, errorColor)
		}
	}
	return encodePNG(img)
}

func encodePNG(img image.Image) []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		panic(err) // encoding an in-memory NRGBA image cannot fail
	}
	return buf.Bytes()
}
