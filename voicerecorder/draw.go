package voicerecorder

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/voicerecorder/voicerecorderconf"
)

// draw paints the recorder: the capsule over the field while recording, the
// lock lane above the mic, the bin at the discard threshold, and the mic.
func (m *machine) draw(p *ui.Painter, r ui.Rect, pr Props) {
	side := float32(pr.Height)
	if side > r.H {
		side = r.H
	}
	if side < 1 {
		return
	}
	cy := r.Y + r.H/2

	accent := hexColor(pr.Accent, s.RGBA(255, 0, 0, 1))
	accentInk := hexColor(pr.AccentInk, s.RGBA(20, 20, 20, 1))
	label := p.Theme().Text
	if pr.LabelColor != "" {
		label = hexColor(pr.LabelColor, label)
	}
	secondary := p.Theme().TextMuted
	if pr.SecondaryColor != "" {
		secondary = hexColor(pr.SecondaryColor, secondary)
	}
	bars := p.Theme().Text
	if pr.BarsColor != "" {
		bars = hexColor(pr.BarsColor, bars)
	}
	surface := p.Theme().Resolve(p.Theme().Surface)
	surface.A = 238
	border := p.Theme().Border

	micCX := r.X + r.W - side/2 - float32(m.slide)
	recording := m.phase != Idle

	// The capsule, from the leading edge to a gap before the mic. On send or
	// discard it gathers back into the mic.
	out := float32(1)
	if !recording {
		out = float32(m.melt)
	}
	if out > 0.01 {
		right := micCX - side/2 - 4
		if m.phase == Locked {
			micCX = r.X + r.W - side/2
			right = micCX - side/2 - 4
		}
		left := r.X
		if right < left {
			right = left
		}
		w := (right - left) * out
		rect := ui.Rect{X: right - w, Y: r.Y, W: w, H: r.H}
		p.Fill(rect, surface, r.H/2)
		p.Border(rect, border, 1, r.H/2)
		if recording {
			p.Clip(rect, r.H/2, func() {
				m.drawCapsuleContent(p, rect, pr, accent, accentInk, label, secondary, bars)
			})
		}
	}

	// The lock lane above the mic, stretched by a finger sliding up.
	if m.phase == Holding {
		m.drawLane(p, micCX, r.Y, side, surface, border, accent, secondary)
	}

	// The bin at the leading edge: armed for a discard, or the delete button
	// of a locked take.
	if m.armed && m.phase == Holding || m.phase == Locked {
		bin := drawCircle(p, r.X+side/2, cy, side, surface, border)
		drawTrash(p, bin.X+bin.W/2, bin.Y+bin.H/2, side, label)
	}

	// The mic: at rest, swollen red while recording, or the send button.
	scale := float32(1)
	if m.pending && !m.reduce {
		scale = 0.94
	}
	micR := side / 2 * scale
	if !m.reduce {
		micR *= 1 + 0.1*float32(m.swell)
	}
	mic := ui.Rect{X: micCX - micR, Y: cy - micR, W: micR * 2, H: micR * 2}
	fill := surface
	glyph := label
	if recording {
		fill = accent
		glyph = accentInk
	}
	p.Fill(mic, fill, micR)
	p.Border(mic, border, 1, micR)
	switch {
	case m.phase == Locked:
		drawSend(p, micCX, cy, side, glyph)
	case recording:
		drawMic(p, micCX, cy, side, glyph)
	default:
		drawMic(p, micCX, cy, side, glyph)
	}

	// The hint that buds above the mic after a tap or a stop.
	if m.hint != "" && m.hintFor > 0 {
		attr := s.Of(s.FontSize(13), s.FontWeight(s.Medium))
		lay := p.ShapeText(m.hint, attr, 360)
		w := lay.Width + 24
		h := lay.Height + 16
		x := micCX - w
		if x < r.X {
			x = r.X
		}
		if x+w > r.X+r.W {
			x = r.X + r.W - w
		}
		box := ui.Rect{X: x, Y: r.Y - h - 8, W: w, H: h}
		p.Fill(box, surface, 10)
		p.Border(box, border, 1, 10)
		p.Text(lay, x+12, box.Y+8, label)
	}
}

// drawCapsuleContent paints the dot, the clock and the live bars inside the
// capsule, with the slide hint at its trailing end.
func (m *machine) drawCapsuleContent(p *ui.Painter, r ui.Rect, pr Props, accent, accentInk, label, secondary, bars s.Color) {
	cy := r.Y + r.H/2
	pad := r.H * 0.22
	x := r.X + pad

	dotR := r.H * 0.075
	breathe := float32(0.55 + 0.45*(math.Sin(m.breathe*2*math.Pi)+1)/2)
	p.Fill(ui.Rect{X: x, Y: cy - dotR, W: dotR * 2, H: dotR * 2}, fade(accent, breathe), dotR)
	x += dotR*2 + r.H*0.14

	text := voicerecorderconf.FormatTime(m.elapsed)
	countdown := pr.MaxDuration-m.elapsed <= 10
	if countdown {
		text = voicerecorderconf.FormatTime(math.Max(pr.MaxDuration-m.elapsed, 0))
	}
	attr := s.Of(s.FontSize(r.H*0.27), s.FontWeight(s.Semibold))
	lay := p.ShapeText(text, attr, 1000)
	if countdown {
		block := ui.Rect{X: x - 6, Y: cy - lay.Height/2 - 3, W: lay.Width + 12, H: lay.Height + 6}
		p.Fill(block, accent, 5)
		p.Text(lay, x, cy-lay.Height/2, accentInk)
	} else {
		p.Text(lay, x, cy-lay.Height/2, label)
	}
	x += lay.Width + r.H*0.16

	// The slide hint fades as the finger goes toward the leading edge.
	hintW := float32(0)
	if m.phase == Holding {
		reach := float32(m.cancelReach())
		alpha := 1 - clamp01(float32(m.slide)/reach)
		if alpha > 0.02 && r.W > r.H*6 {
			hl := p.ShapeText(m.msg.Slide, s.Of(s.FontSize(r.H*0.23), s.FontWeight(s.Medium)), 1000)
			hintW = hl.Width + r.H*0.1
			p.Text(hl, r.X+r.W-hintW, cy-hl.Height/2, fade(secondary, alpha))
		}
	}

	// Bars, newest at the right, toward the mic.
	avail := r.X + r.W - x - hintW - r.H*0.12
	n := voicerecorderconf.Bars(float64(avail), pr.BarWidth, pr.BarSpacing)
	bw := float32(pr.BarWidth)
	gap := float32(pr.BarSpacing)
	for i := 0; i < n; i++ {
		idx := len(m.peaks) - n + i
		var v float64
		if idx >= 0 && idx < len(m.peaks) {
			v = m.peaks[idx]
		}
		bh := float32(0.18+0.82*v) * r.H * 0.55
		col := bars
		if v == 0 {
			bh = 2
			col = fade(bars, 0.3)
		}
		bx := x + float32(i)*(bw+gap)
		p.Fill(ui.Rect{X: bx, Y: cy - bh/2, W: bw, H: bh}, col, bw/2)
	}
}

// drawLane paints the lock lane above the mic, filled from the bottom as the
// finger stretches it.
func (m *machine) drawLane(p *ui.Painter, micCX, top, side float32, surface, border, accent, secondary s.Color) {
	w := side * 0.8
	h := side * 1.4
	rect := ui.Rect{X: micCX - w/2, Y: top - h, W: w, H: h}
	p.Fill(rect, surface, w/2)
	p.Border(rect, border, 1, w/2)
	prog := clamp01(float32(m.stretch / lockReach))
	if prog > 0 {
		p.Clip(rect, w/2, func() {
			p.Fill(ui.Rect{X: rect.X, Y: rect.Y + rect.H*(1-prog), W: rect.W, H: rect.H * prog}, fade(accent, 0.35), w/2)
		})
	}
	drawLock(p, micCX, rect.Y+h*0.22, side*0.36, secondary)
	drawChevron(p, micCX, rect.Y+h*0.62, side*0.14, fade(secondary, 1-prog))
}

// hexColor parses a colour, or returns fallback.
func hexColor(hex string, fallback s.Color) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		return fallback
	}
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		1,
	)
}

// fade scales c's alpha.
func fade(c s.Color, a float32) s.Color {
	c.A = uint8(float32(c.A) * clamp01(a))
	return c
}

func clamp01(v float32) float32 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// drawCircle fills and outlines a circle and returns its box.
func drawCircle(p *ui.Painter, cx, cy, d float32, fill, border s.Color) ui.Rect {
	rect := ui.Rect{X: cx - d/2, Y: cy - d/2, W: d, H: d}
	p.Fill(rect, fill, d/2)
	p.Border(rect, border, 1, d/2)
	return rect
}

// drawMic paints a microphone: a capsule, a stand and its base.
func drawMic(p *ui.Painter, cx, cy, side float32, c s.Color) {
	w := side * 0.15
	h := side * 0.3
	stroke := maxF(side*0.04, 1.2)
	p.Fill(ui.Rect{X: cx - w/2, Y: cy - h/2 - side*0.04, W: w, H: h}, c, w/2)
	p.Line(cx, cy+h/2-side*0.04, cx, cy+h/2+side*0.06, stroke, c)
	p.Line(cx-side*0.09, cy+h/2+side*0.06, cx+side*0.09, cy+h/2+side*0.06, stroke, c)
}

// drawSend paints an arrow up.
func drawSend(p *ui.Painter, cx, cy, side float32, c s.Color) {
	stroke := maxF(side*0.05, 1.6)
	p.Line(cx, cy+side*0.16, cx, cy-side*0.16, stroke, c)
	p.Line(cx, cy-side*0.16, cx-side*0.12, cy-side*0.04, stroke, c)
	p.Line(cx, cy-side*0.16, cx+side*0.12, cy-side*0.04, stroke, c)
}

// drawTrash paints a trash can.
func drawTrash(p *ui.Painter, cx, cy, side float32, c s.Color) {
	w := side * 0.26
	h := side * 0.28
	stroke := maxF(side*0.03, 1.2)
	p.Line(cx-w/2, cy-h/2, cx+w/2, cy-h/2, stroke, c)
	p.Line(cx-w*0.18, cy-h/2, cx-w*0.18, cy-h/2-side*0.05, stroke, c)
	p.Line(cx-w*0.18, cy-h/2-side*0.05, cx+w*0.18, cy-h/2-side*0.05, stroke, c)
	p.Line(cx+w*0.18, cy-h/2-side*0.05, cx+w*0.18, cy-h/2, stroke, c)
	p.Border(ui.Rect{X: cx - w/2 + 1, Y: cy - h/2 + stroke, W: w - 2, H: h}, c, stroke, 3)
	p.Line(cx-2, cy-h/2+5, cx-2, cy+h/2-3, stroke*0.8, c)
	p.Line(cx+2, cy-h/2+5, cx+2, cy+h/2-3, stroke*0.8, c)
}

// drawLock paints a padlock.
func drawLock(p *ui.Painter, cx, cy, size float32, c s.Color) {
	w := size * 0.7
	h := size * 0.55
	stroke := maxF(size*0.08, 1.2)
	p.Border(ui.Rect{X: cx - w/2, Y: cy, W: w, H: h}, c, stroke, 2)
	p.Line(cx-w*0.25, cy, cx-w*0.25, cy-size*0.25, stroke, c)
	p.Line(cx-w*0.25, cy-size*0.25, cx+w*0.25, cy-size*0.25, stroke, c)
	p.Line(cx+w*0.25, cy-size*0.25, cx+w*0.25, cy, stroke, c)
}

// drawChevron paints a small chevron pointing up.
func drawChevron(p *ui.Painter, cx, cy, size float32, c s.Color) {
	p.Line(cx-size/2, cy+size/4, cx, cy-size/4, maxF(size*0.16, 1), c)
	p.Line(cx, cy-size/4, cx+size/2, cy+size/4, maxF(size*0.16, 1), c)
}

func maxF(a, b float32) float32 {
	if a > b {
		return a
	}
	return b
}
