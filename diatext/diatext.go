// Package diatext is Dia Text for MyGo native UI: text revealed by a coloured
// gradient band sweeping across it, with optional cycling between words.
//
// It is a port of reacticx's DiaText
// (https://www.reacticx.com/components/dia-text). The original masks a moving
// LinearGradient with the text; MyGo has no text mask, so the port samples the
// gradient at each glyph's position and paints the glyph in that colour.
//
//	d := diatext.DefaultProps()
//	d.Text, d.Text2, d.Text3 = "beautiful.", "effortless.", "memorable."
//	d.Loop = true
//	diatext.DiaText(d)
//
// The component fills the width its parent gives it. For props that change
// while the app runs, give DiaTextFunc a function that reads your signals.
package diatext

import (
	"math"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/diatext/diatextconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see diatextconf.Props for their ranges.
type Props = diatextconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return diatextconf.Defaults() }

// DiaText builds the component of fixed props in the view being built.
func DiaText(props Props) {
	DiaTextFunc(func() Props { return props })
}

// DiaTextFunc builds the component with props from a function, which runs for
// every frame it draws: read signals with Peek in it, and the component
// follows them. FontSize is read once, as it is built, because it sets the
// height; every other prop is live.
func DiaTextFunc(props func() Props) {
	first := diatextconf.Normalize(props())
	height := float32(first.FontSize * 1.6)
	var st state

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(height))).
		Role(ui.RoleGroup).
		Label(strings.Join(diatextconf.Texts(first), " "))

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := diatextconf.Normalize(props())
		reduce := p.ReduceMotion()
		st.tick(p.Now(), pr, reduce)
		st.update(pr)
		st.draw(p, r, pr, reduce)
		p.AnimationFrame()
	})
}

type phase uint8

const (
	phaseRun phase = iota
	phaseHold
	phaseExit
	phaseDone
)

// state is one sweep cycle. The view makes it once; Draw advances it.
type state struct {
	started bool
	last    time.Time
	textKey string
	index   int
	clock   float64 // milliseconds since the current word started
	phase   phase
	hold    float64 // milliseconds in the loop delay
	exit    float64 // milliseconds into the word exit
}

// tick advances the phase clocks to now.
func (s *state) tick(now time.Time, pr Props, reduce bool) {
	if !s.started {
		s.started = true
		s.last = now
		s.textKey = diatextconf.TextKey(pr)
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
	if pr.Paused || reduce || !pr.AutoPlay {
		return
	}
	ms := dt * 1000 * pr.Speed
	switch s.phase {
	case phaseRun:
		s.clock += ms
	case phaseHold:
		s.hold += ms
	case phaseExit:
		s.exit += ms
	}
}

// update moves the state machine through sweep, hold, exit and the next word.
func (s *state) update(pr Props) {
	texts := diatextconf.Texts(pr)
	key := diatextconf.TextKey(pr)
	if key != s.textKey {
		s.textKey = key
		s.index = 0
		s.clock = 0
		s.phase = phaseRun
		s.hold = 0
		s.exit = 0
	}
	if s.index >= len(texts) {
		s.index = 0
	}
	if !pr.AutoPlay {
		return
	}
	switch s.phase {
	case phaseRun:
		if s.clock >= pr.Delay+pr.Duration {
			if !pr.Loop {
				s.phase = phaseDone
			} else {
				s.phase = phaseHold
				s.hold = 0
			}
		}
	case phaseHold:
		if s.hold >= pr.LoopDelay {
			if len(texts) > 1 {
				s.phase = phaseExit
				s.exit = 0
			} else {
				s.clock = 0
				s.phase = phaseRun
				s.hold = 0
			}
		}
	case phaseExit:
		if s.exit >= diatextconf.ExitDuration {
			s.index = (s.index + 1) % len(texts)
			s.clock = 0
			s.phase = phaseRun
			s.hold = 0
			s.exit = 0
		}
	}
}

// draw paints the current word with the sweep band at its current progress.
func (s *state) draw(p *ui.Painter, r ui.Rect, pr Props, reduce bool) {
	texts := diatextconf.Texts(pr)
	label := texts[s.index]
	if label == "" {
		return
	}

	progress, opacity, shift := 1.0, 1.0, 0.0
	if pr.AutoPlay && !reduce {
		multi := len(texts) > 1
		switch s.phase {
		case phaseRun:
			if multi {
				enter := diatextconf.SwapEase(s.clock / diatextconf.EnterDuration)
				opacity = enter
				shift = diatextconf.SwapShift * (1 - enter)
			}
			progress = diatextconf.EaseInOutCubic((s.clock - pr.Delay) / pr.Duration)
		case phaseHold, phaseDone:
			progress = 1
		case phaseExit:
			exit := diatextconf.SwapEase(s.exit / diatextconf.ExitDuration)
			opacity = 1 - exit
			shift = -diatextconf.SwapShift * exit
			progress = 1
		}
	}
	if opacity <= 0.001 {
		return
	}

	font := ui.Font{Size: float32(pr.FontSize), Weight: 600}
	glyphs := ui.Shape(label, font)
	if len(glyphs) == 0 {
		return
	}
	last := glyphs[len(glyphs)-1]
	width := float64(last.X + last.Advance)
	if width <= 0 {
		return
	}
	band := width * pr.BandRatio
	metrics := font.Metrics()
	textH := float64(metrics.Ascent + metrics.Descent)
	textX := float64(r.X) + (float64(r.W)-width)/2
	textY := float64(r.Y) + (float64(r.H)-textH)/2
	baseline := textY + float64(metrics.Ascent)

	colors := []kit.RGB{
		parseRGB(pr.Color0, kit.RGB{0.776, 0.475, 0.769}),
		parseRGB(pr.Color1, kit.RGB{0.98, 0.239, 0.114}),
		parseRGB(pr.Color2, kit.RGB{1, 0.69, 0.02}),
		parseRGB(pr.Color3, kit.RGB{0.882, 0.882, 0.996}),
		parseRGB(pr.Color4, kit.RGB{0.012, 0.345, 0.969}),
	}
	base := parseRGB(pr.BaseColor, kit.RGB{0.067, 0.067, 0.067})

	p.Clip(r, 0, func() {
		p.Transform(ui.Translation(0, float32(shift)), func() {
			for _, g := range glyphs {
				centerX := float64(g.X + g.Advance/2)
				pos := centerX + (width+band)*(1-progress)
				c, alpha := diatextconf.SampleGradient(colors, base, width, band, pos)
				if alpha <= 0 {
					continue
				}
				gg := g
				gg.X = 0
				p.Glyphs([]ui.Glyph{gg}, float32(textX)+g.X, float32(baseline), rgba(c, alpha*opacity))
			}
		})
	})
}

func parseRGB(hex string, fallback kit.RGB) kit.RGB {
	if c, err := kit.ParseHex(hex); err == nil {
		return c
	}
	return fallback
}

func rgba(c kit.RGB, a float64) s.Color {
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}
