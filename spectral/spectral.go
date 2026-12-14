// Package spectral is a Spectral Wave for MyGo native UI: a rounded card of
// sinuous, ever-moving colour, drawn by a GPU shader.
//
// It is a port of reacticx's SpectralWave (React Native, Skia) to MyGo, with
// the same props: Width, Height, BorderRadius, Iterations, Scale,
// WavelengthOffset, WavelengthRange, TimeScale, BorderWidth, BorderColor,
// BorderGlow, GlowRadius, Brightness and the three custom colours (reacticx's
// colors array), plus Speed and Paused for the animation.
//
//	p := spectral.DefaultProps()
//	p.Width = 320
//	p.Height = 72
//	spectral.Wave(p)
//
// For props that change while the app runs, give WaveFunc a function that
// reads your signals; it runs for every frame the wave draws.
package spectral

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/spectral/waveconf"
)

// Props are the wave's props; see waveconf.Props for their ranges.
type Props = waveconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return waveconf.Defaults() }

// Wave builds a wave of fixed props in the view being built.
func Wave(props Props) {
	WaveFunc(func() Props { return props })
}

// WaveFunc builds a wave whose props come from a function, which runs for
// every frame the wave draws: read signals with Peek in it, and the wave
// follows them. Width and Height are read once, as the wave is built, because
// they set the layout; every other prop is live.
func WaveFunc(props func() Props) {
	first := waveconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := waveconf.Normalize(props())
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		// On a renderer that draws on the CPU the 16-step loop would take
		// seconds a frame: draw one still, cheap pattern and ask for no more.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		paintFull(p, r, pr, phase*pr.TimeScale)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once. MyGo's
		// docs show no cheaper way to wake a paused Draw than this call.
		p.AnimationFrame()
	})
}

// paintFull draws the animated wave. t is the shader's time, already scaled.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, t float64) {
	border, _ := kit.ParseHex(pr.BorderColor)
	c0, c1, c2, custom := waveconf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	waveShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":             t,
		"Iterations":       pr.Iterations,
		"Scale":            pr.Scale,
		"WavelengthOffset": pr.WavelengthOffset,
		"WavelengthRange":  pr.WavelengthRange,
		"BorderRadius":     pr.BorderRadius,
		"BorderWidth":      pr.BorderWidth,
		"BorderColor":      border[:],
		"BorderGlow":       pr.BorderGlow,
		"GlowRadius":       pr.GlowRadius,
		"Brightness":       pr.Brightness,
		"UseCustom":        use,
		"Color0":           c0[:],
		"Color1":           c1[:],
		"Color2":           c2[:],
	}})
}

// paintCheap draws the still fallback. It is a fraction of the cost of one
// frame of paintFull and needs no animation.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	border, _ := kit.ParseHex(pr.BorderColor)
	c0, c1, c2, custom := waveconf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"WavelengthOffset": pr.WavelengthOffset,
		"WavelengthRange":  pr.WavelengthRange,
		"BorderRadius":     pr.BorderRadius,
		"BorderWidth":      pr.BorderWidth,
		"BorderColor":      border[:],
		"BorderGlow":       pr.BorderGlow,
		"GlowRadius":       pr.GlowRadius,
		"Brightness":       pr.Brightness,
		"UseCustom":        use,
		"Color0":           c0[:],
		"Color1":           c1[:],
		"Color2":           c2[:],
	}})
}
