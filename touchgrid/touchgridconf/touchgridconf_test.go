package touchgridconf

import (
	"math"
	"testing"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{
		Spacing: -5, DotSize: 999, Radius: 1, BaseOpacity: 2, Speed: 99,
		DotColor: "nope", HighlightColor: "#zzz",
	})
	if p.Spacing != 4 || p.DotSize != 24 || p.Radius != 8 || p.BaseOpacity != 1 || p.Speed != 10 {
		t.Errorf("numbers not clamped: %+v", p)
	}
	if p.DotColor != "" || p.HighlightColor != "" {
		t.Errorf("bad colours kept: %+v", p)
	}
}

func TestNormalizeKeepsColours(t *testing.T) {
	p := Normalize(Props{DotColor: "#123456", HighlightColor: "abc"})
	if p.DotColor != "#123456" || p.HighlightColor != "abc" {
		t.Errorf("valid colours changed: %+v", p)
	}
}

func TestInfluence(t *testing.T) {
	if got := Influence(0, 100); got != 1 {
		t.Errorf("centre = %v, want 1", got)
	}
	if got := Influence(100, 100); got != 0 {
		t.Errorf("rim = %v, want 0", got)
	}
	if got := Influence(200, 100); got != 0 {
		t.Errorf("outside = %v, want 0", got)
	}
	last := Influence(0, 100)
	for d := 5.0; d < 100; d += 5 {
		v := Influence(d, 100)
		if v > last {
			t.Fatalf("influence is not monotonic at %v: %v > %v", d, v, last)
		}
		last = v
	}
	if Influence(10, 0) != 0 {
		t.Error("a zero radius has no influence")
	}
}

func TestSpringPressConvergesWithoutOvershoot(t *testing.T) {
	var s Spring
	for range 200 {
		s.AdvancePress(1.0/60, 1)
		if s.X > 1.0001 {
			t.Fatalf("press overshot: %v", s.X)
		}
	}
	if !s.Settled(1, 0.001) {
		t.Errorf("press did not settle: x=%v v=%v", s.X, s.V)
	}
}

func TestSpringReleaseSettlesAndDips(t *testing.T) {
	s := Spring{X: 1}
	dipped := false
	for range 400 {
		s.AdvanceRelease(1.0/60, 0)
		if s.X < -0.01 {
			dipped = true
		}
	}
	if !dipped {
		t.Error("release never dipped below rest")
	}
	if !s.Settled(0, 0.001) {
		t.Errorf("release did not settle: x=%v v=%v", s.X, s.V)
	}
}

func TestSpringZeroTimeDoesNothing(t *testing.T) {
	s := Spring{X: 0.5, V: 2}
	s.AdvancePress(0, 1)
	if s.X != 0.5 || s.V != 2 {
		t.Errorf("zero dt moved the spring: %+v", s)
	}
}

func TestDotScale(t *testing.T) {
	if got := DotScale(0); got != 1 {
		t.Errorf("resting scale = %v, want 1", got)
	}
	if got := DotScale(1); math.Abs(got-3.2) > 1e-9 {
		t.Errorf("full lift scale = %v, want 3.2", got)
	}
	if got := DotScale(5); math.Abs(got-3.2) > 1e-9 {
		t.Errorf("lift is not clamped: %v", got)
	}
	if got := DotScale(MinLift); got >= 1 {
		t.Errorf("dip should shrink the dot: %v", got)
	}
}

func TestHighlight(t *testing.T) {
	if got := Highlight(Defaults()); got != HouseRed {
		t.Errorf("default highlight = %v, want %v", got, HouseRed)
	}
	if got := Highlight(Props{HighlightColor: "#00ff00"}); got != (kit.RGB{0, 1, 0}) {
		t.Errorf("custom highlight = %v", got)
	}
}
