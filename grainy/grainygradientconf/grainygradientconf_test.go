package grainygradientconf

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
		Speed: 99, Amplitude: -3, GrainIntensity: 7, GrainSize: 0, Brightness: -9,
	})
	d := Defaults()
	if p.Width != d.Width {
		t.Errorf("width = %v, want the default %v", p.Width, d.Width)
	}
	if p.Height != 4096 {
		t.Errorf("height = %v, want 4096", p.Height)
	}
	if p.Speed != 10 || p.Amplitude != 0 || p.GrainIntensity != 1 || p.GrainSize != 0.1 || p.Brightness != -1 {
		t.Errorf("numeric props not clamped: %+v", p)
	}
}

func TestNormalizeResetsBadColors(t *testing.T) {
	p := Normalize(Props{Color0: "nope", Color1: "#123456", Color4: "#zzz"})
	d := Defaults()
	if p.Color0 != d.Color0 {
		t.Errorf("Color0 = %q, want the default %q", p.Color0, d.Color0)
	}
	if p.Color1 != "#123456" {
		t.Errorf("Color1 = %q, want it kept", p.Color1)
	}
	if p.Color4 != "" {
		t.Errorf("Color4 = %q, want it cleared", p.Color4)
	}
}

func TestColorsSkipsEmptySlotsInOrder(t *testing.T) {
	d := Defaults()
	d.Color1 = ""
	d.Color4 = "#00ff00"
	got := Colors(d)
	want := []kit.RGB{
		must("#5b0bb5"), must("#fb923c"), must("#db2777"), must("#00ff00"),
	}
	if len(got) != len(want) {
		t.Fatalf("len(Colors) = %d, want %d", len(got), len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Colors()[%d] = %v, want %v", i, got[i], want[i])
		}
	}
}

func TestColorsFallsBackWhenAllEmpty(t *testing.T) {
	got := Colors(Props{})
	if len(got) != 1 {
		t.Fatalf("len(Colors) = %d, want 1", len(got))
	}
	if got[0] != must(Defaults().Color0) {
		t.Errorf("Colors()[0] = %v, want the default", got[0])
	}
}

func must(hex string) kit.RGB {
	c, err := kit.ParseHex(hex)
	if err != nil {
		panic(err)
	}
	return c
}
