package mesh

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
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

// A Tester's renderer is never accelerated, so render only exercises the
// fallback; renderFull draws the animated shader directly, which also catches a
// uniform name that does not match the shader.
func render(t *testing.T, p Props, children ...func()) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { MeshGradient(p, children...) }, p.Width, p.Height)
	return tt.Image()
}

func renderFull(t *testing.T, p Props, phase float64) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(p.Width), s.Height(p.Height)).Draw(func(pt *ui.Painter, r ui.Rect) {
			paintFull(pt, r, p, phase)
		})
	}, p.Width, p.Height)
	return tt.Image()
}

func TestGradientFillsItsBox(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 64
	img := render(t, p)

	if a := at(img, 48, 32)[3]; a != 255 {
		t.Fatalf("the centre is not opaque: %v", at(img, 48, 32))
	}
	if n := distinct(img); n < 20 {
		t.Errorf("only %d colours: the gradient is not drawing its blobs", n)
	}
}

func TestColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	original := render(t, p)
	p.Color0, p.Color1, p.Color2, p.Color3 = "#ff0000", "#00ff00", "#0000ff", "#ffff00"
	custom := render(t, p)
	if !differ(original, custom) {
		t.Error("the colours changed nothing")
	}
}

func TestFullShaderDraws(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	if got := at(renderFull(t, p, 0.3), 32, 32); got[3] != 255 {
		t.Errorf("the full shader did not draw an opaque pixel: %v", got)
	}
}

func TestTimeChangesThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	if !differ(renderFull(t, p, 0), renderFull(t, p, 5)) {
		t.Error("the gradient did not change over time")
	}
}

func TestNoiseAndContrastChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	base := renderFull(t, p, 1)
	p.Noise = 0.8
	if !differ(base, renderFull(t, p, 1)) {
		t.Error("Noise changed nothing")
	}
	p = DefaultProps()
	p.Width, p.Height = 64, 64
	p.Contrast = 2
	if !differ(base, renderFull(t, p, 1)) {
		t.Error("Contrast changed nothing")
	}
}

func TestChildrenDrawOver(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 64
	img := render(t, p, func() {
		ui.Box().Style(s.Width(8), s.Height(8), s.Background(s.RGB(255, 0, 0)))
	})
	c := at(img, 48, 32)
	if c[0] < 200 || c[1] > 60 || c[2] > 60 {
		t.Errorf("the child did not draw in the centre: %v", c)
	}
}
