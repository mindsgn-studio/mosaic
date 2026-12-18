// Package themedtoggleconf holds the pure-Go parts of Animated Theme Toggle:
// its props, defaults, clamping and easing. It does not import MyGo, so
// `go test` runs it anywhere.
package themedtoggleconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's AnimatedThemeToggle.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	IsDark      bool    // shows the moon when true, the sun when false
	Size        float32 // width and height in DIPs, 8 to 512
	Duration    float64 // transition length in milliseconds, 50 to 5000
	Color       string  // icon stroke colour, "#rgb" or "#rrggbb"
	StrokeWidth float64 // stroke width in viewBox units, 0.5 to 8
	Speed       float64 // animation speed multiplier, 0 to 10
	Paused      bool    // freezes the transition
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Size:        24,
		Duration:    700,
		Color:       "#000000",
		StrokeWidth: 2,
		Speed:       1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	if p.Size > 512 {
		p.Size = 512
	}
	if _, err := kit.ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	p.Duration = kit.Clamp(p.Duration, 50, 5000)
	p.StrokeWidth = kit.Clamp(p.StrokeWidth, 0.5, 8)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Ease is an ease-in-out curve for the sun-to-moon morph.
func Ease(t float64) float64 {
	t = kit.Clamp(t, 0, 1)
	return 0.5 - 0.5*math.Cos(math.Pi*t)
}

// PathLength maps a shape's scale to the drawn length, from 0 until the
// shape is 60% scaled, then drawing in.
func PathLength(scale float64) float64 {
	s := kit.Clamp(scale, 0, 1)
	if s <= 0.6 {
		return 0
	}
	return (s - 0.6) / 0.4
}

// ShapeScale is a shape's scale at progress: the sun shrinks as the moon
// grows.
func ShapeScale(progress float64) (sun, moon float64) {
	p := kit.Clamp(progress, 0, 1)
	return 1 - p, p
}
