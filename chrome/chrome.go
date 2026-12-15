// Package chrome is a Chrome Backdrop for MyGo native UI: liquid metallic
// reflections drifting over a dark base, in four variants, drawn by a GPU
// shader behind any content.
//
// It is a port of reacticx's ChromeBackdrop (React Native, Skia) to MyGo, with
// the same props: Width, Height, BorderRadius, Variant, AccentColor, BaseColor,
// BaseOpacity, Intensity, Grain, Speed and Paused. reacticx's `asChild` is not
// a prop here: pass children to draw them, leave them out for the backdrop
// alone.
//
//	bg := chrome.DefaultProps()
//	bg.Width = 360
//	bg.Variant = chrome.VariantPool
//	chrome.ChromeBackdrop(bg, func() {
//		ui.Text("Chrome")
//	})
//
// For props that change while the app runs, give ChromeBackdropFunc a function
// that reads your signals; it runs for every frame the backdrop draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package chrome

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/chrome/chromeconf"
	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the backdrop's props; see chromeconf.Props for their ranges.
type Props = chromeconf.Props

// The variants of Props.Variant.
const (
	VariantSolid  = chromeconf.VariantSolid
	VariantStudio = chromeconf.VariantStudio
	VariantPool   = chromeconf.VariantPool
	VariantGrid   = chromeconf.VariantGrid
)

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return chromeconf.Defaults() }

// ChromeBackdrop builds a backdrop of fixed props in the view being built,
// with the children functions drawn centred over it (none is fine).
func ChromeBackdrop(props Props, children ...func()) {
	ChromeBackdropFunc(func() Props { return props }, children...)
}

// ChromeBackdropFunc builds a backdrop whose props come from a function, which
// runs for every frame it draws: read signals with Peek in it, and the backdrop
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func ChromeBackdropFunc(props func() Props, children ...func()) {
	first := chromeconf.Normalize(props())
	radius := float32(first.BorderRadius)
	var clock kit.Clock

	ui.Box().Style(
		s.Width(s.Px(first.Width)),
		s.Height(s.Px(first.Height)),
		s.Radius(radius),
		s.Overflow(s.Clip),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pr := chromeconf.Normalize(props())

		// On a renderer that draws on the CPU the noise shader would be slow:
		// draw a still, cheap gradient and ask for no more frames.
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
			s.Radius(radius), s.Overflow(s.Clip),
		).Children(func() {
			for _, child := range children {
				if child != nil {
					child()
				}
			}
		})
	})
}

// aspect is the width over the height, which the shader's radial maths needs.
func aspect(pr Props) float64 {
	return float64(pr.Width) / math.Max(1, float64(pr.Height))
}

// paintFull draws the animated backdrop. phase is the shader's time in seconds.
func paintFull(p *ui.Painter, r ui.Rect, pr Props, phase float64) {
	accent, base := chromeconf.Colors(pr)
	chromeShader.Draw(p, r, shader.Options{
		Radius: float32(pr.BorderRadius),
		Uniforms: map[string]any{
			"Time":        phase,
			"Aspect":      aspect(pr),
			"Variant":     pr.Variant,
			"Intensity":   pr.Intensity,
			"Grain":       pr.Grain,
			"BaseOpacity": pr.BaseOpacity,
			"Accent":      accent[:],
			"Base":        base[:],
		},
	})
}

// paintCheap draws the still fallback: the studio spotlight, no time, no
// grain. It is drawn once and does not animate.
func paintCheap(p *ui.Painter, r ui.Rect, pr Props) {
	accent, base := chromeconf.Colors(pr)
	fallbackShader.Draw(p, r, shader.Options{
		Radius: float32(pr.BorderRadius),
		Uniforms: map[string]any{
			"Aspect":      aspect(pr),
			"Intensity":   pr.Intensity,
			"BaseOpacity": pr.BaseOpacity,
			"Accent":      accent[:],
			"Base":        base[:],
		},
	})
}
