// Package curvedmarquee is Curved Marquee for MyGo native UI: text that
// scrolls smoothly along a curved quadratic Bezier path.
//
// It is a port of reacticx's CurvedMarquee
// (https://www.reacticx.com/components/curved-marquee). The original uses
// react-native-svg's TextPath; here the path is sampled and each glyph is
// placed and turned along its tangent by MyGo's painter.
//
//	m := curvedmarquee.DefaultProps()
//	m.Text = "⟣ REACTICX ⟢ 🤍"
//	curvedmarquee.CurvedMarquee(m)
//
// The component fills the width its parent gives it and is 390 DIPs high. For
// props that change while the app runs, give CurvedMarqueeFunc a function that
// reads your signals.
package curvedmarquee

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/curvedmarquee/curvedmarqueeconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Height is the component's height in DIPs, as reacticx's default container.
const Height = 390

// Props are the component's props; see curvedmarqueeconf.Props for their ranges.
type Props = curvedmarqueeconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return curvedmarqueeconf.Defaults() }

// CurvedMarquee builds the component of fixed props in the view being built.
func CurvedMarquee(props Props) {
	CurvedMarqueeFunc(func() Props { return props })
}

// CurvedMarqueeFunc builds the component with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// component follows them. Every prop is live; the height is fixed at 390 DIPs.
func CurvedMarqueeFunc(props func() Props) {
	first := curvedmarqueeconf.Normalize(props())
	var st state

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(Height))).
		Role(ui.RoleGroup).
		Label(first.Text)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := curvedmarqueeconf.Normalize(props())
		st.tick(p.Now(), pr, p.ReduceMotion())
		st.draw(p, r, pr, p.ReduceMotion())
		p.AnimationFrame()
	})
}

// state is one marquee's scroll offset. The view makes it once; Draw advances
// it.
type state struct {
	started bool
	last    time.Time
	offset  float64
}

// tick advances the scroll offset to now.
func (s *state) tick(now time.Time, pr Props, reduce bool) {
	if !s.started {
		s.started = true
		s.last = now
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
	text := curvedmarqueeconf.NormalizeText(pr.Text)
	spacing := curvedmarqueeconf.Spacing(text, pr.FontSize)
	s.offset = curvedmarqueeconf.AdvanceOffset(s.offset, pr.Speed, dt, spacing, pr.Direction)
}

// draw paints the repeated text along the curve.
func (s *state) draw(p *ui.Painter, r ui.Rect, pr Props, reduce bool) {
	if r.W <= 0 || r.H <= 0 {
		return
	}
	text := curvedmarqueeconf.NormalizeText(pr.Text)
	spacing := curvedmarqueeconf.Spacing(text, pr.FontSize)
	if spacing <= 0 {
		return
	}
	font := ui.Font{Size: float32(pr.FontSize), Weight: 400}
	glyphs := ui.Shape(text, font)
	if len(glyphs) == 0 {
		return
	}
	last := glyphs[len(glyphs)-1]
	textWidth := float64(last.X + last.Advance)
	if textWidth <= 0 {
		return
	}
	path := curvedmarqueeconf.NewPath(pr.Curve)
	length := path.Length()
	copies := curvedmarqueeconf.Copies(text, pr.FontSize, pr.Copies)
	offset := s.offset
	if reduce {
		offset = 0
	}
	color := ink(pr)

	// The SVG viewBox is 1040x190, scaled to fit the box and centred, as
	// react-native-svg's default preserveAspectRatio does.
	scale := math.Min(float64(r.W)/curvedmarqueeconf.ViewBoxWidth, float64(r.H)/curvedmarqueeconf.ViewBoxHeight)
	ox := float64(r.X) + (float64(r.W)-curvedmarqueeconf.ViewBoxWidth*scale)/2
	oy := float64(r.Y) + (float64(r.H)-curvedmarqueeconf.ViewBoxHeight*scale)/2
	view := ui.Translation(float32(ox), float32(oy)).Then(ui.Scaling(float32(scale), float32(scale)))

	p.Clip(r, 0, func() {
		p.Transform(view, func() {
			for k := 0; k < copies; k++ {
				base := offset + float64(k)*textWidth
				if base > length || base+textWidth < 0 {
					continue
				}
				for _, g := range glyphs {
					d := base + float64(g.X) + float64(g.Advance)/2
					if d < 0 || d > length {
						continue
					}
					x, y, angle := path.At(d)
					gg := g
					gg.X = 0
					p.Transform(ui.Rotation(float32(angle)).Around(float32(x), float32(y)), func() {
						p.Glyphs([]ui.Glyph{gg}, float32(x)-g.Advance/2, float32(y), color)
					})
				}
			}
		})
	})
}

// ink is the text colour, falling back to white.
func ink(pr Props) s.Color {
	c, err := kit.ParseHex(pr.TextColor)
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
