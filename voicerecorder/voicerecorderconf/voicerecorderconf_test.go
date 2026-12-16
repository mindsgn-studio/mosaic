package voicerecorderconf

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
		Height: 1, BarWidth: 0, BarSpacing: 99, MinDuration: 50, MaxDuration: 10,
		Accent: "nope", AccentInk: "#zzz", LabelColor: "nope", SecondaryColor: "#123456",
	})
	if p.Height != 44 || p.BarWidth != 1 || p.BarSpacing != 20 || p.MaxDuration != 10 || p.MinDuration != 10 {
		t.Errorf("not clamped: %+v", p)
	}
	if p.Accent != Defaults().Accent || p.AccentInk != Defaults().AccentInk {
		t.Errorf("bad colours kept: %+v", p)
	}
	if p.LabelColor != "" || p.SecondaryColor != "#123456" {
		t.Errorf("optional colours wrong: %+v", p)
	}
}

func TestFormatTime(t *testing.T) {
	cases := map[float64]string{0: "0:00", 7.9: "0:07", 62: "1:02", 754: "12:34", 3727: "1:02:07", -3: "0:00"}
	for in, want := range cases {
		if got := FormatTime(in); got != want {
			t.Errorf("FormatTime(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestLevelAndPeak(t *testing.T) {
	if Level(nil) != 0 || Peak(nil) != 0 {
		t.Error("an empty chunk is silent")
	}
	quiet := []float32{0.01, -0.01, 0.01, -0.01}
	loud := []float32{0.8, -0.8, 0.8, -0.8}
	if Level(quiet) >= Level(loud) {
		t.Error("a quiet chunk should be quieter than a loud one")
	}
	if got := Level(loud); got < 0.99 {
		t.Errorf("loud level = %v, want about 1", got)
	}
	if got := Peak([]float32{0.2, -0.7, 0.3}); math.Abs(got-0.7) > 1e-6 {
		t.Errorf("peak = %v, want 0.7", got)
	}
}

func TestDownsample(t *testing.T) {
	in := []float64{0.1, 0.9, 0.2, 0.8, 0.3, 0.4}
	got := Downsample(in, 3)
	want := []float64{0.9, 0.8, 0.4}
	if len(got) != len(want) {
		t.Fatalf("Downsample = %v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("Downsample[%d] = %v, want %v", i, got[i], want[i])
		}
	}
	short := Downsample(in, 10)
	if len(short) != len(in) || short[0] != in[0] {
		t.Errorf("a short slice should be copied: %v", short)
	}
	short[0] = 99
	if in[0] == 99 {
		t.Error("Downsample aliased its input")
	}
	if Downsample(in, 0) != nil {
		t.Error("zero buckets is nil")
	}
}

func TestBars(t *testing.T) {
	if got := Bars(100, 3, 2); got != 20 {
		t.Errorf("Bars = %v, want 20", got)
	}
	if got := Bars(0, 3, 2); got != 0 {
		t.Errorf("no width, no bars: %v", got)
	}
	if got := Bars(10, 0, 2); got != 0 {
		t.Errorf("no bar width, no bars: %v", got)
	}
}
