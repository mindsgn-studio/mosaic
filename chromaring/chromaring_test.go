package chromaring

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, p Props, children ...func()) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { ChromaRing(p, children...) }, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

// A Tester's renderer is never accelerated, so render only exercises the
// fallback; these tests call paintFull directly for the animated shader.
func renderFull(t *testing.T, p Props, phase float64) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		// The black background makes a transparent pixel of the ring black,
		// not the Tester's own window colour.
		ui.Box().Style(s.Width(p.Width), s.Height(p.Height), s.Background(s.RGB(0, 0, 0))).Draw(func(pt *ui.Painter, r ui.Rect) {
			paintFull(pt, r, p, phase)
		})
	}, p.Width, p.Height)
	return tt.Image()
}

func TestRingDrawsAroundItsContent(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 40
	p.BorderWidth = 6
	p.BorderRadius = 12
	img := render(t, p)

	// The band, a few DIPs in, is drawn: not the background and not the
	// window behind the component.
	band := at(img, 48, 2)
	if band == [4]uint8{255, 255, 255, 255} || band == at(img, 48, 20) {
		t.Fatalf("the ring band is not drawn: %v", band)
	}
	// The inside is the opaque background.
	if got := at(img, 48, 20); got != [4]uint8{10, 10, 10, 255} {
		t.Fatalf("the centre is not Background: %v", got)
	}
	// The corner is cut by the radius.
	flat := p
	flat.BorderRadius = 0
	if at(img, 0, 0) == at(render(t, flat), 0, 0) {
		t.Errorf("the corner looks the same with and without BorderRadius")
	}
}

func TestBackgroundChangesTheCentre(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	black := render(t, p)
	p.Background = "#ff0000"
	red := render(t, p)
	c := at(black, 32, 16)
	if got := at(red, 32, 16); got == c || got[0] <= c[0] {
		t.Errorf("the centre is unchanged by Background: %v -> %v", c, got)
	}
}

func TestBorderWidthChangesTheRing(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	p.BorderRadius = 10
	thin := render(t, p)
	p.BorderWidth = 10
	thick := render(t, p)
	if at(thin, 32, 5) == at(thick, 32, 5) {
		t.Error("a 10 DIP border did not change the pixel 5 DIPs in")
	}
}

func TestRadiusCutsTheCorner(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	p.BorderWidth = 6
	p.BorderRadius = 0
	square := render(t, p)
	p.BorderRadius = 16
	round := render(t, p)
	if at(square, 1, 1) == at(round, 1, 1) {
		t.Error("the corner looks the same with and without BorderRadius")
	}
}

func TestChildrenDrawInside(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 40
	p.BorderWidth = 4
	img := render(t, p, func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(255, 0, 0)))
	})
	c := at(img, 48, 20)
	if c[0] < 200 || c[1] > 60 || c[2] > 60 {
		t.Errorf("the child did not draw in the centre: %v", c)
	}
}

// TestFullShaderDraws runs the animated shader on the CPU interpreter, which
// catches a uniform name that does not match the shader.
func TestFullShaderDraws(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	p.BorderWidth = 8
	img := renderFull(t, p, 0.3)
	if got := at(img, 32, 3); got == [4]uint8{0, 0, 0, 255} {
		t.Error("the full shader drew nothing in the band")
	}
	if got := at(img, 32, 16); got != [4]uint8{0, 0, 0, 255} {
		t.Errorf("the full shader painted inside the ring: %v", got)
	}
}

func TestSpeedChangesNothingAtOnce(t *testing.T) {
	// Speed only scales the clock; the same phase draws the same pixels.
	p := DefaultProps()
	p.Width, p.Height = 64, 32
	p.BorderWidth = 8
	a := renderFull(t, p, 0.3)
	p.Speed = 4
	if b := renderFull(t, p, 0.3); !equal(a, b) {
		t.Error("Speed changed the picture at a fixed phase")
	}
}

func equal(a, b *image.RGBA) bool {
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
