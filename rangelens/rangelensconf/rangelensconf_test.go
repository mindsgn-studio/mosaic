package rangelensconf

import (
	"math"
	"testing"
	"time"
)

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{ChartHeight: 1, NumeralSize: 999, MinimumSpan: 0, Accent: "nope", AccentInk: "#zzz", TextColor: "nope", GridColor: "#123456"})
	if p.ChartHeight != 80 || p.NumeralSize != 96 || p.MinimumSpan != 1 {
		t.Errorf("numbers not clamped: %+v", p)
	}
	if p.Accent != Defaults().Accent || p.AccentInk != Defaults().AccentInk {
		t.Errorf("bad colours kept: %+v", p)
	}
	if p.TextColor != "" || p.GridColor != "#123456" {
		t.Errorf("optional colours wrong: %+v", p)
	}
}

func TestClampSpan(t *testing.T) {
	cases := []struct {
		in   Span
		n    int
		min  int
		want Span
	}{
		{Span{2, 5}, 10, 1, Span{2, 5}},
		{Span{-3, 1}, 10, 1, Span{0, 4}},
		{Span{8, 20}, 10, 1, Span{0, 10}},
		{Span{4, 4.2}, 10, 7, Span{3, 10}},
		{Span{}, 0, 7, Span{}},
	}
	for _, c := range cases {
		if got := ClampSpan(c.in, c.n, c.min); got != c.want {
			t.Errorf("ClampSpan(%v, %d, %d) = %v, want %v", c.in, c.n, c.min, got, c.want)
		}
	}
}

func TestWindow(t *testing.T) {
	lo, hi, ok := Window(Span{2.2, 4.8}, 10, 1)
	if !ok || lo != 2 || hi != 4 {
		t.Errorf("Window = %d..%d %v", lo, hi, ok)
	}
	lo, hi, _ = Window(Span{9, 10}, 10, 4)
	if hi-lo+1 != 4 {
		t.Errorf("minimum not kept: %d..%d", lo, hi)
	}
	if _, _, ok := Window(Span{}, 0, 1); ok {
		t.Error("an empty series has no window")
	}
}

func TestValue(t *testing.T) {
	values := []float64{2, 4, 6, 8}
	prefix := Prefix(values)
	if got := Value(Average, values, prefix, 0, 3); got != 5 {
		t.Errorf("average = %v", got)
	}
	if got := Value(Total, values, prefix, 1, 2); got != 10 {
		t.Errorf("total = %v", got)
	}
	if got := Value(Maximum, values, prefix, 0, 3); got != 8 {
		t.Errorf("maximum = %v", got)
	}
	if got := Value(Minimum, values, prefix, 0, 3); got != 2 {
		t.Errorf("minimum = %v", got)
	}
}

func TestMeanWeightsPartialSamples(t *testing.T) {
	values := []float64{0, 10}
	prefix := Prefix(values)
	if got := Mean(values, prefix, 0, 2); got != 5 {
		t.Errorf("mean = %v", got)
	}
	if got := Mean(values, prefix, 1, 2); got != 10 {
		t.Errorf("mean of the second sample = %v", got)
	}
	if got := Mean(values, prefix, 1.5, 2); got != 10 {
		t.Errorf("half of the second = %v", got)
	}
	if got := Mean(values, prefix, 2, 2); got != 0 {
		t.Errorf("empty mean = %v", got)
	}
}

func TestNewScale(t *testing.T) {
	sc := NewScale(13240)
	if sc.Top < 13240 {
		t.Errorf("top %v below the peak", sc.Top)
	}
	if sc.Top/sc.Step > 4.001 {
		t.Errorf("too many gridlines: top %v step %v", sc.Top, sc.Step)
	}
	if sc.Step != 5000 {
		t.Errorf("step = %v, want 5000", sc.Step)
	}
	if z := NewScale(0); z.Top != 1 || z.Step != 0 {
		t.Errorf("empty scale = %+v", z)
	}
}

func TestFormatValue(t *testing.T) {
	cases := map[float64]string{0: "0", 0.6: "0.6", 12.5: "12.5", 99.94: "99.9", 120: "120", -3: "-3"}
	for in, want := range cases {
		if got := FormatValue(in); got != want {
			t.Errorf("FormatValue(%v) = %q, want %q", in, got, want)
		}
	}
	if got := FormatNumeral(12345); got != "12,345" {
		t.Errorf("FormatNumeral = %q", got)
	}
	if got := Thousands("1234567.5"); got != "1,234,567.5" {
		t.Errorf("Thousands = %q", got)
	}
}

func TestStep(t *testing.T) {
	day := 24 * time.Hour
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	daily := []time.Time{start, start.Add(day), start.Add(2 * day)}
	if got := Step(daily); got != 7 {
		t.Errorf("daily step = %d, want 7", got)
	}
	weekly := []time.Time{start, start.Add(7 * day), start.Add(14 * day)}
	if got := Step(weekly); got != 4 {
		t.Errorf("weekly step = %d, want 4", got)
	}
	monthly := []time.Time{start, start.Add(30 * day), start.Add(60 * day)}
	if got := Step(monthly); got != 3 {
		t.Errorf("monthly step = %d, want 3", got)
	}
	if got := Step(nil); got != 1 {
		t.Errorf("no dates step = %d, want 1", got)
	}
}

func TestDateRange(t *testing.T) {
	first := time.Date(2026, 3, 3, 0, 0, 0, 0, time.UTC)
	last := time.Date(2026, 4, 14, 0, 0, 0, 0, time.UTC)
	if got := DateRange(first, last, 2026); got != "3 Mar – 14 Apr" {
		t.Errorf("same year = %q", got)
	}
	if got := DateRange(first, last, 2027); got != "3 Mar 2026 – 14 Apr 2026" {
		t.Errorf("earlier year = %q", got)
	}
	if got := DateRange(first, first, 2026); got != "3 Mar" {
		t.Errorf("one day = %q", got)
	}
	if got := SpokenRange(first, last, 2026); got != "3 March to 14 April" {
		t.Errorf("spoken = %q", got)
	}
}

func TestMarks(t *testing.T) {
	day := 24 * time.Hour
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	if got := MarkUnit(start, start.Add(900*day)); got < 300*day {
		t.Errorf("a long series should mark years: %v", got)
	}
	if got := MarkUnit(start, start.Add(20*day)); got != 7*day {
		t.Errorf("a short series should mark weeks: %v", got)
	}
	if got := MonthMark(start, 30*day, true); got != "2026" {
		t.Errorf("January should name its year: %q", got)
	}
	if got := MonthMark(time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC), 30*day, true); got != "Apr" {
		t.Errorf("April mark = %q", got)
	}
}

func TestSpringSettles(t *testing.T) {
	s := Spring{X: 8}
	for range 300 {
		s.Step(1.0/60, 2)
	}
	if !s.Settled(2) {
		t.Errorf("spring did not settle: %+v", s)
	}
	if math.Abs(s.X-2) > 0.01 {
		t.Errorf("spring settled at %v, want 2", s.X)
	}
}

func TestJoinStrings(t *testing.T) {
	if got := JoinStrings("Average", "", "8,412"); got != "Average 8,412" {
		t.Errorf("JoinStrings = %q", got)
	}
}
