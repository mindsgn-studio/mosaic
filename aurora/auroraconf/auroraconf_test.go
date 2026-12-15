package auroraconf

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
	p := Normalize(Props{Speed: 99, Intensity: -1, WaveDirectionX: 100, WaveDirectionY: -100})
	if p.Speed != 10 {
		t.Errorf("Speed = %v, want 10", p.Speed)
	}
	if p.Intensity != 0 {
		t.Errorf("Intensity = %v, want 0", p.Intensity)
	}
	if p.WaveDirectionX != 20 || p.WaveDirectionY != -20 {
		t.Errorf("WaveDirection = (%v, %v), want (20, -20)", p.WaveDirectionX, p.WaveDirectionY)
	}
}

func TestNormalizeResetsBadColors(t *testing.T) {
	d := Defaults()
	p := Normalize(Props{
		AuroraColor0: "nope", AuroraColor1: "#12345", AuroraColor2: "",
		SkyTop: "zzz", SkyBottom: "#000",
	})
	if p.AuroraColor0 != d.AuroraColor0 || p.AuroraColor1 != d.AuroraColor1 || p.AuroraColor2 != d.AuroraColor2 {
		t.Errorf("aurora colours not reset: %+v", p)
	}
	if p.SkyTop != d.SkyTop {
		t.Errorf("SkyTop = %q, want %q", p.SkyTop, d.SkyTop)
	}
	if p.SkyBottom != "#000" {
		t.Errorf("SkyBottom = %q, want the valid %q", p.SkyBottom, "#000")
	}
}

func TestColors(t *testing.T) {
	p := Defaults()
	c0, c1, c2 := AuroraColors(p)
	top, bottom := SkyColors(p)
	want0, _ := kit.ParseHex(p.AuroraColor0)
	want1, _ := kit.ParseHex(p.AuroraColor1)
	want2, _ := kit.ParseHex(p.AuroraColor2)
	wantTop, _ := kit.ParseHex(p.SkyTop)
	wantBottom, _ := kit.ParseHex(p.SkyBottom)
	if c0 != want0 || c1 != want1 || c2 != want2 {
		t.Errorf("AuroraColors = %v %v %v, want %v %v %v", c0, c1, c2, want0, want1, want2)
	}
	if top != wantTop || bottom != wantBottom {
		t.Errorf("SkyColors = %v %v, want %v %v", top, bottom, wantTop, wantBottom)
	}
}
