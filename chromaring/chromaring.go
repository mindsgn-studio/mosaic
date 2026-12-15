// Package chromaring is a Chroma Ring for MyGo native UI: a rounded ring with
// travelling lights, a rainbow tint and a soft glow, drawn by a GPU shader
// around whatever you put inside it.
//
// It is a port of reacticx's ChromaRing (React Native, Skia) to MyGo, with the
// same props: Width, Height, BorderRadius, BorderWidth, Speed, Base, Glow,
// Background and Paused.
//
//	ring := chromaring.DefaultProps()
//	ring.Width = 320
//	chromaring.ChromaRing(ring, func() {
//		ui.Text("Chroma Ring")
//	})
//
// For props that change while the app runs, give ChromaRingFunc a function
// that reads your signals; it runs for every frame the ring draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package chromaring

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/chromaring/chromaringconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the ring's props; see chromaringconf.Props for their ranges.
type Props = chromaringconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return chromaringconf.Defaults() }

// ChromaRing builds a ring of fixed props in the view being built, around the
// children functions, which draw inside it (none is fine).
func ChromaRing(props Props, children ...func()) {
	ChromaRingFunc(func() Props { return props }, children...)
}

// ChromaRingFunc builds a ring whose props come from a function, which runs
// for every frame the ring draws: read signals with Peek in it, and the ring
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func ChromaRingFunc(props func() Props, children ...func()) {
	first := chromaringconf.Normalize(props())
	radius := float32(chromaringconf.Radius(first))
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
		s.Radius(radius),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := chromaringconf.Normalize(props())

		// On a renderer that draws on the CPU the noise shader would be slow:
		// draw a still, cheap ring and ask for no more frames.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			paintBackground(p, r, pr)
			return
		}

		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)
		paintFull(p, r, pr, phase)
		paintBackground(p, r, pr)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	}).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Align(s.Center), s.Justify(s.Center),
			s.Radius(radius), s.Overflow(s.Clip),
		).Children(func() {
			for _, child := range children {
				if child != nil {
					child()
				}
			}
		})
	})
}

// paintFull draws the animated ring. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	base, glow := chromaringconf.RingColors(pr)
	chromaShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":         phase,
		"BorderWidth":  pr.BorderWidth,
		"BorderRadius": chromaringconf.Radius(pr),
		"BaseColor":    base[:],
		"GlowColor":    glow[:],
	}})
}

// paintCheap draws the still fallback: the same ring, shaded top to bottom, no
// noise, no lights, no time. It is drawn once and does not animate.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	base, glow := chromaringconf.RingColors(pr)
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"BorderWidth":  pr.BorderWidth,
		"BorderRadius": chromaringconf.Radius(pr),
		"BaseColor":    base[:],
		"GlowColor":    glow[:],
	}})
}

// paintBackground fills the inside of the ring with Background, as reacticx
// does with a view inset by BorderWidth.
func paintBackground(p *ui.Painter, r ui.Rect, pr Props) {
	bw := float32(pr.BorderWidth)
	inner := ui.Rect{X: r.X + bw, Y: r.Y + bw, W: r.W - 2*bw, H: r.H - 2*bw}
	if inner.W <= 0 || inner.H <= 0 {
		return
	}
	p.Fill(inner, s.Hex(pr.Background), float32(chromaringconf.InnerRadius(pr)))
}
