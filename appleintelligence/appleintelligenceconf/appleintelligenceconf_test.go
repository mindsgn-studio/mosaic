package appleintelligenceconf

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
		Width: -5, Height: 99999, Speed: 99, Intensity: 3, WaveSpeed: 999,
		WaveStrength: -2, WaveOriginX: 2, WaveOriginY: -1, NoiseScale: 0,
		NoiseSpeed: 0, NoiseStrength: 9, GlowSpeed: 20, GlowSaturation: 5,
		GlowLightness: -1, ShimmerAmount: 8, ShimmerSpeed: -3, BorderMargin: -4,
		BorderSpread: 999, BorderRadius: 1, Color1: "nope",
	})
	d := Defaults()
	if p.Width != d.Width || p.Height != 4096 {
		t.Errorf("size not clamped: %+v", p)
	}
	if p.Speed != 10 || p.Intensity != 1 || p.WaveSpeed != 50 || p.WaveStrength != 0 {
		t.Errorf("first ranges not clamped: %+v", p)
	}
	if p.WaveOriginX != 1 || p.WaveOriginY != 0 || p.NoiseScale != 0.1 || p.NoiseSpeed != 0.1 {
		t.Errorf("wave/noise ranges not clamped: %+v", p)
	}
	if p.NoiseStrength != 2 || p.GlowSpeed != 5 || p.GlowSaturation != 1 || p.GlowLightness != 0 {
		t.Errorf("glow ranges not clamped: %+v", p)
	}
	if p.ShimmerAmount != 2 || p.ShimmerSpeed != 0 || p.BorderMargin != 0 || p.BorderSpread != 200 || p.BorderRadius != 8 {
		t.Errorf("shimmer/border ranges not clamped: %+v", p)
	}
	if p.Color1 != "" {
		t.Errorf("invalid colour should reset to auto: %+v", p)
	}
}

func TestPalette(t *testing.T) {
	p := Defaults()
	if _, _, _, custom := Palette(p); custom {
		t.Fatal("default palette should use the HSL rainbow")
	}
	p.Color2 = "#00ff00"
	c0, c1, c2, custom := Palette(p)
	if !custom {
		t.Fatal("a set colour should enable the custom palette")
	}
	w0, _ := kit.ParseHex("#ff2d55")
	w1, _ := kit.ParseHex("#af52de")
	w2, _ := kit.ParseHex("#00ff00")
	if c0 != w0 || c1 != w1 || c2 != w2 {
		t.Errorf("Palette = %v %v %v", c0, c1, c2)
	}
}
