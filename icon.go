package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
)

// macOS draws status bar and menu item images at 16×16 pt, so every image is
// rendered at 32×32 px for Retina screens.
const iconPx = 32

var (
	trackColor = color.NRGBA{128, 128, 128, 90}
	badgeColor = color.NRGBA{255, 59, 48, 255}
	white      = color.NRGBA{255, 255, 255, 255}
)

// levelStops is a green → yellow → orange → red ramp built from the macOS
// system colors. Usage stays green for most of the range and turns warm
// only when it is worth paying attention.
var levelStops = []struct {
	at float64
	c  color.NRGBA
}{
	{0.00, color.NRGBA{52, 199, 89, 255}}, // systemGreen
	{0.50, color.NRGBA{52, 199, 89, 255}}, // systemGreen
	{0.70, color.NRGBA{255, 204, 0, 255}}, // systemYellow
	{0.85, color.NRGBA{255, 149, 0, 255}}, // systemOrange
	{1.00, color.NRGBA{255, 59, 48, 255}}, // systemRed
}

// levelColor maps a 0–100 % value onto levelStops.
func levelColor(pct float64) color.NRGBA {
	t := clampPct(pct) / 100
	for i := 1; i < len(levelStops); i++ {
		lo, hi := levelStops[i-1], levelStops[i]
		if t <= hi.at {
			f := (t - lo.at) / (hi.at - lo.at)
			return color.NRGBA{
				R: lerp8(lo.c.R, hi.c.R, f),
				G: lerp8(lo.c.G, hi.c.G, f),
				B: lerp8(lo.c.B, hi.c.B, f),
				A: 255,
			}
		}
	}
	return levelStops[len(levelStops)-1].c
}

// statusIcon draws two capsule progress bars: session on top, weekly below.
// A stale icon (last refresh failed) dims the bars and adds a red badge.
func statusIcon(sessionPct, weeklyPct float64, stale bool) []byte {
	c := newCanvas()
	const (
		left, right = 2.0, 30.0
		height      = 8.0
	)
	for _, bar := range []struct{ top, pct float64 }{{7, sessionPct}, {17, weeklyPct}} {
		c.fill(capsule(left, bar.top, right, bar.top+height), trackColor)
		if p := clampPct(bar.pct); p > 0 {
			// The fill is never shorter than a circle, so 1 % is still visible.
			end := left + math.Max(height, (right-left)*p/100)
			col := levelColor(p)
			if stale {
				col.A = 110
			}
			c.fill(capsule(left, bar.top, end, bar.top+height), col)
		}
	}
	if stale {
		c.badge(25, 7)
	}
	return c.png()
}

// ringIcon draws a circular progress indicator for a menu item.
func ringIcon(pct float64) []byte {
	c := newCanvas()
	const cx, cy, radius, width = 16.0, 16.0, 11.0, 5.0
	c.fill(ring(cx, cy, radius, width), trackColor)
	if p := clampPct(pct); p > 0 {
		c.fill(arc(cx, cy, radius, width, 2*math.Pi*p/100), levelColor(p))
	}
	return c.png()
}

// blankIcon is a transparent spacer that keeps menu text aligned.
func blankIcon() []byte { return newCanvas().png() }

// --- rasterizer ---------------------------------------------------------

// sdf is a signed distance field in pixels: negative inside the shape.
type sdf func(x, y float64) float64

type canvas struct{ img *image.NRGBA }

func newCanvas() canvas {
	return canvas{image.NewNRGBA(image.Rect(0, 0, iconPx, iconPx))}
}

// fill composites the shape over the canvas, using the distance at each
// pixel center as a one-pixel-wide anti-aliasing ramp.
func (c canvas) fill(shape sdf, col color.NRGBA) {
	for y := range iconPx {
		for x := range iconPx {
			coverage := math.Min(math.Max(0.5-shape(float64(x)+0.5, float64(y)+0.5), 0), 1)
			if coverage > 0 {
				c.blend(x, y, col, coverage)
			}
		}
	}
}

// blend is Porter-Duff "source over" on non-premultiplied pixels.
func (c canvas) blend(x, y int, src color.NRGBA, coverage float64) {
	dst := c.img.NRGBAAt(x, y)
	sa := float64(src.A) / 255 * coverage
	da := float64(dst.A) / 255
	oa := sa + da*(1-sa)
	if oa == 0 {
		return
	}
	mix := func(s, d uint8) uint8 {
		return uint8(math.Round((float64(s)*sa + float64(d)*da*(1-sa)) / oa))
	}
	c.img.SetNRGBA(x, y, color.NRGBA{mix(src.R, dst.R), mix(src.G, dst.G), mix(src.B, dst.B), uint8(math.Round(oa * 255))})
}

// badge draws a red circle with a white exclamation mark.
func (c canvas) badge(cx, cy float64) {
	c.fill(circle(cx, cy, 6.5), badgeColor)
	c.fill(capsule(cx-1.1, cy-4, cx+1.1, cy+1.2), white)
	c.fill(circle(cx, cy+3.3, 1.1), white)
}

func (c canvas) png() []byte {
	var buf bytes.Buffer
	if err := png.Encode(&buf, c.img); err != nil {
		panic(err) // encoding an in-memory NRGBA image cannot fail
	}
	return buf.Bytes()
}

// --- shapes -------------------------------------------------------------

func circle(cx, cy, r float64) sdf {
	return func(x, y float64) float64 { return math.Hypot(x-cx, y-cy) - r }
}

// capsule is a rectangle with fully rounded short ends.
func capsule(x0, y0, x1, y1 float64) sdf {
	r := math.Min(x1-x0, y1-y0) / 2
	cx, cy := (x0+x1)/2, (y0+y1)/2
	hw, hh := (x1-x0)/2-r, (y1-y0)/2-r
	return func(x, y float64) float64 {
		qx, qy := math.Abs(x-cx)-hw, math.Abs(y-cy)-hh
		outside := math.Hypot(math.Max(qx, 0), math.Max(qy, 0))
		inside := math.Min(math.Max(qx, qy), 0)
		return outside + inside - r
	}
}

func ring(cx, cy, r, width float64) sdf {
	return func(x, y float64) float64 { return math.Abs(math.Hypot(x-cx, y-cy)-r) - width/2 }
}

// arc is a ring segment starting at 12 o'clock and running clockwise for
// sweep radians, with round caps.
func arc(cx, cy, r, width, sweep float64) sdf {
	if sweep >= 2*math.Pi {
		return ring(cx, cy, r, width)
	}
	endX, endY := cx+r*math.Sin(sweep), cy-r*math.Cos(sweep)
	return func(x, y float64) float64 {
		angle := math.Atan2(x-cx, cy-y) // 0 at the top, growing clockwise
		if angle < 0 {
			angle += 2 * math.Pi
		}
		if angle <= sweep {
			return math.Abs(math.Hypot(x-cx, y-cy)-r) - width/2
		}
		toStart := math.Hypot(x-cx, y-(cy-r))
		toEnd := math.Hypot(x-endX, y-endY)
		return math.Min(toStart, toEnd) - width/2
	}
}

// --- helpers ------------------------------------------------------------

func clampPct(p float64) float64 { return min(max(p, 0), 100) }

func lerp8(a, b uint8, f float64) uint8 {
	return uint8(math.Round(float64(a) + (float64(b)-float64(a))*f))
}
