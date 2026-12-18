// Package elasticsliderconf holds the pure-Go parts of Elastic Slider: its
// props, defaults, clamping and track maths. It does not import MyGo, so
// `go test` runs it anywhere.
package elasticsliderconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's ElasticSlider root and its track,
// fill, icons and value parts. reacticx is a compound component; here one
// component draws the default leading minus, track, fill, trailing plus and
// value readout.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width      float32 // component width in DIPs, 120 to 800
	Value      float64 // current value, clamped to Min..Max
	Min        float64 // smallest value, -1000 to 1000
	Max        float64 // largest value, -1000 to 1000
	Step       float64 // step size when IsStepped, 0.01 to 100
	IsStepped  bool    // snaps values to whole steps
	TrackColor string  // resting track colour
	FillColor  string  // filled portion colour
	IconColor  string  // minus and plus colour
	Speed      float64 // spring speed multiplier, 0 to 10
	Paused     bool    // freezes the spring animation
}

// Defaults returns reacticx's default look.
func Defaults() Props {
	return Props{
		Width:      240,
		Value:      50,
		Min:        0,
		Max:        100,
		Step:       1,
		TrackColor: "#9CA3AF",
		FillColor:  "#6B7280",
		IconColor:  "#6B7280",
		Speed:      1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width < 120 {
		p.Width = 120
	}
	if p.Width > 800 {
		p.Width = 800
	}
	if _, err := kit.ParseHex(p.TrackColor); err != nil {
		p.TrackColor = d.TrackColor
	}
	if _, err := kit.ParseHex(p.FillColor); err != nil {
		p.FillColor = d.FillColor
	}
	if _, err := kit.ParseHex(p.IconColor); err != nil {
		p.IconColor = d.IconColor
	}
	p.Min = kit.Clamp(p.Min, -1000, 1000)
	p.Max = kit.Clamp(p.Max, -1000, 1000)
	if p.Max <= p.Min {
		p.Max = p.Min + 1
	}
	p.Value = kit.Clamp(p.Value, p.Min, p.Max)
	p.Step = kit.Clamp(p.Step, 0.01, 100)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Decay is reacticx's elastic overflow decay with a scale factor of 80.
func Decay(x float64) float64 {
	if x <= 0 {
		return 0
	}
	const scale = 80.0
	return scale * math.Log(1+x/scale)
}

// Snap applies the step when IsStepped is on and clamps to Min..Max.
func Snap(v float64, p Props) float64 {
	if p.IsStepped && p.Step > 0 {
		v = p.Min + math.Round((v-p.Min)/p.Step)*p.Step
	}
	return kit.Clamp(v, p.Min, p.Max)
}

// ValueForX turns a horizontal position on the track into a value.
func ValueForX(x, trackW float64, p Props) float64 {
	if trackW <= 0 {
		return p.Min
	}
	v := p.Min + (x/trackW)*(p.Max-p.Min)
	return Snap(v, p)
}

// Fraction is the filled fraction of the track at value v, from 0 to 1.
func Fraction(v float64, p Props) float64 {
	if p.Max <= p.Min {
		return 0
	}
	return kit.Clamp((v-p.Min)/(p.Max-p.Min), 0, 1)
}

// TrackHeight is the bar height at a drag scale from 1 to 1.2: 6 to 12.
func TrackHeight(scale float64) float64 {
	s := kit.Clamp((scale-1)/0.2, 0, 1)
	return 6 + 6*s
}

// IconScale is the leading or trailing icon's scale: side is positive while
// pulling past the left end, negative past the right.
func IconScale(side float64) (leading, trailing float64) {
	return 1 + 0.4*math.Max(0, side), 1 + 0.4*math.Max(0, -side)
}

// Approached moves current toward target by a capped fraction of dt, for a
// spring-like ease without overshoot.
func Approached(current, target, dt, speed float64) float64 {
	if dt <= 0 {
		return current
	}
	return current + (target-current)*math.Min(1, dt*12*speed)
}
