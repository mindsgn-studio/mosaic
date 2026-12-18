// Package auralift is Aura Lift for MyGo native UI: a glass card that lifts
// with a soft coloured aura, a rising ring and a highlight sweep when clicked.
//
// It is a port of reacticx's AuraLift
// (https://www.reacticx.com/components/aura-lift). reacticx captures the
// wrapped view and distorts it with a Skia shader; MyGo has no view capture,
// so this port draws its own glass card and paints the aura, glass tint,
// highlight ring and fade directly.
//
//	a := auralift.DefaultProps()
//	a.Width, a.Height = 300, 168
//	auralift.AuraLift(a)
//
// For props that change while the app runs, give AuraLiftFunc a function that
// reads your signals.
package auralift

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/auralift/auraliftconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see auraliftconf.Props for their ranges.
type Props = auraliftconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return auraliftconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnLift runs when a lift starts.
	OnLift func()
}

// AuraLift builds the component of fixed props in the view being built.
func AuraLift(props Props, opts ...Options) {
	AuraLiftFunc(func() Props { return props }, opts...)
}

// AuraLiftFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Width, Height and Radius are read once, as it is built,
// because they set the layout.
func AuraLiftFunc(props func() Props, opts ...Options) {
	first := auraliftconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{}
	el := ui.Box().
		Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).
		Role(ui.RoleButton).
		Label(first.Label)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := auraliftconf.Normalize(props())
		st.frame(p.Now(), pr)
		st.draw(p, r, pr)
		if st.active || pr.Paused {
			p.AnimationFrame()
		}
	})

	el.OnClick(func() {
		if st.active {
			return
		}
		st.active = true
		st.progress = 0
		st.fade = 0
		if opt.OnLift != nil {
			opt.OnLift()
		}
		el.Repaint()
	})
}

type state struct {
	started  bool
	last     time.Time
	active   bool
	progress float64
	fade     float64
}

func (st *state) frame(now time.Time, pr Props) {
	var dt float64
	if !st.started {
		st.started = true
		st.last = now
	} else {
		dt = now.Sub(st.last).Seconds()
		st.last = now
		if dt > kit.MaxStep.Seconds() {
			dt = kit.MaxStep.Seconds()
		}
	}
	if !st.active {
		return
	}
	var on bool
	st.progress, st.fade, on = auraliftconf.Advance(st.progress, st.fade, dt, pr)
	st.active = on
}

func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	radius := float32(pr.Radius)
	rangeV := 0.0
	opacity := 1.0
	if st.active {
		rangeV = auraliftconf.Range(st.progress)
		opacity = auraliftconf.FadeOpacity(st.fade)
		if st.progress < 1 {
			opacity = 1
		}
	}
	tint, _ := kit.ParseHex(pr.TintColor)
	col := func(c kit.RGB, a float64) s.Color {
		return s.RGBA(
			uint8(math.Round(float64(c[0])*255)),
			uint8(math.Round(float64(c[1])*255)),
			uint8(math.Round(float64(c[2])*255)),
			float32(kit.Clamp(a, 0, 1)),
		)
	}

	// Aura glow, behind the card.
	if rangeV > 0.001 {
		p.Shadow(r, radius, 0, 6*float32(rangeV), 34*float32(rangeV), 2*float32(rangeV), col(tint, 0.55*rangeV*opacity))
	}

	// Card fill and a soft top-to-bottom sheen.
	inner := ui.Rect{X: r.X + 1, Y: r.Y + 1, W: r.W - 2, H: r.H - 2}
	p.Fill(r, s.RGBA(24, 28, 40, 0.9), radius)
	p.FillGradient(inner, ui.LinearGradient{
		From:  s.RGBA(255, 255, 255, float32(0.08+0.08*rangeV*opacity)),
		To:    s.RGBA(255, 255, 255, 0),
		Angle: 180,
	}, radius)
	p.FillGradient(inner, ui.LinearGradient{
		From:  col(tint, 0.06+0.14*rangeV*opacity),
		To:    s.RGBA(0, 0, 0, 0),
		Angle: 160,
	}, radius)
	p.Border(r, s.RGBA(255, 255, 255, float32(0.15+0.47*rangeV*opacity)), 1.2+1.6*float32(rangeV), radius)

	// A rising ring and a glassy wave line, like the shader's ring.
	if rangeV > 0.001 {
		ringY := r.Y + r.H*(1-0.62*float32(rangeV))
		ring := ui.Rect{
			X: r.X + r.W*0.12,
			Y: ringY,
			W: r.W * 0.76,
			H: r.H * 0.36,
		}
		ringCol := col(tint, 0.45*rangeV*opacity)
		p.Border(ring, ringCol, 2, ring.W/2)
		wave := ui.Rect{
			X: r.X + r.W*0.06,
			Y: ringY + r.H*0.12,
			W: r.W * 0.88,
			H: r.H * 0.16,
		}
		p.Fill(wave, col(kit.RGB{1, 1, 1}, 0.08*rangeV*opacity), wave.H/2)
		// A bright glint at the top edge.
		p.Fill(ui.Rect{X: r.X + r.W*0.2, Y: r.Y + 4, W: r.W * 0.6, H: 3}, col(kit.RGB{1, 1, 1}, 0.35*rangeV*opacity), 2)
	}

	// Label.
	font := ui.Font{Size: 20, Weight: 600}
	glyphs := ui.Shape(pr.Label, font)
	if len(glyphs) > 0 {
		last := glyphs[len(glyphs)-1]
		w := last.X + last.Advance
		metrics := font.Metrics()
		lift := 0
		if rangeV > 0 {
			lift = int(-4 * rangeV)
		}
		cy := r.Y + r.H/2 + float32(lift)
		baseline := cy + (metrics.Ascent-metrics.Descent)/2
		x := r.X + (r.W-w)/2
		a := 0.95 - 0.18*rangeV
		p.Glyphs(glyphs, x, baseline, s.RGBA(240, 244, 255, float32(a)))
	}
}
