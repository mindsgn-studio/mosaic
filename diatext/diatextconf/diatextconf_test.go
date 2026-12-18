package diatextconf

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
		Color0: "nope", Color1: "nope", Color2: "nope", Color3: "nope", Color4: "nope",
		BaseColor: "nope", Duration: 1, Delay: -1, LoopDelay: 99999, BandRatio: 5,
		FontSize: 1, Speed: 99,
	})
	d := Defaults()
	if p.Text != d.Text {
		t.Errorf("empty text did not fall back: %q", p.Text)
	}
	if p.Color0 != d.Color0 || p.Color1 != d.Color1 || p.Color2 != d.Color2 || p.Color3 != d.Color3 || p.Color4 != d.Color4 || p.BaseColor != d.BaseColor {
		t.Errorf("bad colours not reset: %+v", p)
	}
	if p.Duration != 50 || p.Delay != 0 || p.LoopDelay != 10000 || p.BandRatio != 1 || p.FontSize != 8 || p.Speed != 10 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestTextsAndKey(t *testing.T) {
	p := Props{Text: "one", Text2: "", Text3: "three"}
	got := Texts(p)
	if len(got) != 2 || got[0] != "one" || got[1] != "three" {
		t.Errorf("Texts = %v", got)
	}
	if TextKey(p) != "one\x00three" {
		t.Errorf("TextKey = %q", TextKey(p))
	}
	if got := Texts(Props{}); len(got) != 1 || got[0] != "" {
		t.Errorf("empty Texts = %v", got)
	}
}

func TestEasingEndpoints(t *testing.T) {
	if EaseInOutCubic(0) != 0 || EaseInOutCubic(1) != 1 || SwapEase(0) != 0 || SwapEase(1) != 1 {
		t.Fatal("easing endpoints are wrong")
	}
	if math.Abs(EaseInOutCubic(0.5)-0.5) > 1e-9 {
		t.Errorf("EaseInOutCubic(0.5) = %v", EaseInOutCubic(0.5))
	}
	if SwapEase(0.5) <= 0.5 {
		t.Errorf("SwapEase should rise fast, got %v", SwapEase(0.5))
	}
}

func TestGradientSampling(t *testing.T) {
	colors := []kit.RGB{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}}
	base := kit.RGB{0.5, 0.5, 0.5}
	if got, a := SampleGradient(colors, base, 100, 40, 20); a != 1 || got != base {
		t.Errorf("before band = %v, %v", got, a)
	}
	if got, a := SampleGradient(colors, base, 100, 40, 100); a != 1 || got != colors[0] {
		t.Errorf("band start = %v, %v", got, a)
	}
	if got, a := SampleGradient(colors, base, 100, 40, 120); a != 1 || got != colors[1] {
		t.Errorf("band middle = %v, %v", got, a)
	}
	if got, a := SampleGradient(colors, base, 100, 40, 140); a != 1 || got != colors[2] {
		t.Errorf("band end = %v, %v", got, a)
	}
	if _, a := SampleGradient(colors, base, 100, 40, 141); a != 0 {
		t.Errorf("after band alpha = %v, want 0", a)
	}
	if SweepStripWidth(100, 40) != 240 || SweepStartOffset(100, 40) != -140 {
		t.Error("strip geometry is wrong")
	}
}
