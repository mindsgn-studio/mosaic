// Package skiaripple is Skia Ripple for MyGo native UI: a tap sends a damped
// ripple through an image, warping it and brightening the crests.
//
// It is a port of reacticx's SkiaRippleEffect (React Native, Skia) to MyGo.
// reacticx snapshots its children and applies the ripple to the snapshot; here
// the image comes in Options.Image (nil uses the built-in violet-to-coral
// card).
//
//	r := skiaripple.DefaultProps()
//	r.Width, r.Height = 320, 320
//	skiaripple.SkiaRipple(r)
//
// For props that change while the app runs, give SkiaRippleFunc a function
// that reads your signals; it runs for every frame the component draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package skiaripple

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/skiaripple/skiarippleconf"
)

// Props are the component's props; see skiarippleconf.Props for their ranges.
type Props = skiarippleconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return skiarippleconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// Image is the content the ripple warps. Nil uses the built-in card.
	Image *ui.Bitmap
}

// SkiaRipple builds the component of fixed props in the view being built.
func SkiaRipple(props Props, opts ...Options) {
	SkiaRippleFunc(func() Props { return props }, opts...)
}

// SkiaRippleFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func SkiaRippleFunc(props func() Props, opts ...Options) {
	first := skiarippleconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	img := opt.Image
	if img == nil {
		img = ui.NewBitmap(skiarippleconf.DefaultImage(int(first.Width*2)+1, int(first.Height*2)+1))
	}

	st := &state{originX: float64(first.Width) / 2, originY: float64(first.Height) / 2}
	el := ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height)))

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := skiarippleconf.Normalize(props())
		st.rect = r

		// On a renderer that draws on the CPU the texture shader would be slow:
		// draw the image still and ask for no more frames.
		if !p.Accelerated() {
			p.Image(img, r, ui.Cover)
			return
		}

		st.tick(p.Now(), pr)
		t := 0.0
		if st.active {
			t = st.age
		}
		rippleShader.Draw(p, r, shader.Options{
			Radius: float32(pr.BorderRadius),
			Images: [4]*ui.Bitmap{img},
			Uniforms: map[string]any{
				"Time":      t,
				"Origin":    []float32{float32(st.originX), float32(st.originY)},
				"Amplitude": pr.Amplitude,
				"Frequency": pr.Frequency,
				"Decay":     pr.Decay,
				"Speed":     pr.Speed,
			},
		})

		// Keep asking for frames so a tap, a pause or a prop change shows at
		// once, as the other animated components do.
		p.AnimationFrame()
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		if ev.Kind != ui.PointerPress {
			return
		}
		st.tap(ev.X, ev.Y)
		el.Repaint()
	})
}

// state is one card's ripple. The view makes it once; Draw advances it.
type state struct {
	started bool
	last    time.Time
	rect    ui.Rect
	active  bool
	age     float64 // animation phase in seconds, stopped while paused
	originX float64 // tap point in DIPs inside the card
	originY float64
}

// tap starts a new ripple at the pointer, in window DIPs.
func (s *state) tap(x, y float32) {
	s.originX = float64(x - s.rect.X)
	s.originY = float64(y - s.rect.Y)
	if s.originX < 0 {
		s.originX = 0
	}
	if s.originX > float64(s.rect.W) {
		s.originX = float64(s.rect.W)
	}
	if s.originY < 0 {
		s.originY = 0
	}
	if s.originY > float64(s.rect.H) {
		s.originY = float64(s.rect.H)
	}
	s.active = true
	s.age = 0
}

// tick advances the ripple clock to now, capping a stalled frame.
func (s *state) tick(now time.Time, pr Props) {
	if !s.started {
		s.started = true
		s.last = now
		return
	}
	dt := now.Sub(s.last).Seconds()
	s.last = now
	if dt < 0 {
		dt = 0
	}
	if dt > kit.MaxStep.Seconds() {
		dt = kit.MaxStep.Seconds()
	}
	if s.active && !pr.Paused {
		s.age += dt
		if s.age >= pr.Duration {
			s.active = false
			s.age = 0
		}
	}
}
