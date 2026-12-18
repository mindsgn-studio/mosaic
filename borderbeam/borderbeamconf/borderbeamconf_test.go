package borderbeamconf

import (
	"math"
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
		Width: -1, Height: 10, Radius: 999, BorderWidth: 99, Glow: -2, Duration: 0,
		BeamLength: 0, Color0: "nope", Color5: "nope", Intensity: 99, Ambient: -1, Speed: 99,
	})
	d := Defaults()
	if p.Width != d.Width || p.Height != 48 || p.Radius != 200 || p.Label != d.Label {
		t.Errorf("size or label not defaulted: %+v", p)
	}
	if p.Color0 != d.Color0 || p.Color5 != d.Color5 {
		t.Errorf("bad colours not reset: %+v", p)
	}
	if p.BorderWidth != 20 || p.Glow != 0 || p.Duration != 0.1 || p.BeamLength != 0.02 || p.Intensity != 3 || p.Ambient != 0 || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestWindowAndPalette(t *testing.T) {
	if Fract(2.25) != 0.25 {
		t.Errorf("Fract = %v", Fract(2.25))
	}
	if Smoothstep(0, 1, 0) != 0 || Smoothstep(0, 1, 1) != 1 || math.Abs(Smoothstep(0, 1, 0.5)-0.5) > 1e-9 {
		t.Error("smoothstep is wrong")
	}
	if Window(0.5, 0.5, 0.25) != 1 {
		t.Errorf("beam centre = %v", Window(0.5, 0.5, 0.25))
	}
	if Window(0.0, 0.5, 0.25) != 0 {
		t.Errorf("beam away = %v", Window(0.0, 0.5, 0.25))
	}
	colors := []kit.RGB{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	if got := Palette(colors, 0); got != colors[0] {
		t.Errorf("palette start = %v", got)
	}
	if got := Palette(colors, 1); got != colors[2] {
		t.Errorf("palette end = %v", got)
	}
	if Arc(0.36) != 0.18 {
		t.Errorf("arc = %v", Arc(0.36))
	}
}

func TestPerimeter(t *testing.T) {
	pts := Perimeter(200, 100, 20, 96)
	if len(pts) != 97 {
		t.Fatalf("points = %d, want 97", len(pts))
	}
	if pts[0] != pts[len(pts)-1] {
		t.Error("perimeter is not closed")
	}
	for _, p := range pts {
		if p[0] < -1e-9 || p[0] > 200+1e-9 || p[1] < -1e-9 || p[1] > 100+1e-9 {
			t.Errorf("point outside the box: %v", p)
		}
	}
}
