package animatedtextconf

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
		FontSize: -5, Color: "nope", CharacterDelay: 9999, EnterDuration: -1,
		ExitDuration: 99999, MaxBlur: 100, SpringDamping: 0, SpringStiffness: 0,
		SpringMass: 0, EnterTranslateY: 2000, EnterScale: 20, EnterRotate: 999,
		ExitTranslateY: -2000, ExitScale: 20, ExitRotate: -999, Speed: 99,
	})
	d := Defaults()
	if p.Text != d.Text {
		t.Errorf("empty text did not fall back: %q", p.Text)
	}
	if p.Color != "" {
		t.Errorf("bad colour not cleared: %q", p.Color)
	}
	if p.FontSize != 8 || p.CharacterDelay != 1000 || p.EnterDuration != 0 || p.ExitDuration != 5000 || p.MaxBlur != 64 {
		t.Errorf("ranges not clamped: %+v", p)
	}
	if p.SpringDamping != 0.1 || p.SpringStiffness != 1 || p.SpringMass != 0.01 {
		t.Errorf("spring ranges not clamped: %+v", p)
	}
	if p.EnterTranslateY != 1000 || p.EnterScale != 10 || p.EnterRotate != 360 || p.ExitTranslateY != -1000 || p.ExitScale != 10 || p.ExitRotate != -360 || p.Speed != 10 {
		t.Errorf("transform or speed ranges not clamped: %+v", p)
	}
}

func TestNormalizeKeepsValidColor(t *testing.T) {
	p := Normalize(Props{Text: "Hi", Color: "#8b5cf6", FontSize: 30, SpringDamping: 14, SpringStiffness: 120, SpringMass: 0.6, CharacterDelay: 40, EnterDuration: 350, ExitDuration: 250, MaxBlur: 12, EnterTranslateY: 25, EnterScale: 0.5, ExitTranslateY: -20, ExitScale: 0.8, ExitRotate: -15, Speed: 1})
	if p.Color != "#8b5cf6" || p.Text != "Hi" || p.FontSize != 30 {
		t.Errorf("valid values changed: %+v", p)
	}
}

func TestEasingEndpoints(t *testing.T) {
	if EaseOutCubic(0) != 0 || EaseOutCubic(1) != 1 || EaseInCubic(0) != 0 || EaseInCubic(1) != 1 {
		t.Fatal("easing endpoints are wrong")
	}
	if EaseOutCubic(0.5) <= 0.5 || EaseInCubic(0.5) >= 0.5 {
		t.Fatal("easing curves are wrong")
	}
}

func TestSpringValueReachesTarget(t *testing.T) {
	got := SpringValue(0.5, 1, 2, 120, 14, 0.6)
	if math.Abs(got-1) > 0.01 {
		t.Errorf("spring after 2s = %v, want near 1", got)
	}
	if got := SpringValue(0.5, 1, 0, 120, 14, 0.6); got != 0.5 {
		t.Errorf("spring at 0s = %v, want start", got)
	}
}

func TestDelaysAndSpans(t *testing.T) {
	p := Defaults()
	if EnterDelay(3, p) != 0.12 || ExitDelay(3, p) != 0.06 {
		t.Errorf("delays = %v, %v", EnterDelay(3, p), ExitDelay(3, p))
	}
	if got := EnterSeconds(4, p); math.Abs(got-(0.12+1.2)) > 1e-9 {
		t.Errorf("EnterSeconds = %v", got)
	}
	if got := ExitSeconds(4, p); math.Abs(got-(0.06+0.25)) > 1e-9 {
		t.Errorf("ExitSeconds = %v", got)
	}
}
