package chromeconf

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
	p := Normalize(Props{BorderRadius: -5, Variant: 9, BaseOpacity: 2, Intensity: 99, Grain: -1, Speed: 99})
	if p.BorderRadius != 0 {
		t.Errorf("BorderRadius = %v, want 0", p.BorderRadius)
	}
	if p.Variant != 3 {
		t.Errorf("Variant = %v, want 3", p.Variant)
	}
	if p.BaseOpacity != 1 {
		t.Errorf("BaseOpacity = %v, want 1", p.BaseOpacity)
	}
	if p.Intensity != 4 {
		t.Errorf("Intensity = %v, want 4", p.Intensity)
	}
	if p.Grain != 0 {
		t.Errorf("Grain = %v, want 0", p.Grain)
	}
	if p.Speed != 10 {
		t.Errorf("Speed = %v, want 10", p.Speed)
	}
	if p := Normalize(Props{Variant: -2}); p.Variant != 0 {
		t.Errorf("Variant = %v, want 0", p.Variant)
	}
}

func TestNormalizeResetsBadColors(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{AccentColor: "nope", BaseColor: "#12345"})
	if p.AccentColor != d.AccentColor || p.BaseColor != d.BaseColor {
		t.Errorf("colours not reset: %+v", p)
	}
	if p := Normalize(Props{AccentColor: "#ff0000"}); p.AccentColor != "#ff0000" {
		t.Errorf("AccentColor = %q, want the valid %q", p.AccentColor, "#ff0000")
	}
}

func TestColors(t *testing.T) {
	p := Defaults()
	accent, base := Colors(p)
	wantAccent, _ := kit.ParseHex(p.AccentColor)
	wantBase, _ := kit.ParseHex(p.BaseColor)
	if accent != wantAccent || base != wantBase {
		t.Errorf("Colors = %v %v, want %v %v", accent, base, wantAccent, wantBase)
	}
}
