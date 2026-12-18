// Package appleintelligence is Apple Intelligence for MyGo native UI: a
// glowing, wavy glass overlay with a noise-roughened colour border and an
// orbiting shimmer, drawn by a GPU shader.
//
// It is a port of reacticx's Apple Intelligence (React Native, Skia) to
// MyGo. reacticx snapshots its children and applies the shader over them; here
// the shader draws its own dark glass panel by default, or applies the effect
// to an image passed in Options.Image.
//
//	a := appleintelligence.DefaultProps()
//	a.Width, a.Height = 420, 240
//	appleintelligence.AppleIntelligence(a)
//
// For props that change while the app runs, give AppleIntelligenceFunc a
// function that reads your signals; it runs for every frame the overlay draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package appleintelligence

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/appleintelligence/appleintelligenceconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the overlay's props; see appleintelligenceconf.Props for their
// ranges.
type Props = appleintelligenceconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return appleintelligenceconf.Defaults() }

// Options are the overlay's non-visual settings.
type Options struct {
	// Image is the content the effect draws over. Nil uses the built-in dark
	// glass panel. An opaque image fills the panel.
	Image *ui.Bitmap
}

// AppleIntelligence builds the overlay of fixed props in the view being built.
func AppleIntelligence(props Props, opts ...Options) {
	AppleIntelligenceFunc(func() Props { return props }, opts...)
}

// AppleIntelligenceFunc builds the overlay with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the overlay
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func AppleIntelligenceFunc(props func() Props, opts ...Options) {
	first := appleintelligenceconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := appleintelligenceconf.Normalize(props())

		// On a renderer that draws on the CPU the noise and loops would be
		// slow: draw a still, cheap panel once and ask for no more frames.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)
		paintFull(p, r, pr, phase, opt.Image)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	})
}

// paintFull draws the animated overlay. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64, image *ui.Bitmap) {
	c0, c1, c2, custom := appleintelligenceconf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	siriShader.Draw(p, r, shader.Options{
		Images: [4]*ui.Bitmap{image},
		Uniforms: map[string]any{
			"Time":           phase,
			"Intensity":      pr.Intensity,
			"BorderMargin":   pr.BorderMargin,
			"BorderSpread":   pr.BorderSpread,
			"BorderRadius":   pr.BorderRadius,
			"WaveSpeed":      pr.WaveSpeed,
			"WaveStrength":   pr.WaveStrength,
			"WaveOrigin":     []float32{float32(pr.WaveOriginX), float32(pr.WaveOriginY)},
			"NoiseScale":     pr.NoiseScale,
			"NoiseSpeed":     pr.NoiseSpeed,
			"NoiseStrength":  pr.NoiseStrength,
			"GlowSpeed":      pr.GlowSpeed,
			"GlowSaturation": pr.GlowSaturation,
			"GlowLightness":  pr.GlowLightness,
			"ShimmerAmount":  pr.ShimmerAmount,
			"ShimmerSpeed":   pr.ShimmerSpeed,
			"UsePalette":     use,
			"Color0":         c0[:],
			"Color1":         c1[:],
			"Color2":         c2[:],
		},
	})
}

// paintCheap draws the still fallback panel: a dark rounded card with a soft
// glowing rim, no noise, no wave, no time.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	c0, c1, c2, custom := appleintelligenceconf.Palette(pr)
	use := 0.0
	if custom {
		use = 1
	}
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"BorderMargin": pr.BorderMargin,
		"BorderSpread": pr.BorderSpread,
		"BorderRadius": pr.BorderRadius,
		"Intensity":    pr.Intensity,
		"UsePalette":   use,
		"Color0":       c0[:],
		"Color1":       c1[:],
		"Color2":       c2[:],
	}})
}
