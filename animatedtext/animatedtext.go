// Package animatedtext is Animated Text for MyGo native UI: text whose
// characters stagger in and out with a spring, a fade and a soft blur.
//
// It is a port of reacticx's AnimatedText / StaggeredText
// (https://www.reacticx.com/components/animated-text). The original uses
// React Native Reanimated entering/exiting animations and expo-blur; here the
// spring solver, timing and per-character transforms are MyGo's own.
//
//	a := animatedtext.DefaultProps()
//	a.Text = "Hello"
//	animatedtext.AnimatedText(a)
//
// The component fills the width its parent gives it. For props that change
// while the app runs, give AnimatedTextFunc a function that reads your signals.
//
// MyGo has no text blur, so the blur is approximated with soft ghost copies of
// each character. The look is close to the original, not pixel-identical.
package animatedtext

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/animatedtext/animatedtextconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see animatedtextconf.Props for their ranges.
type Props = animatedtextconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return animatedtextconf.Defaults() }

// AnimatedText builds the component of fixed props in the view being built.
func AnimatedText(props Props) {
	AnimatedTextFunc(func() Props { return props })
}

// AnimatedTextFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. FontSize is read once, as it is built, because it sets the
// height; every other prop is live.
func AnimatedTextFunc(props func() Props) {
	first := animatedtextconf.Normalize(props())
	height := float32(first.FontSize*1.5 + math.Max(math.Abs(first.EnterTranslateY), math.Abs(first.ExitTranslateY)) + 12)
	var st state

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(height))).
		Role(ui.RoleGroup).
		Label(first.Text)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := animatedtextconf.Normalize(props())
		st.tick(p.Now(), pr)
		st.update(pr)

		if p.ReduceMotion() {
			drawText(p, r, pr, pr.Text, true, 0, true)
		} else {
			enter := st.phase == phaseEnter
			drawText(p, r, pr, st.text, enter, st.elapsed, false)
		}
		p.AnimationFrame()
	})
}

type phase uint8

const (
	phaseEnter phase = iota
	phaseExit
)

// state is one text transition. The view makes it once; Draw advances it.
type state struct {
	started    bool
	last       time.Time
	phase      phase
	elapsed    float64 // seconds, scaled by Speed and stopped while paused
	text       string  // text on screen
	pending    string  // text waiting for the exit to finish
	hasPending bool
}

// tick advances the animation clock to now.
func (s *state) tick(now time.Time, pr Props) {
	if !s.started {
		s.started = true
		s.last = now
		s.text = pr.Text
		s.phase = phaseEnter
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
	if !pr.Paused {
		s.elapsed += dt * pr.Speed
	}
}

// update starts an exit when the text changes and swaps in the pending text
// once the exit is done.
func (s *state) update(pr Props) {
	if pr.Text != s.text {
		if s.phase == phaseExit {
			s.pending, s.hasPending = pr.Text, true
		} else {
			s.phase = phaseExit
			s.elapsed = 0
			s.pending, s.hasPending = pr.Text, true
		}
	} else if s.phase == phaseExit && s.hasPending {
		// The text changed back while the old text was leaving.
		s.hasPending = false
		s.pending = ""
		s.phase = phaseEnter
		s.elapsed = 0
	}
	if s.phase == phaseExit && s.hasPending {
		if s.elapsed >= animatedtextconf.ExitSeconds(len([]rune(s.text)), pr) {
			s.text, s.pending, s.hasPending = s.pending, "", false
			s.phase = phaseEnter
			s.elapsed = 0
		}
	}
}

// drawText paints text with each character's enter or exit pose.
func drawText(p *ui.Painter, r ui.Rect, pr Props, text string, enter bool, elapsed float64, final bool) {
	font := ui.Font{Size: float32(pr.FontSize), Weight: 700}
	glyphs := ui.Shape(text, font)
	if len(glyphs) == 0 {
		return
	}
	metrics := font.Metrics()
	baseline := r.Y + (r.H-(metrics.Ascent+metrics.Descent))/2 + metrics.Ascent
	centerY := baseline + (metrics.Descent-metrics.Ascent)/2
	color := ink(p, pr)

	runes := []rune(text)
	byCluster := make([][]ui.Glyph, len(runes))
	for _, g := range glyphs {
		if g.Cluster >= 0 && g.Cluster < len(byCluster) {
			byCluster[g.Cluster] = append(byCluster[g.Cluster], g)
		}
	}
	// Where each rune starts. Glyphs of a space still carry an advance; a rune
	// without glyphs (a newline, say) gets a nominal advance.
	xs := make([]float32, len(runes))
	advances := make([]float32, len(runes))
	cursor := float32(0)
	for i := range runes {
		gs := byCluster[i]
		if len(gs) == 0 {
			xs[i] = cursor
			advances[i] = float32(pr.FontSize) * 0.3
			cursor += advances[i]
			continue
		}
		first, last := gs[0], gs[len(gs)-1]
		xs[i] = first.X
		advances[i] = last.X + last.Advance - first.X
		cursor = xs[i] + advances[i]
	}

	maxBlur := math.Max(pr.MaxBlur, 1)
	for i, gs := range byCluster {
		if len(gs) == 0 || (runes[i] == '\n' || runes[i] == '\r') {
			continue
		}
		var opacity, translateY, scale, rotate, blur float64
		if final {
			opacity, scale = 1, 1
		} else if enter {
			delay := animatedtextconf.EnterDelay(i, pr)
			t := elapsed - delay
			if t <= 0 {
				opacity = 0
				translateY, scale, rotate = pr.EnterTranslateY, pr.EnterScale, pr.EnterRotate
				blur = pr.MaxBlur
			} else {
				fade := 1.0
				if pr.EnterDuration > 0 {
					fade = animatedtextconf.EaseOutCubic(t / (pr.EnterDuration / 1000))
				}
				opacity = fade
				translateY = animatedtextconf.SpringValue(pr.EnterTranslateY, 0, t, pr.SpringStiffness, pr.SpringDamping, pr.SpringMass)
				scale = animatedtextconf.SpringValue(pr.EnterScale, 1, t, pr.SpringStiffness, pr.SpringDamping, pr.SpringMass)
				rotate = animatedtextconf.SpringValue(pr.EnterRotate, 0, t, pr.SpringStiffness, pr.SpringDamping, pr.SpringMass)
				blur = pr.MaxBlur * (1 - animatedtextconf.EaseOutCubic(t/(pr.EnterDuration*0.8/1000)))
			}
		} else {
			delay := animatedtextconf.ExitDelay(i, pr)
			t := elapsed - delay
			if t <= 0 {
				opacity, scale = 1, 1
			} else {
				progress := 1.0
				if pr.ExitDuration > 0 {
					progress = animatedtextconf.EaseInCubic(t / (pr.ExitDuration / 1000))
				}
				opacity = 1 - progress
				translateY = pr.ExitTranslateY * progress
				scale = 1 + (pr.ExitScale-1)*progress
				rotate = pr.ExitRotate * progress
				blur = pr.MaxBlur * animatedtextconf.EaseInCubic(t/(pr.ExitDuration*0.6/1000))
			}
		}
		if opacity <= 0.001 {
			continue
		}
		blur = math.Max(blur, 0)

		cx := r.X + xs[i] + advances[i]/2
		cy := centerY
		m := ui.Translation(0, float32(translateY)).
			Then(ui.Scaling(float32(scale), float32(scale))).
			Then(ui.Rotation(float32(rotate))).
			Around(cx, cy)

		// MyGo has no text blur: soft ghost copies stand in for it.
		if blur > 0.5 {
			radius := float32(math.Min(blur*0.35, 8))
			ghostAlpha := opacity * 0.12 * math.Min(blur/maxBlur, 1)
			for k := 0; k < 8; k++ {
				a := float64(k) * math.Pi / 4
				off := ui.Translation(float32(math.Cos(a))*radius, float32(math.Sin(a))*radius)
				p.Transform(off.Then(m), func() {
					p.Glyphs(gs, 0, baseline, withAlpha(color, ghostAlpha))
				})
			}
			opacity *= 1 - 0.35*math.Min(blur/maxBlur, 1)
		}
		p.Transform(m, func() {
			p.Glyphs(gs, 0, baseline, withAlpha(color, opacity))
		})
	}
}

// ink is the text colour: Color when valid, else the theme's text colour.
func ink(p *ui.Painter, pr Props) s.Color {
	if pr.Color != "" {
		if c, err := kit.ParseHex(pr.Color); err == nil {
			return s.RGBA(
				uint8(math.Round(float64(c[0])*255)),
				uint8(math.Round(float64(c[1])*255)),
				uint8(math.Round(float64(c[2])*255)),
				1,
			)
		}
	}
	return p.Theme().Text
}

// withAlpha is c with its alpha scaled by a.
func withAlpha(c s.Color, a float64) s.Color {
	c.A = uint8(float32(c.A) * float32(kit.Clamp(a, 0, 1)))
	return c
}
