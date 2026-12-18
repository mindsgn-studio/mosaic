// Package statusduo is Circular Status Bar iPhone Duo for MyGo native UI:
// four cellular bars collapse and fly into a ring around Wi-Fi, while the
// battery squeezes into an orbiting arc.
//
// It is a port of reacticx's CircularStatusBarIphoneDuo
// (https://www.reacticx.com/components/circular-status-bar-iphone-duo). The
// pose maths is ported from its helper.ts and drawn with MyGo paths and
// fills.
//
//	s := statusduo.DefaultProps()
//	s.Size = 320
//	statusduo.StatusDuo(s)
//
// For props that change while the app runs, give StatusDuoFunc a function
// that reads your signals.
package statusduo

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/statusduo/statusduoconf"
)

// Props are the component's props; see statusduoconf.Props for their ranges.
type Props = statusduoconf.Props

// DefaultProps returns the default look. Start from it, as the zero Props is
// not the default.
func DefaultProps() Props { return statusduoconf.Defaults() }

// Options are the component's non-visual settings.
type Options struct {
	// OnAnimationEnd runs once when a non-looping timeline reaches its end.
	OnAnimationEnd func()
}

// StatusDuo builds the component of fixed props in the view being built.
func StatusDuo(props Props, opts ...Options) {
	StatusDuoFunc(func() Props { return props }, opts...)
}

// StatusDuoFunc builds the component with props from a function, which runs
// for every frame it draws: read signals with Peek in it, and the component
// follows them. Size is read once, as it is built, because it sets the layout.
func StatusDuoFunc(props func() Props, opts ...Options) {
	first := statusduoconf.Normalize(props())
	var opt Options
	if len(opts) > 0 {
		opt = opts[0]
	}
	st := &state{}
	el := ui.Box().
		Style(s.Width(s.Px(first.Size)), s.Height(s.Px(float32(statusduoconf.HeightFor(float64(first.Size)))))).
		Role(ui.RoleImage).
		Label(first.AccessibilityLabel)

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		pr := statusduoconf.Normalize(props())
		st.frame(p.Now(), pr, opt)
		st.draw(p, r, pr)
		p.AnimationFrame()
	})
}

type state struct {
	clk   kit.Clock
	clock float64
	ended bool
}

func (st *state) frame(now time.Time, pr Props, opt Options) {
	st.clock = st.clk.Advance(now, pr.Speed, pr.Paused)
	if pr.Loop || !pr.AutoPlay {
		st.ended = false
	} else if !st.ended && st.clock >= statusduoconf.TimelineLength {
		st.ended = true
		if opt.OnAnimationEnd != nil {
			opt.OnAnimationEnd()
		}
	}
}

// draw paints the glyphs for timeline progress.
func (st *state) draw(p *ui.Painter, r ui.Rect, pr Props) {
	progress := statusduoconf.Progress(st.clock, pr)
	time := progress * statusduoconf.TimelineLength
	col := color(pr.Color)
	scale := float32(float64(pr.Size) / statusduoconf.ViewBoxW)
	trans := ui.Translation(
		r.X-float32(statusduoconf.ViewBoxX)*scale,
		r.Y-float32(statusduoconf.ViewBoxY)*scale,
	).Then(ui.Scaling(scale, scale))

	p.Transform(trans, func() {
		// Cellular bars.
		for i := 0; i < statusduoconf.SignalCount; i++ {
			pose := statusduoconf.SignalPoseAt(i, time)
			w := float32(statusduoconf.SignalWidth)
			h := float32(pose.Height)
			radius := float32(math.Min(statusduoconf.SignalWidth, pose.Height) / 2)
			rect := ui.Rect{
				X: float32(pose.CX - statusduoconf.SignalWidth/2),
				Y: float32(pose.CY - pose.Height/2),
				W: w, H: h,
			}
			p.Fill(rect, col, radius)
		}

		// Wi-Fi glyph.
		wifi := statusduoconf.WifiPoseAt(time)
		p.Transform(
			ui.Translation(float32(wifi.CX), float32(wifi.CY)).
				Then(ui.Scaling(float32(wifi.Scale), float32(wifi.Scale))).
				Then(ui.Translation(-70, -55)),
			func() {
				outer := &ui.Path{}
				outer.MoveTo(15, 38)
				outer.QuadTo(70, -6, 125, 38)
				p.StrokePath(outer, float32(statusduoconf.WifiArcWidth), col)
				inner := &ui.Path{}
				inner.MoveTo(38, 62)
				inner.QuadTo(70, 37, 102, 62)
				p.StrokePath(inner, float32(statusduoconf.WifiArcWidth), col)
				wedge := &ui.Path{}
				wedge.MoveTo(55, 80)
				wedge.QuadTo(70, 70, 85, 80)
				wedge.QuadTo(90, 83, 86, 88)
				wedge.LineTo(76, 99)
				wedge.QuadTo(70, 106, 64, 99)
				wedge.LineTo(54, 88)
				wedge.QuadTo(50, 83, 55, 80)
				wedge.Close()
				p.FillPath(wedge, col)
			})

		if time < statusduoconf.SwapAt {
			// Battery body and cap.
			body := statusduoconf.BatteryPoseAt(time)
			radius := float32(math.Min(statusduoconf.BatteryRadius, body.Width/2))
			rect := ui.Rect{
				X: float32(body.CX - body.Width/2),
				Y: float32(body.CY - body.Height/2),
				W: float32(body.Width), H: float32(body.Height),
			}
			p.Fill(rect, col, radius)
			if body.CapScale > 0.001 {
				cw := float32(statusduoconf.BatteryCapW * body.CapScale)
				ch := float32(statusduoconf.BatteryCapH * body.CapScale)
				capRect := ui.Rect{
					X: float32(body.CapX),
					Y: float32(body.CY) - ch/2,
					W: cw, H: ch,
				}
				p.Fill(capRect, col, cw/2)
			}
		} else {
			// Orbiting arc.
			pose := statusduoconf.ArcPoseAt(time)
			curves := statusduoconf.TraceArc(pose)
			if len(curves) > 0 {
				path := &ui.Path{}
				path.MoveTo(float32(curves[0].X0), float32(curves[0].Y0))
				for _, c := range curves {
					path.CubeTo(
						float32(c.C1X), float32(c.C1Y),
						float32(c.C2X), float32(c.C2Y),
						float32(c.X1), float32(c.Y1),
					)
				}
				p.StrokePath(path, float32(statusduoconf.LineWidth), col)
			}
		}
	})
}

func color(hex string) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		c = kit.RGB{1, 1, 1}
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		1,
	)
}
