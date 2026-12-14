package waveconf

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

func TestNormalizeClampsEveryNumber(t *testing.T) {
	p := Normalize(Props{
		Width: -5, Height: 99999, BorderRadius: -1, Iterations: 99, Scale: 0,
		WavelengthOffset: 0, WavelengthRange: -3, Speed: 99, TimeScale: -1,
		BorderWidth: -2, BorderGlow: 99, GlowRadius: -4, Brightness: 99,
	})
	d := Defaults()
	checks := []struct {
		name      string
		got, want float64
	}{
		{"Width", float64(p.Width), float64(d.Width)},
		{"Height", float64(p.Height), 4096},
		{"BorderRadius", p.BorderRadius, 0},
		{"Iterations", p.Iterations, 16},
		{"Scale", p.Scale, 0.1},
		{"WavelengthOffset", p.WavelengthOffset, 300},
		{"WavelengthRange", p.WavelengthRange, 0},
		{"Speed", p.Speed, 10},
		{"TimeScale", p.TimeScale, 0},
		{"BorderWidth", p.BorderWidth, 0},
		{"BorderGlow", p.BorderGlow, 4},
		{"GlowRadius", p.GlowRadius, 0},
		{"Brightness", p.Brightness, 3},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
}

func TestNormalizeResetsBadColours(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{BorderColor: "nope", Color0: "nope", Color1: "#fff", Color2: "also nope"})
	if p.BorderColor != d.BorderColor {
		t.Errorf("BorderColor = %q, want %q", p.BorderColor, d.BorderColor)
	}
	if p.Color0 != "" || p.Color2 != "" {
		t.Errorf("bad custom colours not cleared: %+v", p)
	}
	if p.Color1 != "#fff" {
		t.Errorf("good custom colour lost: %q", p.Color1)
	}
}

func TestPaletteNeedsAllThree(t *testing.T) {
	if _, _, _, ok := Palette(Defaults()); ok {
		t.Error("Palette with no custom colours is ok, want not ok")
	}
	if _, _, _, ok := Palette(Props{Color0: "#ff0000", Color1: "#00ff00"}); ok {
		t.Error("Palette with two colours is ok, want not ok")
	}
	c0, c1, c2, ok := Palette(Props{Color0: "#ff0000", Color1: "#00ff00", Color2: "#0000ff"})
	if !ok {
		t.Fatal("Palette with three colours is not ok")
	}
	for i, c := range []kit.RGB{c0, c1, c2} {
		want := kit.RGB{0, 0, 0}
		want[i] = 1
		if c != want {
			t.Errorf("colour %d = %v, want %v", i, c, want)
		}
	}
}
