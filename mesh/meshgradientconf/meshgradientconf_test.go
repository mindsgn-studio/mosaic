package meshgradientconf

import (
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
		Width: -5, Height: 99999,
		Speed: 99, Noise: -3, Blur: 7, Contrast: 9,
	})
	d := Defaults()
	if p.Width != d.Width {
		t.Errorf("width = %v, want the default %v", p.Width, d.Width)
	}
	if p.Height != 4096 {
		t.Errorf("height = %v, want 4096", p.Height)
	}
	if p.Speed != 10 || p.Noise != 0 || p.Blur != 1 || p.Contrast != 2 {
		t.Errorf("numeric props not clamped: %+v", p)
	}
}

func TestNormalizeClampsHigh(t *testing.T) {
	p := Normalize(Props{Speed: 99, Noise: 7, Blur: 7, Contrast: 9})
	if p.Speed != 10 || p.Noise != 1 || p.Blur != 1 || p.Contrast != 2 {
		t.Errorf("numeric props not clamped: %+v", p)
	}
}

func TestNormalizeResetsBadColors(t *testing.T) {
	p := Normalize(Props{Color0: "nope", Color1: "#123456"})
	d := Defaults()
	if p.Color0 != d.Color0 {
		t.Errorf("Color0 = %q, want the default %q", p.Color0, d.Color0)
	}
	if p.Color1 != "#123456" {
		t.Errorf("Color1 = %q, want it kept", p.Color1)
	}
}

func TestColorsInOrder(t *testing.T) {
	got := Colors(Defaults())
	want := [4]kit.RGB{
		must("#008c8c"), must("#f2d94d"), must("#d9f2d9"), must("#1a5973"),
	}
	if got != want {
		t.Errorf("Colors(Defaults()) = %v, want %v", got, want)
	}
}

func must(hex string) kit.RGB {
	c, err := kit.ParseHex(hex)
	if err != nil {
		panic(err)
	}
	return c
}
