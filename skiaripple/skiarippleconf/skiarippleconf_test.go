package skiarippleconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Width: -5, Height: 99999, Amplitude: 500, Frequency: -2, Decay: 99, Speed: 0, Duration: 0, BorderRadius: -1})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.Amplitude != 100 || p.Frequency != 0 || p.Decay != 50 {
		t.Errorf("ripple ranges not clamped: %+v", p)
	}
	if p.Speed != 1 || p.Duration != 0.1 || p.BorderRadius != 0 {
		t.Errorf("speed/duration/radius not clamped: %+v", p)
	}
}

func TestDefaultImage(t *testing.T) {
	img := DefaultImage(32, 24)
	if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 24 {
		t.Errorf("DefaultImage size = %v", img.Bounds())
	}
	if z := DefaultImage(0, 0); z.Bounds().Dx() != 1 || z.Bounds().Dy() != 1 {
		t.Errorf("zero-sized image should be 1x1, got %v", z.Bounds())
	}
}
