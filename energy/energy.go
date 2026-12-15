// Package energy is an Energy Orb for MyGo native UI: a glowing core whose
// ripples pulse outward, blended between three colours, drawn by a GPU shader.
//
// It is a port of reacticx's EnergyOrb (React Native, Skia) to MyGo, with the
// same props: Width, Height, Speed, Intensity, GlowRadius and the three
// colours (reacticx's colours array), plus Paused.
//
//	o := energy.DefaultProps()
//	o.Width, o.Height = 300, 300
//	o.Intensity = 0.8
//	o.Color0, o.Color1, o.Color2 = "#FFF3B0", "#FFD166", "#FFB703"
//	energy.Orb(o)
//
// For props that change while the app runs, give OrbFunc a function that reads
// your signals; it runs for every frame the orb draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package energy

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/energy/energyconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the orb's props; see energyconf.Props for their ranges.
type Props = energyconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return energyconf.Defaults() }

// Orb builds an orb of fixed props in the view being built.
func Orb(props Props) {
	OrbFunc(func() Props { return props })
}

// OrbFunc builds an orb whose props come from a function, which runs for every
// frame the orb draws: read signals with Peek in it, and the orb follows them.
// Width and Height are read once, as it is built, because they set the layout;
// every other prop is live.
func OrbFunc(props func() Props) {
	first := energyconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := energyconf.Normalize(props())

		// On a renderer that draws on the CPU the shader runs interpreted:
		// draw one still frame and ask for no more.
		if !p.Accelerated() {
			paintOrb(p, r, pr, 0)
			return
		}

		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)
		paintOrb(p, r, pr, phase)

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once.
		p.AnimationFrame()
	})
}

// paintOrb draws the orb. phase is the shader's time in seconds.
func paintOrb(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	c0, c1, c2 := energyconf.Colors(pr)
	orbShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
		"Time":       phase,
		"Intensity":  pr.Intensity,
		"GlowRadius": pr.GlowRadius,
		"Color0":     c0[:],
		"Color1":     c1[:],
		"Color2":     c2[:],
	}})
}
