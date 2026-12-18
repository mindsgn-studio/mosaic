// Package wavescrawlerconf holds the pure-Go parts of Wave Scrawler: its
// props, defaults, clamping, easing and the built-in images. It does not
// import MyGo, so `go test` runs it anywhere.
package wavescrawlerconf

import (
	"image"
	"image/color"
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's WaveScrawler. Index plays the role of
// its index prop: changing it runs the wave transition to that image.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width           float32 // width in DIPs
	Height          float32 // height in DIPs
	Duration        float64 // transition length in milliseconds, 50 to 20000
	Amplitude       float64 // strength of the wave displacement, 0 to 4
	Waves           float64 // number of waves in the pattern, 1 to 100
	ColorSeparation float64 // how far the colour channels separate, 0 to 20
	Index           float64 // which image to show, 0 to 15
	Speed           float64 // playback speed multiplier, 0 to 10
	Paused          bool    // freezes a transition
}

// Defaults returns reacticx's default size and wave settings.
func Defaults() Props {
	return Props{
		Width:           320,
		Height:          420,
		Duration:        800,
		Amplitude:       1,
		Waves:           30,
		ColorSeparation: 0.3,
		Index:           0,
		Speed:           1,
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
	p.Amplitude = kit.Clamp(p.Amplitude, 0, 4)
	p.Waves = kit.Clamp(p.Waves, 1, 100)
	p.ColorSeparation = kit.Clamp(p.ColorSeparation, 0, 20)
	p.Index = kit.Clamp(p.Index, 0, 15)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// ImageIndex turns Index into a valid index into n images.
func ImageIndex(index float64, n int) int {
	if n <= 0 {
		return 0
	}
	i := int(math.Round(index))
	if i < 0 {
		i = 0
	}
	if i >= n {
		i = n - 1
	}
	return i
}

// Ease is reacticx's cubic-bezier(0.4, 0, 0.2, 1) transition curve.
func Ease(x float64) float64 {
	x = kit.Clamp(x, 0, 1)
	if x <= 0 {
		return 0
	}
	if x >= 1 {
		return 1
	}
	lo, hi := 0.0, 1.0
	for i := 0; i < 24; i++ {
		mid := (lo + hi) / 2
		if bezier(mid, 0.4, 0.2) < x {
			lo = mid
		} else {
			hi = mid
		}
	}
	return bezier((lo+hi)/2, 0, 1)
}

func bezier(t, p1, p2 float64) float64 {
	mt := 1 - t
	return 3*mt*mt*t*p1 + 3*mt*t*t*p2 + t*t*t
}

// DefaultImages draws the three built-in scenes: a coral sunset, an emerald
// valley and a moonlit night. They stand in for reacticx's image sources.
func DefaultImages(w, h int) []*image.RGBA {
	return []*image.RGBA{DefaultImage(0, w, h), DefaultImage(1, w, h), DefaultImage(2, w, h)}
}

// DefaultImage draws one built-in scene by kind (0, 1 or 2; other values wrap).
func DefaultImage(kind, w, h int) *image.RGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	kind = ((kind % 3) + 3) % 3
	var top, mid, bottom [3]float64
	var orb [3]float64
	switch kind {
	case 0: // sunset
		top, mid, bottom = [3]float64{0.16, 0.06, 0.34}, [3]float64{1.0, 0.45, 0.28}, [3]float64{1.0, 0.82, 0.45}
		orb = [3]float64{1.0, 0.93, 0.72}
	case 1: // emerald
		top, mid, bottom = [3]float64{0.02, 0.10, 0.16}, [3]float64{0.04, 0.42, 0.36}, [3]float64{0.62, 0.88, 0.58}
		orb = [3]float64{0.92, 1.0, 0.86}
	default: // night
		top, mid, bottom = [3]float64{0.02, 0.03, 0.14}, [3]float64{0.08, 0.18, 0.42}, [3]float64{0.32, 0.42, 0.68}
		orb = [3]float64{0.93, 0.96, 1.0}
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	orbX, orbY := 0.5*float64(w), 0.4*float64(h)
	orbR := 0.16 * math.Min(float64(w), float64(h))
	fase := []float64{0.4, 1.3, 2.1}[kind]
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(maxInt(h-1, 1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(w-1, 1))
			r, g, b := mixRGB(top, mid, smooth(fy*1.7))
			if fy > 0.55 {
				r, g, b = mixRGB(mid, bottom, smooth((fy-0.55)*2.4))
			}
			if kind == 2 && fy < 0.6 && (x*7919+y*104729)%9973 < 4 {
				r, g, b = 0.92, 0.96, 1.0
			}
			d := math.Hypot(float64(x)-orbX, float64(y)-orbY)
			if d < orbR*1.4 {
				k := 1 - smooth(d/(orbR*1.4))
				r, g, b = lerp(r, orb[0], k), lerp(g, orb[1], k), lerp(b, orb[2], k)
			}
			hill := 0.76 + 0.06*math.Sin(fx*6.0+fase) + 0.03*math.Sin(fx*15.0+fase)
			if fy > hill {
				r, g, b = lerp(r, 0.04, 0.86), lerp(g, 0.05, 0.86), lerp(b, 0.12, 0.86)
			}
			img.SetRGBA(x, y, color.RGBA{to8(r), to8(g), to8(b), 255})
		}
	}
	return img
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
