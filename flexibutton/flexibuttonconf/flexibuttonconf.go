// Package flexibuttonconf holds the pure-Go parts of Flexi Button: its props,
// defaults, clamping and interpolation helpers. It does not import MyGo, so
// `go test` runs it anywhere.
package flexibuttonconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Height is the pill's fixed height in DIPs, as in reacticx.
const Height = 40.0

// Props mirrors the props of reacticx's FlexiButton, plus Expanded, Speed and
// Paused for the port.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	CollapsedWidth  float32 // width with only the icon, 24 to 120
	ExpandedWidth   float32 // width with the label, 48 to 400
	Text            string  // label shown while expanded
	BackgroundColor string  // pill background colour
	Expanded        bool    // starts expanded
	Speed           float64 // animation speed multiplier, 0 to 10
	Paused          bool    // freezes the expand animation
}

// Defaults returns reacticx's default look. BackgroundColor approximates its
// translucent white on a dark surface, since the port's colours are opaque hex.
func Defaults() Props {
	return Props{
		CollapsedWidth:  40,
		ExpandedWidth:   120,
		Text:            "Clear All",
		BackgroundColor: "#3a3f4b",
		Speed:           1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.CollapsedWidth > 0) {
		p.CollapsedWidth = d.CollapsedWidth
	}
	if p.CollapsedWidth < 24 {
		p.CollapsedWidth = 24
	}
	if p.CollapsedWidth > 120 {
		p.CollapsedWidth = 120
	}
	if !(p.ExpandedWidth > 0) {
		p.ExpandedWidth = d.ExpandedWidth
	}
	if p.ExpandedWidth < 48 {
		p.ExpandedWidth = 48
	}
	if p.ExpandedWidth > 400 {
		p.ExpandedWidth = 400
	}
	if p.ExpandedWidth < p.CollapsedWidth {
		p.ExpandedWidth = p.CollapsedWidth
	}
	if _, err := kit.ParseHex(p.BackgroundColor); err != nil {
		p.BackgroundColor = d.BackgroundColor
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Width is the pill width at progress.
func Width(progress float64, p Props) float64 {
	t := kit.Clamp(progress, 0, 1)
	return float64(p.CollapsedWidth) + (float64(p.ExpandedWidth)-float64(p.CollapsedWidth))*t
}

// IconScale is the icon's scale at progress, from 1 down to 0.8.
func IconScale(progress float64) float64 {
	return 1 - 0.2*kit.Clamp(progress, 0, 1)
}

// IconAlpha fades the icon from 1 to 0 over the first 30% of the expansion.
func IconAlpha(progress float64) float64 {
	return 1 - kit.Clamp(progress/0.3, 0, 1)
}

// TextAlpha fades the label in from 10% to 100%.
func TextAlpha(progress float64) float64 {
	return kit.Clamp((kit.Clamp(progress, 0, 1)-0.1)/0.9, 0, 1)
}

// TextScale grows the label from 0.8 to 1.
func TextScale(progress float64) float64 {
	return 0.8 + 0.2*kit.Clamp(progress, 0, 1)
}

// Approached moves current toward target by a capped fraction of dt, for a
// spring-like ease without overshoot.
func Approached(current, target, dt, speed float64) float64 {
	if dt <= 0 {
		return current
	}
	return current + (target-current)*math.Min(1, dt*10*speed)
}
