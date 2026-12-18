package gooeyswitchconf

import (
	"math"
	"testing"
)

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{
		Size: 10, InactiveColor: "nope", ActiveColor: "nope", TrackColor: "nope", IconTint: "nope",
		ToggleThreshold: 2, Gooey: 200, StretchX: 5, SquishY: 0.1, SideBlobScale: 3,
		ConnectorHeight: 2, ConnectorOffset: 100, Speed: 99,
	})
	if p.Size != 80 || p.ToggleThreshold != 1 || p.Gooey != 100 || p.StretchX != 2 ||
		p.SquishY != 0.4 || p.SideBlobScale != 1.2 || p.ConnectorHeight != 0.8 ||
		p.ConnectorOffset != 40 || p.Speed != 10 {
		t.Errorf("fields not clamped: %+v", p)
	}
	if p.InactiveColor != "#9CA3AF" || p.ActiveColor != "#34D399" || p.TrackColor != "#1F2937" || p.IconTint != "#FFFFFF" {
		t.Errorf("bad colours not reset: %+v", p)
	}
}

func TestGeometry(t *testing.T) {
	d := Defaults()
	if rx, ry := MainRadii(0, d); math.Abs(rx-44) > 1e-9 || math.Abs(ry-44) > 1e-9 {
		t.Errorf("rest radii = %v %v", rx, ry)
	}
	if rx, _ := MainRadii(0.5, d); math.Abs(rx-44*1.18) > 1e-9 {
		t.Errorf("stretched rx = %v", rx)
	}
	if _, ry := MainRadii(0.5, d); math.Abs(ry-44*0.88) > 1e-9 {
		t.Errorf("squished ry = %v", ry)
	}
	// At rest the main blob sits at leftX = 56; bridge spans 56..56 = 0.
	if x, w, h := Bridge(0, 56, d); math.Abs(x-56) > 1e-9 || w != 0 || math.Abs(h-120*0.35*0.6) > 1e-9 {
		t.Errorf("bridge at rest = %v %v %v", x, w, h)
	}
	if x, w, _ := Bridge(0.25, 84, d); math.Abs(x-56) > 1e-9 || math.Abs(w-28) > 1e-9 {
		t.Errorf("bridge left half = %v %v", x, w)
	}
	if x, w, _ := Bridge(0.75, 116, d); math.Abs(x-116) > 1e-9 || math.Abs(w-28) > 1e-9 {
		t.Errorf("bridge right half = %v %v", x, w)
	}
	if dx, _, _ := IconTransform(0, d); math.Abs(dx+44) > 1e-9 {
		t.Errorf("icon dx at rest = %v", dx)
	}
	if op, sc := ActiveIcon(0.6); op != 0 || sc != 0.5 {
		t.Errorf("active icon at 0.6 = %v %v", op, sc)
	}
	if op, sc := InactiveIcon(0.4); op != 0 || sc != 0.5 {
		t.Errorf("inactive icon at 0.4 = %v %v", op, sc)
	}
}

func TestSpringSettles(t *testing.T) {
	pos, vel := 0.0, 0.0
	for i := 0; i < 600; i++ {
		pos, vel = SpringStep(pos, vel, 1, 1.0/60.0, 1)
	}
	if pos != 1 || vel != 0 {
		t.Errorf("spring did not settle: pos=%v vel=%v", pos, vel)
	}
	if p, v := SpringStep(0.2, 0, 1, 0, 1); p != 0.2 || v != 0 {
		t.Error("zero dt should not move the spring")
	}
}
