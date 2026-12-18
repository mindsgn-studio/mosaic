package curvedmarqueeconf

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
		Speed: 99999, Curve: -99999, Direction: "up", TextColor: "nope",
		FontSize: 1, Copies: 999,
	})
	d := Defaults()
	if p.Text != d.Text {
		t.Errorf("empty text did not fall back: %q", p.Text)
	}
	if p.Speed != 5000 || p.Curve != -2000 || p.Direction != "left" || p.TextColor != d.TextColor || p.FontSize != 8 || p.Copies != 200 {
		t.Errorf("ranges not clamped: %+v", p)
	}
	if got := Normalize(Props{Text: "x", Direction: "right", Speed: 1, Curve: 1, TextColor: "#fff", FontSize: 10, Copies: 1}); got.Direction != "right" {
		t.Errorf("right direction lost: %+v", got)
	}
}

func TestNormalizeText(t *testing.T) {
	if got := NormalizeText("hello  "); got != "hello\u00A0" {
		t.Errorf("NormalizeText = %q", got)
	}
	if got := NormalizeText("hello\u00A0"); got != "hello\u00A0" {
		t.Errorf("NormalizeText nbsp = %q", got)
	}
	if got := NormalizeText("hello"); got != "hello\u00A0" {
		t.Errorf("NormalizeText plain = %q", got)
	}
}

func TestUTF16LenAndSpacing(t *testing.T) {
	if got := UTF16Len("🤍"); got != 2 {
		t.Errorf("UTF16Len emoji = %d, want 2", got)
	}
	if got := UTF16Len("abc"); got != 3 {
		t.Errorf("UTF16Len abc = %d, want 3", got)
	}
	if got := Spacing("abc", 100); got != 1200 {
		t.Errorf("Spacing = %v, want 1200", got)
	}
}

func TestCopies(t *testing.T) {
	if got := Copies("abc", 100, 50); got != 50 {
		t.Errorf("Copies = %d, want 50", got)
	}
	if got := Copies("abc", 100, 1); got != 4 {
		t.Errorf("Copies minimum = %d, want 4", got)
	}
}

func TestAdvanceOffsetWraps(t *testing.T) {
	if got := AdvanceOffset(0, 500, 0.1, 1000, "left"); math.Abs(got+50) > 1e-9 {
		t.Errorf("left offset = %v, want -50", got)
	}
	if got := AdvanceOffset(-950, 500, 0.2, 1000, "left"); math.Abs(got+50) > 1e-9 {
		t.Errorf("left wrap = %v, want -50", got)
	}
	if got := AdvanceOffset(0, 500, 0.1, 1000, "right"); math.Abs(got+950) > 1e-9 {
		t.Errorf("right offset = %v, want -950", got)
	}
	if got := AdvanceOffset(-950, 500, 0.1, 1000, "right"); math.Abs(got+900) > 1e-9 {
		t.Errorf("right wrap = %v, want -900", got)
	}
}

func TestPath(t *testing.T) {
	p := NewPath(-500)
	if p.Length() <= 0 {
		t.Fatal("path has no length")
	}
	x, y, angle := p.At(0)
	if math.Abs(x-PathStartX) > 1e-6 || math.Abs(y-PathY) > 1e-6 {
		t.Errorf("path start = (%v, %v)", x, y)
	}
	if angle >= 0 {
		t.Errorf("path start should head up-right, angle = %v", angle)
	}
	x, y, _ = p.At(p.Length())
	if math.Abs(x-PathEndX) > 1e-6 || math.Abs(y-PathY) > 1e-6 {
		t.Errorf("path end = (%v, %v)", x, y)
	}
	// The default curve arches upward, so the middle is above the endpoints.
	x, y, _ = p.At(p.Length() / 2)
	if y >= PathY {
		t.Errorf("path middle y = %v, want above %v", y, PathY)
	}
	if x <= 0 || x >= ViewBoxWidth {
		t.Errorf("path middle x = %v, want inside the viewBox", x)
	}
}
