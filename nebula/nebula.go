// Package nebula is a Nebula Orb for MyGo native UI: a sphere of swirling,
// domain-warped nebula colour with depth, drawn by a GPU shader.
//
// It is a port of reacticx's NebulaOrb (React Native, Skia) to MyGo, with the
// same props: Size, Color, HighlightColor, Speed, Turbulence, Detail, Contrast,
// EdgeSoftness and Paused.
//
//	p := nebula.DefaultProps()
//	p.Size = 260
//	p.Color = "#1a73f2"
//	nebula.Orb(p)
//
// For props that change while the app runs, give OrbFunc a function that reads
// your signals; it runs for every frame the orb draws.
package nebula

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/nebula/orbconf"
)

// Props are the orb's props; see orbconf.Props for their ranges.
type Props = orbconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return orbconf.Defaults() }

// Orb builds an orb of fixed props in the view being built.
func Orb(props Props) {
	OrbFunc(func() Props { return props })
}

// OrbFunc builds an orb whose props come from a function, which runs for every
// frame the orb draws: read signals with Peek in it, and the orb follows them.
// Size is read once, as the orb is built, because it sets the layout; every
// other prop is live.
func OrbFunc(props func() Props) {
	size := orbconf.Normalize(props()).Size
	var clock orbconf.Clock

	ui.Box().Style(s.Width(s.Px(size)), s.Height(s.Px(size))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := orbconf.Normalize(props())
		base, highlight := orbconf.Colors(pr)
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		// On a renderer that draws on the CPU the noise shader would take
		// seconds a frame: draw the plain sphere, once, and ask for no more.
		if !p.Accelerated() {
			fallbackShader.Draw(p, r, shaderOptions(map[string]any{
				"Color":        base[:],
				"Highlight":    highlight[:],
				"EdgeSoftness": pr.EdgeSoftness,
			}))
			return
		}

		orbShader.Draw(p, r, shaderOptions(map[string]any{
			"Time":         phase,
			"Color":        base[:],
			"Highlight":    highlight[:],
			"Turbulence":   pr.Turbulence,
			"Detail":       pr.Detail,
			"Contrast":     pr.Contrast,
			"EdgeSoftness": pr.EdgeSoftness,
		}))

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once. MyGo's
		// docs show no cheaper way to wake a paused Draw than this call.
		p.AnimationFrame()
	})
}
