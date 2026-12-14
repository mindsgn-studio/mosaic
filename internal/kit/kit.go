// Package kit holds the small pure-Go helpers every component's conf package
// needs: colour parsing, clamping and the animation clock. It does not import
// MyGo, so `go test` runs it anywhere.
//
// nebula/orbconf predates this package and carries its own copies; new
// components use kit. Moving orbconf over is a safe follow-up.
package kit

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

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
		return RGB{}, fmt.Errorf("kit: bad colour %q", s)
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if err != nil {
		return RGB{}, fmt.Errorf("kit: bad colour %q", s)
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

// Clamp limits v to lo..hi; NaN becomes lo.
func Clamp(v, lo, hi float64) float64 {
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

// MaxStep is the longest gap one Clock.Advance counts.
const MaxStep = 100 * time.Millisecond

// Clock turns wall time into animation phase. The phase advances by
// elapsed*speed, stands still while paused, and never jumps: a long gap
// (a hidden window, a stalled frame) counts for at most MaxStep.
type Clock struct {
	last    time.Time
	phase   float64
	started bool
}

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
