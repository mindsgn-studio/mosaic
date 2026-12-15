package unstable

import (
	"image"
	"testing"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/shader"
	"github.com/mindsgn-studio/mosaic/unstable/unstableconf"
)

func render(t *testing.T, p Props) *image.RGBA {
	t.Helper()
	tt := ui.NewTester(func() { Orb(p) }, p.Width, p.Height)
	return tt.Image()
}

// renderFull draws the animated shader directly: a Tester's renderer is never
// accelerated, so Orb alone only ever exercises the fallback.
func renderFull(t *testing.T, mod func(*Props)) *image.RGBA {
	t.Helper()
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	if mod != nil {
		mod(&p)
	}
	bg, c1, c2, c3 := unstableconf.Colors(p)
	tt := ui.NewTester(func() {
		ui.Box().Style(s.Width(p.Width), s.Height(p.Height)).Draw(func(pt *ui.Painter, r ui.Rect) {
			orbShader.Draw(pt, r, shader.Options{Uniforms: map[string]any{
				"Time":       0.3,
				"ColorShift": p.ColorShift,
				"Distortion": p.Intensity,
				"BgColor":    bg[:],
				"OrbColor1":  c1[:],
				"OrbColor2":  c2[:],
				"OrbColor3":  c3[:],
			}})
		})
	}, p.Width, p.Height)
	return tt.Image()
}

func at(img *image.RGBA, x, y int) [4]uint8 {
	o := img.PixOffset(x, y)
	return [4]uint8{img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3]}
}

// distinct counts the different colours in img.
func distinct(img *image.RGBA) int {
	seen := map[[4]uint8]bool{}
	for y := 0; y < img.Rect.Dy(); y++ {
		for x := 0; x < img.Rect.Dx(); x++ {
			seen[at(img, x, y)] = true
		}
	}
	return len(seen)
}

// differ reports whether two images have any pixel that differs.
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

func TestOrbDrawsASoftColourfulSphere(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 96, 96
	img := render(t, p)

	if centre := at(img, 48, 48); centre[3] == 0 {
		t.Fatalf("the centre pixel is transparent: %v", centre)
	}
	if n := distinct(img); n < 20 {
		t.Errorf("only %d colours: the orb is not drawing its shape", n)
	}
}

func TestColoursChangeThePicture(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	original := render(t, p)
	p.Color1, p.Color2, p.Color3 = "#ff0000", "#00ff00", "#0000ff"
	custom := render(t, p)
	if at(original, 32, 32) == at(custom, 32, 32) {
		t.Error("the centre pixel is unchanged by the colours")
	}
}

func TestColorShiftChangesThePicture(t *testing.T) {
	plain := renderFull(t, nil)
	shifted := renderFull(t, func(p *Props) { p.ColorShift = 120 })
	if !differ(plain, shifted) {
		t.Error("ColorShift changed nothing")
	}
}

func TestBackgroundChangesTheCorner(t *testing.T) {
	p := DefaultProps()
	p.Width, p.Height = 64, 64
	black := render(t, p)
	p.Background = "#ff0000"
	red := render(t, p)
	if at(black, 1, 1) == at(red, 1, 1) {
		t.Error("the corner is unchanged by the background colour")
	}
}

func TestIntensityChangesThePicture(t *testing.T) {
	still := renderFull(t, nil)
	distorted := renderFull(t, func(p *Props) { p.Intensity = 2 })
	if !differ(still, distorted) {
		t.Error("Intensity changed nothing")
	}
}

// TestFullShaderDraws runs the animated shader on the CPU interpreter, which
// catches a uniform name that does not match the shader.
func TestFullShaderDraws(t *testing.T) {
	if a := at(renderFull(t, nil), 32, 32)[3]; a == 0 {
		t.Error("the full shader drew nothing")
	}
}
