package auraliftconf

import (
	"math"
	"testing"
)

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Width: -1, Height: 10, Radius: 999, Duration: 1, TintColor: "nope", Speed: 99})
	d := Defaults()
	if p.Width != d.Width || p.Height != 48 || p.Radius != 200 || p.TintColor != d.TintColor {
		t.Errorf("fields not clamped or reset: %+v", p)
	}
	if p.Label != d.Label {
		t.Errorf("empty label did not fall back: %q", p.Label)
	}
	if p.Duration != 200 || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestTiming(t *testing.T) {
	if math.Abs(Range(0)) > 1e-9 || math.Abs(Range(1)) > 1e-9 || math.Abs(Range(0.5)-1) > 1e-9 {
		t.Error("range swell is wrong")
	}
	if math.Abs(EaseIn(0)) > 1e-9 || math.Abs(EaseIn(1)-1) > 1e-9 {
		t.Error("ease endpoints are wrong")
	}
	if FadeOpacity(0) != 1 || FadeOpacity(FadeDuration) != 0 {
		t.Error("fade opacity is wrong")
	}
	pr := Defaults()
	progress, fade, active := Advance(0.9, 0, 0.2, pr)
	if !active || progress != 1 || fade == 0 {
		t.Errorf("advance did not finish the lift: %v %v %v", progress, fade, active)
	}
	pr.Paused = true
	progress, fade, active = Advance(0.9, 0, 0.2, pr)
	if !active || math.Abs(progress-0.9) > 1e-9 || fade != 0 {
		t.Errorf("paused advance moved: %v %v %v", progress, fade, active)
	}
}
