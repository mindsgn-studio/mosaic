package animatedchipconf

import "testing"

func TestNormalizeKeepsDefaults(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{
		ActiveColor: "nope", InactiveColor: "nope", LabelColor: "nope",
		Selected: 9, Gap: -2, Speed: 99,
	})
	d := Defaults()
	if p.Label0 != d.Label0 || p.Label1 != d.Label1 || p.Label2 != d.Label2 {
		t.Errorf("empty labels did not fall back: %+v", p)
	}
	if p.ActiveColor != d.ActiveColor || p.InactiveColor != d.InactiveColor || p.LabelColor != d.LabelColor {
		t.Errorf("bad colours not reset: %+v", p)
	}
	if p.Selected != 3 || p.Gap != 0 || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestLabelsAndSelected(t *testing.T) {
	p := Normalize(Props{Label0: "One", Label2: "Three", Selected: 3})
	got := Labels(p)
	if len(got) != 2 || got[0] != "One" || got[1] != "Three" {
		t.Errorf("Labels = %v", got)
	}
	if i := SelectedIndex(p); i != 1 {
		t.Errorf("SelectedIndex = %d, want 1", i)
	}
}

func TestWidthAndLabel(t *testing.T) {
	if Width(0, 80) != Collapsed {
		t.Errorf("collapsed width = %v", Width(0, 80))
	}
	if Width(1, 80) != Collapsed+LabelGap+80 {
		t.Errorf("expanded width = %v", Width(1, 80))
	}
	if LabelAlpha(0.2) != 0 || LabelAlpha(1) != 1 || LabelOffset(0) != -LabelShift || LabelOffset(1) != 0 {
		t.Error("label fade or travel is wrong")
	}
}
