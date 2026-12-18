// Package metal is a Metal border for MyGo native UI: a rounded ring of
// banded metallic colour with a specular highlight, drawn by a GPU shader
// around whatever you put inside it.
//
// It is a port of reacticx's Metal (React Native, Skia) to MyGo. The palette
// array is spread into six colours (Color0 to Color5), one per default stop;
// the other props keep their reacticx names and meaning.
//
//	m := metal.DefaultProps()
//	m.Width, m.Height = 120, 120
//	metal.Metal(m, func() {
//		ui.Text("♥")
//	})
//
// For props that change while the app runs, give MetalFunc a function that
// reads your signals; it runs for every frame the border draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package metal

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/metal/metalconf"
)

// Props are the border's props; see metalconf.Props for their ranges.
type Props = metalconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return metalconf.Defaults() }

// Metal builds a border of fixed props in the view being built, around the
// children functions, which draw inside it (none is fine).
func Metal(props Props, children ...func()) {
	MetalFunc(func() Props { return props }, children...)
}

// MetalFunc builds a border whose props come from a function, which runs for
// every frame the border draws: read signals with Peek in it, and the border
// follows them. Width, Height and the glow bleed are read once, as it is
// built, because they set the layout; every other prop is live.
func MetalFunc(props func() Props, children ...func()) {
	first := metalconf.Normalize(props())
	bleed := float32(metalconf.Bleed(first))
	radius := float32(metalconf.Radius(first))
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width+2*bleed)),
		s.Height(s.Px(first.Height+2*bleed)),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := metalconf.Normalize(props())

		// On a renderer that draws on the CPU the noise is slow: draw a still,
		// cheap ring and ask for no more frames.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)
		paintFull(p, r, pr, phase)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	}).Children(func() {
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(s.Px(bleed)), s.Left(s.Px(bleed)),
			s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height)),
			s.Radius(radius), s.Align(s.Center), s.Justify(s.Center),
			s.Overflow(s.Clip),
		).Children(func() {
			for _, child := range children {
				if child != nil {
					child()
				}
			}
		})
	})
}

// paintFull draws the animated border. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	pal := metalconf.Palette(pr)
	metalShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":         phase,
		"BorderWidth":  pr.BorderWidth,
		"BorderRadius": metalconf.Radius(pr),
		"Softness":     pr.Softness,
		"Opacity":      pr.Opacity,
		"Glow":         pr.Glow,
		"Sheen":        pr.Sheen,
		"Bands":        pr.Bands,
		"Sharpness":    pr.Sharpness,
		"Distortion":   pr.Distortion,
		"NoiseScale":   pr.NoiseScale,
		"Bevel":        pr.Bevel,
		"Contrast":     pr.Contrast,
		"Direction":    pr.Direction * math.Pi / 180,
		"Color0":       pal[0][:],
		"Color1":       pal[1][:],
		"Color2":       pal[2][:],
		"Color3":       pal[3][:],
		"Color4":       pal[4][:],
		"Color5":       pal[5][:],
	}})
}

// paintCheap draws the still fallback ring, shaded from Color0 to Color1.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	pal := metalconf.Palette(pr)
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"BorderWidth":  pr.BorderWidth,
		"BorderRadius": metalconf.Radius(pr),
		"Softness":     pr.Softness,
		"Opacity":      pr.Opacity,
		"Glow":         pr.Glow,
		"Color0":       pal[0][:],
		"Color1":       pal[1][:],
	}})
}
