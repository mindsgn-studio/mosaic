// Package rangelens is an overview and detail chart for long series in MyGo
// native UI: a readout of the window's summary, a detail chart of the window,
// and a strip of the whole series with a lens you drag and resize.
//
// It is an independent MyGo implementation inspired by SwiftPieces' Range Lens
// (SwiftUI, https://swiftpieces.com/docs/components/data/range-lens). It shares
// the interaction, not the source.
//
//	samples := []rangelens.Sample{{Date: day, Value: 8412}, ...}
//	rangelens.RangeLens(rangelens.DefaultProps(), rangelens.Options{
//		Samples: samples,
//		OnSelect: func(window rangelens.Range) { ... },
//	})
//
// The lens fills the width its parent gives it.
package rangelens

import (
	"math"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/mindsgn-studio/mosaic/rangelens/rangelensconf"
)

// Props are the lens's visual props; see rangelensconf.Props.
type Props = rangelensconf.Props

// DefaultProps returns the default look.
func DefaultProps() Props { return rangelensconf.Defaults() }

// Messages are the lens's copy. The zero Messages are the defaults.
type Messages struct {
	Average      string
	Total        string
	Maximum      string
	Minimum      string
	AverageMark  string
	Range        string
	Chart        string
	Empty        string
	Widen        string
	Narrow       string
	ShowAll      string
	ShowPrevious string
	Hint         string
}

// DefaultMessages returns the English copy.
func DefaultMessages() Messages {
	return Messages{
		Average:      "Average",
		Total:        "Total",
		Maximum:      "Highest",
		Minimum:      "Lowest",
		AverageMark:  "avg",
		Range:        "Range",
		Chart:        "Values in range",
		Empty:        "No data yet",
		Widen:        "Widen",
		Narrow:       "Narrow",
		ShowAll:      "Show all",
		ShowPrevious: "Back to previous range",
		Hint:         "Swipe up or down to move a step. Drag to move, drag an edge to resize.",
	}
}

// fill returns m with every empty line the default.
func (m Messages) fill() Messages {
	d := DefaultMessages()
	for _, f := range []struct {
		got  *string
		want string
	}{
		{&m.Average, d.Average}, {&m.Total, d.Total}, {&m.Maximum, d.Maximum}, {&m.Minimum, d.Minimum},
		{&m.AverageMark, d.AverageMark}, {&m.Range, d.Range}, {&m.Chart, d.Chart}, {&m.Empty, d.Empty},
		{&m.Widen, d.Widen}, {&m.Narrow, d.Narrow}, {&m.ShowAll, d.ShowAll},
		{&m.ShowPrevious, d.ShowPrevious}, {&m.Hint, d.Hint},
	} {
		if *f.got == "" {
			*f.got = f.want
		}
	}
	return m
}

// caption is the readout's title for a summary.
func (m Messages) caption(summary Summary) string {
	switch summary {
	case Total:
		return m.Total
	case Maximum:
		return m.Maximum
	case Minimum:
		return m.Minimum
	default:
		return m.Average
	}
}

// Options are the lens's data and the non-visual settings.
type Options struct {
	// Samples is the series. It is sorted once, when the lens is built.
	Samples []Sample
	// Selection reads the window from your state. Set it and OnSelect to keep
	// the window in a signal; leave it nil for the last 42 samples.
	Selection func() Range
	// OnSelect gets the window as the lens moves and once more when it lands.
	OnSelect func(Range)
	// Summary is the figure the readout shows. Average by default.
	Summary Summary
	// Unit is what the numbers count, shown after the numeral, such as
	// "steps a day".
	Unit string
	// Messages replaces any of the copy.
	Messages Messages
	// ValueLabel formats a value in the readout. Nil groups thousands and
	// keeps one decimal below 100.
	ValueLabel func(float64) string
}

// part is what a finger holds on the lens.
type part uint8

const (
	partNone part = iota
	partLower
	partBody
	partUpper
)

// event is a pointer event waiting for the next draw, which has the time.
type event struct {
	kind   ui.PointerEventKind
	at     ui.Point
	clicks int
}

// lens is one lens's state. The view makes it once; Draw advances it.
type lens struct {
	opts    Options
	msg     Messages
	model   *model
	minimum int
	summary Summary
	unit    string
	label   func(float64) string

	span     Span
	settling bool
	from, to Span
	settle   rangelensconf.Spring
	dragging bool
	grab     part
	grabX    float64
	origin   Span
	lastX    float64
	lastTime time.Time
	downAt   ui.Point
	downTime time.Time
	moved    float64
	handles  part
	previous Span
	hasPrev  bool
	written  Range
	hasWrote bool
	lastSeen Range
	events   []event
	last     time.Time
	reduce   bool
	metrics  metrics
	geom     geometry
}

// RangeLens builds a lens of fixed props in the view being built.
func RangeLens(props Props, opts Options) {
	RangeLensFunc(func() Props { return props }, opts)
}

// RangeLensFunc builds a lens whose props come from a function, which runs for
// every frame it draws. Its height is read once, as it is built.
func RangeLensFunc(props func() Props, opts Options) {
	pr := rangelensconf.Normalize(props())
	l := &lens{
		opts:    opts,
		msg:     opts.Messages.fill(),
		model:   newModel(opts.Samples),
		minimum: int(math.Round(pr.MinimumSpan)),
		summary: opts.Summary,
		unit:    opts.Unit,
		label:   opts.ValueLabel,
	}
	if l.label == nil {
		l.label = rangelensconf.FormatNumeral
	}
	n := l.model.count()
	if opts.Selection != nil {
		l.lastSeen = opts.Selection()
		if l.lastSeen.Valid() {
			l.span = l.model.spanFor(l.lastSeen, l.minimum)
			l.written, l.hasWrote = l.lastSeen, true
		}
	}
	if l.span.Width() == 0 && n > 0 {
		lo := max(n-42, 0)
		l.span = rangelensconf.SpanFor(lo, n-1, n, l.minimum)
	}

	el := ui.Box().
		Style(s.Width(s.Fill), s.Height(s.Px(float32(contentHeight(pr))))).
		Focusable().
		Role(ui.RoleGroup).
		Label("Range Lens")

	el.Draw(func(p *ui.Painter, r ui.Rect) {
		l.frame(p, r, rangelensconf.Normalize(props()))
	})

	el.OnPointer(func(ev ui.PointerEvent) {
		l.events = append(l.events, event{kind: ev.Kind, at: ui.Point{X: ev.X, Y: ev.Y}, clicks: ev.Clicks})
		el.Repaint()
	})

	el.OnKey(func(k ui.KeyEvent) bool {
		if k.Mods != 0 {
			return false
		}
		pr := rangelensconf.Normalize(props())
		switch k.Key {
		case ui.KeyLeft:
			l.moveBy(-l.model.step, pr)
		case ui.KeyRight:
			l.moveBy(l.model.step, pr)
		case ui.KeyUp:
			l.resizeBy(l.model.step, pr)
		case ui.KeyDown:
			l.resizeBy(-l.model.step, pr)
		case ui.KeySpace:
			l.toggleAll(pr)
		default:
			return false
		}
		el.Repaint()
		return true
	})
}

// frame draws one frame and advances the lens.
func (l *lens) frame(p *ui.Painter, r ui.Rect, pr Props) {
	now := p.Now()
	dt := 0.0
	if !l.last.IsZero() {
		dt = math.Min(math.Max(now.Sub(l.last).Seconds(), 0), 0.1)
	}
	l.last = now
	l.reduce = p.ReduceMotion()
	l.metrics = newMetrics(r, pr)
	l.geom = newGeometry(l.metrics.strip, l.model.count())
	if min := int(math.Round(pr.MinimumSpan)); min != l.minimum {
		l.minimum = min
		l.span = rangelensconf.ClampSpan(l.span, l.model.count(), l.minimum)
	}
	l.follow(pr)
	l.process(now, pr)
	l.settleFrame(dt)
	l.draw(p, pr)
	if l.dragging || l.settling {
		p.AnimationFrame()
	}
}

// follow glides the lens to a selection set from outside, once.
func (l *lens) follow(pr Props) {
	if l.opts.Selection == nil || l.dragging || l.model.count() == 0 {
		return
	}
	sel := l.opts.Selection()
	if !sel.Valid() || sameRange(sel, l.lastSeen) {
		return
	}
	l.lastSeen = sel
	if l.hasWrote && sameRange(sel, l.written) {
		return
	}
	l.glide(l.model.spanFor(sel, l.minimum), pr)
}

// process runs the queued pointer events.
func (l *lens) process(now time.Time, pr Props) {
	for _, ev := range l.events {
		switch ev.kind {
		case ui.PointerPress:
			l.press(now, ev, pr)
		case ui.PointerMove:
			l.move(now, ev)
		case ui.PointerRelease:
			l.release(pr)
		case ui.PointerCancel:
			l.cancel(pr)
		}
	}
	l.events = l.events[:0]
}

// press takes the lens by a part, or brings it to the finger.
func (l *lens) press(now time.Time, ev event, pr Props) {
	if l.model.count() == 0 {
		return
	}
	strip := l.metrics.strip
	if ev.at.Y < strip.Y || ev.at.Y > strip.Y+strip.H+axisRow {
		return
	}
	x := float64(ev.at.X - strip.X)
	l.settling = false
	if ev.clicks >= 2 {
		l.toggleAll(pr)
		return
	}

	held := l.geom.partAt(x, l.span)
	if held == partNone {
		width := l.span.Width()
		start := l.geom.slotAt(x) - width/2
		l.span = rangelensconf.ClampSpan(Span{Start: start, End: start + width}, l.model.count(), l.minimum)
		held = partBody
		l.write()
	}
	l.dragging = true
	l.grab = held
	l.grabX = x
	l.origin = l.span
	l.lastX = x
	l.lastTime = now
	l.downAt = ev.at
	l.downTime = now
	l.moved = 0
	if held == partLower || held == partUpper {
		l.handles = held
	}
}

// move drags the held part.
func (l *lens) move(now time.Time, ev event) {
	if !l.dragging {
		return
	}
	if d := distance(ev.at, l.downAt); d > l.moved {
		l.moved = d
	}
	x := float64(ev.at.X - l.metrics.strip.X)
	dx := (x - l.grabX) / math.Max(l.geom.slot, 0.0001)
	n := float64(l.model.count())
	minimum := math.Min(float64(l.minimum), n)
	next := l.span
	switch l.grab {
	case partBody:
		width := l.origin.Width()
		start := math.Min(math.Max(l.origin.Start+dx, 0), n-width)
		next = Span{Start: start, End: start + width}
	case partLower:
		start := math.Min(math.Max(l.origin.Start+dx, 0), l.origin.End-minimum)
		next = Span{Start: start, End: l.origin.End}
	case partUpper:
		end := math.Max(math.Min(l.origin.End+dx, n), l.origin.Start+minimum)
		next = Span{Start: l.origin.Start, End: end}
	}
	l.span = next
	l.lastX = x
	l.lastTime = now
	l.write()
}

// release lands the lens on whole samples.
func (l *lens) release(pr Props) {
	if !l.dragging {
		return
	}
	l.dragging = false
	l.handles = partNone
	target := rangelensconf.ClampSpan(Span{Start: math.Round(l.span.Start), End: math.Round(l.span.End)}, l.model.count(), l.minimum)
	l.writeAt(target)
	l.glide(target, pr)
}

// cancel settles the lens where it was.
func (l *lens) cancel(pr Props) {
	if !l.dragging {
		return
	}
	l.dragging = false
	l.handles = partNone
	l.glide(rangelensconf.ClampSpan(Span{Start: math.Round(l.span.Start), End: math.Round(l.span.End)}, l.model.count(), l.minimum), pr)
}

// glide springs the lens to target.
func (l *lens) glide(target Span, pr Props) {
	if target.Equal(l.span) {
		return
	}
	if l.reduce {
		l.span = target
		l.settling = false
		return
	}
	l.from, l.to = l.span, target
	l.settle = rangelensconf.Spring{}
	l.settling = true
}

// settleFrame advances the settle.
func (l *lens) settleFrame(dt float64) {
	if !l.settling {
		return
	}
	l.settle.Step(dt, 1)
	t := math.Min(math.Max(l.settle.X, 0), 1)
	l.span = Span{
		Start: l.from.Start + (l.to.Start-l.from.Start)*t,
		End:   l.from.End + (l.to.End-l.from.End)*t,
	}
	if l.settle.Settled(1) {
		l.span = l.to
		l.settling = false
	}
}

// write tells OnSelect the window the lens rests on, when it changes.
func (l *lens) write() {
	lo, hi, ok := l.model.windowOf(l.span, l.minimum)
	if !ok {
		return
	}
	first, last := l.model.datesOf(lo, hi)
	r := Range{Start: first, End: last}
	if l.hasWrote && sameRange(r, l.written) {
		return
	}
	l.written, l.hasWrote = r, true
	if l.opts.OnSelect != nil {
		l.opts.OnSelect(r)
	}
}

// moveBy shifts the window by step samples.
func (l *lens) moveBy(step int, pr Props) {
	l.settlingTo(rangelensconf.ClampSpan(Span{Start: l.span.Start + float64(step), End: l.span.End + float64(step)}, l.model.count(), l.minimum), pr)
}

// resizeBy widens (positive) or narrows the window from its end.
func (l *lens) resizeBy(step int, pr Props) {
	end := math.Min(math.Max(l.span.End+float64(step), l.span.Start+float64(l.minimum)), float64(l.model.count()))
	l.settlingTo(rangelensconf.ClampSpan(Span{Start: l.span.Start, End: end}, l.model.count(), l.minimum), pr)
}

// settlingTo glides to target and writes it.
func (l *lens) settlingTo(target Span, pr Props) {
	if target.Equal(l.span) {
		return
	}
	l.glide(target, pr)
	l.writeAt(target)
}

// writeAt writes target without waiting for the settle.
func (l *lens) writeAt(target Span) {
	saved := l.span
	l.span = target
	l.write()
	l.span = saved
}

// toggleAll shows the whole series, and from there goes back.
func (l *lens) toggleAll(pr Props) {
	n := l.model.count()
	if n < 2 {
		return
	}
	all := Span{Start: 0, End: float64(n)}
	if l.span.Start <= 0 && l.span.End >= float64(n) {
		if !l.hasPrev {
			return
		}
		l.settlingTo(l.previous, pr)
		l.hasPrev = false
		return
	}
	l.previous, l.hasPrev = l.span, true
	l.settlingTo(all, pr)
}

// sameRange reports whether two ranges name the same instants.
func sameRange(a, b Range) bool {
	return a.Start.Equal(b.Start) && a.End.Equal(b.End)
}

// distance is the length of b-a.
func distance(a, b ui.Point) float64 {
	return math.Hypot(float64(a.X-b.X), float64(a.Y-b.Y))
}
