// Package auraliftconf holds the pure-Go parts of Aura Lift: its props,
// defaults, clamping and timing helpers. It does not import MyGo, so
// `go test` runs it anywhere.
package auraliftconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// FadeDuration is the milliseconds the overlay takes to fade out after the
// lift finishes.
const FadeDuration = 400.0

// Props mirrors the props of reacticx's AuraLift provider. reacticx wraps
// arbitrary children and captures them; here the component draws a glass
// card of its own with a Label, and clicking it lifts the aura.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width     float32 // card width in DIPs, 80 to 1200
	Height    float32 // card height in DIPs, 48 to 800
	Radius    float32 // corner radius in DIPs, 0 to 200
	Duration  float64 // aura lift length in milliseconds, 200 to 10000
	Label     string  // text on the card
	TintColor string  // aura glow colour, "#rgb" or "#rrggbb"
	Speed     float64 // animation speed multiplier, 0 to 10
	Paused    bool    // freezes the aura animation
}

// Defaults returns the default look: a glass card with a cool aura.
func Defaults() Props {
	return Props{
		Width:     300,
		Height:    168,
		Radius:    24,
		Duration:  2000,
		Label:     "Aura Lift",
		TintColor: "#8fd6ff",
		Speed:     1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width < 80 {
		p.Width = 80
	}
	if p.Width > 1200 {
		p.Width = 1200
	}
	if !(p.Height > 0) {
		p.Height = d.Height
	}
	if p.Height < 48 {
		p.Height = 48
	}
	if p.Height > 800 {
		p.Height = 800
	}
	if p.Radius < 0 {
		p.Radius = 0
	}
	if p.Radius > 200 {
		p.Radius = 200
	}
	if p.Label == "" {
		p.Label = d.Label
	}
	if _, err := kit.ParseHex(p.TintColor); err != nil {
		p.TintColor = d.TintColor
	}
	p.Duration = kit.Clamp(p.Duration, 200, 10000)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Range is the sine swell of the lift at progress, from 0 up to 1 and back.
func Range(progress float64) float64 {
	return math.Sin(kit.Clamp(progress, 0, 1) * math.Pi)
}

// EaseIn is reacticx's easeIn: 1 - cos(x * pi / 2).
func EaseIn(x float64) float64 {
	return 1 - math.Cos(kit.Clamp(x, 0, 1)*math.Pi/2)
}

// FadeOpacity is the overlay's opacity during the fade, from 1 to 0.
func FadeOpacity(fade float64) float64 {
	return 1 - kit.Clamp(fade/FadeDuration, 0, 1)
}

// Advance moves the lift clock by dt seconds. It returns the new progress,
// fade time and whether the lift is still active.
func Advance(progress, fade, dt float64, pr Props) (float64, float64, bool) {
	if dt < 0 {
		dt = 0
	}
	if progress < 1 {
		if !pr.Paused && pr.Duration > 0 {
			progress += dt * 1000 * pr.Speed / pr.Duration
		}
		if progress < 1 {
			return progress, 0, true
		}
		progress = 1
	}
	if !pr.Paused {
		fade += dt * 1000
	}
	if fade >= FadeDuration {
		return 0, 0, false
	}
	return progress, fade, true
}
