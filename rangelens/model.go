package rangelens

import (
	"fmt"
	"slices"
	"time"

	"github.com/mindsgn-studio/mosaic/rangelens/rangelensconf"
)

// Sample is one point of the series.
type Sample struct {
	Date  time.Time
	Value float64
}

// Range is the window the lens chooses, from the date of its first sample to
// the date of its last.
type Range struct {
	Start, End time.Time
}

// Valid reports whether both ends are set and in order.
func (r Range) Valid() bool {
	return !r.Start.IsZero() && !r.End.IsZero() && !r.End.Before(r.Start)
}

// Summary is the figure the readout shows: Average, Total, Maximum or Minimum.
type Summary = rangelensconf.Summary

// The summaries.
const (
	Average = rangelensconf.Average
	Total   = rangelensconf.Total
	Maximum = rangelensconf.Maximum
	Minimum = rangelensconf.Minimum
)

// Span is a window in sample units, exported for tests and for code that reads
// the lens.
type Span = rangelensconf.Span

// LastWindow is the window over the last count samples, a good opening value:
// the last six weeks of daily samples for count 42. An empty series is the zero
// Range.
func LastWindow(count int, samples []Sample) Range {
	if len(samples) == 0 {
		return Range{}
	}
	dates := make([]time.Time, len(samples))
	for i, s := range samples {
		dates[i] = s.Date
	}
	slices.SortFunc(dates, time.Time.Compare)
	last := dates[len(dates)-1]
	first := dates[max(len(dates)-max(count, 1), 0)]
	return Range{Start: first, End: last}
}

// mark is one label under the strip.
type mark struct {
	index  int
	text   string
	isYear bool
}

// model is the series, sorted once, with running sums.
type model struct {
	dates      []time.Time
	values     []float64
	prefix     []float64
	maximum    float64
	step       int
	marks      []mark
	latestYear int
}

// newModel sorts the samples by date, clamps what can't be drawn, and sums.
func newModel(samples []Sample) *model {
	sorted := append([]Sample(nil), samples...)
	slices.SortStableFunc(sorted, func(a, b Sample) int { return a.Date.Compare(b.Date) })
	m := &model{}
	for _, s := range sorted {
		v := s.Value
		if !(v > 0) { // negative, zero and NaN draw as zero
			v = 0
		}
		m.dates = append(m.dates, s.Date)
		m.values = append(m.values, v)
		if v > m.maximum {
			m.maximum = v
		}
	}
	m.prefix = rangelensconf.Prefix(m.values)
	m.step = rangelensconf.Step(m.dates)
	m.marks = m.monthMarks()
	if n := len(m.dates); n > 0 {
		m.latestYear = m.dates[n-1].Year()
	}
	return m
}

func (m *model) count() int { return len(m.values) }

// spanFor is the span a selection covers, at least minimum wide.
func (m *model) spanFor(r Range, minimum int) Span {
	n := m.count()
	if n == 0 {
		return Span{}
	}
	lo := slices.IndexFunc(m.dates, func(d time.Time) bool { return !d.Before(r.Start) })
	if lo < 0 {
		lo = n - 1
	}
	hi := -1
	for i, d := range m.dates {
		if !d.After(r.End) {
			hi = i
		}
	}
	if hi < lo {
		hi = lo
	}
	return rangelensconf.SpanFor(lo, hi, n, minimum)
}

// windowOf is the whole samples a span rests on.
func (m *model) windowOf(sp Span, minimum int) (lo, hi int, ok bool) {
	return rangelensconf.Window(sp, m.count(), minimum)
}

// datesOf is the first and last date of a window.
func (m *model) datesOf(lo, hi int) (time.Time, time.Time) {
	if m.count() == 0 {
		return time.Time{}, time.Time{}
	}
	return m.dates[lo], m.dates[hi]
}

// valueOf is a window's summary.
func (m *model) valueOf(summary Summary, lo, hi int) float64 {
	return rangelensconf.Value(summary, m.values, m.prefix, lo, hi)
}

// peakOf is a window's highest sample.
func (m *model) peakOf(lo, hi int) float64 {
	return rangelensconf.Value(Maximum, m.values, m.prefix, lo, hi)
}

// meanOf is the average over a fractional span.
func (m *model) meanOf(sp Span) float64 {
	return rangelensconf.Mean(m.values, m.prefix, sp.Start, sp.End)
}

// monthMarks labels the strip where the month, year, week or day changes.
func (m *model) monthMarks() []mark {
	if len(m.dates) < 2 {
		return nil
	}
	unit := rangelensconf.MarkUnit(m.dates[0], m.dates[len(m.dates)-1])
	years := map[int]bool{}
	for _, d := range m.dates {
		years[d.Year()] = true
	}
	crosses := len(years) > 1
	var out []mark
	last := ""
	for i, d := range m.dates {
		key := markKey(d, unit)
		if key == last {
			continue
		}
		last = key
		text := rangelensconf.MonthMark(d, unit, crosses)
		out = append(out, mark{index: i, text: text, isYear: text == fmt.Sprint(d.Year())})
	}
	return out
}

// markKey groups dates by the unit a mark names.
func markKey(t time.Time, unit time.Duration) string {
	switch {
	case unit >= 300*24*time.Hour:
		return t.Format("2006")
	case unit >= 20*24*time.Hour:
		return t.Format("2006-01")
	case unit >= 6*24*time.Hour:
		y, w := t.ISOWeek()
		return fmt.Sprintf("%d-%d", y, w)
	default:
		return t.Format("2006-01-02")
	}
}
