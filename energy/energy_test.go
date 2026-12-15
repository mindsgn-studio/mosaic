package energy

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func render(t *testing.T, p Props) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { Orb(p) }, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

// A Tester's renderer is never accelerated, so render draws one still frame;
// renderPhase calls the shader at another phase.
func renderPhase(t *testing.T, p Props, phase float64) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		// A black background makes a transparent pixel of the shader black.
		ui.Box().Style(s.Width(p.Width), s.Height(p.Height), s.Background(s.RGB(0, 0, 0))).Draw(func(pt *ui.Painter, r ui.Rect) {
			paintOrb(pt, r, p, phase)
		})
	}, p.Width, p.Height)
	return tt.Image()
}

func distinct(img *image.RGBA) int {
	seen := map[[4]uint8]bool{}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			seen[at(img, x, y)] = true
		}
	}
	return len(seen)
}

func differ(a, b *image.RGBA) bool {
	for y := 0; y < a.Rect.Dy(); y++ {
		for x := 0; x < a.Rect.Dx(); x++ {
			if at(a, x, y) != at(b, x, y) {
				return true
			}
		}
	}
	return false
}

func TestOrbDrawsAGlow(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 120, 120
	img := render(t, p)

	if c := at(img, 60, 60); c == [4]uint8{255, 255, 255, 255} {
		t.Fatalf("the centre is not drawn: %v", c)
	}
	if n := distinct(img); n < 20 {
		t.Errorf("only %d colours: the orb is not drawing its glow", n)
	}
	// The orb is round: the far corner is outside both the glow and the rim.
	if c := at(img, 2, 2); c != [4]uint8{255, 255, 255, 255} {
		t.Errorf("the corner is drawn: %v", c)
	}
}

func TestColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 96
	original := render(t, p)
	p.Color0, p.Color1, p.Color2 = "#ff0000", "#00ff00", "#0000ff"
	custom := render(t, p)
	if !differ(original, custom) {
		t.Error("the colours changed nothing")
	}
}

func TestGlowRadiusChangesThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 96
	// A pixel about half a height from the centre: inside a 0.9 glow, outside
	// a 0.3 one.
	p.GlowRadius = 0.3
	tight := at(render(t, p), 72, 48)
	p.GlowRadius = 0.9
	wide := at(render(t, p), 72, 48)
	if tight == wide {
		t.Errorf("GlowRadius changed nothing: %v", tight)
	}
}

func TestIntensityChangesThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 96
	p.Intensity = 0.5
	dim := render(t, p)
	p.Intensity = 3
	bright := render(t, p)
	if !differ(dim, bright) {
		t.Error("Intensity changed nothing")
	}
}

func TestTimeChangesThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 96
	if !differ(renderPhase(t, p, 0), renderPhase(t, p, 2)) {
		t.Error("the orb did not change over time")
	}
}

func TestWideBoxKeepsTheOrbRound(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 240, 80
	img := render(t, p)
	// Centred: the middle of the box is drawn...
	if at(img, 120, 40) == [4]uint8{255, 255, 255, 255} {
		t.Error("the centre is not drawn")
	}
	// ...and the far edges, more than a height away, are not.
	if at(img, 2, 40) != [4]uint8{255, 255, 255, 255} {
		t.Errorf("the far edge is drawn: %v", at(img, 2, 40))
	}
}
