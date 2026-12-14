package orbconf

import (
	"testing"
	"time"
)

func TestParseHex(t *testing.T) {
	cases := []struct {
		in   string
		want RGB
		ok   bool
	}{
		{"#000000", RGB{0, 0, 0}, true},
		{"#ffffff", RGB{1, 1, 1}, true},
		{"#fff", RGB{1, 1, 1}, true},
		{"1a73f2", RGB{26.0 / 255, 115.0 / 255, 242.0 / 255}, true},
		{"#1a73f2cc", RGB{26.0 / 255, 115.0 / 255, 242.0 / 255}, true},
		{"#12", RGB{}, false},
		{"#gggggg", RGB{}, false},
		{"", RGB{}, false},
	}
	for _, c := range cases {
		got, err := ParseHex(c.in)
		if (err == nil) != c.ok {
			t.Errorf("ParseHex(%q) error = %v, want ok=%v", c.in, err, c.ok)
			continue
		}
		if c.ok && got != c.want {
			t.Errorf("ParseHex(%q) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestNormalizeClamps(t *testing.T) {
	p := Normalize(Props{Size: -5, Color: "nope", HighlightColor: "zzz",
		Speed: 99, Turbulence: -1, Detail: 0, Contrast: 100, EdgeSoftness: 7})
	d := Defaults()
	if p.Size != d.Size || p.Color != d.Color || p.HighlightColor != "" {
		t.Errorf("size/colours not reset: %+v", p)
	}
	if p.Speed != 10 || p.Turbulence != 0 || p.Detail != 1 || p.Contrast != 4 || p.EdgeSoftness != 1 {
		t.Errorf("ranges not clamped: %+v", p)
	}
}

func TestNormalizeKeepsValidProps(t *testing.T) {
	d := Defaults()
	if got := Normalize(d); got != d {
		t.Errorf("Normalize(Defaults()) = %+v, want %+v", got, d)
	}
}

func TestHighlightDerivedFromColor(t *testing.T) {
	base, hl := Colors(Normalize(Defaults()))
	for i := range base {
		if hl[i] < base[i] {
			t.Errorf("derived highlight %v is darker than base %v", hl, base)
		}
	}
}

func TestClock(t *testing.T) {
	var c Clock
	t0 := time.Unix(1000, 0)
	if got := c.Advance(t0, 1, false); got != 0 {
		t.Fatalf("first Advance = %v, want 0", got)
	}
	if got := c.Advance(t0.Add(50*time.Millisecond), 2, false); got < 0.0999 || got > 0.1001 {
		t.Errorf("50ms at speed 2 = %v, want 0.1", got)
	}
	before := c.phase
	if got := c.Advance(t0.Add(100*time.Millisecond), 2, true); got != before {
		t.Errorf("paused clock moved: %v -> %v", before, got)
	}
	// A 10 s stall counts for MaxStep only: no jump after a hidden window.
	got := c.Advance(t0.Add(10*time.Second), 1, false)
	if got-before > MaxStep.Seconds()+1e-9 {
		t.Errorf("stall jumped the phase by %v", got-before)
	}
}
