package statusduoconf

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
	p := Normalize(Props{Size: 20, Color: "nope", Speed: 99, LoopDelay: 99999})
	d := Defaults()
	if p.Size != 80 || p.Color != d.Color || p.AccessibilityLabel != d.AccessibilityLabel {
		t.Errorf("fields not defaulted: %+v", p)
	}
	if p.Speed != 10 || p.LoopDelay != 10000 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestProgress(t *testing.T) {
	pr := Defaults()
	if got := Progress(0, pr); got != 0 {
		t.Errorf("start = %v", got)
	}
	if got := Progress(1.6, pr); math.Abs(got-0.5) > 1e-9 {
		t.Errorf("half = %v", got)
	}
	if got := Progress(TimelineLength+0.533, pr); got != 0 {
		t.Errorf("looped = %v, want 0", got)
	}
	pr.Reverse = true
	if got := Progress(TimelineLength+0.2, pr); got != 1 {
		t.Errorf("reverse hold = %v, want 1", got)
	}
	pr.AutoPlay = false
	if got := Progress(2, pr); got != 0 {
		t.Errorf("autoPlay off = %v", got)
	}
}

func TestPoses(t *testing.T) {
	if p := SignalPoseAt(0, 0); p.CX != SignalFirstX || p.Height != 44 {
		t.Errorf("signal start = %+v", p)
	}
	slot := 120 * math.Pi / 180
	wantX := RingX + RingRadius*math.Cos(slot)
	wantY := RingY + RingRadius*math.Sin(slot)
	if p := SignalPoseAt(0, TimelineLength); math.Abs(p.CX-wantX) > 1e-6 || math.Abs(p.CY-wantY) > 1e-6 {
		t.Errorf("signal end = %+v, want %v %v", p, wantX, wantY)
	}
	if p := WifiPoseAt(0); p.CX != WifiStartX || p.Scale != 1 {
		t.Errorf("wifi start = %+v", p)
	}
	if p := WifiPoseAt(TimelineLength); math.Abs(p.CX-RingX) > 1e-6 || math.Abs(p.Scale-WifiEndScale) > 1e-6 {
		t.Errorf("wifi end = %+v", p)
	}
	if p := BatteryPoseAt(0); p.CX != BatteryStartX || p.Width != BatteryStartW || p.Height != BatteryHeight {
		t.Errorf("battery start = %+v", p)
	}
	if p := BatteryPoseAt(TimelineLength); math.Abs(p.CX-BatteryEndX) > 1e-6 || math.Abs(p.Width-BatteryEndW) > 1e-6 {
		t.Errorf("battery end = %+v", p)
	}
	arc := ArcPoseAt(TimelineLength)
	if arc.Length < 300 {
		t.Errorf("arc end length = %v", arc.Length)
	}
	if curves := TraceArc(arc); len(curves) == 0 {
		t.Error("arc has no curves")
	}
}
