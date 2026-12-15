package energyconf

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

func TestNormalizeResetsSize(t *testing.T) {
	d := Defaults()
	for _, p := range []Props{
		{Width: 0, Height: 0},
		{Width: -5, Height: -1},
		{Width: 99999, Height: 99999},
	} {
		got := Normalize(p)
		if p.Width > 0 {
			if got.Width != 4096 || got.Height != 4096 {
				t.Errorf("Normalize(%+v) = %+v, want both 4096", p, got)
			}
			continue
		}
		if got.Width != d.Width || got.Height != d.Height {
			t.Errorf("Normalize(%+v) = %+v, want the defaults", p, got)
		}
	}
}

func TestNormalizeClampsNumbers(t *testing.T) {
	p := Normalize(Props{Speed: 99, Intensity: -1, GlowRadius: 42})
	if p.Speed != 10 {
		t.Errorf("Speed = %v, want 10", p.Speed)
	}
	if p.Intensity != 0 {
		t.Errorf("Intensity = %v, want 0", p.Intensity)
	}
	if p.GlowRadius != 1 {
		t.Errorf("GlowRadius = %v, want 1", p.GlowRadius)
	}
}

func TestNormalizeFallsBackColors(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{Color0: "nope", Color1: "#12345", Color2: ""})
	if p.Color0 != d.Color0 {
		t.Errorf("Color0 = %q, want %q", p.Color0, d.Color0)
	}
	if p.Color1 != p.Color0 || p.Color2 != p.Color0 {
		t.Errorf("Color1 and Color2 should fall back to Color0: %+v", p)
	}
	p = Normalize(Props{Color0: "#ff0000", Color1: "#00ff00", Color2: "#0000ff"})
	if p.Color0 != "#ff0000" || p.Color1 != "#00ff00" || p.Color2 != "#0000ff" {
		t.Errorf("valid colours changed: %+v", p)
	}
}

func TestColors(t *testing.T) {
	p := Defaults()
	c0, c1, c2 := Colors(p)
	w0, _ := kit.ParseHex(p.Color0)
	w1, _ := kit.ParseHex(p.Color1)
	w2, _ := kit.ParseHex(p.Color2)
	if c0 != w0 || c1 != w1 || c2 != w2 {
		t.Errorf("Colors = %v %v %v, want %v %v %v", c0, c1, c2, w0, w1, w2)
	}
}
