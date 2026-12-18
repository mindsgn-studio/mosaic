// Package hamburgerconf holds the pure-Go parts of Hamburger: its props,
// defaults, clamping and line geometry. It does not import MyGo, so `go test`
// runs it anywhere.
package hamburgerconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's HamburgerIcon. Zero StrokeWidth,
// LineWidth and LineGap mean "derive from Size", as in the original.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Progress    float64 // 0 is the three bars, 1 is the cross
	Size        float32 // button box in DIPs, 24 to 200
	Color       string  // bar colour, opaque hex or #rgb
	StrokeWidth float32 // bar thickness; 0 uses Size * 0.04
	LineWidth   float32 // bar length; 0 uses Size * 0.75
	LineGap     float32 // gap from centre to outer bars; 0 uses Size * 0.25
	Speed       float64 // animation speed multiplier, 0 to 10
	Paused      bool    // freezes the animation
}

// Defaults returns reacticx's default look. The zero stroke, line width and
// gap derive from Size, so they stay on the automatic values here.
func Defaults() Props {
	return Props{
		Progress: 0,
		Size:     54,
		Color:    "#000000",
		Speed:    1,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	p.Progress = kit.Clamp(p.Progress, 0, 1)
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	p.Size = float32(kit.Clamp(float64(p.Size), 24, 200))
	if _, err := kit.ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	p.StrokeWidth = float32(kit.Clamp(float64(p.StrokeWidth), 0, 40))
	p.LineWidth = float32(kit.Clamp(float64(p.LineWidth), 0, 400))
	p.LineGap = float32(kit.Clamp(float64(p.LineGap), 0, 200))
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	return p
}

// Stroke is the bar thickness: StrokeWidth, or Size * 0.04 when that is 0.
func Stroke(p Props) float64 {
	if p.StrokeWidth > 0 {
		return float64(p.StrokeWidth)
	}
	return float64(p.Size) * 0.04
}

// LineWidth is the bar length: LineWidth, or Size * 0.75 when that is 0.
func LineWidth(p Props) float64 {
	if p.LineWidth > 0 {
		return float64(p.LineWidth)
	}
	return float64(p.Size) * 0.75
}

// LineGap is the distance from the centre to the outer bars: LineGap, or
// Size * 0.25 when that is 0.
func LineGap(p Props) float64 {
	if p.LineGap > 0 {
		return float64(p.LineGap)
	}
	return float64(p.Size) * 0.25
}

// TopOffset is the top bar's vertical offset from the centre.
func TopOffset(p Props) float64 {
	return -LineGap(p) * (1 - p.Progress)
}

// BottomOffset is the bottom bar's vertical offset from the centre.
func BottomOffset(p Props) float64 {
	return LineGap(p) * (1 - p.Progress)
}

// TopAngle is the top bar's clockwise rotation in degrees: 0 to 45.
func TopAngle(p Props) float64 {
	return 45 * p.Progress
}

// BottomAngle is the bottom bar's clockwise rotation in degrees: 0 to -45.
func BottomAngle(p Props) float64 {
	return -45 * p.Progress
}

// MiddleAlpha is the middle bar's opacity: 1 down to 0 by 90% progress.
func MiddleAlpha(p Props) float64 {
	if p.Progress >= 0.9 {
		return 0
	}
	return 1 - p.Progress/0.9
}

// Blur is the original's blur amount in pixels at progress.
func Blur(progress float64) float64 {
	pts := []float64{0, 0.3, 0.6, 1}
	vals := []float64{0, 2.5, 9.5, 0}
	t := kit.Clamp(progress, 0, 1)
	if t <= pts[0] {
		return vals[0]
	}
	for i := 1; i < len(pts); i++ {
		if t <= pts[i] {
			f := (t - pts[i-1]) / (pts[i] - pts[i-1])
			return vals[i-1] + (vals[i]-vals[i-1])*f
		}
	}
	return vals[len(vals)-1]
}

// Approached moves current toward target by a capped fraction of dt, for a
// spring-like ease without overshoot.
func Approached(current, target, dt, speed float64) float64 {
	if dt <= 0 {
		return current
	}
	return current + (target-current)*math.Min(1, dt*12*speed)
}
