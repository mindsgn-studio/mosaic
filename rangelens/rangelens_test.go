package rangelens

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// series is n daily samples from 1 January 2026, value i.
func series(n int) []Sample {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	out := make([]Sample, n)
	for i := range out {
		out[i] = Sample{Date: start.AddDate(0, 0, i), Value: float64(i)}
	}
	return out
}

type results struct {
	ranges []Range
}

func mount(t *testing.T, samples []Sample, modify func(*Props, *Options)) (*ui.Tester, *results) {
	t.Helper()
	got := &results{}
	p := DefaultProps()
	opts := Options{Samples: samples}
	opts.OnSelect = func(r Range) { got.ranges = append(got.ranges, r) }
	if modify != nil {
		modify(&p, &opts)
	}
	tt := ui.NewTester(func() { RangeLens(p, opts) }, 400, 400)
	return tt, got
}

// stripY is the middle of the lens strip in these tests' layout.
const stripY = 320

func TestEmptySeriesDrawsNothingHeld(t *testing.T) {
	tt, got := mount(t, nil, nil)
	tt.Frame()
	if tt.FrameRequested() {
		t.Error("an empty lens asked for a frame")
	}
	if len(got.ranges) != 0 {
		t.Errorf("an empty lens selected %v", got.ranges)
	}
}

func TestDragMovesTheWindow(t *testing.T) {
	tt, got := mount(t, series(100), nil)
	// The opening window is the last 42 samples: its slab runs from about x=229 to the end.
	tt.PressButton(ui.Point{X: 300, Y: stripY}, 0, 1)
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 250, Y: stripY})
	tt.Advance(60 * time.Millisecond)
	tt.ReleaseButton(ui.Point{X: 250, Y: stripY}, 0)
	tt.Advance(1200 * time.Millisecond)

	if len(got.ranges) == 0 {
		t.Fatal("dragging selected nothing")
	}
	last := got.ranges[len(got.ranges)-1]
	if !last.End.Before(time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("the window did not move back: %v", last)
	}
	if tt.FrameRequested() {
		t.Error("the lens never settled")
	}
}

func TestTapCentresTheLens(t *testing.T) {
	tt, got := mount(t, series(100), nil)
	tt.ClickAt(ui.Point{X: 150, Y: stripY})
	tt.Advance(1200 * time.Millisecond)

	if len(got.ranges) == 0 {
		t.Fatal("a tap selected nothing")
	}
	first := got.ranges[0]
	// 200 DIPs is about sample 50 of 100, so the 42-wide lens starts near 29.
	if first.Start.YearDay() < 10 || first.Start.YearDay() > 25 {
		t.Errorf("tap centred on %v, want around day 20", first.Start)
	}
}

func TestDoubleTapShowsAllThenGoesBack(t *testing.T) {
	tt, got := mount(t, series(100), nil)
	tt.ClickCount(ui.Point{X: 90, Y: stripY}, 2)
	tt.Advance(1200 * time.Millisecond)
	if len(got.ranges) == 0 {
		t.Fatal("show all selected nothing")
	}
	all := got.ranges[len(got.ranges)-1]
	if !all.Start.Equal(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)) || !all.End.Equal(time.Date(2026, 4, 10, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("show all = %v", all)
	}

	before := len(got.ranges)
	tt.ClickCount(ui.Point{X: 200, Y: stripY}, 2)
	tt.Advance(1200 * time.Millisecond)
	if len(got.ranges) == before {
		t.Fatal("the second double tap selected nothing")
	}
	back := got.ranges[len(got.ranges)-1]
	if back.Start.Equal(all.Start) && back.End.Equal(all.End) {
		t.Error("the second double tap stayed on all")
	}
}

func TestMinimumSpanHoldsWhileResizing(t *testing.T) {
	tt, got := mount(t, series(100), func(p *Props, _ *Options) { p.MinimumSpan = 20 })
	// Grab the lens's leading handle and pull it far to the right.
	tt.PressButton(ui.Point{X: 232, Y: stripY}, 0, 1)
	tt.Advance(60 * time.Millisecond)
	tt.MoveTo(ui.Point{X: 370, Y: stripY})
	tt.Advance(60 * time.Millisecond)
	tt.ReleaseButton(ui.Point{X: 370, Y: stripY}, 0)
	tt.Advance(1200 * time.Millisecond)

	if len(got.ranges) == 0 {
		t.Fatal("resizing selected nothing")
	}
	last := got.ranges[len(got.ranges)-1]
	days := int(last.End.Sub(last.Start).Hours()/24) + 1
	if days < 20 {
		t.Errorf("the window shrank to %d samples, want at least 20: %v", days, last)
	}
}

func TestKeyboardMovesAndWidens(t *testing.T) {
	tt, got := mount(t, series(100), nil)
	tt.ClickAt(ui.Point{X: 200, Y: 40}) // focus the lens on its readout
	tt.Advance(100 * time.Millisecond)
	before := len(got.ranges)
	tt.Key(0, ui.KeyLeft)
	tt.Advance(1200 * time.Millisecond)
	if len(got.ranges) == before {
		t.Fatal("the left arrow selected nothing")
	}
	moved := got.ranges[len(got.ranges)-1]

	before = len(got.ranges)
	tt.Key(0, ui.KeyUp)
	tt.Advance(1200 * time.Millisecond)
	if len(got.ranges) == before {
		t.Fatal("the up arrow selected nothing")
	}
	widened := got.ranges[len(got.ranges)-1]
	if widened.End.Sub(widened.Start) <= moved.End.Sub(moved.Start) {
		t.Errorf("up did not widen: %v then %v", moved, widened)
	}
}

func TestExternalSelectionIsFollowed(t *testing.T) {
	selection := Range{Start: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 2, 20, 0, 0, 0, 0, time.UTC)}
	tt, got := mount(t, series(100), func(_ *Props, o *Options) {
		o.Selection = func() Range { return selection }
	})
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if len(got.ranges) != 0 {
		t.Errorf("following a selection wrote back: %v", got.ranges)
	}
	// A window set from outside glides there.
	selection = Range{Start: time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), End: time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC)}
	tt.Frame()
	tt.Advance(1200 * time.Millisecond)
	if !tt.Animating() && tt.FrameRequested() {
		t.Error("the glide never finished")
	}
}

func TestLastWindow(t *testing.T) {
	s := series(100)
	r := LastWindow(10, s)
	if !r.Start.Equal(s[90].Date) || !r.End.Equal(s[99].Date) {
		t.Errorf("LastWindow = %v..%v, want %v..%v", r.Start, r.End, s[90].Date, s[99].Date)
	}
	if LastWindow(5, nil) != (Range{}) {
		t.Error("an empty series has no window")
	}
}
