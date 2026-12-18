// Package circulartext is Circular Text for MyGo native UI: text set around a
// circle that turns continuously, and speeds up, slows down, pauses or goes
// bonkers while pressed.
//
// It is a port of reacticx's CircularText
// (https://www.reacticx.com/components/circular-text), which is itself
// inspired by React Bits' Circular Text. The letter placement, rotation and
// press effects are reimplemented for MyGo's painter.
//
//	c := circulartext.DefaultProps()
//	c.Text = " ✦ ⋆ REACTICX IS ✦ ⋆ AWESOME"
//	circulartext.CircularText(c)
//
// For props that change while the app runs, give CircularTextFunc a function
// that reads your signals.
package circulartext

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/circulartext/circulartextconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see circulartextconf.Props for their ranges.
type Props = circulartextconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return circulartextconf.Defaults() }

// CircularText builds the component of fixed props in the view being built.
func CircularText(props Props) {
	CircularTextFunc(func() Props { return props })
}

// CircularTextFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Radius and FontSize are read once, as it is built, because
// they set the size; every other prop is live.
func CircularTextFunc(props func() Props) {
	first := circulartextconf.Normalize(props())
	size := float32(circulartextconf.ContainerSize(first.Radius, first.FontSize))
	var st state

	el := ui.Box().
		Style(s.Width(s.Px(size)), s.Height(s.Px(size))).
		Role(ui.RoleGroup).
		Label(first.Text)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := circulartextconf.Normalize(props())
		st.tick(p.Now(), pr, p.ReduceMotion())
		st.draw(p, r, pr, p.ReduceMotion())
		p.AnimationFrame()
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		switch ev.Kind {
		case ui.PointerPress:
			st.pressed = true
		case ui.PointerRelease, ui.PointerCancel:
			st.pressed = false
		}
		el.Repaint()
	})
}

// state is one ring's rotation and press scale. The view makes it once; Draw
// advances it.
type state struct {
	started bool
	last    time.Time
	angle   float64 // degrees
	scale   circulartextconf.Spring
	pressed bool
}

// tick advances the rotation and the press scale to now.
func (s *state) tick(now time.Time, pr Props, reduce bool) {
	if !s.started {
		s.started = true
		s.last = now
		s.scale.X = 1
		return
	}
	dt := now.Sub(s.last).Seconds()
	s.last = now
	if dt < 0 {
		dt = 0
	}
	if dt > kit.MaxStep.Seconds() {
		dt = kit.MaxStep.Seconds()
	}
	if pr.Paused || reduce {
		return
	}
	multiplier := 1.0
	target := 1.0
	if s.pressed {
		multiplier = circulartextconf.PressMultiplier(pr.PressEffect)
		target = circulartextconf.PressScale(pr.PressEffect)
	}
	s.angle = math.Mod(s.angle+dt*pr.Speed*(360/pr.SpinDuration)*multiplier, 360)
	if s.angle < 0 {
		s.angle += 360
	}
	s.scale.Advance(dt*pr.Speed, target, 300, 20, 1)
}

// draw paints the ring.
func (s *state) draw(p *ui.Painter, r ui.Rect, pr Props, reduce bool) {
	runes := []rune(pr.Text)
	if len(runes) == 0 {
		return
	}
	angle := s.angle
	scale := s.scale.X
	if reduce {
		angle, scale = 0, 1
	}
	if scale <= 0.001 {
		return
	}

	color := ink(pr)
	font := ui.Font{Size: float32(pr.FontSize), Weight: 900}
	metrics := font.Metrics()
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	outer := ui.Rotation(float32(angle)).
		Then(ui.Scaling(float32(scale), float32(scale))).
		Around(cx, cy)

	p.Transform(outer, func() {
		for i, rn := range runes {
			glyphs := ui.Shape(string(rn), font)
			if len(glyphs) == 0 {
				continue
			}
			last := glyphs[len(glyphs)-1]
			width := last.X + last.Advance
			letterAngle := circulartextconf.LetterAngle(i, len(runes))
			x, y := circulartextconf.LetterPosition(letterAngle, pr.Radius)
			lx, ly := cx+float32(x), cy+float32(y)
			baseline := ly + (metrics.Ascent-metrics.Descent)/2
			rot := circulartextconf.LetterRotation(letterAngle)
			p.Transform(ui.Rotation(float32(rot)).Around(lx, ly), func() {
				p.Glyphs(glyphs, lx-width/2, baseline, color)
			})
		}
	})
}

// ink is the text colour, falling back to white.
func ink(pr Props) s.Color {
	c, err := kit.ParseHex(pr.Color)
	if err != nil {
		c = kit.RGB{1, 1, 1}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		1,
	)
}
