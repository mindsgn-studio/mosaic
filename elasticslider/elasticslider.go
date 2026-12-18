// Package elasticslider is Elastic Slider for MyGo native UI: a slider that
// stretches past either end with a decayed offset, thickens while dragged,
// and snaps back like a spring when released.
//
// It is a port of reacticx's ElasticSlider
// (https://www.reacticx.com/components/elastic-slider). reacticx exposes
// compound parts (Root, Leading, Track, Fill, Trailing, Value); here one
// component draws them all, with the same gutters, decay and drag maths.
//
//	e := elasticslider.DefaultProps()
//	e.Width = 280
//	elasticslider.ElasticSlider(e)
//
// For props that change while the app runs, give ElasticSliderFunc a function
// that reads your signals.
package elasticslider

import (
	"fmt"
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/elasticslider/elasticsliderconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see elasticsliderconf.Props for their
// ranges.
type Props = elasticsliderconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return elasticsliderconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnValueChange gets the rounded value as the slider moves.
	OnValueChange func(value float64)
	// OnDragStart runs when a drag begins.
	OnDragStart func()
	// OnDragEnd gets the final rounded value when a drag ends.
	OnDragEnd func(value float64)
}

// ElasticSlider builds the component of fixed props in the view being built.
func ElasticSlider(props Props, opts ...Options) {
	ElasticSliderFunc(func() Props { return props }, opts...)
}

// ElasticSliderFunc builds the component with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// component follows them. Width is read once, as it is built, because it
// sets the layout.
func ElasticSliderFunc(props func() Props, opts ...Options) {
	first := elasticsliderconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{value: first.Value, lastProp: first.Value}
	el := ui.Box().
		Style(s.Width(s.Px(first.Width)), s.Height(s.Px(84))).
		Role(ui.RoleSlider).
		Label("Elastic Slider")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := elasticsliderconf.Normalize(props())
		st.frame(p, r, pr)
		st.draw(p, r, pr)
		if st.moving || pr.Paused {
			p.AnimationFrame()
		}
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		pr := elasticsliderconf.Normalize(props())
		x := float64(ev.X)
		switch ev.Kind {
		case ui.PointerPress:
			if st.trackW <= 0 {
				return
			}
			st.dragging = true
			st.scaleTarget = 1.2
			if opt.OnDragStart != nil {
				opt.OnDragStart()
			}
			st.setFromX(x, pr, opt)
		case ui.PointerMove:
			if st.dragging {
				st.setFromX(x, pr, opt)
			}
		case ui.PointerRelease, ui.PointerCancel:
			if !st.dragging {
				return
			}
			st.dragging = false
			st.scaleTarget = 1
			st.overflowTarget = 0
			st.sideTarget = 0
			if ev.Kind == ui.PointerRelease && opt.OnDragEnd != nil {
				opt.OnDragEnd(math.Round(st.value))
			}
		}
		el.Repaint()
	})
}

type state struct {
	started bool
	last    time.Time

	value    float64
	lastProp float64

	dragging       bool
	scale          float64
	scaleTarget    float64
	overflow       float64
	overflowTarget float64
	side           float64
	sideTarget     float64
	region         int // -1 left end, 0 middle, 1 right end

	trackX float64
	trackW float64
	moving bool
}

func (st *state) frame(p *ui.Painter, r ui.Rect, pr Props) {
	now := p.Now()
	var dt float64
	if !st.started {
		st.started = true
		st.last = now
		st.scale = 1
		st.scaleTarget = 1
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
	if pr.Value != st.lastProp {
		st.lastProp = pr.Value
		if !st.dragging {
			st.value = pr.Value
		}
	}
	st.value = kit.Clamp(st.value, pr.Min, pr.Max)
	if st.dragging {
		st.scaleTarget = 1.2
	}
	if dt > 0 && !pr.Paused {
		st.scale = elasticsliderconf.Approached(st.scale, st.scaleTarget, dt, pr.Speed)
		st.overflow = elasticsliderconf.Approached(st.overflow, st.overflowTarget, dt, pr.Speed)
		st.side = elasticsliderconf.Approached(st.side, st.sideTarget, dt, pr.Speed)
	}
	st.moving = st.dragging ||
		math.Abs(st.scale-st.scaleTarget) > 0.001 ||
		math.Abs(st.overflow-st.overflowTarget) > 0.01 ||
		math.Abs(st.side-st.sideTarget) > 0.001
}

// setFromX updates the value and the elastic overflow for pointer x.
func (st *state) setFromX(x float64, pr Props, opt Options) {
	rel := x - st.trackX
	v := elasticsliderconf.ValueForX(rel, st.trackW, pr)
	changed := v != st.value
	st.value = v
	if changed && opt.OnValueChange != nil {
		opt.OnValueChange(math.Round(v))
	}
	if rel < 0 {
		st.region = -1
		st.sideTarget = 1
		st.overflowTarget = elasticsliderconf.Decay(-rel)
	} else if rel > st.trackW {
		st.region = 1
		st.sideTarget = -1
		st.overflowTarget = elasticsliderconf.Decay(rel - st.trackW)
	} else {
		st.region = 0
		st.sideTarget = 0
		st.overflowTarget = 0
	}
}

func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	const (
		sideGap   = 4.0
		iconBox   = 24.0
		iconGap   = 16.0
		trackY    = 30.0
		valueY    = 70.0
		valueSize = 12.0
	)
	leftCenter := float64(r.X) + sideGap + iconBox/2
	rightCenter := float64(r.X) + float64(r.W) - sideGap - iconBox/2
	trackX := float64(r.X) + sideGap + iconBox + iconGap
	trackW := float64(r.W) - 2*(sideGap+iconBox+iconGap)
	if trackW < 1 {
		trackW = 1
	}
	st.trackX = trackX
	st.trackW = trackW
	cy := float64(r.Y) + trackY
	alpha := 0.7 + 0.3*kit.Clamp((st.scale-1)/0.2, 0, 1)

	track := rgba(pr.TrackColor, alpha)
	fill := rgba(pr.FillColor, alpha)
	icon := rgba(pr.IconColor, alpha)

	// The whole control scales slightly while dragging.
	p.Transform(ui.Scaling(float32(st.scale), float32(st.scale)).Around(r.X+r.W/2, float32(r.Y)+trackY), func() {
		// Icons.
		leadingScale, trailingScale := elasticsliderconf.IconScale(st.side)
		drawIcon(p, "-", leftCenter, cy, leadingScale, icon)
		drawIcon(p, "+", rightCenter, cy, trailingScale, icon)

		// Track: stretches by overflow and thickens with the drag scale.
		scaleX := 1 + st.overflow/trackW
		w := trackW * scaleX
		expansion := trackW * (scaleX - 1)
		tx := 0.0
		if st.region < 0 {
			tx = -expansion / 4
		} else if st.region > 0 {
			tx = expansion / 4
		}
		h := elasticsliderconf.TrackHeight(st.scale)
		box := ui.Rect{
			X: float32(trackX + trackW/2 - w/2 + tx),
			Y: float32(cy - h/2),
			W: float32(w),
			H: float32(h),
		}
		radius := float32(h / 2)
		p.Fill(box, track, radius)
		frac := elasticsliderconf.Fraction(st.value, pr)
		if frac > 0.001 {
			p.Fill(ui.Rect{
				X: box.X, Y: box.Y,
				W: float32(w * frac), H: float32(h),
			}, fill, radius)
		}
	})

	// Value readout below.
	label := fmt.Sprintf("%.0f", math.Round(st.value))
	font := ui.Font{Size: valueSize, Weight: 500}
	glyphs := ui.Shape(label, font)
	if len(glyphs) > 0 {
		last := glyphs[len(glyphs)-1]
		w := last.X + last.Advance
		m := font.Metrics()
		x := r.X + (r.W-w)/2
		baseline := r.Y + valueY + (m.Ascent-m.Descent)/2
		p.Glyphs(glyphs, x, baseline, s.RGBA(156, 163, 175, float32(alpha)))
	}
}

func drawIcon(p *ui.Painter, label string, cx, cy, scale float64, col s.Color) {
	font := ui.Font{Size: 18, Weight: 500}
	glyphs := ui.Shape(label, font)
	if len(glyphs) == 0 {
		return
	}
	last := glyphs[len(glyphs)-1]
	w := last.X + last.Advance
	m := font.Metrics()
	x := float32(cx) - w/2
	baseline := float32(cy) + (m.Ascent-m.Descent)/2
	p.Transform(ui.Scaling(float32(scale), float32(scale)).Around(float32(cx), float32(cy)), func() {
		p.Glyphs(glyphs, x, baseline, col)
	})
}

func rgba(hex string, a float64) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		c = kit.RGB{0.6, 0.64, 0.7}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}
