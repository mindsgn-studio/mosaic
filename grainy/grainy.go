// Package grainy is the Grainy Gradient for MyGo native UI: a soft field of
// drifting colour blobs under fine film grain, drawn by a GPU shader.
//
// It is a port of reacticx's GrainyGradient (React Native, Skia) to MyGo, with
// the same props: Width, Height, Color0 to Color4 (the `colors` array), Speed,
// Amplitude, GrainIntensity, GrainSize, GrainEnabled, Brightness and Paused
// (reacticx's `animated`, inverted). reacticx's `style` is not a prop here:
// wrap the component in a container instead.
//
//	p := grainy.DefaultProps()
//	p.Width = 480
//	p.Height = 260
//	grainy.GrainyGradient(p)
//
// For props that change while the app runs, give GrainyGradientFunc a function
// that reads your signals; it runs for every frame the gradient draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation with value noise instead of simplex noise, not
// a line-by-line port.
package grainy

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/grainy/grainygradientconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the component's props; see grainygradientconf.Props for their ranges.
type Props = grainygradientconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return grainygradientconf.Defaults() }

// GrainyGradient builds the component of fixed props in the view being built.
func GrainyGradient(props Props) {
	GrainyGradientFunc(func() Props { return props })
}

// GrainyGradientFunc builds the component with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// component follows them. Width and Height are read once, as it is built,
// because they set the layout; every other prop is live.
func GrainyGradientFunc(props func() Props) {
	first := grainygradientconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := grainygradientconf.Normalize(props())

		// On a renderer that draws on the CPU the noise would be slow: draw
		// the still blobs once, and ask for no more frames.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)
		paintFull(p, r, pr, phase)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	})
}

// paintFull draws the animated gradient. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	colors := grainygradientconf.Colors(pr)
	enabled := 0.0
	if pr.GrainEnabled {
		enabled = 1
	}
	grainyShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":           phase,
		"Color0":         slot(colors, 0),
		"Color1":         slot(colors, 1),
		"Color2":         slot(colors, 2),
		"Color3":         slot(colors, 3),
		"Color4":         slot(colors, 4),
		"ColorCount":     float64(len(colors)),
		"Amplitude":      pr.Amplitude,
		"GrainIntensity": pr.GrainIntensity,
		"GrainSize":      pr.GrainSize,
		"GrainEnabled":   enabled,
		"Brightness":     pr.Brightness,
	}})
}

// paintCheap draws the still fallback: the blobs at rest, no grain, no time.
// It is drawn once and does not animate.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	colors := grainygradientconf.Colors(pr)
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Color0":     slot(colors, 0),
		"Color1":     slot(colors, 1),
		"Color2":     slot(colors, 2),
		"Color3":     slot(colors, 3),
		"Color4":     slot(colors, 4),
		"ColorCount": float64(len(colors)),
		"Brightness": pr.Brightness,
	}})
}

// slot returns the i-th colour as a shader vec3, or black past the end.
func slot(colors []kit.RGB, i int) []float32 {
	if i < len(colors) {
		c := colors[i]
		return c[:]
	}
	return []float32{0, 0, 0}
}
