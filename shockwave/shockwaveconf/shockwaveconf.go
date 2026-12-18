// Package shockwaveconf holds the pure-Go parts of Shockwave: its props,
// defaults, clamping and the built-in from/to images. It does not import MyGo,
// so `go test` runs it anywhere.
package shockwaveconf

import (
	"image"
	"image/color"
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's Shockwave. To plays the role of its
// value ("from" or "to"): changing it runs the wave transition.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width         float32 // width in DIPs
	Height        float32 // height in DIPs
	Duration      float64 // transition length in milliseconds, 50 to 20000
	OriginX       float64 // wave origin x in DIPs; -1 is the centre
	OriginY       float64 // wave origin y in DIPs; -1 is the centre
	ShockStrength float64 // strength of the lensing ring, 0 to 2
	LensingSpread float64 // how far the three colour channels separate, 0 to 3
	To            bool    // false shows the From image, true transitions to the To image
	Speed         float64 // playback speed multiplier, 0 to 10
	Paused        bool    // freezes a transition
}

// Defaults returns reacticx's default size and shockwave settings.
func Defaults() Props {
	return Props{
		Width:         300,
		Height:        300,
		Duration:      900,
		OriginX:       -1,
		OriginY:       -1,
		ShockStrength: 0.12,
		LensingSpread: 0.2,
		To:            false,
		Speed:         1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width > 4096 {
		p.Width = 4096
	}
	if !(p.Height > 0) {
		p.Height = d.Height
	}
	if p.Height > 4096 {
		p.Height = 4096
	}
	p.Duration = kit.Clamp(p.Duration, 50, 20000)
	p.OriginX = kit.Clamp(p.OriginX, -1, 4096)
	p.OriginY = kit.Clamp(p.OriginY, -1, 4096)
	p.ShockStrength = kit.Clamp(p.ShockStrength, 0, 2)
	p.LensingSpread = kit.Clamp(p.LensingSpread, 0, 3)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Origin resolves the wave origin in DIPs: the centre where OriginX or
// OriginY is negative, else the given coordinate.
func Origin(p Props) (x, y float64) {
	x, y = p.OriginX, p.OriginY
	if x < 0 {
		x = float64(p.Width) / 2
	}
	if y < 0 {
		y = float64(p.Height) / 2
	}
	return x, y
}

// DefaultFrom draws the built-in first image: a warm sunset over dark hills.
func DefaultFrom(w, h int) *image.RGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sunX, sunY := 0.5*float64(w), 0.48*float64(h)
	sunR := 0.15 * math.Min(float64(w), float64(h))
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(h-1+boolInt(h == 1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(w-1, 1))
			r, g, b := mixRGB([3]float64{0.22, 0.08, 0.38}, [3]float64{1.0, 0.45, 0.25}, smooth(fy*1.6))
			r2, g2, b2 := mixRGB([3]float64{1.0, 0.45, 0.25}, [3]float64{1.0, 0.85, 0.45}, smooth((fy-0.6)*2.5))
			if fy > 0.6 {
				r, g, b = r2, g2, b2
			}
			d := math.Hypot(float64(x)-sunX, float64(y)-sunY)
			if d < sunR {
				k := 1 - smooth(d/sunR)
				r, g, b = lerp(r, 1.0, k), lerp(g, 0.95, k), lerp(b, 0.75, k)
			}
			hill := 0.74 + 0.05*math.Sin(fx*7.0) + 0.03*math.Sin(fx*17.0+1.0)
			if fy > hill {
				shade := 0.06 + 0.08*(fy-hill)
				r, g, b = lerp(r, 0.08, 0.85), lerp(g, 0.04+shade, 0.85), lerp(b, 0.14, 0.85)
			}
			img.SetRGBA(x, y, color.RGBA{to8(r), to8(g), to8(b), 255})
		}
	}
	return img
}

// DefaultTo draws the built-in second image: a cool moonlit night with stars.
func DefaultTo(w, h int) *image.RGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	moonX, moonY := 0.34*float64(w), 0.36*float64(h)
	moonR := 0.12 * math.Min(float64(w), float64(h))
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(maxInt(h-1, 1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(w-1, 1))
			r, g, b := mixRGB([3]float64{0.02, 0.04, 0.16}, [3]float64{0.07, 0.24, 0.42}, smooth(fy*1.2))
			// Deterministic sparse stars in the upper sky.
			if fy < 0.6 && (x*7919+y*104729)%9973 < 4 {
				r, g, b = 0.92, 0.96, 1.0
			}
			d := math.Hypot(float64(x)-moonX, float64(y)-moonY)
			if d < moonR {
				k := 1 - smooth(d/moonR)
				r, g, b = lerp(r, 0.95, k), lerp(g, 0.97, k), lerp(b, 1.0, k)
			}
			ridge := 0.78 + 0.05*math.Sin(fx*5.0+0.5) + 0.025*math.Sin(fx*13.0)
			if fy > ridge {
				r, g, b = lerp(r, 0.02, 0.9), lerp(g, 0.06, 0.9), lerp(b, 0.12, 0.9)
			}
			img.SetRGBA(x, y, color.RGBA{to8(r), to8(g), to8(b), 255})
		}
	}
	return img
}

func boolInt(b bool) int {
	if b {
		return 1
	}
	return 0
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func smooth(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

func lerp(a, b, t float64) float64 { return a + (b-a)*t }

func mixRGB(a, b [3]float64, t float64) (float64, float64, float64) {
	return lerp(a[0], b[0], t), lerp(a[1], b[1], t), lerp(a[2], b[2], t)
}

func to8(v float64) uint8 {
	v = math.Max(0, math.Min(1, v))
	return uint8(math.Round(v * 255))
}
