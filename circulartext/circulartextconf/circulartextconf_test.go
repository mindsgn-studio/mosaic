package circulartextconf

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
	p := Normalize(Props{
		SpinDuration: 0, PressEffect: "nope", Radius: -5, FontSize: 999,
		Color: "nope", Speed: 99,
	})
	d := Defaults()
	if p.Text != d.Text {
		t.Errorf("empty text did not fall back: %q", p.Text)
	}
	if p.SpinDuration != 1 || p.Radius != 10 || p.FontSize != 200 || p.Color != d.Color || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
	if p.PressEffect != d.PressEffect {
		t.Errorf("bad press effect not reset: %q", p.PressEffect)
	}
}

func TestPressEffectAliasAndMultipliers(t *testing.T) {
	if got := NormalizePressEffect("accelerate"); got != "speedUp" {
		t.Errorf("accelerate = %q, want speedUp", got)
	}
	if PressMultiplier("speedUp") != 4 || PressMultiplier("slowDown") != 0.5 || PressMultiplier("pause") != 0 || PressMultiplier("goBonkers") != 20 || PressMultiplier("none") != 1 {
		t.Error("press multipliers are wrong")
	}
	if PressScale("goBonkers") != 0.8 || PressScale("speedUp") != 1 {
		t.Error("press scales are wrong")
	}
}

func TestGeometry(t *testing.T) {
	if got := ContainerSize(85, 24); got != 218 {
		t.Errorf("ContainerSize = %v, want 218", got)
	}
	if got := LetterAngle(0, 4); got != -90 {
		t.Errorf("first letter angle = %v, want -90", got)
	}
	if got := LetterAngle(1, 4); got != 0 {
		t.Errorf("second letter angle = %v, want 0", got)
	}
	x, y := LetterPosition(-90, 100)
	if math.Abs(x) > 1e-9 || math.Abs(y+100) > 1e-9 {
		t.Errorf("top position = (%v, %v), want (0, -100)", x, y)
	}
	if got := LetterRotation(-90); got != 0 {
		t.Errorf("top letter rotation = %v, want 0", got)
	}
}

func TestSpringSettles(t *testing.T) {
	s := Spring{X: 1}
	s.Advance(2, 0.8, 300, 20, 1)
	if math.Abs(s.X-0.8) > 0.01 {
		t.Errorf("spring after 2s = %v, want near 0.8", s.X)
	}
}
