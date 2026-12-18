// Package themedtoggle is Animated Theme Toggle for MyGo native UI: a sun
// that shrinks and draws itself away into a growing moon, and back.
//
// It is a port of reacticx's AnimatedThemeToggle
// (https://www.reacticx.com/components/animated-theme-toggle). The sun's
// circle and rays and the moon outline are drawn with MyGo paths and trimmed
// by the same draw-in rule.
//
//	t := themedtoggle.DefaultProps()
//	t.Size = 48
//	t.Color = "#f6f3ec"
//	themedtoggle.ThemeToggle(t)
//
// For props that change while the app runs, give ThemeToggleFunc a function
// that reads your signals.
package themedtoggle

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/themedtoggle/themetoggleconf"
)

// Props are the component's props; see themedtoggleconf.Props for their ranges.
type Props = themedtoggleconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return themedtoggleconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnToggle gets the new dark state when the icon is clicked.
	OnToggle func(isDark bool)
}

// ThemeToggle builds the component of fixed props in the view being built.
func ThemeToggle(props Props, opts ...Options) {
	ThemeToggleFunc(func() Props { return props }, opts...)
}

// ThemeToggleFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Size is read once, as it is built, because it sets the layout.
func ThemeToggleFunc(props func() Props, opts ...Options) {
	first := themedtoggleconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{dark: first.IsDark, lastDark: first.IsDark}
	if first.IsDark {
		st.progress = 1
	}

	el := ui.Box().
		Style(s.Width(s.Px(first.Size)), s.Height(s.Px(first.Size))).
		Role(ui.RoleButton).
		Label("Theme toggle")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := themedtoggleconf.Normalize(props())
		st.frame(p.Now(), pr)
		st.draw(p, r, pr)
		if st.moving {
			p.AnimationFrame()
		}
	})

	el.OnClick(func() {
		st.dark = !st.dark
		if opt.OnToggle != nil {
			opt.OnToggle(st.dark)
		}
		el.Repaint()
	})
}

type state struct {
	started  bool
	last     time.Time
	dark     bool
	lastDark bool
	progress float64
	moving   bool
}

func (s *state) frame(now time.Time, pr Props) {
	var dt float64
	if !s.started {
		s.started = true
		s.last = now
	} else {
		dt = now.Sub(s.last).Seconds()
		s.last = now
		if dt < 0 {
			dt = 0
		}
		if dt > kit.MaxStep.Seconds() {
			dt = kit.MaxStep.Seconds()
		}
	}
	if pr.IsDark != s.lastDark {
		s.lastDark = pr.IsDark
		s.dark = pr.IsDark
	}
	want := 0.0
	if s.dark {
		want = 1
	}
	if !pr.Paused && dt > 0 && pr.Duration > 0 {
		step := dt * 1000 * pr.Speed / pr.Duration
		if s.progress < want {
			s.progress = math.Min(want, s.progress+step)
		} else if s.progress > want {
			s.progress = math.Max(want, s.progress-step)
		}
	}
	s.moving = math.Abs(want-s.progress) > 0.0005
}

// draw paints the sun and moon in a 25 by 25 box scaled to the element.
func (s *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	c, err := kit.ParseHex(pr.Color)
	if err != nil {
		c = kit.RGB{0, 0, 0}
	}
	col := sColor(c, 1)
	size := float64(pr.Size)
	k := float32(size / 25)
	progress := themedtoggleconf.Ease(s.progress)
	sunScale, moonScale := themedtoggleconf.ShapeScale(progress)
	sw := float32(pr.StrokeWidth) / k
	if sw < 0.05 {
		sw = 0.05
	}

	p.Transform(ui.Translation(r.X, r.Y).Then(ui.Scaling(k, k)), func() {
		// Sun: circle and eight rays, drawn as it shrinks.
		if sunScale > 0.001 {
			drawSun := themedtoggleconf.PathLength(sunScale)
			if drawSun > 0 {
				p.Transform(ui.Scaling(float32(sunScale), float32(sunScale)).Around(12.5, 12.5), func() {
					circle := &ui.Path{}
					circle.Circle(12.5, 12.5, 5)
					circle.Trim(0, float32(drawSun))
					p.StrokePath(circle, sw, col)
					for i := 0; i < 8; i++ {
						a := float64(i) * math.Pi / 4
						ray := &ui.Path{}
						ray.MoveTo(12.5+float32(math.Cos(a)*7.6), 12.5+float32(math.Sin(a)*7.6))
						ray.LineTo(12.5+float32(math.Cos(a)*10.8), 12.5+float32(math.Sin(a)*10.8))
						ray.Trim(0, float32(drawSun))
						p.StrokePath(ray, sw, col)
					}
				})
			}
		}
		// Moon: a crescent, drawn as it grows.
		if moonScale > 0.001 {
			drawMoon := themedtoggleconf.PathLength(moonScale)
			if drawMoon > 0 {
				p.Transform(ui.Scaling(float32(moonScale), float32(moonScale)).Around(12.5, 12.5), func() {
					moon := crescent(12.5, 12.5)
					moon.Trim(0, float32(drawMoon))
					p.StrokePath(moon, sw, col)
				})
			}
		}
	})
}

// crescent is a crescent moon in a 25 by 25 box: an outer arc around the
// left, closed by an inner arc that cuts in from the right.
func crescent(cx, cy float32) *ui.Path {
	p := &ui.Path{}
	const r = 8.5
	// Top and bottom tips, a little right of centre.
	tx, ty := cx+1.5, cy-r
	bx, by := cx+1.5, cy+r
	p.MoveTo(tx, ty)
	// Outer arc from top tip around the left to the bottom tip.
	p.CubeTo(tx-10.5, ty+0.5, cx-r-1, cy, cx-r, cy)
	p.CubeTo(cx-r, cy+5, tx-5.5, by-0.5, bx, by)
	// Inner arc back up, bowing to the right.
	p.CubeTo(cx+5.5, by-4.5, cx+7.5, cy+2, cx+6.5, cy-4)
	p.CubeTo(cx+6, cy-7, tx+3.5, ty+1, tx, ty)
	p.Close()
	return p
}

func sColor(c kit.RGB, a float64) s.Color {
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}
