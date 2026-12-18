// Package sirios27 is Siri iOS 27 for MyGo native UI: glowing strands of
// rainbow or custom colour waving in a dark scene, drawn by a GPU shader.
//
// It is a port of reacticx's SiriIOS27 (React Native, Skia) to MyGo. The
// optional colours array is spread into three colours (Color0 to Color2);
// empty colours use the rainbow spectrum.
//
//	s := sirios27.DefaultProps()
//	s.Width, s.Height = 420, 200
//	sirios27.SiriIOS27(s)
//
// For props that change while the app runs, give SiriIOS27Func a function
// that reads your signals; it runs for every frame the wave draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package sirios27

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/sirios27/siriios27conf"
)

// Props are the wave's props; see siriios27conf.Props for their ranges.
type Props = siriios27conf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return siriios27conf.Defaults() }

// SiriIOS27 builds the wave of fixed props in the view being built.
func SiriIOS27(props Props) {
	SiriIOS27Func(func() Props { return props })
}

// SiriIOS27Func builds the wave with props from a function, which runs for
// every frame it draws: read signals with Peek in it, and the wave follows
// them. Width and Height are read once, as it is built, because they set the
// layout; every other prop is live.
func SiriIOS27Func(props func() Props) {
	first := siriios27conf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := siriios27conf.Normalize(props())
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		// On a renderer that draws on the CPU the eight-strand loop would take
		// seconds a frame: draw two still strands once and ask for no more.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		paintFull(p, r, pr, phase)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	})
}

// paintFull draws the animated wave. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	c0, c1, c2, custom := siriios27conf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	siriShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":        phase,
		"Level":       pr.Level,
		"Amplitude":   pr.Amplitude,
		"Thickness":   pr.Thickness,
		"HueShift":    pr.HueShift,
		"Exposure":    pr.Exposure,
		"StrandCount": pr.StrandCount,
		"UsePalette":  use,
		"Color0":      c0[:],
		"Color1":      c1[:],
		"Color2":      c2[:],
	}})
}

// paintCheap draws the still fallback: two strands, no time, no loop.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	c0, c1, _, custom := siriios27conf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Level":      pr.Level,
		"Amplitude":  pr.Amplitude,
		"Thickness":  pr.Thickness,
		"UsePalette": use,
		"Color0":     c0[:],
		"Color1":     c1[:],
	}})
}
