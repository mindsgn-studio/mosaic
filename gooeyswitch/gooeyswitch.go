// Package gooeyswitch is Gooey Switch for MyGo native UI: a switch whose blob
// stretches and squishes between two side blobs, joined by a bridge, with a
// check or cross inside. Click to toggle, or drag the blob across.
//
// It is a port of reacticx's GooeySwitch
// (https://www.reacticx.com/components/gooey-switch). The original blurs the
// track layer and applies a colour matrix to make the shapes melt together;
// MyGo has no blur filter, so this port draws the same blobs and bridge as
// crisp shapes. Gooey is kept as a prop for parity.
//
//	g := gooeyswitch.DefaultProps()
//	g.Size = 220
//	gooeyswitch.GooeySwitch(g)
//
// For props that change while the app runs, give GooeySwitchFunc a function
// that reads your signals.
package gooeyswitch

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/gooeyswitch/gooeyswitchconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see gooeyswitchconf.Props for their
// ranges.
type Props = gooeyswitchconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return gooeyswitchconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnToggle runs when a click or drag changes the switch.
	OnToggle func(active bool)
	// OnDragBegin runs when a drag starts.
	OnDragBegin func()
	// OnDragFinish runs when a drag ends with the resulting state.
	OnDragFinish func(active bool)
}

// GooeySwitch builds the component of fixed props in the view being built.
func GooeySwitch(props Props, opts ...Options) {
	GooeySwitchFunc(func() Props { return props }, opts...)
}

// GooeySwitchFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Size is read once, as it is built, because it sets the layout.
func GooeySwitchFunc(props func() Props, opts ...Options) {
	first := gooeyswitchconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{active: first.Active, lastProp: first.Active}
	if first.Active {
		st.progress = 1
	}
	el := ui.Box().
		Style(s.Width(s.Px(first.Size)), s.Height(s.Px(first.Size*0.6))).
		Role(ui.RoleSwitch).
		Label("Gooey Switch")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := gooeyswitchconf.Normalize(props())
		st.frame(p.Now(), pr)
		st.draw(p, r, pr)
		if st.moving || pr.Paused {
			p.AnimationFrame()
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		pr := gooeyswitchconf.Normalize(props())
		if pr.IsDisabled {
			return
		}
		now := time.Now()
		x := float64(ev.X)
		switch ev.Kind {
		case ui.PointerPress:
			st.dragging = true
			st.moved = false
			st.pressX = x
			st.pressProgress = st.progress
			st.lastX = x
			st.lastTime = now
			st.velocity = 0
		case ui.PointerMove:
			if !st.dragging {
				return
			}
			dx := x - st.pressX
			if math.Abs(dx) > 3 {
				if !st.moved {
					st.moved = true
					if opt.OnDragBegin != nil {
						opt.OnDragBegin()
					}
				}
			}
			if st.moved {
				span := float64(pr.Size) * 0.44
				st.progress = kit.Clamp(st.pressProgress+dx/span, 0, 1)
				if dt := now.Sub(st.lastTime).Seconds(); dt > 0.001 {
					v := (x - st.lastX) / dt
					st.velocity = st.velocity*0.5 + v*0.5
				}
				st.lastX = x
				st.lastTime = now
				st.vel = 0
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !st.dragging {
				return
			}
			st.dragging = false
			if ev.Kind == ui.PointerCancel {
				st.target = boolTarget(st.active)
				return
			}
			if !st.moved {
				// Tap: flip.
				st.setActive(!st.active, opt)
				st.target = boolTarget(st.active)
				return
			}
			shouldBeOn := st.progress > pr.ToggleThreshold
			if math.Abs(st.velocity) > 500 {
				shouldBeOn = st.velocity > 0
			}
			if shouldBeOn != st.active {
				st.setActive(shouldBeOn, opt)
			}
			st.target = boolTarget(st.active)
			if opt.OnDragFinish != nil {
				opt.OnDragFinish(st.active)
			}
		}
		el.Repaint()
	})
}

func boolTarget(active bool) float64 {
	if active {
		return 1
	}
	return 0
}

type state struct {
	started bool
	last    time.Time

	active   bool
	lastProp bool
	progress float64
	vel      float64
	target   float64

	dragging      bool
	moved         bool
	pressX        float64
	pressProgress float64
	lastX         float64
	lastTime      time.Time
	velocity      float64

	moving bool
}

func (st *state) setActive(active bool, opt Options) {
	st.active = active
	st.target = boolTarget(active)
	if opt.OnToggle != nil {
		opt.OnToggle(active)
	}
}

func (st *state) frame(now time.Time, pr Props) {
	var dt float64
	if !st.started {
		st.started = true
		st.last = now
		st.target = boolTarget(st.active)
	} else {
		dt = now.Sub(st.last).Seconds()
		st.last = now
		if dt < 0 {
			dt = 0
		}
		if dt > kit.MaxStep.Seconds() {
			dt = kit.MaxStep.Seconds()
		}
	}
	if pr.Active != st.lastProp && !st.dragging {
		st.lastProp = pr.Active
		st.active = pr.Active
		st.target = boolTarget(st.active)
	}
	if !st.dragging && !pr.Paused && dt > 0 {
		st.progress, st.vel = gooeyswitchconf.SpringStep(st.progress, st.vel, st.target, dt, pr.Speed)
	}
	st.moving = st.dragging || math.Abs(st.progress-st.target) > 0.001 || math.Abs(st.vel) > 0.001
}

func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	size := float64(r.W)
	h := float64(r.H)
	cy := float64(r.Y) + h/2
	leftX := float64(r.X) + size*0.28
	rightX := float64(r.X) + size*0.72
	progress := kit.Clamp(st.progress, 0, 1)
	mainX := leftX + (rightX-leftX)*progress
	blobR := size * 0.22
	sideR := blobR * pr.SideBlobScale
	track := color(pr.TrackColor, 1)
	alpha := 1.0
	if pr.IsDisabled {
		alpha = 0.5
	}

	p.Transform(ui.Translation(0, 0), func() {
		// Side blobs.
		drawOval(p, leftX, cy, sideR, sideR, track, alpha)
		drawOval(p, rightX, cy, sideR, sideR, track, alpha)

		// Bridge between the side blobs and the main blob.
		if pr.ConnectorShow {
			bx, bw, bh := gooeyswitchconf.Bridge(progress, mainX-float64(r.X), pr)
			if bw > 0.5 && bh > 0.5 {
				rect := ui.Rect{
					X: float32(float64(r.X) + bx),
					Y: float32(cy + pr.ConnectorOffset - bh/2),
					W: float32(bw),
					H: float32(bh),
				}
				p.Fill(rect, withAlpha(track, alpha), float32(bh/2))
			}
		}

		// Outer blob in the track colour, then the inner blob in the state
		// colour, one DIP smaller on each radius.
		rx, ry := gooeyswitchconf.MainRadii(progress, pr)
		drawOval(p, mainX, cy, rx, ry, track, alpha)
		off := color(pr.InactiveColor, 1)
		on := color(pr.ActiveColor, 1)
		mix := kit.Mix(rgbOf(off), rgbOf(on), float32(progress))
		inner := s.RGBA(
			uint8(math.Round(float64(mix[0])*255)),
			uint8(math.Round(float64(mix[1])*255)),
			uint8(math.Round(float64(mix[2])*255)),
			float32(alpha),
		)
		drawOval(p, mainX, cy, math.Max(rx-1, 0.5), math.Max(ry-1, 0.5), inner, 1)

		// Icons.
		if pr.ShowIcons {
			dx, sx, sy := gooeyswitchconf.IconTransform(progress, pr)
			icx := float64(r.X) + size/2 + dx
			tint := withAlpha(color(pr.IconTint, 1), alpha)
			if op, sc := gooeyswitchconf.ActiveIcon(progress); op > 0.001 {
				drawCheck(p, icx, cy, size*0.12, sc*sx, sc*sy, float32(op), tint)
			}
			if op, sc := gooeyswitchconf.InactiveIcon(progress); op > 0.001 {
				drawCross(p, icx, cy, size*0.1, sc*sx, sc*sy, float32(op), tint)
			}
		}
	})
}

func drawOval(p *ui.Painter, cx, cy, rx, ry float64, col s.Color, alpha float64) {
	if rx <= 0 || ry <= 0 {
		return
	}
	c := withAlpha(col, alpha)
	p.Transform(ui.Scaling(1, float32(ry/rx)).Around(float32(cx), float32(cy)), func() {
		rect := ui.Rect{
			X: float32(cx - rx), Y: float32(cy - rx),
			W: float32(rx * 2), H: float32(rx * 2),
		}
		p.Fill(rect, c, float32(rx))
	})
}

func drawCheck(p *ui.Painter, cx, cy, size, sx, sy float64, alpha float32, col s.Color) {
	p.Transform(ui.Scaling(float32(sx), float32(sy)).Around(float32(cx), float32(cy)), func() {
		path := &ui.Path{}
		path.MoveTo(float32(cx-size*0.42), float32(cy+size*0.02))
		path.LineTo(float32(cx-size*0.1), float32(cy+size*0.34))
		path.LineTo(float32(cx+size*0.46), float32(cy-size*0.32))
		p.StrokePath(path, float32(math.Max(2, size*0.18)), withAlpha(col, float64(alpha)))
	})
}

func drawCross(p *ui.Painter, cx, cy, size, sx, sy float64, alpha float32, col s.Color) {
	p.Transform(ui.Scaling(float32(sx), float32(sy)).Around(float32(cx), float32(cy)), func() {
		a := &ui.Path{}
		a.MoveTo(float32(cx-size*0.36), float32(cy-size*0.36))
		a.LineTo(float32(cx+size*0.36), float32(cy+size*0.36))
		p.StrokePath(a, float32(math.Max(2, size*0.16)), withAlpha(col, float64(alpha)))
		b := &ui.Path{}
		b.MoveTo(float32(cx+size*0.36), float32(cy-size*0.36))
		b.LineTo(float32(cx-size*0.36), float32(cy+size*0.36))
		p.StrokePath(b, float32(math.Max(2, size*0.16)), withAlpha(col, float64(alpha)))
	})
}

func color(hex string, a float64) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		c = kit.RGB{1, 1, 1}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}

func rgbOf(c s.Color) kit.RGB {
	return kit.RGB{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

func withAlpha(c s.Color, a float64) s.Color {
	return s.RGBA(c.R, c.G, c.B, float32(kit.Clamp(float64(c.A)*a, 0, 1)))
}
