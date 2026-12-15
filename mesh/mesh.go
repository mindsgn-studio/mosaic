// Package mesh is the Mesh Gradient for MyGo native UI: four colours blending
// as drifting metaball blobs through warped noise, drawn by a GPU shader.
//
// It is a port of reacticx's AnimatedMeshGradient (React Native, Skia) to
// MyGo, with the same props: Width, Height, Color0 to Color3 (the colors
// array), Speed, Noise, Blur, Contrast and Paused (reacticx's animated,
// inverted). reacticx's style, children and performance hints have no MyGo
// prop here: wrap the component in a container, and pass children to draw
// them centred over the gradient.
//
//	p := mesh.DefaultProps()
//	p.Width = 480
//	p.Height = 260
//	mesh.MeshGradient(p)
//
// For props that change while the app runs, give MeshGradientFunc a function
// that reads your signals; it runs for every frame the gradient draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation with value noise instead of simplex noise, not
// a line-by-line port.
package mesh

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/mesh/meshgradientconf"
)

// Props are the gradient's props; see meshgradientconf.Props for their ranges.
type Props = meshgradientconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return meshgradientconf.Defaults() }

// MeshGradient builds a gradient of fixed props in the view being built, with
// the children functions drawn centred over it (none is fine).
func MeshGradient(props Props, children ...func()) {
	MeshGradientFunc(func() Props { return props }, children...)
}

// MeshGradientFunc builds a gradient whose props come from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// gradient follows them. Width and Height are read once, as it is built,
// because they set the layout; every other prop is live.
func MeshGradientFunc(props func() Props, children ...func()) {
	first := meshgradientconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := meshgradientconf.Normalize(props())

		// On a renderer that draws on the CPU the noise shader would be slow:
		// draw the still blobs and ask for no more frames.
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
		if len(children) == 0 {
			return
		}
		ui.Box().Style(
			s.Position(s.Absolute), s.Top(0), s.Left(0), s.Right(0), s.Bottom(0),
			s.Align(s.Center), s.Justify(s.Center),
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

// paintFull draws the animated gradient. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	c := meshgradientconf.Colors(pr)
	meshShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":     phase,
		"Noise":    pr.Noise,
		"Blur":     pr.Blur,
		"Contrast": pr.Contrast,
		"Color0":   c[0][:],
		"Color1":   c[1][:],
		"Color2":   c[2][:],
		"Color3":   c[3][:],
	}})
}

// paintCheap draws the still fallback: the blobs at rest, no warp, no grain.
// It is drawn once and does not animate.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	c := meshgradientconf.Colors(pr)
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Color0": c[0][:],
		"Color1": c[1][:],
		"Color2": c[2][:],
		"Color3": c[3][:],
	}})
}
