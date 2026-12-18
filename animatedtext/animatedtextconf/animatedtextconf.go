// Package animatedtextconf holds the pure-Go parts of Animated Text: its
// props, defaults, clamping, easing and spring solver. It does not import
// MyGo, so `go test` runs it anywhere.
package animatedtextconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's StaggeredText (Animated Text).
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Text            string  // the text to animate
	FontSize        float64 // font size in DIPs, 8 to 400
	Color           string  // text colour; "" follows the theme's text colour
	CharacterDelay  float64 // delay between characters in milliseconds, 0 to 1000
	EnterDuration   float64 // enter fade in milliseconds, 0 to 5000
	ExitDuration    float64 // exit fade in milliseconds, 0 to 5000
	MaxBlur         float64 // strongest blur on each character, 0 to 64
	SpringDamping   float64 // enter spring damping, 0.1 to 100
	SpringStiffness float64 // enter spring stiffness, 1 to 2000
	SpringMass      float64 // enter spring mass, 0.01 to 20
	EnterTranslateY float64 // enter start offset in DIPs, -1000 to 1000
	EnterScale      float64 // enter start scale, 0 to 10
	EnterRotate     float64 // enter start rotation in degrees, -360 to 360
	ExitTranslateY  float64 // exit end offset in DIPs, -1000 to 1000
	ExitScale       float64 // exit end scale, 0 to 10
	ExitRotate      float64 // exit end rotation in degrees, -360 to 360
	Speed           float64 // animation speed multiplier, 0 to 10
	Paused          bool    // freezes the animation
}

// Defaults returns reacticx's default animation settings.
func Defaults() Props {
	return Props{
		Text:            "Animated Text",
		FontSize:        48,
		CharacterDelay:  40,
		EnterDuration:   350,
		ExitDuration:    250,
		MaxBlur:         12,
		SpringDamping:   14,
		SpringStiffness: 120,
		SpringMass:      0.6,
		EnterTranslateY: 25,
		EnterScale:      0.5,
		EnterRotate:     0,
		ExitTranslateY:  -20,
		ExitScale:       0.8,
		ExitRotate:      -15,
		Speed:           1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if p.Text == "" {
		p.Text = d.Text
	}
	p.FontSize = kit.Clamp(p.FontSize, 8, 400)
	if p.Color != "" {
		if _, err := kit.ParseHex(p.Color); err != nil {
			p.Color = ""
		}
	}
	p.CharacterDelay = kit.Clamp(p.CharacterDelay, 0, 1000)
	p.EnterDuration = kit.Clamp(p.EnterDuration, 0, 5000)
	p.ExitDuration = kit.Clamp(p.ExitDuration, 0, 5000)
	p.MaxBlur = kit.Clamp(p.MaxBlur, 0, 64)
	p.SpringDamping = kit.Clamp(p.SpringDamping, 0.1, 100)
	p.SpringStiffness = kit.Clamp(p.SpringStiffness, 1, 2000)
	p.SpringMass = kit.Clamp(p.SpringMass, 0.01, 20)
	p.EnterTranslateY = kit.Clamp(p.EnterTranslateY, -1000, 1000)
	p.EnterScale = kit.Clamp(p.EnterScale, 0, 10)
	p.EnterRotate = kit.Clamp(p.EnterRotate, -360, 360)
	p.ExitTranslateY = kit.Clamp(p.ExitTranslateY, -1000, 1000)
	p.ExitScale = kit.Clamp(p.ExitScale, 0, 10)
	p.ExitRotate = kit.Clamp(p.ExitRotate, -360, 360)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// EaseOutCubic is reacticx's Easing.out(Easing.ease) approximation.
func EaseOutCubic(t float64) float64 {
	t = kit.Clamp(t, 0, 1)
	u := 1 - t
	return 1 - u*u*u
}

// EaseInCubic is reacticx's Easing.in(Easing.ease) approximation.
func EaseInCubic(t float64) float64 {
	t = kit.Clamp(t, 0, 1)
	return t * t * t
}

// EnterDelay is a character's enter delay in seconds.
func EnterDelay(index int, p Props) float64 {
	return float64(index) * p.CharacterDelay / 1000
}

// ExitDelay is a character's exit delay in seconds.
func ExitDelay(index int, p Props) float64 {
	return float64(index) * p.CharacterDelay * 0.5 / 1000
}

// EnterSeconds is the longest enter delay plus the fade, in seconds.
func EnterSeconds(chars int, p Props) float64 {
	if chars < 1 {
		chars = 1
	}
	delay := EnterDelay(chars-1, p)
	return delay + math.Max(p.EnterDuration, 1200)/1000
}

// ExitSeconds is the longest exit delay plus the fade, in seconds.
func ExitSeconds(chars int, p Props) float64 {
	if chars < 1 {
		chars = 1
	}
	delay := ExitDelay(chars-1, p)
	return delay + p.ExitDuration/1000
}

// Spring is a damped oscillator for one transform value.
type Spring struct {
	X, V float64
}

// Advance moves s toward target by dt seconds with the given spring settings.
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

// SpringValue is the value of a spring from start to target after seconds.
func SpringValue(start, target, seconds, stiffness, damping, mass float64) float64 {
	if seconds <= 0 {
		return start
	}
	s := Spring{X: start}
	s.Advance(seconds, target, stiffness, damping, mass)
	return s.X
}
