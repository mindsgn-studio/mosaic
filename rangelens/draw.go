package rangelens

import (
	"math"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/internal/kit"
	"github.com/mindsgn-studio/mosaic/rangelens/rangelensconf"
)

// The lens's sizes, in DIPs.
const (
	lensHeight  = 52
	handleWidth = 14
	lensGap     = 4
	axisRow     = 22
	chartGap    = 16
	valueAxis   = 46
)

// contentHeight is the element's height for props: the readout, the detail
// chart, and the strip with its marks.
func contentHeight(pr Props) float64 {
	readout := 18 + pr.NumeralSize*1.25 + 18
	detail := pr.ChartHeight + 26
	return readout + chartGap + detail + chartGap + lensHeight + axisRow
}

// metrics is where each part sits in the element.
type metrics struct {
	r         ui.Rect
	readout   ui.Rect
	detail    ui.Rect
	strip     ui.Rect
	axis      ui.Rect
	valueAxis float32
}

func newMetrics(r ui.Rect, pr Props) metrics {
	numeral := float32(pr.NumeralSize)
	readoutH := 18 + numeral*1.25 + 18
	detailH := float32(pr.ChartHeight) + 26
	y := r.Y
	readout := ui.Rect{X: r.X, Y: y, W: r.W, H: readoutH}
	y += readoutH + chartGap
	detail := ui.Rect{X: r.X, Y: y, W: r.W, H: detailH}
	y += detailH + chartGap
	strip := ui.Rect{X: r.X, Y: y, W: r.W, H: lensHeight}
	axis := ui.Rect{X: r.X, Y: y + lensHeight, W: r.W, H: axisRow}
	return metrics{r: r, readout: readout, detail: detail, strip: strip, axis: axis, valueAxis: valueAxis}
}

// geometry lays the strip along time: one slot per sample, an inset at either
// end for the handles.
type geometry struct {
	strip ui.Rect
	count int
	inset float64
	slot  float64
}

func newGeometry(strip ui.Rect, count int) geometry {
	inset := float64(handleWidth + lensGap)
	slot := 0.0
	if count > 0 {
		slot = math.Max(float64(strip.W)-inset*2, 1) / float64(count)
	}
	return geometry{strip: strip, count: count, inset: inset, slot: slot}
}

// x is a sample position along the strip, local to it.
func (g geometry) x(at float64) float64 { return g.inset + at*g.slot }

// slotAt is the sample position at a local x.
func (g geometry) slotAt(x float64) float64 {
	if g.slot <= 0 {
		return 0
	}
	return (x - g.inset) / g.slot
}

// lens is the slab's extent, local to the strip, at least 20 wide and kept on
// the track.
func (g geometry) lens(sp Span) (lo, hi float64) {
	lo, hi = g.x(sp.Start), g.x(sp.End)
	width := math.Max(hi-lo, 20)
	lo = math.Min(math.Max((lo+hi)/2-width/2, g.inset), float64(g.strip.W)-g.inset-width)
	hi = lo + width
	return lo, hi
}

// partAt is which part of the lens a finger at local x takes.
func (g geometry) partAt(x float64, sp Span) part {
	lo, hi := g.lens(sp)
	reach := math.Min(22, (hi-lo)/3)
	outer := float64(handleWidth + lensGap + 12)
	switch {
	case x >= lo-outer && x <= lo+reach:
		return partLower
	case x <= hi+outer && x >= hi-reach:
		return partUpper
	case x > lo+reach && x < hi-reach:
		return partBody
	}
	return partNone
}

// colors are what one frame paints with.
type colors struct {
	accent, accentInk, text, secondary, tertiary, dim, grid, track, surface s.Color
}

func (l *lens) palette(p *ui.Painter, pr Props) colors {
	theme := p.Theme()
	text := theme.Text
	if pr.TextColor != "" {
		text = colorOr(pr.TextColor, text)
	}
	secondary := theme.TextMuted
	if pr.SecondaryColor != "" {
		secondary = colorOr(pr.SecondaryColor, secondary)
	}
	tertiary := theme.TextMuted
	if pr.TertiaryColor != "" {
		tertiary = colorOr(pr.TertiaryColor, tertiary)
	}
	grid := theme.Border
	if pr.GridColor != "" {
		grid = colorOr(pr.GridColor, grid)
	}
	track := theme.Background
	if pr.TrackColor != "" {
		track = colorOr(pr.TrackColor, track)
	}
	dim := colorOr(pr.DimColor, s.Color{})
	if pr.DimColor == "" {
		dim = rgba(kit.Mix(rgb(theme.Resolve(theme.Background)), rgb(theme.Resolve(theme.Text)), 0.28), 1)
	}
	surface := theme.Resolve(theme.Surface)
	surface.A = 235
	return colors{
		accent:    colorOr(pr.Accent, s.RGBA(255, 0, 0, 1)),
		accentInk: colorOr(pr.AccentInk, s.RGBA(20, 20, 20, 1)),
		text:      text,
		secondary: secondary,
		tertiary:  tertiary,
		dim:       dim,
		grid:      grid,
		track:     track,
		surface:   surface,
	}
}

// draw paints the readout, the detail chart and the strip.
func (l *lens) draw(p *ui.Painter, pr Props) {
	c := l.palette(p, pr)
	if l.model.count() == 0 {
		l.drawReadout(p, pr, c, false, 0, 0)
		l.drawEmptyStrip(p, c)
		return
	}
	lo, hi, ok := l.model.windowOf(l.span, l.minimum)
	l.drawReadout(p, pr, c, ok, lo, hi)
	l.drawDetail(p, pr, c, lo, hi)
	l.drawStrip(p, pr, c, lo, hi)
}

// drawReadout paints the summary, the numeral, its unit and the dates.
func (l *lens) drawReadout(p *ui.Painter, pr Props, c colors, ok bool, lo, hi int) {
	r := l.metrics.readout
	x, y := r.X, r.Y
	capL := p.ShapeText(l.msg.caption(l.summary), attr(13, s.Semibold), r.W)
	p.Text(capL, x, y, c.secondary)
	y += capL.Height + 3

	if !ok || l.model.count() == 0 {
		empty := p.ShapeText(l.msg.Empty, attr(float32(pr.NumeralSize)*0.5, s.Semibold), r.W)
		p.Text(empty, x, y, c.secondary)
		return
	}

	value := l.model.valueOf(l.summary, lo, hi)
	numL := p.ShapeText(l.label(value), attr(float32(pr.NumeralSize), s.Semibold), r.W)
	p.Text(numL, x, y, c.text)
	if l.unit != "" {
		unitL := p.ShapeText(l.unit, attr(15, s.Semibold), r.W)
		ux, uy := x+numL.Width+6, y+numL.Height-unitL.Height
		if ux+unitL.Width > r.X+r.W {
			ux, uy = x, y+numL.Height+2
		}
		p.Text(unitL, ux, uy, c.secondary)
	}
	y += numL.Height + 3

	first, last := l.model.datesOf(lo, hi)
	dates := p.ShapeText(rangelensconf.DateRange(first, last, l.model.latestYear), attr(13, s.Semibold), r.W)
	p.Text(dates, x, y, c.secondary)
}

// drawDetail paints the window's bars, its gridlines and the average rule.
func (l *lens) drawDetail(p *ui.Painter, pr Props, c colors, lo, hi int) {
	d := l.metrics.detail
	plot := ui.Rect{X: d.X, Y: d.Y + 13, W: d.W - valueAxis, H: float32(pr.ChartHeight)}
	scale := rangelensconf.NewScale(l.model.peakOf(lo, hi))

	for v := scale.Step; v <= scale.Top && scale.Step > 0; v += scale.Step {
		y := plot.Y + plot.H - float32(v/scale.Top)*plot.H
		p.Line(plot.X, y, plot.X+plot.W, y, 1, c.grid)
		lab := p.ShapeText(rangelensconf.FormatValue(v), attr(10, s.Semibold), 60)
		p.Text(lab, plot.X+plot.W+6, y-lab.Height/2, c.tertiary)
	}
	p.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 1, c.grid)

	count := hi - lo + 1
	slot := plot.W / float32(count)
	barW := max(slot-1, 1)
	for i := 0; i < count; i++ {
		v := l.model.values[lo+i]
		bh := float32(v/scale.Top) * plot.H
		if v > 0 && bh < 1 {
			bh = 1
		}
		p.Fill(ui.Rect{X: plot.X + float32(i)*slot, Y: plot.Y + plot.H - bh, W: barW, H: bh}, c.text, min(barW/2, 3))
	}

	if pr.ShowsAverage && l.span.Width() > 0 {
		mean := l.model.meanOf(l.span)
		if mean > 0 {
			y := plot.Y + plot.H - float32(mean/scale.Top)*plot.H
			dashed(p, plot.X, y, plot.X+plot.W, y, 4, 3, 1.5, c.accent)
			chip := p.ShapeText(l.msg.AverageMark, attr(10, s.Semibold), 60)
			ch := chip.Height + 4
			cw := chip.Width + 8
			p.Fill(ui.Rect{X: plot.X + plot.W + 2, Y: y - ch/2, W: cw, H: ch}, c.accent, ch/2)
			p.Text(chip, plot.X+plot.W+6, y-chip.Height/2, c.accentInk)
		}
	}
}

// drawStrip paints every sample, the lens over the window, and the marks.
func (l *lens) drawStrip(p *ui.Painter, pr Props, c colors, lo, hi int) {
	st := l.metrics.strip
	ax := l.metrics.axis

	p.Fill(ui.Rect{X: st.X, Y: st.Y, W: st.W, H: st.H}, c.track, 8)

	maxV := math.Max(l.model.maximum, 1e-9)
	barW := float32(math.Max(l.geom.slot*0.55, 1))
	for i, v := range l.model.values {
		bh := float32(v/maxV) * (st.H - 14)
		if v > 0 && bh < 1 {
			bh = 1
		}
		x := st.X + float32(l.geom.inset+float64(i)*l.geom.slot) + (float32(l.geom.slot)-barW)/2
		col := c.dim
		if i >= lo && i <= hi {
			col = c.text
		}
		p.Fill(ui.Rect{X: x, Y: st.Y + st.H - 8 - bh, W: barW, H: bh}, col, barW/2)
	}
	p.Line(st.X, st.Y+st.H-8, st.X+st.W, st.Y+st.H-8, 1, c.grid)

	// The lens: a slab with a handle joined to each end.
	loX, hiX := l.geom.lens(l.span)
	swell := float32(0)
	if l.dragging && l.grab == partBody {
		swell = 2
	}
	slab := ui.Rect{
		X: st.X + float32(loX), Y: st.Y - 2 - swell,
		W: float32(hiX - loX), H: st.H + 4 + swell*2,
	}
	p.Shadow(slab, 12, 0, 2, 10, 0, s.RGBA(0, 0, 0, 28))
	p.Fill(slab, c.surface, 12)
	p.Border(slab, c.grid, 1.5, 12)
	for i, hp := range []part{partLower, partUpper} {
		hx := slab.X
		if i == 1 {
			hx = slab.X + slab.W - handleWidth
		}
		held := l.handles == hp
		fill := fade(c.secondary, 0.15)
		grip := c.secondary
		if held {
			fill, grip = c.accent, c.accentInk
		}
		p.Fill(ui.Rect{X: hx, Y: slab.Y, W: handleWidth, H: slab.H}, fill, handleWidth/2)
		p.Fill(ui.Rect{X: hx + handleWidth/2 - 1.5, Y: slab.Y + slab.H/2 - 8, W: 3, H: 16}, grip, 1.5)
	}

	// Marks under the strip, thinned so they never crowd.
	lastRight := float32(-1e9)
	for _, mk := range l.model.marks {
		x := st.X + float32(l.geom.x(float64(mk.index)))
		lay := p.ShapeText(mk.text, attr(10, s.Semibold), 80)
		if x < lastRight+10 && !mk.isYear {
			continue
		}
		if x+lay.Width > st.X+st.W {
			continue
		}
		p.Text(lay, x, ax.Y+4, c.tertiary)
		lastRight = x + lay.Width
	}
}

// drawEmptyStrip paints a bare track and baseline for an empty series.
func (l *lens) drawEmptyStrip(p *ui.Painter, c colors) {
	st := l.metrics.strip
	p.Fill(ui.Rect{X: st.X, Y: st.Y + st.H/2, W: st.W, H: 2}, c.track, 1)
}

// attr is text of size and weight.
func attr(size float32, weight s.Weight) s.Attr {
	return s.Of(s.FontSize(size), s.FontWeight(weight))
}

// colorOr parses hex, or returns fallback.
func colorOr(hex string, fallback s.Color) s.Color {
	c, err := kit.ParseHex(hex)
	if err != nil {
		return fallback
	}
	return rgba(c, 1)
}

// rgba is a style colour of an RGB and an alpha.
func rgba(c kit.RGB, a float64) s.Color {
	return s.RGBA(
		uint8(math.Round(float64(c[0])*255)),
		uint8(math.Round(float64(c[1])*255)),
		uint8(math.Round(float64(c[2])*255)),
		float32(math.Min(math.Max(a, 0), 1)),
	)
}

// fade scales c's alpha.
func fade(c s.Color, a float32) s.Color {
	c.A = uint8(float32(c.A) * min(max(a, 0), 1))
	return c
}

// rgb reads a resolved colour's channels.
func rgb(c s.Color) kit.RGB {
	return kit.RGB{float32(c.R) / 255, float32(c.G) / 255, float32(c.B) / 255}
}

// dashed paints a dashed line.
func dashed(p *ui.Painter, x0, y0, x1, y1, dash, gap, width float32, c s.Color) {
	length := float32(math.Hypot(float64(x1-x0), float64(y1-y0)))
	if length == 0 {
		return
	}
	ux, uy := (x1-x0)/length, (y1-y0)/length
	for d := float32(0); d < length; d += dash + gap {
		e := min(d+dash, length)
		p.Line(x0+ux*d, y0+uy*d, x0+ux*e, y0+uy*e, width, c)
	}
}
