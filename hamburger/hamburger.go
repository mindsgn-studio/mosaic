// Package hamburger is Hamburger for MyGo native UI: three bars that fold into
// a cross as Progress goes from 0 to 1. Clicking the box toggles between the
// two ends.
//
// It is a port of reacticx's HamburgerIcon
// (https://www.reacticx.com/components/hamburger). reacticx takes a controlled
// progress and an onPress callback; this port keeps the state itself and
// animates toward the prop or the clicked state. On iOS the original adds a
// BlurView and a blur filter on each bar; MyGo has no blur filter, so the port
// draws crisp bars with a soft glow shadow instead.
//
//	h := hamburger.DefaultProps()
//	h.Color = "#f6f3ec"
//	hamburger.Hamburger(h)
//
// For props that change while the app runs, give HamburgerFunc a function
// that reads your signals.
package hamburger

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/hamburger/hamburgerconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see hamburgerconf.Props for their ranges.
type Props = hamburgerconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return hamburgerconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnPress runs after each click with true when the menu is open.
	OnPress func(open bool)
}

// Hamburger builds the component of fixed props in the view being built.
func Hamburger(props Props, opts ...Options) {
	HamburgerFunc(func() Props { return props }, opts...)
}

// HamburgerFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Size is read once, as it is built, because it sets the layout.
func HamburgerFunc(props func() Props, opts ...Options) {
	first := hamburgerconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{progress: first.Progress, target: first.Progress, lastProp: first.Progress}
	el := ui.Box().
		Style(s.Width(s.Px(first.Size)), s.Height(s.Px(first.Size))).
		Role(ui.RoleButton).
		Label("Menu")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := hamburgerconf.Normalize(props())
		st.frame(p.Now(), pr)
		st.draw(p, r, pr)
		if st.moving || pr.Paused {
			p.AnimationFrame()
		}
	})

	el.OnClick(func() {
		open := st.target <= 0.5
		if open {
			st.target = 1
		} else {
			st.target = 0
		}
		if opt.OnPress != nil {
			opt.OnPress(open)
		}
		el.Repaint()
	})
}

type state struct {
	started  bool
	last     time.Time
	progress float64
	target   float64
	lastProp float64
	moving   bool
}

func (st *state) frame(now time.Time, pr Props) {
	var dt float64
	if !st.started {
		st.started = true
		st.last = now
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
	if pr.Progress != st.lastProp {
		st.lastProp = pr.Progress
		st.target = pr.Progress
	}
	if !pr.Paused && dt > 0 {
		st.progress = hamburgerconf.Approached(st.progress, st.target, dt, pr.Speed)
	}
	st.moving = math.Abs(st.progress-st.target) > 0.0005
}

func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	pr.Progress = kit.Clamp(st.progress, 0, 1)
	cx := r.X + r.W/2
	cy := r.Y + r.H/2
	lineW := float32(hamburgerconf.LineWidth(pr))
	stroke := float32(hamburgerconf.Stroke(pr))
	radius := stroke / 2
	col := color(pr.Color)
	soft := s.RGBA(col.R, col.G, col.B, 0.35)

	bar := func(ty, deg, alpha float32) {
		if alpha <= 0.001 {
			return
		}
		p.Transform(ui.Rotation(deg).Around(cx, cy+ty), func() {
			rect := ui.Rect{X: cx - lineW/2, Y: cy + ty - stroke/2, W: lineW, H: stroke}
			p.Shadow(rect, radius, 0, 0, 6, 0, soft)
			p.Fill(rect, col, radius)
		})
	}

	bar(float32(hamburgerconf.TopOffset(pr)), float32(hamburgerconf.TopAngle(pr)), 1)
	bar(0, 0, float32(hamburgerconf.MiddleAlpha(pr)))
	bar(float32(hamburgerconf.BottomOffset(pr)), float32(hamburgerconf.BottomAngle(pr)), 1)
}

func color(hex string) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		c = kit.RGB{0, 0, 0}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		1,
	)
}
