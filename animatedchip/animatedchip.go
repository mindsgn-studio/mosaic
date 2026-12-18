// Package animatedchip is Animated Chip for MyGo native UI: a row of pill
// chips; the selected chip expands to show its label and changes colour.
//
// It is a port of reacticx's AnimatedChip
// (https://www.reacticx.com/components/animated-chip). reacticx is a
// compound component with custom icon and label children; here up to four
// labels are props, the icon is a dot, and clicking a chip selects it.
//
//	c := animatedchip.DefaultProps()
//	c.Label0, c.Label1, c.Label2 = "Home", "Search", "Profile"
//	animatedchip.AnimatedChip(c)
//
// The row fills the width its parent gives it. For props that change while
// the app runs, give AnimatedChipFunc a function that reads your signals.
package animatedchip

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/animatedchip/animatedchipconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see animatedchipconf.Props for their
// ranges.
type Props = animatedchipconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return animatedchipconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnSelect gets the index of the chip the user picks.
	OnSelect func(index int)
}

// AnimatedChip builds the component of fixed props in the view being built.
func AnimatedChip(props Props, opts ...Options) {
	AnimatedChipFunc(func() Props { return props }, opts...)
}

// AnimatedChipFunc builds the component with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// component follows them.
func AnimatedChipFunc(props func() Props, opts ...Options) {
	first := animatedchipconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	var st state
	st.selected = animatedchipconf.SelectedIndex(first)
	st.lastProp = first.Selected
	for i := 0; i < 4; i++ {
		if i == st.selected {
			st.progress[i] = 1
		}
	}

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(animatedchipconf.ChipHeight))).
		Role(ui.RoleGroup).
		Label("Animated Chips")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := animatedchipconf.Normalize(props())
		st.frame(p.Now(), pr, opt)
		st.draw(p, r, pr)
		if st.moving {
			p.AnimationFrame()
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress || !st.hasRects {
			return
		}
		x, y := float64(ev.X), float64(ev.Y)
		for i := 0; i < st.rectCount; i++ {
			rc := st.rects[i]
			if x >= float64(rc.X) && x <= float64(rc.X+rc.W) && y >= float64(rc.Y) && y <= float64(rc.Y+rc.H) {
				st.selected = i
				st.chosen = true
				if opt.OnSelect != nil {
					opt.OnSelect(i)
				}
				el.Repaint()
				return
			}
		}
	})
}

type state struct {
	started   bool
	last      time.Time
	selected  int
	chosen    bool
	lastProp  float64
	progress  [4]float64
	rects     [4]ui.Rect
	rectCount int
	hasRects  bool
	moving    bool
}

// frame advances the chips toward the selected one.
func (s *state) frame(now time.Time, pr Props, opt Options) {
	_ = opt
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
	if pr.Selected != s.lastProp {
		s.lastProp = pr.Selected
		s.chosen = false
	}
	target := s.selected
	if !s.chosen {
		target = animatedchipconf.SelectedIndex(pr)
		s.selected = target
	}
	n := len(animatedchipconf.Labels(pr))
	s.moving = false
	for i := 0; i < n; i++ {
		want := 0.0
		if i == target {
			want = 1
		}
		if !pr.Paused && dt > 0 {
			s.progress[i] += (want - s.progress[i]) * math.Min(1, dt*10*pr.Speed)
		}
		if math.Abs(want-s.progress[i]) > 0.001 {
			s.moving = true
		}
	}
}

// draw paints the chips and records their rectangles for pointer hits.
func (s *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	labels := animatedchipconf.Labels(pr)
	activeRGB, _ := kit.ParseHex(pr.ActiveColor)
	inactiveRGB, _ := kit.ParseHex(pr.InactiveColor)
	inkRGB, _ := kit.ParseHex(pr.LabelColor)

	font := ui.Font{Size: 15, Weight: 600}
	metrics := font.Metrics()
	x := float64(r.X)
	y := float64(r.Y)
	cy := y + animatedchipconf.ChipHeight/2
	s.rectCount = 0
	for i, label := range labels {
		prog := kit.Clamp(s.progress[i], 0, 1)
		glyphs := ui.Shape(label, font)
		labelW := 0.0
		if len(glyphs) > 0 {
			labelW = float64(glyphs[len(glyphs)-1].X + glyphs[len(glyphs)-1].Advance)
		}
		w := animatedchipconf.Width(prog, labelW)
		rect := ui.Rect{X: float32(x), Y: float32(y), W: float32(w), H: float32(animatedchipconf.ChipHeight)}
		s.rects[i] = rect
		s.rectCount = i + 1
		bg := kit.Mix(inactiveRGB, activeRGB, float32(prog))
		p.Fill(rect, rgbaRGB(bg, 1), float32(animatedchipconf.ChipHeight/2))

		alpha := animatedchipconf.LabelAlpha(prog)
		dot := ui.Rect{
			X: float32(x + 15 + 7), Y: float32(cy - 5),
			W: 10, H: 10,
		}
		p.Fill(dot, rgbaRGB(inkRGB, alpha), 5)
		if alpha > 0.01 && len(glyphs) > 0 {
			tx := x + 15 + animatedchipconf.IconSize + animatedchipconf.LabelGap + animatedchipconf.LabelOffset(prog)
			baseline := cy + float64(metrics.Ascent-metrics.Descent)/2
			col := rgbaRGB(inkRGB, alpha)
			p.Clip(rect, float32(animatedchipconf.ChipHeight/2), func() {
				p.Glyphs(glyphs, float32(tx), float32(baseline), col)
			})
		}
		x += w + pr.Gap
	}
	s.hasRects = true
}

func rgbaRGB(c kit.RGB, a float64) s.Color {
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}
