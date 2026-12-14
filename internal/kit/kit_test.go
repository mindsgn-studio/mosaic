package kit

import (
	"math"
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

func TestMix(t *testing.T) {
	if got := Mix(RGB{0, 0, 0}, RGB{1, 1, 1}, 0.5); got != (RGB{0.5, 0.5, 0.5}) {
		t.Errorf("Mix half = %v", got)
	}
}

func TestClamp(t *testing.T) {
	if Clamp(5, 0, 1) != 1 || Clamp(-5, 0, 1) != 0 || Clamp(0.5, 0, 1) != 0.5 {
		t.Error("Clamp does not limit to the range")
	}
	if Clamp(math.NaN(), 2, 3) != 2 {
		t.Error("Clamp(NaN) should be the lower bound")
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
	got := c.Advance(t0.Add(10*time.Second), 1, false)
	if got-before > MaxStep.Seconds()+1e-9 {
		t.Errorf("stall jumped the phase by %v", got-before)
	}
}
