package wavescrawlerconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Width: -5, Height: 99999, Duration: 1, Amplitude: 9, Waves: 0, ColorSeparation: -1, Index: 99, Speed: 99})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.Duration != 50 || p.Amplitude != 4 || p.Waves != 1 || p.ColorSeparation != 0 {
		t.Errorf("wave ranges not clamped: %+v", p)
	}
	if p.Index != 15 || p.Speed != 10 {
		t.Errorf("index/speed not clamped: %+v", p)
	}
}

func TestImageIndex(t *testing.T) {
	if got := ImageIndex(-2, 3); got != 0 {
		t.Errorf("ImageIndex(-2) = %d, want 0", got)
	}
	if got := ImageIndex(2, 3); got != 2 {
		t.Errorf("ImageIndex(2) = %d, want 2", got)
	}
	if got := ImageIndex(9, 3); got != 2 {
		t.Errorf("ImageIndex(9) = %d, want 2", got)
	}
	if got := ImageIndex(1, 0); got != 0 {
		t.Errorf("ImageIndex(no images) = %d, want 0", got)
	}
}

func TestEase(t *testing.T) {
	if got := Ease(0); got != 0 {
		t.Errorf("Ease(0) = %v, want 0", got)
	}
	if got := Ease(1); got != 1 {
		t.Errorf("Ease(1) = %v, want 1", got)
	}
	prev := 0.0
	for i := 1; i <= 10; i++ {
		v := Ease(float64(i) / 10)
		if v < prev {
			t.Errorf("Ease should be increasing: %v after %v", v, prev)
		}
		prev = v
	}
}

func TestDefaultImages(t *testing.T) {
	imgs := DefaultImages(32, 24)
	if len(imgs) != 3 {
		t.Fatalf("DefaultImages returned %d images, want 3", len(imgs))
	}
	for i, img := range imgs {
		if img.Bounds().Dx() != 32 || img.Bounds().Dy() != 24 {
			t.Errorf("image %d size = %v", i, img.Bounds())
		}
	}
	if imgs[0].RGBAAt(16, 12) == imgs[1].RGBAAt(16, 12) {
		t.Error("built-in scenes should differ")
	}
}
