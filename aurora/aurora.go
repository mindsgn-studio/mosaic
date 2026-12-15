// Package aurora is an Aurora for MyGo native UI: flowing curtains of light
// over a soft night sky, drawn by a GPU shader.
//
// It is a port of reacticx's Aurora (React Native, Skia) to MyGo, with the same
// props: Width, Height, the three aurora colours, the two sky colours, Speed,
// Intensity, WaveDirectionX, WaveDirectionY and Paused.
//
//	a := aurora.DefaultProps()
//	a.Width = 480
//	a.Height = 240
//	aurora.Aurora(a)
//
// For props that change while the app runs, give AuroraFunc a function that
// reads your signals; it runs for every frame the aurora draws.
//
// Matched to the documented props and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package aurora

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/aurora/auroraconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the aurora's props; see auroraconf.Props for their ranges.
type Props = auroraconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return auroraconf.Defaults() }

// Aurora builds an aurora of fixed props in the view being built.
func Aurora(props Props) {
	AuroraFunc(func() Props { return props })
}

// AuroraFunc builds an aurora whose props come from a function, which runs for
// every frame the aurora draws: read signals with Peek in it, and the aurora
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func AuroraFunc(props func() Props) {
	first := auroraconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := auroraconf.Normalize(props())
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		// On a renderer that draws on the CPU the noise shader would be slow:
		// draw a still, cheap sky once and ask for no more frames.
		if !p.Accelerated() {
			paintCheap(p, r, pr)
			return
		}

		paintFull(p, r, pr, phase)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once. MyGo's
		// docs show no cheaper way to wake a paused Draw than this call.
		p.AnimationFrame()
	})
}

// paintFull draws the animated aurora. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	c0, c1, c2 := auroraconf.AuroraColors(pr)
	top, bottom := auroraconf.SkyColors(pr)
	auroraShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":          phase,
		"Color1":        c0[:],
		"Color2":        c1[:],
		"Color3":        c2[:],
		"SkyTop":        top[:],
		"SkyBottom":     bottom[:],
		"Intensity":     pr.Intensity,
		"WaveDirection": []float32{float32(pr.WaveDirectionX), float32(pr.WaveDirectionY)},
	}})
}

// paintCheap draws the still fallback: a gradient sky with three soft bands,
// no noise, no time. It is drawn once and does not animate.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	c0, c1, c2 := auroraconf.AuroraColors(pr)
	top, bottom := auroraconf.SkyColors(pr)
	fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Color1":    c0[:],
		"Color2":    c1[:],
		"Color3":    c2[:],
		"SkyTop":    top[:],
		"SkyBottom": bottom[:],
	}})
}
