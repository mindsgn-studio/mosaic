// Package unstable is the Unstable Orb for MyGo native UI: a soft, drifting
// sphere of violet, cyan and indigo light, drawn by a GPU shader.
//
// It is a port of reacticx's UnstableOrb (React Native, Skia) to MyGo, with
// the same props: ColorShift, Intensity, Background and the three colours
// (reacticx's colors array), plus Width, Height, Speed and Paused.
//
//	p := unstable.DefaultProps()
//	p.Width = 320
//	p.Height = 200
//	p.Intensity = 0.6
//	unstable.Orb(p)
//
// For props that change while the app runs, give OrbFunc a function that
// reads your signals; it runs for every frame the orb draws.
package unstable

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/unstable/unstableconf"
)

// Props are the orb's props; see unstableconf.Props for their ranges.
type Props = unstableconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return unstableconf.Defaults() }

// Orb builds an orb of fixed props in the view being built.
func Orb(props Props) {
	OrbFunc(func() Props { return props })
}

// OrbFunc builds an orb whose props come from a function, which runs for
// every frame the orb draws: read signals with Peek in it, and the orb follows
// them. Width and Height are read once, as the orb is built, because they set
// the layout; every other prop is live.
func OrbFunc(props func() Props) {
	first := unstableconf.Normalize(props())
	var clock kit.Clock

	ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height))).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := unstableconf.Normalize(props())
		bg, c1, c2, c3 := unstableconf.Colors(pr)
		phase := clock.Advance(p.Now(), pr.Speed, pr.Paused)

		// On a renderer that draws on the CPU the simplex noise would take
		// seconds a frame: draw one still, cheap sphere and ask for no more.
		if !p.Accelerated() {
			fallbackShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
				"BgColor":   bg[:],
				"OrbColor1": c1[:],
				"OrbColor2": c2[:],
				"OrbColor3": c3[:],
			}})
			return
		}

		orbShader.Draw(p, r, shader.Options{Uniforms: map[string]any{
			"Time":       phase,
			"ColorShift": pr.ColorShift,
			"Distortion": pr.Intensity,
			"BgColor":    bg[:],
			"OrbColor1":  c1[:],
			"OrbColor2":  c2[:],
			"OrbColor3":  c3[:],
		}})

		// Paused freezes the phase (the clock stands still) but keeps asking
		// for frames, so resuming, or changing a prop, shows at once. MyGo's
		// docs show no cheaper way to wake a paused Draw than this call.
		p.AnimationFrame()
	})
}
