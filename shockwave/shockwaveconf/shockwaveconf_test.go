package shockwaveconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Width: -5, Height: 99999, Duration: 1, OriginX: -9, OriginY: 99999, ShockStrength: 9, LensingSpread: -1, Speed: 99})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.Duration != 50 || p.OriginX != -1 || p.OriginY != 4096 {
		t.Errorf("first ranges not clamped: %+v", p)
	}
	if p.ShockStrength != 2 || p.LensingSpread != 0 || p.Speed != 10 {
		t.Errorf("shock ranges not clamped: %+v", p)
	}
}

func TestOrigin(t *testing.T) {
	p := Defaults()
	if x, y := Origin(p); x != 150 || y != 150 {
		t.Errorf("Origin(defaults) = %v, %v; want 150, 150", x, y)
	}
	p.OriginX, p.OriginY = 40, 80
	if x, y := Origin(p); x != 40 || y != 80 {
		t.Errorf("Origin(set) = %v, %v; want 40, 80", x, y)
	}
}

func TestDefaultImages(t *testing.T) {
	from := DefaultFrom(32, 24)
	to := DefaultTo(32, 24)
	if from.Bounds().Dx() != 32 || from.Bounds().Dy() != 24 {
		t.Errorf("DefaultFrom size = %v", from.Bounds())
	}
	if to.Bounds().Dx() != 32 || to.Bounds().Dy() != 24 {
		t.Errorf("DefaultTo size = %v", to.Bounds())
	}
	if from.RGBAAt(16, 12) == to.RGBAAt(16, 12) {
		t.Error("from and to images should differ")
	}
	if z := DefaultFrom(0, 0); z.Bounds().Dx() != 1 || z.Bounds().Dy() != 1 {
		t.Errorf("zero-sized image should be 1x1, got %v", z.Bounds())
	}
}
