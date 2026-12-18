// Package wavescrawler is Wave Scrawler for MyGo native UI: changing the
// index sweeps from one image to the next along a curling wave displacement
// with colour separation.
//
// It is a port of reacticx's WaveScrawler (React Native, Skia) to MyGo.
// reacticx loads its images from URIs; here they come in Options.Images (nil
// or fewer than two uses the built-in sunset, emerald and night scenes).
//
//	w := wavescrawler.DefaultProps()
//	w.Width, w.Height = 320, 420
//	w.Index = 1
//	wavescrawler.WaveScrawler(w)
//
// For props that change while the app runs, give WaveScrawlerFunc a function
// that reads your signals; it runs for every frame the component draws.
//
// Matched to the published source and the look of the reacticx component; the
// shader is a reimplementation, not a line-by-line port.
package wavescrawler

import (
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/wavescrawler/wavescrawlerconf"
)

// Props are the component's props; see wavescrawlerconf.Props for their
// ranges.
type Props = wavescrawlerconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return wavescrawlerconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// Images are the pictures the wave moves between. Fewer than two uses the
	// built-in three scenes.
	Images []*ui.Bitmap
}

// WaveScrawler builds the component of fixed props in the view being built.
func WaveScrawler(props Props, opts ...Options) {
	WaveScrawlerFunc(func() Props { return props }, opts...)
}

// WaveScrawlerFunc builds the component with props from a function, which
// runs for every frame it draws: read signals with Peek in it, and the
// component follows them. Width and Height are read once, as it is built,
// because they set the layout; every other prop is live.
func WaveScrawlerFunc(props func() Props, opts ...Options) {
	first := wavescrawlerconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	images := opt.Images
	if len(images) < 2 {
		pw, ph := int(first.Width*2)+1, int(first.Height*2)+1
		images = make([]*ui.Bitmap, 0, 3)
		for _, img := range wavescrawlerconf.DefaultImages(pw, ph) {
			images = append(images, ui.NewBitmap(img))
		}
	}

	st := &state{}
	el := ui.Box().Style(s.Width(s.Px(first.Width)), s.Height(s.Px(first.Height)))

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := wavescrawlerconf.Normalize(props())

		// On a renderer that draws on the CPU the texture shader would be slow:
		// draw the selected image still and ask for no more frames.
		if !p.Accelerated() {
			p.Image(images[wavescrawlerconf.ImageIndex(pr.Index, len(images))], r, ui.Cover)
			return
		}

		now := p.Now()
		st.tick(now, pr, len(images))

		if st.active {
			waveShader.Draw(p, r, shader.Options{
				Images: [4]*ui.Bitmap{images[st.shown], images[st.target]},
				Uniforms: map[string]any{
					"Progress":        wavescrawlerconf.Ease(st.progress),
					"Amplitude":       pr.Amplitude,
					"Waves":           pr.Waves,
					"ColorSeparation": pr.ColorSeparation,
				},
			})
		} else {
			p.Image(images[st.shown], r, ui.Cover)
		}

		// Keep asking for frames so an index change, a pause or a prop change
		// shows at once, as the other animated components do.
		p.AnimationFrame()
	})
}

// state is one transition's progress. The view makes it once; Draw advances it.
type state struct {
	started  bool
	last     time.Time
	shown    int     // the stable image index
	target   int     // the image the running transition moves to
	active   bool    // a transition is running
	progress float64 // 0 to 1, linear before Ease
}

// tick advances the transition clock to now.
func (s *state) tick(now time.Time, pr Props, n int) {
	idx := wavescrawlerconf.ImageIndex(pr.Index, n)
	if !s.started {
		s.started = true
		s.last = now
		s.shown = idx
		s.target = idx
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
	if !s.active && idx != s.shown {
		s.target = idx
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
