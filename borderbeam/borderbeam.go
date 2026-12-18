// Package borderbeam is Border Beam for MyGo native UI: a beam of colour
// travels around the rounded border of a card, leaving a soft glow and a
// dim resting border.
//
// It is a port of reacticx's BorderBeam
// (https://www.reacticx.com/components/border-beam). reacticx wraps children
// and draws a Skia shader; here the component draws its own dark glass card
// with a Label and paints the perimeter in segments, mixing the six-stop
// palette along the border and windowing the beam by angle.
//
//	b := borderbeam.DefaultProps()
//	b.Width, b.Height = 320, 180
//	borderbeam.BorderBeam(b)
//
// For props that change while the app runs, give BorderBeamFunc a function
// that reads your signals.
package borderbeam

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/borderbeam/borderbeamconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see borderbeamconf.Props for their
// ranges.
type Props = borderbeamconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return borderbeamconf.Defaults() }

// BorderBeam builds the component of fixed props in the view being built.
func BorderBeam(props Props) {
	BorderBeamFunc(func() Props { return props })
}

// BorderBeamFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Width, Height and Radius are read once, as it is built,
// because they set the layout.
func BorderBeamFunc(props func() Props) {
	first := borderbeamconf.Normalize(props())
	var clk kit.Clock

	el := ui.Box().
		Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).
		Role(ui.RoleGroup).
		Label(first.Label)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := borderbeamconf.Normalize(props())
		phase := clk.Advance(p.Now(), pr.Speed, pr.Paused)
		draw(p, r, pr, phase)
		p.AnimationFrame()
	})
}

func draw(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	radius := float32(pr.Radius)
	p.Fill(r, s.RGBA(15, 17, 24, 0.42), radius)

	colors := make([]kit.RGB, 0, 6)
	for _, hex := range []string{pr.Color0, pr.Color1, pr.Color2, pr.Color3, pr.Color4, pr.Color5} {
		c, err := kit.ParseHex(hex)
		if err != nil {
			c = kit.RGB{1, 1, 1}
		}
		colors = append(colors, c)
	}

	pts := borderbeamconf.Perimeter(float64(r.W), float64(r.H), math.Min(float64(pr.Radius), math.Min(float64(r.W), float64(r.H))/2), 96)
	sweep := borderbeamconf.Fract(phase / math.Max(pr.Duration, 0.1))
	arc := borderbeamconf.Arc(pr.BeamLength)
	cx := float64(r.X) + float64(r.W)/2
	cy := float64(r.Y) + float64(r.H)/2
	w := float64(r.W)
	h := float64(r.H)

	haloW := float32(pr.BorderWidth + math.Max(pr.Glow, 0)*0.35)
	coreW := float32(pr.BorderWidth)

	// Resting border: one pass around the perimeter with the palette and
	// ambient brightness.
	ambient := kit.Clamp(pr.Ambient*pr.Intensity, 0, 1)
	if ambient > 0.002 {
		for i := 0; i < len(pts)-1; i++ {
			ax, ay := pts[i][0]+float64(r.X), pts[i][1]+float64(r.Y)
			bx, by := pts[i+1][0]+float64(r.X), pts[i+1][1]+float64(r.Y)
			t := kit.Clamp(((ax-float64(r.X))/w+(ay-float64(r.Y))/h)/2, 0, 1)
			c := borderbeamconf.Palette(colors, t)
			seg := [][2]float32{{float32(ax), float32(ay)}, {float32(bx), float32(by)}}
			p.StrokePolyline(seg, coreW, rgba(c, ambient))
		}
	}

	// The beam: bright beside the sweep angle, fading out across the arc,
	// with a wider soft halo around the core.
	for i := 0; i < len(pts)-1; i++ {
		ax, ay := pts[i][0]+float64(r.X), pts[i][1]+float64(r.Y)
		bx, by := pts[i+1][0]+float64(r.X), pts[i+1][1]+float64(r.Y)
		mx, my := (ax+bx)/2, (ay+by)/2
		a := math.Atan2(my-cy, mx-cx)/(2*math.Pi) + 0.5
		win := borderbeamconf.Window(a, sweep, arc)
		if win <= 0.004 {
			continue
		}
		t := kit.Clamp(((mx-float64(r.X))/w+(my-float64(r.Y))/h)/2, 0, 1)
		c := borderbeamconf.Palette(colors, t)
		alpha := kit.Clamp(win*pr.Intensity, 0, 1)
		seg := [][2]float32{{float32(ax), float32(ay)}, {float32(bx), float32(by)}}
		if pr.Glow > 0.1 {
			p.StrokePolyline(seg, haloW, rgba(c, alpha*0.18))
		}
		p.StrokePolyline(seg, coreW, rgba(c, alpha))
	}

	// Label.
	if pr.Label != "" {
		font := ui.Font{Size: 18, Weight: 600}
		glyphs := ui.Shape(pr.Label, font)
		if len(glyphs) > 0 {
			last := glyphs[len(glyphs)-1]
			tw := last.X + last.Advance
			m := font.Metrics()
			x := r.X + (r.W-tw)/2
			baseline := r.Y + r.H/2 + (m.Ascent-m.Descent)/2
			p.Glyphs(glyphs, x, baseline, s.RGBA(240, 244, 255, 0.92))
		}
	}
}

func rgba(c kit.RGB, a float64) s.Color {
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(kit.Clamp(a, 0, 1)),
	)
}
