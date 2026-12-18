package themedtoggleconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Size: -1, Duration: 1, Color: "nope", StrokeWidth: 20, Speed: 99})
	d := Defaults()
	if p.Size != d.Size || p.Color != d.Color {
		t.Errorf("size or colour not reset: %+v", p)
	}
	if p.Duration != 50 || p.StrokeWidth != 8 || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestEaseAndScales(t *testing.T) {
	if Ease(0) != 0 || Ease(1) != 1 {
		t.Error("ease endpoints are wrong")
	}
	if sun, moon := ShapeScale(0); sun != 1 || moon != 0 {
		t.Errorf("at 0: sun %v moon %v", sun, moon)
	}
	if sun, moon := ShapeScale(1); sun != 0 || moon != 1 {
		t.Errorf("at 1: sun %v moon %v", sun, moon)
	}
	if PathLength(0.5) != 0 || PathLength(1) != 1 {
		t.Error("path length is wrong")
	}
}
