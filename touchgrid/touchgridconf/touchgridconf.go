// Package touchgridconf holds the pure-Go parts of the Touch Grid: its props,
// defaults, clamping, palette, spring solver and dot falloff. It does not
// import MyGo, so `go test` runs it anywhere.
package touchgridconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the Touch Grid's props.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Spacing 0 is clamped to 4, not read as "unset").
type Props struct {
	Spacing        float64 // distance between dots in DIPs, 4 to 200
	DotSize        float64 // resting dot diameter in DIPs, 0.5 to 24
	Radius         float64 // influence radius of the touch in DIPs, 8 to 2000
	BaseOpacity    float64 // opacity of resting dots, 0 to 1
	Ripples        bool    // whether a tap sends a ripple out
	DotColor       string  // resting dot colour; "" is the theme's text colour
	HighlightColor string  // colour dots warm into; "" is the house red
	Probe          bool    // holds a programmatic touch at ProbeX, ProbeY
	ProbeX         float64 // probe x, in the grid's DIPs
	ProbeY         float64 // probe y, in the grid's DIPs
	Paused         bool    // freezes the springs and ripples
	Speed          float64 // animation speed multiplier, 0 to 10
}

// Defaults returns the default look.
func Defaults() Props {
	return Props{
		Spacing:     24,
		DotSize:     3,
		Radius:      120,
		BaseOpacity: 0.18,
		Ripples:     true,
		Speed:       1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	p.Spacing = kit.Clamp(p.Spacing, 4, 200)
	p.DotSize = kit.Clamp(p.DotSize, 0.5, 24)
	p.Radius = kit.Clamp(p.Radius, 8, 2000)
	p.BaseOpacity = kit.Clamp(p.BaseOpacity, 0, 1)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	if p.DotColor != "" {
		if _, err := kit.ParseHex(p.DotColor); err != nil {
			p.DotColor = ""
		}
	}
	if p.HighlightColor != "" {
		if _, err := kit.ParseHex(p.HighlightColor); err != nil {
			p.HighlightColor = ""
		}
	}
	return p
}

// HouseRed is the block colour of the standard look.
var HouseRed = kit.RGB{1, 0, 0}

// Highlight resolves the colour dots warm into: HighlightColor when set,
// else the house red.
func Highlight(p Props) kit.RGB {
	if c, err := kit.ParseHex(p.HighlightColor); err == nil {
		return c
	}
	return HouseRed
}

// Influence is how strongly a point at distance feels a touch of radius: 1 at
// the centre, 0 at the rim, smoothing to 0 with a smoothstep so the edge of the
// field has no crease.
func Influence(distance, radius float64) float64 {
	if radius <= 0 {
		return 0
	}
	f := 1 - distance/radius
	if f <= 0 {
		return 0
	}
	if f >= 1 {
		return 1
	}
	return f * f * (3 - 2*f)
}

// Lift is the range a dot's lift is clamped to: a release may dip a little
// below rest before it settles.
const MinLift, MaxLift = -0.15, 1.0

// ClampLift limits a dot's summed lift.
func ClampLift(v float64) float64 { return kit.Clamp(v, MinLift, MaxLift) }

// DotScale is a dot's diameter as a multiple of DotSize at lift.
func DotScale(lift float64) float64 { return 1 + ClampLift(lift)*2.2 }

// Spring is a damped harmonic oscillator, advanced by small fixed steps.
//
// X is the value (a dot-field strength, or a probe) and V its rate per second.
type Spring struct {
	X, V float64
}

// The solver's springs: a press arrives with no overshoot; a release gives a
// little and settles.
const (
	PressStiffness   = 45.0 * 45.0
	PressDamping     = 2 * 1.00 * 45.0
	ReleaseStiffness = 18.0 * 18.0
	ReleaseDamping   = 2 * 0.35 * 18.0
)

// step is the longest integration step; smaller is stable for these springs.
const step = 1.0 / 240.0

// Advance moves the spring toward target by dt seconds, in steps no longer
// than 1/240 s, with stiffness k and damping c.
func (s *Spring) Advance(dt, target, k, c float64) {
	if dt <= 0 {
		return
	}
	for dt > 0 {
		h := math.Min(dt, step)
		a := -k*(s.X-target) - c*s.V
		s.V += a * h
		s.X += s.V * h
		dt -= h
	}
}

// AdvancePress moves the spring as a touch arrives at target.
func (s *Spring) AdvancePress(dt, target float64) {
	s.Advance(dt, target, PressStiffness, PressDamping)
}

// AdvanceRelease moves the spring back toward target with the expressive
// release.
func (s *Spring) AdvanceRelease(dt, target float64) {
	s.Advance(dt, target, ReleaseStiffness, ReleaseDamping)
}

// Settled reports whether the spring is within eps of target and nearly still.
func (s *Spring) Settled(target, eps float64) bool {
	return math.Abs(s.X-target) < eps && math.Abs(s.V) < eps*10
}
