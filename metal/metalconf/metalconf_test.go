package metalconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Width: -5, Height: 99999, BorderWidth: 500, BorderRadius: -3, Glow: 9, Color0: "nope", Color5: "#zzz"})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.BorderWidth != 100 || p.BorderRadius != 0 || p.Glow != 4 {
		t.Errorf("ranges not clamped: %+v", p)
	}
	if p.Color0 != d.Color0 || p.Color5 != d.Color5 {
		t.Errorf("colours not reset: %+v", p)
	}
}

func TestRadiusAndBleed(t *testing.T) {
	p := Defaults()
	if got := Radius(p); got != 60 {
		t.Errorf("Radius(defaults) = %v, want 60", got)
	}
	if got := Bleed(p); got != 8 {
		t.Errorf("Bleed(defaults) = %v, want 8", got)
	}
	p.Glow = 0
	if got := Bleed(p); got != 0 {
		t.Errorf("Bleed(no glow) = %v, want 0", got)
	}
	p.BorderWidth = 10
	p.Glow = 1
	if got := Bleed(p); got != 40 {
		t.Errorf("Bleed(wide border) = %v, want 40", got)
	}
}
