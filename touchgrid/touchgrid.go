// Package touchgrid is an interactive dot grid for MyGo native UI: the dots
// swell and warm under the pointer, spring back on release, and a tap sends a
// ripple out.
//
// It is an independent MyGo implementation inspired by SwiftPieces' Touch Grid
// (SwiftUI, https://swiftpieces.com/docs/components/backgrounds/touch-grid).
// It shares the interaction, not the source: the physics, drawing and API here
// are mosaic's own.
//
//	p := touchgrid.DefaultProps()
//	p.Radius = 160
//	touchgrid.TouchGrid(p)
//
// The grid fills the space its parent gives it. For props that change while the
// app runs, give TouchGridFunc a function that reads your signals.
package touchgrid

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/touchgrid/touchgridconf"
)

// Props are the grid's props; see touchgridconf.Props for their ranges.
type Props = touchgridconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return touchgridconf.Defaults() }

// TouchGrid builds a grid of fixed props in the view being built.
func TouchGrid(props Props) {
	TouchGridFunc(func() Props { return props })
}

// TouchGridFunc builds a grid whose props come from a function, which runs for
// every frame the grid draws: read signals with Peek in it, and the grid
// follows them.
func TouchGridFunc(props func() Props) {
	var g grid
	el := ui.Box().Style(s.Width(s.Fill), s.Height(s.Fill)).AccessHidden(true)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := touchgridconf.Normalize(props())
		da, _ := g.tick(p.Now(), pr)
		g.reduce = p.ReduceMotion()
		g.inputs(pr)
		g.probe(pr, da)
		g.step(da)
		g.draw(p, r, pr)
		if g.moving(pr) {
			p.AnimationFrame()
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		g.queue(ev)
		el.Repaint()
	})
}

// point is a position in the grid, in DIPs.
type point struct{ x, y float64 }

// event is a pointer event waiting for the next draw, which gives it a time.
type event struct {
	kind ui.PointerEventKind
	at   point
}

// sample is where the pointer was at a time, for the release's velocity.
type sample struct {
	at point
	t  float64
}

// field is a touch that was let go and is springing back.
type field struct {
	center point
	spring touchgridconf.Spring
	drift  point
	age    float64
}

// ripple is a tap's ring, or under Reduce Motion its in-place bloom.
type ripple struct {
	center point
	age    float64
	bloom  bool
}

// grid is one grid's state. The view makes it once; Draw advances it.
type grid struct {
	started bool
	last    time.Time
	real    float64 // seconds, unscaled: how long a touch is held
	anim    float64 // seconds, scaled by Speed and stopped while paused
	reduce  bool

	queued []event

	touching bool
	touch    point
	downAt   point
	downTime float64
	moved    float64
	press    touchgridconf.Spring
	samples  []sample

	fields  []field
	ripples []ripple

	probeOn     bool
	probeAt     point
	probeDown   float64
	probeSpring touchgridconf.Spring
}

// tick moves the clocks to now and returns the animation and real seconds
// since the last draw. Both are capped like kit.Clock, so a stalled frame does
// not jump the grid; anim stands still while paused.
func (g *grid) tick(now time.Time, pr Props) (anim, real float64) {
	if !g.started {
		g.started = true
		g.last = now
		return 0, 0
	}
	dt := now.Sub(g.last).Seconds()
	g.last = now
	if dt < 0 {
		dt = 0
	}
	if dt > kit.MaxStep.Seconds() {
		dt = kit.MaxStep.Seconds()
	}
	real = dt
	if !pr.Paused {
		anim = dt * pr.Speed
	}
	g.real += real
	g.anim += anim
	return anim, real
}

// queue keeps a pointer event for the next draw.
func (g *grid) queue(ev ui.PointerEvent) {
	g.queued = append(g.queued, event{kind: ev.Kind, at: point{float64(ev.X), float64(ev.Y)}})
}

// inputs applies the queued pointer events at the current time.
func (g *grid) inputs(pr Props) {
	for _, ev := range g.queued {
		switch ev.kind {
		case ui.PointerPress:
			g.touching = true
			g.touch = ev.at
			g.downAt = ev.at
			g.downTime = g.real
			g.moved = 0
			g.press = touchgridconf.Spring{}
			g.samples = g.samples[:0]
			g.addSample(ev.at)
		case ui.PointerMove:
			if !g.touching {
				continue
			}
			g.touch = ev.at
			if d := distance(ev.at, g.downAt); d > g.moved {
				g.moved = d
			}
			g.addSample(ev.at)
		case ui.PointerRelease, ui.PointerCancel:
			if !g.touching {
				continue
			}
			held := g.real - g.downTime
			tapped := ev.kind == ui.PointerRelease && g.moved < tapSlop && held < tapHold
			g.release(tapped, pr)
		}
	}
	g.queued = g.queued[:0]
}

// addSample records the pointer for the release's velocity, keeping the last
// 150 ms and at most one sample per instant.
func (g *grid) addSample(at point) {
	if n := len(g.samples); n > 0 && g.samples[n-1].t == g.real {
		g.samples[n-1].at = at
		return
	}
	g.samples = append(g.samples, sample{at: at, t: g.real})
	for len(g.samples) > 1 && g.real-g.samples[0].t > 0.15 {
		g.samples = g.samples[1:]
	}
}

// velocity is the pointer's speed when it lifted, in DIPs a second.
func (g *grid) velocity() point {
	if len(g.samples) < 2 {
		return point{}
	}
	a, b := g.samples[0], g.samples[len(g.samples)-1]
	dt := b.t - a.t
	if dt < 0.001 {
		return point{}
	}
	return point{(b.at.x - a.at.x) / dt, (b.at.y - a.at.y) / dt}
}

// release lets go of the touch: its field springs back from where it was,
// carrying the press's speed and, unless Reduce Motion, coasting along the
// pointer's last direction. A tap sends a ripple, or blooms in place.
func (g *grid) release(tapped bool, pr Props) {
	drift := point{}
	if !g.reduce {
		drift = coast(g.velocity(), pr.Radius)
	}
	g.spawn(g.touch, g.press, drift, tapped, pr)
	g.touching = false
	g.press = touchgridconf.Spring{}
	g.samples = g.samples[:0]
}

// spawn starts a released field and, for a tap, its ripple.
func (g *grid) spawn(at point, spring touchgridconf.Spring, drift point, tapped bool, pr Props) {
	from := spring.X
	if from > 0.002 || math.Abs(spring.V) > 0.002 {
		// A hard flick adds give, not a slingshot: cap the speed near the
		// release spring's frequency.
		cap := 2 * math.Pi / 0.48 * 1.5 * math.Max(from, 0.05)
		v := kit.Clamp(spring.V, -cap, cap)
		g.fields = append(g.fields, field{
			center: at,
			spring: touchgridconf.Spring{X: from, V: v},
			drift:  drift,
		})
		if len(g.fields) > maxFields {
			g.fields = g.fields[1:]
		}
	}
	if tapped && pr.Ripples {
		g.ripples = append(g.ripples, ripple{center: at, bloom: g.reduce})
		if len(g.ripples) > maxRipples {
			g.ripples = g.ripples[1:]
		}
	}
}

// coast is how far a lifted field drifts: a fraction of the pointer's speed,
// eased toward half the radius so a flick leaves a short wake.
func coast(v point, radius float64) point {
	travel := point{v.x * 0.25, v.y * 0.25}
	length := math.Hypot(travel.x, travel.y)
	if length < 0.5 {
		return point{}
	}
	reach := radius * 0.5
	scale := reach * math.Tanh(length/reach) / length
	return point{travel.x * scale, travel.y * scale}
}

// probe holds and releases a programmatic touch, as a finger would. Setting
// Probe back to false releases it; held under 0.3 s counts as a tap.
func (g *grid) probe(pr Props, da float64) {
	at := point{pr.ProbeX, pr.ProbeY}
	if pr.Probe {
		if !g.probeOn {
			g.probeOn = true
			g.probeDown = g.real
			g.probeSpring = touchgridconf.Spring{}
		}
		g.probeAt = at
		g.probeSpring.AdvancePress(da, 1)
		return
	}
	if g.probeOn {
		g.spawn(g.probeAt, g.probeSpring, point{}, g.real-g.probeDown < tapHold, pr)
		g.probeOn = false
		g.probeSpring = touchgridconf.Spring{}
	}
}

// step advances the springs and ripples.
func (g *grid) step(da float64) {
	if g.touching {
		g.press.AdvancePress(da, 1)
	}

	live := g.fields[:0]
	for i := range g.fields {
		f := &g.fields[i]
		if g.reduce {
			f.spring.Advance(da, 0, touchgridconf.PressStiffness, touchgridconf.PressDamping)
		} else {
			f.spring.AdvanceRelease(da, 0)
		}
		f.age += da
		if !f.spring.Settled(0, 0.002) {
			live = append(live, *f)
		}
	}
	g.fields = live

	rings := g.ripples[:0]
	for _, r := range g.ripples {
		r.age += da
		limit := rippleDuration
		if r.bloom {
			limit = bloomDuration
		}
		if r.age < limit {
			rings = append(rings, r)
		}
	}
	g.ripples = rings
}

// moving reports whether anything needs another frame.
func (g *grid) moving(pr Props) bool {
	return g.touching || g.probeOn || len(g.fields) > 0 || len(g.ripples) > 0 || pr.Paused
}

// draw paints the grid.
func (g *grid) draw(p *ui.Painter, r ui.Rect, pr Props) {
	dot := dotColor(p, pr)
	highlight := touchgridconf.Highlight(pr)

	spacing := pr.Spacing
	half := spacing / 2
	x0, y0 := float64(r.X), float64(r.Y)
	x1, y1 := x0+float64(r.W), y0+float64(r.H)

	for y := y0 + half; y < y1; y += spacing {
		for x := x0 + half; x < x1; x += spacing {
			at := point{x, y}
			lift, glow := g.lift(at, pr)
			scale := touchgridconf.DotScale(lift)
			size := pr.DotSize * scale
			if size < 0.1 {
				continue
			}
			rise := kit.Clamp(math.Max(lift, 0)+glow, 0, 1)
			rect := ui.Rect{
				X: float32(x - size/2), Y: float32(y - size/2),
				W: float32(size), H: float32(size),
			}
			radius := float32(size / 2)
			if a := pr.BaseOpacity * (1 - rise); a > 0.002 {
				p.Fill(rect, withAlpha(dot, a), radius)
			}
			if rise > 0.01 {
				p.Fill(rect, withAlpha(highlight, math.Min(1, 0.25+rise*0.9)), radius)
			}
		}
	}
}

// lift is a dot's summed lift and colour glow from every field and ripple.
func (g *grid) lift(at point, pr Props) (lift, glow float64) {
	for _, f := range g.fields {
		off := 1 - math.Exp(-f.age/0.22)
		center := point{f.center.x + f.drift.x*off, f.center.y + f.drift.y*off}
		lift += touchgridconf.Influence(distance(at, center), pr.Radius) * f.spring.X
	}
	if g.touching {
		lift += touchgridconf.Influence(distance(at, g.touch), pr.Radius) * g.press.X
	}
	if g.probeOn {
		lift += touchgridconf.Influence(distance(at, g.probeAt), pr.Radius) * g.probeSpring.X
	}
	for _, r := range g.ripples {
		d := distance(at, r.center)
		if r.bloom {
			t := r.age / bloomDuration
			falloff := touchgridconf.Influence(d, pr.Radius*1.6)
			envelope := math.Min(t*6, 1) * (1 - t) * (1 - t)
			glow += falloff * envelope * 0.8
			continue
		}
		t := r.age / rippleDuration
		eased := 1 - math.Pow(1-t, 3)
		front := eased * pr.Radius * 2.4
		band := pr.Spacing * (1.2 + eased*2)
		wave := math.Exp(-math.Pow((d-front)/band, 2)) * (1 - t)
		lift += wave * 0.7
	}
	return lift, glow
}

// dotColor is the resting ink: DotColor, else the theme's text colour.
func dotColor(p *ui.Painter, pr Props) kit.RGB {
	if c, err := kit.ParseHex(pr.DotColor); err == nil {
		return c
	}
	c := p.Theme().Resolve(p.Theme().Text)
	return kit.RGB{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// withAlpha makes a colour with opacity a.
func withAlpha(c kit.RGB, a float64) s.Color {
	a = kit.Clamp(a, 0, 1)
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(a),
	)
}

// distance is the length of b-a.
func distance(a, b point) float64 { return math.Hypot(a.x-b.x, a.y-b.y) }

const (
	maxFields      = 4
	maxRipples     = 3
	rippleDuration = 1.1
	bloomDuration  = 0.45
	tapSlop        = 8   // DIPs a tap may move
	tapHold        = 0.3 // seconds a tap may be held
)
