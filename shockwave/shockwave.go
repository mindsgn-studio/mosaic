// Package shockwave is a Shockwave image transition for MyGo native UI: when
// To changes, the From image warps into the To image through an expanding
// ring of lensing with colour separation, drawn by a GPU shader.
//
// It is a port of reacticx's Shockwave (React Native, Skia) to MyGo. reacticx
// snapshots two child views; here the two images come in Options.From and
// Options.To (nil uses the built-in sunset and night scenes).
//
//	s := shockwave.DefaultProps()
//	s.To = true
//	shockwave.Shockwave(s)
//
// For props that change while the app runs, give ShockwaveFunc a function and
// read signals with Peek; it runs for every frame the component draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package shockwave

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/shockwave/shockwaveconf"
)

// Props are the component's props; see shockwaveconf.Props for their ranges.
type Props = shockwaveconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return shockwaveconf.Defaults() }

// Options are the two images the transition runs between. A nil image uses
// the built-in scene of that size.
type Options struct {
	From *ui.Bitmap
	To   *ui.Bitmap
}

// Shockwave builds the transition of fixed props in the view being built.
func Shockwave(props Props, opts ...Options) {
	ShockwaveFunc(func() Props { return props }, opts...)
}

// ShockwaveFunc builds the transition with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the transition
// follows them. Width and Height are read once, as it is built, because they
// set the layout; every other prop is live.
func ShockwaveFunc(props func() Props, opts ...Options) {
	first := shockwaveconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	pw, ph := int(first.Width*2)+1, int(first.Height*2)+1
	from, to := opt.From, opt.To
	if from == nil {
		from = ui.NewBitmap(shockwaveconf.DefaultFrom(pw, ph))
	}
	if to == nil {
		to = ui.NewBitmap(shockwaveconf.DefaultTo(pw, ph))
	}

	st := &state{}
	el := ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height)))

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := shockwaveconf.Normalize(props())

		// On a renderer that draws on the CPU the texture shader would be slow:
		// draw the target image still and ask for no more frames.
		if !p.Accelerated() {
			img := from
			if pr.To {
				img = to
			}
			p.Image(img, r, ui.Cover)
			return
		}

		now := p.Now()
		st.tick(now, pr)

		if st.active {
			img0, img1 := from, to
			if st.shown {
				img0, img1 = to, from
			}
			ox, oy := shockwaveconf.Origin(pr)
			shockwaveShader.Draw(p, r, shader.Options{
				Images: [4]*ui.Bitmap{img0, img1},
				Uniforms: map[string]any{
					"Time":          st.progress,
					"Origin":        []float32{float32(ox), float32(oy)},
					"ShockStrength": pr.ShockStrength,
					"LensingSpread": pr.LensingSpread,
				},
			})
		} else {
			img := from
			if st.shown {
				img = to
			}
			p.Image(img, r, ui.Cover)
		}

		// Keep asking for frames so a change of To, a pause or a prop change
		// shows at once, as the other animated components do.
		p.AnimationFrame()
	})
}

// state is one transition's progress. The view makes it once; Draw advances it.
type state struct {
	started  bool
	last     time.Time
	shown    bool    // the stable image: false is From, true is To
	target   bool    // the image the running transition moves to
	active   bool    // a transition is running
	progress float64 // 0 to 1 while running
}

// tick advances the transition clock to now.
func (s *state) tick(now time.Time, pr Props) {
	if !s.started {
		s.started = true
		s.last = now
		s.shown = pr.To
		s.target = pr.To
		s.progress = 1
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
	if !s.active && pr.To != s.shown {
		s.target = pr.To
		s.active = true
		s.progress = 0
	}
	if s.active && !pr.Paused {
		s.progress += dt * 1000.0 / pr.Duration * pr.Speed
		if s.progress >= 1 {
			s.progress = 1
			s.shown = s.target
			s.active = false
		}
	}
}
