package elasticsliderconf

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
		Width: 20, Value: 200, Min: -5, Max: 50, Step: 0,
		TrackColor: "nope", FillColor: "nope", IconColor: "nope", Speed: 99,
	})
	if p.Width != 120 || p.Value != 50 || p.Min != -5 || p.Max != 50 || p.Step != 0.01 || p.Speed != 10 {
		t.Errorf("fields not clamped: %+v", p)
	}
	if p.TrackColor != "#9CA3AF" || p.FillColor != "#6B7280" || p.IconColor != "#6B7280" {
		t.Errorf("bad colours not reset: %+v", p)
	}
	p = Normalize(Props{Min: 10, Max: 5})
	if p.Max <= p.Min {
		t.Errorf("max did not move above min: %+v", p)
	}
}

func TestHelperMaths(t *testing.T) {
	if Decay(0) != 0 || Decay(-4) != 0 {
		t.Error("decay of zero or negative should be zero")
	}
	if got := Decay(80); math.Abs(got-80*math.Log(2)) > 1e-9 {
		t.Errorf("Decay(80) = %v", got)
	}
	pr := Defaults()
	if got := ValueForX(0, 200, pr); got != 0 {
		t.Errorf("ValueForX start = %v", got)
	}
	if got := ValueForX(200, 200, pr); got != 100 {
		t.Errorf("ValueForX end = %v", got)
	}
	if got := ValueForX(150, 200, pr); got != 75 {
		t.Errorf("ValueForX 3/4 = %v", got)
	}
	pr.IsStepped = true
	pr.Step = 10
	if got := ValueForX(74, 200, pr); got != 40 {
		t.Errorf("stepped ValueForX = %v", got)
	}
	if Fraction(50, Defaults()) != 0.5 {
		t.Error("fraction is wrong")
	}
	if math.Abs(TrackHeight(1)-6) > 1e-9 || math.Abs(TrackHeight(1.2)-12) > 1e-9 {
		t.Errorf("track height is wrong: %v %v", TrackHeight(1), TrackHeight(1.2))
	}
	if l, r := IconScale(1); l != 1.4 || r != 1 {
		t.Errorf("leading icon scale = %v %v", l, r)
	}
	if l, r := IconScale(-1); l != 1 || r != 1.4 {
		t.Errorf("trailing icon scale = %v %v", l, r)
	}
}
