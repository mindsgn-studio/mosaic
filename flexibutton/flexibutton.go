// Package flexibutton is Flexi Button for MyGo native UI: a compact pill that
// expands from a notification bell into a labelled button and back when
// clicked.
//
// It is a port of reacticx's FlexiButton
// (https://www.reacticx.com/components/flexi-button). The original draws an
// Ionicons bell and uses expo-blur on Apple platforms; here the bell is drawn
// with MyGo paths and the background is a solid pill, since MyGo has no
// backdrop blur call.
//
//	f := flexibutton.DefaultProps()
//	f.Text = "Clear All"
//	flexibutton.FlexiButton(f)
//
// For props that change while the app runs, give FlexiButtonFunc a function
// that reads your signals.
package flexibutton

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/flexibutton/flexibuttonconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see flexibuttonconf.Props for their
// ranges.
type Props = flexibuttonconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return flexibuttonconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnPress runs after each click with the new expanded state.
	OnPress func(expanded bool)
}

// FlexiButton builds the component of fixed props in the view being built.
func FlexiButton(props Props, opts ...Options) {
	FlexiButtonFunc(func() Props { return props }, opts...)
}

// FlexiButtonFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. ExpandedWidth is read once, as it is built, because the
// element reserves that width; the drawn pill animates between the widths.
func FlexiButtonFunc(props func() Props, opts ...Options) {
	first := flexibuttonconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{expanded: first.Expanded, lastProp: first.Expanded}
	if first.Expanded {
		st.progress = 1
	}
	el := ui.Box().
		Style(s.Width(s.Px(first.ExpandedWidth)), s.Height(s.Px(flexibuttonconf.Height))).
		Role(ui.RoleButton).
		Label(first.Text)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := flexibuttonconf.Normalize(props())
		st.frame(p.Now(), pr)
		st.draw(p, r, pr)
		if st.moving || pr.Paused {
			p.AnimationFrame()
		}
	})

	el.OnClick(func() {
		st.expanded = !st.expanded
		if opt.OnPress != nil {
			opt.OnPress(st.expanded)
		}
		el.Repaint()
	})
}

type state struct {
	started  bool
	last     time.Time
	expanded bool
	lastProp bool
	progress float64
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
	if pr.Expanded != st.lastProp {
		st.lastProp = pr.Expanded
		st.expanded = pr.Expanded
	}
	want := 0.0
	if st.expanded {
		want = 1
	}
	if !pr.Paused && dt > 0 {
		st.progress = flexibuttonconf.Approached(st.progress, want, dt, pr.Speed)
	}
	st.moving = math.Abs(want-st.progress) > 0.001
}

func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	progress := kit.Clamp(st.progress, 0, 1)
	w := float32(flexibuttonconf.Width(progress, pr))
	h := float32(flexibuttonconf.Height)
	cx := r.X + r.W/2
	cy := r.Y + h/2
	pill := ui.Rect{X: cx - w/2, Y: r.Y, W: w, H: h}

	bg := color(pr.BackgroundColor)
	p.Clip(pill, h/2, func() {
		p.Fill(pill, bg, h/2)

		// Icon: a bell silhouette, shrinking and fading as the pill opens.
		ia := flexibuttonconf.IconAlpha(progress)
		if ia > 0.001 {
			sc := flexibuttonconf.IconScale(progress)
			p.Transform(ui.Scaling(float32(sc), float32(sc)).Around(cx, cy), func() {
				bell := &ui.Path{}
				bell.MoveTo(cx-5, cy+4)
				bell.QuadTo(cx-5, cy-6, cx, cy-6)
				bell.QuadTo(cx+5, cy-6, cx+5, cy+4)
				bell.LineTo(cx+6, cy+5)
				bell.LineTo(cx-6, cy+5)
				bell.Close()
				p.FillPath(bell, s.RGBA(255, 255, 255, float32(ia)))
				p.Fill(ui.Rect{X: cx - 1.5, Y: cy + 5, W: 3, H: 3}, s.RGBA(255, 255, 255, float32(ia)), 1.5)
			})
		}

		// Label: fades in and grows from 0.8, centred in the pill.
		ta := flexibuttonconf.TextAlpha(progress)
		if ta > 0.001 && pr.Text != "" {
			ts := flexibuttonconf.TextScale(progress)
			font := ui.Font{Size: 14, Weight: 600}
			glyphs := ui.Shape(pr.Text, font)
			if len(glyphs) > 0 {
				last := glyphs[len(glyphs)-1]
				tw := last.X + last.Advance
				m := font.Metrics()
				x := cx - tw/2
				baseline := cy + (m.Ascent-m.Descent)/2
				p.Transform(ui.Scaling(float32(ts), float32(ts)).Around(cx, cy), func() {
					p.Glyphs(glyphs, x, baseline, s.RGBA(255, 255, 255, float32(ta)))
				})
			}
		}
	})
}

func color(hex string) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		c = kit.RGB{0.23, 0.25, 0.29}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		1,
	)
}
