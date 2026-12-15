package chromaringconf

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
	p := Normalize(Props{BorderRadius: 99999, BorderWidth: -2, Speed: 99})
	if p.BorderRadius != 2048 {
		t.Errorf("BorderRadius = %v, want 2048", p.BorderRadius)
	}
	if p.BorderWidth != 0 {
		t.Errorf("BorderWidth = %v, want 0", p.BorderWidth)
	}
	if p.Speed != 10 {
		t.Errorf("Speed = %v, want 10", p.Speed)
	}
	if p := Normalize(Props{BorderRadius: -999}); p.BorderRadius != -1 {
		t.Errorf("BorderRadius = %v, want the auto sentinel -1", p.BorderRadius)
	}
}

func TestNormalizeResetsBadColors(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{Base: "nope", Glow: "#12345", Background: ""})
	if p.Base != d.Base || p.Glow != d.Glow || p.Background != d.Background {
		t.Errorf("colours not reset: %+v", p)
	}
	if p := Normalize(Props{Base: "#ff0000"}); p.Base != "#ff0000" {
		t.Errorf("Base = %q, want the valid %q", p.Base, "#ff0000")
	}
}

func TestRadius(t *testing.T) {
	p := Defaults()
	p.Height = 56
	if got := Radius(p); got != 28 {
		t.Errorf("Radius(auto) = %v, want half the height, 28", got)
	}
	p.BorderRadius = 12
	if got := Radius(p); got != 12 {
		t.Errorf("Radius(12) = %v, want 12", got)
	}
	p.BorderRadius = 0
	if got := Radius(p); got != 0 {
		t.Errorf("Radius(0) = %v, want square corners", got)
	}
}

func TestInnerRadius(t *testing.T) {
	p := Defaults()
	p.Height, p.BorderWidth = 56, 2
	if got := InnerRadius(p); got != 26 {
		t.Errorf("InnerRadius = %v, want 26", got)
	}
	p.BorderWidth = 100
	if got := InnerRadius(p); got != 0 {
		t.Errorf("InnerRadius with a thick ring = %v, want 0", got)
	}
}

func TestRingColors(t *testing.T) {
	p := Defaults()
	base, glow := RingColors(p)
	wantBase, _ := kit.ParseHex(p.Base)
	wantGlow, _ := kit.ParseHex(p.Glow)
	if base != wantBase || glow != wantGlow {
		t.Errorf("RingColors = %v %v, want %v %v", base, glow, wantBase, wantGlow)
	}
}
