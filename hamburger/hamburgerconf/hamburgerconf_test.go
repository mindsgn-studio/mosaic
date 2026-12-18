package hamburgerconf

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
	p := Normalize(Props{Progress: 2, Size: 5, Color: "nope", StrokeWidth: 100, LineWidth: 900, LineGap: 400, Speed: 99})
	if p.Progress != 1 || p.Size != 24 || p.Color != "#000000" || p.StrokeWidth != 40 ||
		p.LineWidth != 400 || p.LineGap != 200 || p.Speed != 10 {
		t.Errorf("fields not clamped: %+v", p)
	}
}

func TestDerivedLines(t *testing.T) {
	d := Defaults()
	if math.Abs(Stroke(d)-54*0.04) > 1e-9 {
		t.Errorf("stroke = %v", Stroke(d))
	}
	if math.Abs(LineWidth(d)-54*0.75) > 1e-9 {
		t.Errorf("line width = %v", LineWidth(d))
	}
	if math.Abs(LineGap(d)-54*0.25) > 1e-9 {
		t.Errorf("line gap = %v", LineGap(d))
	}
	custom := d
	custom.StrokeWidth, custom.LineWidth, custom.LineGap = 4, 30, 10
	if Stroke(custom) != 4 || LineWidth(custom) != 30 || LineGap(custom) != 10 {
		t.Error("explicit values should win")
	}
}

func TestProgressGeometry(t *testing.T) {
	d := Defaults()
	if TopOffset(d) != -13.5 || BottomOffset(d) != 13.5 || TopAngle(d) != 0 || BottomAngle(d) != 0 || MiddleAlpha(d) != 1 {
		t.Error("closed geometry is wrong")
	}
	open := d
	open.Progress = 1
	if TopOffset(open) != 0 || BottomOffset(open) != 0 || TopAngle(open) != 45 || BottomAngle(open) != -45 || MiddleAlpha(open) != 0 {
		t.Error("open geometry is wrong")
	}
	if Blur(0) != 0 || Blur(0.3) != 2.5 || Blur(0.6) != 9.5 || Blur(1) != 0 {
		t.Error("blur curve is wrong")
	}
	if Blur(0.15) != 1.25 {
		t.Errorf("blur midpoint = %v", Blur(0.15))
	}
}
