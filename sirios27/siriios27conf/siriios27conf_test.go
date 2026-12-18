package siriios27conf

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
	p := Normalize(Props{Width: -5, Height: 99999, Speed: 99, Level: 2, Amplitude: 9, Thickness: 0, StrandCount: 20, HueShift: -4, Exposure: 0, Color0: "nope"})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.Speed != 10 || p.Level != 1 || p.Amplitude != 3 || p.Thickness != 0.1 || p.StrandCount != 8 || p.HueShift != -1 || p.Exposure != 0.1 {
		t.Errorf("ranges not clamped: %+v", p)
	}
	if p.Color0 != "" {
		t.Errorf("invalid colour should reset to auto: %+v", p)
	}
}

func TestPalette(t *testing.T) {
	p := Defaults()
	if _, _, _, custom := Palette(p); custom {
		t.Fatal("default palette should use the rainbow spectrum")
	}
	p.Color0 = "#ff0000"
	c0, c1, c2, custom := Palette(p)
	if !custom {
		t.Fatal("a set colour should enable the custom palette")
	}
	want0, _ := kit.ParseHex("#ff0000")
	want1, _ := kit.ParseHex("#0072ff")
	want2, _ := kit.ParseHex("#00ffa3")
	if c0 != want0 || c1 != want1 || c2 != want2 {
		t.Errorf("Palette = %v %v %v", c0, c1, c2)
	}
}
