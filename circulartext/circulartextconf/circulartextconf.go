// Package circulartextconf holds the pure-Go parts of Circular Text: its
// props, defaults, clamping, letter geometry and press-effect rules. It does
// not import MyGo, so `go test` runs it anywhere.
package circulartextconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's CircularText.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Text         string  // the text to set around the circle
	SpinDuration float64 // seconds for one full turn, 1 to 120
	PressEffect  string  // "speedUp", "slowDown", "pause", "goBonkers" or "none"
	Radius       float64 // circle radius in DIPs, 10 to 1000
	FontSize     float64 // font size in DIPs, 6 to 200
	Color        string  // text colour, "#rgb" or "#rrggbb"
	Speed        float64 // animation speed multiplier, 0 to 10
	Paused       bool    // freezes the rotation and scale
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Text:         " ✦ ⋆ REACTICX IS ✦ ⋆ AWESOME",
		SpinDuration: 20,
		PressEffect:  "speedUp",
		Radius:       85,
		FontSize:     24,
		Color:        "#ffffff",
		Speed:        1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if p.Text == "" {
		p.Text = d.Text
	}
	p.SpinDuration = kit.Clamp(p.SpinDuration, 1, 120)
	p.PressEffect = NormalizePressEffect(p.PressEffect)
	p.Radius = kit.Clamp(p.Radius, 10, 1000)
	p.FontSize = kit.Clamp(p.FontSize, 6, 200)
	if _, err := kit.ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// NormalizePressEffect maps a press effect to one of the supported values.
// "accelerate" is accepted as an alias of "speedUp", as the reacticx docs and
// source disagree on the name.
func NormalizePressEffect(effect string) string {
	switch effect {
	case "":
		return Defaults().PressEffect
	case "accelerate":
		return "speedUp"
	case "speedUp", "slowDown", "pause", "goBonkers", "none":
		return effect
	default:
		return Defaults().PressEffect
	}
}

// PressMultiplier is the spin speed multiplier while the ring is pressed.
func PressMultiplier(effect string) float64 {
	switch NormalizePressEffect(effect) {
	case "speedUp":
		return 4
	case "slowDown":
		return 0.5
	case "pause":
		return 0
	case "goBonkers":
		return 20
	default:
		return 1
	}
}

// PressScale is the scale the ring springs to while it is pressed.
func PressScale(effect string) float64 {
	if NormalizePressEffect(effect) == "goBonkers" {
		return 0.8
	}
	return 1
}

// ContainerSize is the square that holds the ring: the diameter plus one font
// size on each side, as reacticx's containerSize.
func ContainerSize(radius, fontSize float64) float64 {
	return radius*2 + fontSize*2
}

// LetterAngle is a letter's angle around the circle in degrees, starting at
// the top and going clockwise.
func LetterAngle(index, total int) float64 {
	if total <= 0 {
		return -90
	}
	return (360/float64(total))*float64(index) - 90
}

// LetterPosition is a letter's centre relative to the circle's centre.
func LetterPosition(angle, radius float64) (x, y float64) {
	rad := angle * math.Pi / 180
	return radius * math.Cos(rad), radius * math.Sin(rad)
}

// LetterRotation is the rotation of a letter so its top points away from the
// circle's centre.
func LetterRotation(angle float64) float64 { return angle + 90 }

// Spring is a damped oscillator for the press scale.
type Spring struct {
	X, V float64
}

// Advance moves s toward target by dt seconds.
func (s *Spring) Advance(dt, target, stiffness, damping, mass float64) {
	if dt <= 0 {
		return
	}
	if mass <= 0 {
		mass = 1
	}
	const step = 1.0 / 240.0
	for dt > 0 {
		h := math.Min(dt, step)
		a := (-stiffness*(s.X-target) - damping*s.V) / mass
		s.V += a * h
		s.X += s.V * h
		dt -= h
	}
}
