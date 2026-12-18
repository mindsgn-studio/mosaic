// Package skiarippleconf holds the pure-Go parts of Skia Ripple: its props,
// defaults, clamping and the built-in image. It does not import MyGo, so
// `go test` runs it anywhere.
package skiarippleconf

import (
	"image"
	"image/color"
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's SkiaRippleEffect.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width        float32 // width in DIPs
	Height       float32 // height in DIPs
	Amplitude    float64 // peak displacement of the ripple in DIPs, 0 to 100
	Frequency    float64 // angular frequency of the ripple, 0 to 100
	Decay        float64 // how fast the ripple fades, 0 to 50
	Speed        float64 // how fast the ripple travels, in DIPs a second, 1 to 10000
	Duration     float64 // how long a ripple lasts, in seconds, 0.1 to 30
	BorderRadius float64 // corner radius in DIPs, 0 to 4096
	Paused       bool    // freezes a ripple
}

// Defaults returns reacticx's default ripple settings.
func Defaults() Props {
	return Props{
		Width:        320,
		Height:       320,
		Amplitude:    12,
		Frequency:    15,
		Decay:        8,
		Speed:        1200,
		Duration:     4,
		BorderRadius: 0,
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
	p.Amplitude = kit.Clamp(p.Amplitude, 0, 100)
	p.Frequency = kit.Clamp(p.Frequency, 0, 100)
	p.Decay = kit.Clamp(p.Decay, 0, 50)
	p.Speed = kit.Clamp(p.Speed, 1, 10000)
	p.Duration = kit.Clamp(p.Duration, 0.1, 30)
	p.BorderRadius = kit.Clamp(p.BorderRadius, 0, 4096)
	return p
}

// DefaultImage draws the built-in card: a violet-to-coral gradient with a
// soft sun and dark hills. It stands in for the snapshot reacticx takes of
// its children.
func DefaultImage(w, h int) *image.RGBA {
	if w < 1 {
		w = 1
	}
	if h < 1 {
		h = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	sunX, sunY := 0.5*float64(w), 0.42*float64(h)
	sunR := 0.17 * math.Min(float64(w), float64(h))
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(maxInt(h-1, 1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(w-1, 1))
			r, g, b := mixRGB([3]float64{0.05, 0.07, 0.18}, [3]float64{0.36, 0.20, 0.56}, smooth(fy*1.7))
			r2, g2, b2 := mixRGB([3]float64{0.36, 0.20, 0.56}, [3]float64{1.0, 0.48, 0.58}, smooth((fy-0.55)*2.4))
			if fy > 0.55 {
				r, g, b = r2, g2, b2
			}
			d := math.Hypot(float64(x)-sunX, float64(y)-sunY)
			if d < sunR*1.5 {
				k := 1 - smooth(d/(sunR*1.5))
				r, g, b = lerp(r, 1.0, k*0.9), lerp(g, 0.86, k*0.9), lerp(b, 0.72, k*0.9)
			}
			hill := 0.76 + 0.06*math.Sin(fx*6.0+0.4) + 0.03*math.Sin(fx*15.0)
			if fy > hill {
				r, g, b = lerp(r, 0.05, 0.88), lerp(g, 0.04, 0.88), lerp(b, 0.13, 0.88)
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
