package flexibuttonconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{CollapsedWidth: 5, ExpandedWidth: 10, BackgroundColor: "nope", Speed: 99})
	if p.CollapsedWidth != 24 || p.ExpandedWidth != 48 || p.BackgroundColor != "#3a3f4b" || p.Speed != 10 {
		t.Errorf("fields not clamped: %+v", p)
	}
	p = Normalize(Props{CollapsedWidth: 60, ExpandedWidth: 50})
	if p.ExpandedWidth < p.CollapsedWidth {
		t.Errorf("expanded width below collapsed: %+v", p)
	}
}

func TestInterpolation(t *testing.T) {
	d := Defaults()
	if Width(0, d) != 40 || Width(1, d) != 120 || Width(0.5, d) != 80 {
		t.Errorf("width = %v %v %v", Width(0, d), Width(1, d), Width(0.5, d))
	}
	if IconScale(0) != 1 || IconScale(1) != 0.8 {
		t.Error("icon scale is wrong")
	}
	if IconAlpha(0) != 1 || IconAlpha(0.3) != 0 || IconAlpha(1) != 0 {
		t.Error("icon alpha is wrong")
	}
	if TextAlpha(0) != 0 || TextAlpha(1) != 1 {
		t.Error("text alpha is wrong")
	}
	if TextScale(0) != 0.8 || TextScale(1) != 1 {
		t.Error("text scale is wrong")
	}
}
