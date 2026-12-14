// Package orbconf holds the pure-Go parts of the Nebula Orb: its props,
// defaults, clamping, colour parsing and animation clock. It does not import
// MyGo, so it is unit-testable with plain `go test`.
package orbconf

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Props mirrors the props of reacticx's NebulaOrb.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Size 0 and Detail 0 are clamped, not "unset").
type Props struct {
	Size           float32 // width and height in DIPs
	Color          string  // base colour, "#rgb" or "#rrggbb"
	HighlightColor string  // bright wisps; "" derives it from Color
	Speed          float64 // animation speed multiplier, 0 to 10
	Turbulence     float64 // how hard the noise is warped (swirl), 0 to 3
	Detail         float64 // noise octaves, 1 to 6 (fractions blend smoothly)
	Contrast       float64 // contrast of the cloud pattern, 0.2 to 4
	EdgeSoftness   float64 // feather of the rim, as a fraction of the radius, 0 to 1
	Paused         bool    // freezes the animation
}

// Defaults returns the default look: a 200 DIP blue orb.
func Defaults() Props {
	return Props{
		Size:         200,
		Color:        "#1a73f2",
		Speed:        1,
		Turbulence:   1,
		Detail:       4,
		Contrast:     1.5,
		EdgeSoftness: 0.08,
	}
}

func clamp(v, lo, hi float64) float64 {
	if v != v { // NaN
		return lo
	}
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Size > 0) {
		p.Size = d.Size
	}
	if p.Size > 4096 {
		p.Size = 4096
	}
	if _, err := ParseHex(p.Color); err != nil {
		p.Color = d.Color
	}
	if p.HighlightColor != "" {
		if _, err := ParseHex(p.HighlightColor); err != nil {
			p.HighlightColor = ""
		}
	}
	p.Speed = clamp(p.Speed, 0, 10)
	p.Turbulence = clamp(p.Turbulence, 0, 3)
	p.Detail = clamp(p.Detail, 1, 6)
	p.Contrast = clamp(p.Contrast, 0.2, 4)
	p.EdgeSoftness = clamp(p.EdgeSoftness, 0, 1)
	return p
}

// RGB is a colour with components from 0 to 1.
type RGB [3]float32

// ParseHex reads "#rgb", "#rrggbb" or "#rrggbbaa" (the alpha is ignored).
func ParseHex(s string) (RGB, error) {
	h := strings.TrimPrefix(strings.TrimSpace(s), "#")
	switch len(h) {
	case 3:
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	case 6:
	case 8:
		h = h[:6]
	default:
		return RGB{}, fmt.Errorf("orbconf: bad colour %q", s)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("orbconf: bad colour %q", s)
	}
	return RGB{
		float32(v>>16&0xff) / 255,
		float32(v>>8&0xff) / 255,
		float32(v&0xff) / 255,
	}, nil
}

// Mix blends a toward b by t (0 gives a, 1 gives b).
func Mix(a, b RGB, t float32) RGB {
	var o RGB
	for i := range o {
		o[i] = a[i] + (b[i]-a[i])*t
	}
	return o
}

// Colors resolves the base and highlight colours of already-normalized props.
// A missing highlight is the base colour lightened toward white.
func Colors(p Props) (base, highlight RGB) {
	base, _ = ParseHex(p.Color)
	if p.HighlightColor == "" {
		return base, Mix(base, RGB{1, 1, 1}, 0.62)
	}
	highlight, _ = ParseHex(p.HighlightColor)
	return base, highlight
}

// Clock turns wall time into animation phase. The phase advances by
// elapsed*speed, stands still while paused, and never jumps: a long gap
// (a hidden window, a stalled frame) counts for at most MaxStep.
type Clock struct {
	last    time.Time
	phase   float64
	started bool
}

// MaxStep is the longest gap one Advance counts.
const MaxStep = 100 * time.Millisecond

// Advance moves the clock to now and returns the phase in seconds.
func (c *Clock) Advance(now time.Time, speed float64, paused bool) float64 {
	if !c.started {
		c.started = true
		c.last = now
		return c.phase
	}
	dt := now.Sub(c.last)
	c.last = now
	if dt < 0 {
		dt = 0
	}
	if dt > MaxStep {
		dt = MaxStep
	}
	if !paused {
		c.phase += dt.Seconds() * speed
	}
	return c.phase
}
