// Package rangelensconf holds the pure-Go parts of the Range Lens: its props,
// defaults, clamping, the window maths, the chart scale, value formatting and
// the spring that settles the lens. It does not import MyGo, so `go test` runs
// it anywhere.
package rangelensconf

import (
	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props are the Range Lens's visual props.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	ChartHeight    float64 // the detail chart's plot height in DIPs, 80 to 600
	NumeralSize    float64 // the readout numeral's size in DIPs, 17 to 96
	Accent         string  // the average rule, its chip and a held handle, "#rgb" or "#rrggbb"
	AccentInk      string  // text and the grip on the accent
	TextColor      string  // the numeral, the detail bars and lit strip bars; "" is the theme's text
	SecondaryColor string  // the caption, unit, dates and handle grips; "" is the theme's muted text
	TertiaryColor  string  // the axis labels; "" is the theme's muted text
	DimColor       string  // the strip's bars outside the window; "" is a mix of text into the ground
	GridColor      string  // the detail chart's gridlines; "" is the theme's border
	TrackColor     string  // the track under the strip; "" is the theme's surface
	MinimumSpan    float64 // the fewest samples the window may cover, 1 to 1000
	ShowsAverage   bool    // draws the average rule and its chip on the detail chart
}

// Defaults returns the default look.
func Defaults() Props {
	return Props{
		ChartHeight:  160,
		NumeralSize:  32,
		Accent:       "#ff0000",
		AccentInk:    "#141414",
		MinimumSpan:  7,
		ShowsAverage: true,
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	p.ChartHeight = kit.Clamp(p.ChartHeight, 80, 600)
	p.NumeralSize = kit.Clamp(p.NumeralSize, 17, 96)
	p.MinimumSpan = kit.Clamp(p.MinimumSpan, 1, 1000)
	if _, err := kit.ParseHex(p.Accent); err != nil {
		p.Accent = d.Accent
	}
	if _, err := kit.ParseHex(p.AccentInk); err != nil {
		p.AccentInk = d.AccentInk
	}
	for _, c := range []*string{&p.TextColor, &p.SecondaryColor, &p.TertiaryColor, &p.DimColor, &p.GridColor, &p.TrackColor} {
		if *c != "" {
			if _, err := kit.ParseHex(*c); err != nil {
				*c = ""
			}
		}
	}
	return p
}

// Summary is the figure the readout shows for the window.
type Summary uint8

const (
	Average Summary = iota
	Total
	Maximum
	Minimum
)

// Caption names the summary in the readout.
func (s Summary) Caption() string {
	switch s {
	case Total:
		return "Total"
	case Maximum:
		return "Highest"
	case Minimum:
		return "Lowest"
	default:
		return "Average"
	}
}

// Span is the window in sample units: Start is the leading edge of the first
// sample in it, End the trailing edge of the last, so one sample is one wide.
// It is fractional while a finger moves the lens.
type Span struct {
	Start, End float64
}

// Width is how many samples the span covers.
func (s Span) Width() float64 { return s.End - s.Start }

// Equal reports whether two spans are the same.
func (s Span) Equal(o Span) bool { return s.Start == o.Start && s.End == o.End }

// ClampSpan limits s to the series, at least minimum wide and never inverted.
func ClampSpan(s Span, n int, minimum int) Span {
	if n <= 0 {
		return Span{}
	}
	width := math.Min(math.Max(math.Max(s.Width(), float64(minimum)), 1), float64(n))
	start := math.Min(math.Max(s.Start, 0), float64(n)-width)
	return Span{Start: start, End: start + width}
}

// Window is the whole samples a span rests on: at least minimum wide, inside
// the series, and nil for an empty series.
func Window(s Span, n int, minimum int) (lo, hi int, ok bool) {
	if n <= 0 {
		return 0, 0, false
	}
	lo = min(max(int(math.Round(s.Start)), 0), n-1)
	hi = min(max(int(math.Round(s.End))-1, lo), n-1)
	width := min(max(minimum, 1), n)
	if hi-lo+1 < width {
		hi = min(lo+width-1, n-1)
		lo = max(hi-width+1, 0)
	}
	return lo, hi, true
}

// SpanFor is the span covering the samples from lo to hi, inclusive.
func SpanFor(lo, hi, n int, minimum int) Span {
	if n <= 0 {
		return Span{}
	}
	lo = min(max(lo, 0), n-1)
	hi = min(max(hi, lo), n-1)
	return ClampSpan(Span{Start: float64(lo), End: float64(hi + 1)}, n, minimum)
}

// Prefix is the running sum of values: Prefix[i] is the sum of the first i.
func Prefix(values []float64) []float64 {
	out := make([]float64, len(values)+1)
	for i, v := range values {
		out[i+1] = out[i] + v
	}
	return out
}

// Value is the summary of the window lo..hi, inclusive. Prefix is Prefix(values).
func Value(summary Summary, values, prefix []float64, lo, hi int) float64 {
	if len(values) == 0 || lo < 0 || hi >= len(values) || hi < lo {
		return 0
	}
	switch summary {
	case Total:
		return prefix[hi+1] - prefix[lo]
	case Maximum:
		return sliceMax(values[lo : hi+1])
	case Minimum:
		return sliceMin(values[lo : hi+1])
	default:
		return (prefix[hi+1] - prefix[lo]) / float64(hi-lo+1)
	}
}

// Mean is the average over a fractional span, each sample weighted by how much
// of it the span covers, so the average rule glides with the bars.
func Mean(values, prefix []float64, start, end float64) float64 {
	n := float64(len(values))
	a := math.Min(math.Max(start, 0), n)
	b := math.Min(math.Max(end, 0), n)
	if b-a <= 0.0001 {
		return 0
	}
	cumulative := func(x float64) float64 {
		whole := int(math.Floor(x))
		if whole >= len(values) {
			return prefix[len(values)]
		}
		return prefix[whole] + values[whole]*(x-float64(whole))
	}
	return (cumulative(b) - cumulative(a)) / (b - a)
}

func sliceMax(v []float64) float64 {
	m := math.Inf(-1)
	for _, x := range v {
		if x > m {
			m = x
		}
	}
	if math.IsInf(m, -1) {
		return 0
	}
	return m
}

func sliceMin(v []float64) float64 {
	m := math.Inf(1)
	for _, x := range v {
		if x < m {
			m = x
		}
	}
	if math.IsInf(m, 1) {
		return 0
	}
	return m
}

// Scale is the detail chart's ceiling and the step between its gridlines.
type Scale struct {
	Top  float64
	Step float64
}

// NewScale follows a peak with a little headroom, and picks the smallest round
// step (1, 2 or 5 of a power of ten) that leaves at most four gridlines.
func NewScale(peak float64) Scale {
	if !(peak > 0) || math.IsInf(peak, 0) {
		return Scale{Top: 1}
	}
	top := peak * 1.08
	magnitude := math.Pow(10, math.Floor(math.Log10(top)))
	for _, m := range []float64{0.1, 0.2, 0.5, 1, 2, 5, 10} {
		step := m * magnitude
		if top/step <= 4 {
			return Scale{Top: top, Step: step}
		}
	}
	return Scale{Top: top, Step: magnitude * 10}
}

// FormatValue writes a value for the readout: whole numbers from 100 up, and
// one decimal below that when it has one.
func FormatValue(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	if math.Abs(v) >= 100 || v == math.Trunc(v) {
		return strconv.FormatFloat(v, 'f', 0, 64)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

// Step is how far a keyboard or VoiceOver step moves the lens, from the median
// gap between samples: a week of daily samples, a month of weekly ones, a year
// of monthly ones.
func Step(dates []time.Time) int {
	if len(dates) < 2 {
		return 1
	}
	gaps := make([]float64, 0, len(dates)-1)
	for i := 1; i < len(dates); i++ {
		gaps = append(gaps, dates[i].Sub(dates[i-1]).Seconds())
	}
	slices.Sort(gaps)
	gap := gaps[len(gaps)/2]
	day := 86400.0
	switch {
	case gap < day*0.5:
		return max(int(math.Round(day/math.Max(gap, 1))), 1)
	case gap < day*3:
		return 7
	case gap < day*20:
		return 4
	default:
		return 3
	}
}

// DateRange writes a window's dates as "3 Mar – 14 Apr", with the year when
// the window crosses one or lies in an earlier year than latestYear.
func DateRange(first, last time.Time, latestYear int) string {
	carries := first.Year() != last.Year() || last.Year() != latestYear
	layout := "2 Jan"
	if carries {
		layout = "2 Jan 2006"
	}
	if sameDay(first, last) {
		return first.Format(layout)
	}
	return first.Format(layout) + " – " + last.Format(layout)
}

// SpokenRange writes a window's dates for VoiceOver: "3 March to 14 April".
func SpokenRange(first, last time.Time, latestYear int) string {
	carries := first.Year() != last.Year() || last.Year() != latestYear
	layout := "2 January"
	if carries {
		layout = "2 January 2006"
	}
	a, b := first.Format(layout), last.Format(layout)
	if a == b {
		return a
	}
	return a + " to " + b
}

// MonthMark names the mark under the strip at date: a year for long series,
// a month, a week or a day for short ones, and January names its year when the
// series crosses one.
func MonthMark(date time.Time, unit time.Duration, crossesYear bool) string {
	switch {
	case unit >= 300*24*time.Hour:
		return date.Format("2006")
	case unit >= 20*24*time.Hour:
		if date.Month() == time.January && crossesYear {
			return date.Format("2006")
		}
		return date.Format("Jan")
	case unit >= 6*24*time.Hour:
		return date.Format("2 Jan")
	default:
		return date.Format("Mon")
	}
}

// MarkUnit is the spacing of the strip's marks for a series this long.
func MarkUnit(first, last time.Time) time.Duration {
	total := last.Sub(first)
	switch {
	case total > 800*24*time.Hour:
		return 365 * 24 * time.Hour
	case total > 62*24*time.Hour:
		return 30 * 24 * time.Hour
	case total > 6*24*time.Hour:
		return 7 * 24 * time.Hour
	default:
		return 24 * time.Hour
	}
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

// Spring is a damped oscillator for the lens settling.
type Spring struct {
	X, V float64
}

// The lens settles quickly with a little give.
const (
	SettleStiffness = 14.0 * 14.0
	SettleDamping   = 2 * 0.6 * 14.0
)

// Step moves the spring toward target by dt seconds.
func (s *Spring) Step(dt, target float64) {
	if dt <= 0 {
		return
	}
	for dt > 0 {
		h := math.Min(dt, 1.0/240.0)
		a := -SettleStiffness*(s.X-target) - SettleDamping*s.V
		s.V += a * h
		s.X += s.V * h
		dt -= h
	}
}

// Settled reports whether the spring has come to rest at target.
func (s *Spring) Settled(target float64) bool {
	return math.Abs(s.X-target) < 0.002 && math.Abs(s.V) < 0.02
}

// JoinStrings joins non-empty parts with a space, for captions.
func JoinStrings(parts ...string) string {
	kept := make([]string, 0, len(parts))
	for _, p := range parts {
		if p != "" {
			kept = append(kept, p)
		}
	}
	return strings.Join(kept, " ")
}

// Thousands groups a formatted number's integer digits with commas.
func Thousands(s string) string {
	neg := strings.HasPrefix(s, "-")
	if neg {
		s = s[1:]
	}
	intPart, frac, _ := strings.Cut(s, ".")
	var b strings.Builder
	for i, r := range intPart {
		if i > 0 && (len(intPart)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(r)
	}
	if frac != "" {
		b.WriteByte('.')
		b.WriteString(frac)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

// FormatNumeral writes a value with thousands groups, for the big readout.
func FormatNumeral(v float64) string { return Thousands(FormatValue(v)) }
