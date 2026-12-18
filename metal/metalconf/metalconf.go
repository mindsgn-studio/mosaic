// Package metalconf holds the pure-Go parts of the Metal border: its props,
// defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package metalconf

import (
	"math"

	"github.com/mindsgn-studio/mosaic/internal/kit"
)

// Props mirrors the props of reacticx's Metal, with the palette array spread
// into six colours (Color0 to Color5).
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width        float32 // width in DIPs
	Height       float32 // height in DIPs
	BorderWidth  float64 // thickness of the border in DIPs, 0.5 to 100
	BorderRadius float64 // corner radius in DIPs, 0 to 4096
	Softness     float64 // edge feathering in DIPs, 0.01 to 32
	Opacity      float64 // overall border opacity, 0 to 1
	Glow         float64 // outward bloom around the border, 0 to 4
	Sheen        float64 // strength of the orbiting specular highlight, 0 to 4
	Speed        float64 // animation speed multiplier, 0 to 10
	Bands        float64 // how many times the palette repeats around the border, 0.1 to 16
	Sharpness    float64 // transition hardness between stops, 0.1 to 20
	Distortion   float64 // strength of the noise warp, 0 to 2
	NoiseScale   float64 // frequency of the noise warp, 0.05 to 10
	Bevel        float64 // cross section shading, 0 to 1
	Contrast     float64 // gamma applied to the final colour, 0.1 to 5
	Direction    float64 // rotation of the pattern in degrees, -360 to 360
	Color0       string  // first palette stop, "#rrggbb"
	Color1       string  // second palette stop
	Color2       string  // third palette stop
	Color3       string  // fourth palette stop
	Color4       string  // fifth palette stop
	Color5       string  // sixth palette stop
	Paused       bool    // freezes the animation
}

// Defaults returns the default look: a 120 by 120 DIP circle with reacticx's
// chromatic palette and border settings.
func Defaults() Props {
	return Props{
		Width:        120,
		Height:       120,
		BorderWidth:  2,
		BorderRadius: 60,
		Softness:     1,
		Opacity:      1,
		Glow:         0.35,
		Sheen:        0.35,
		Speed:        1,
		Bands:        3,
		Sharpness:    2.2,
		Distortion:   0.35,
		NoiseScale:   1,
		Bevel:        0.6,
		Contrast:     1.2,
		Direction:    0,
		Color0:       "#28304a",
		Color1:       "#9fe8ff",
		Color2:       "#ffffff",
		Color3:       "#ffc2d8",
		Color4:       "#8f7bd6",
		Color5:       "#2b2740",
	}
}

// Normalize returns p with every field inside its valid range.
func Normalize(p Props) Props {
	d := Defaults()
	if !(p.Width > 0) {
		p.Width = d.Width
	}
	if p.Width > 4096 {
		p.Width = 4096
	}
	if !(p.Height > 0) {
		p.Height = d.Height
	}
	if p.Height > 4096 {
		p.Height = 4096
	}
	for _, c := range []struct {
		field *string
		def   string
	}{
		{&p.Color0, d.Color0},
		{&p.Color1, d.Color1},
		{&p.Color2, d.Color2},
		{&p.Color3, d.Color3},
		{&p.Color4, d.Color4},
		{&p.Color5, d.Color5},
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	p.BorderWidth = kit.Clamp(p.BorderWidth, 0.5, 100)
	p.BorderRadius = kit.Clamp(p.BorderRadius, 0, 4096)
	p.Softness = kit.Clamp(p.Softness, 0.01, 32)
	p.Opacity = kit.Clamp(p.Opacity, 0, 1)
	p.Glow = kit.Clamp(p.Glow, 0, 4)
	p.Sheen = kit.Clamp(p.Sheen, 0, 4)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Bands = kit.Clamp(p.Bands, 0.1, 16)
	p.Sharpness = kit.Clamp(p.Sharpness, 0.1, 20)
	p.Distortion = kit.Clamp(p.Distortion, 0, 2)
	p.NoiseScale = kit.Clamp(p.NoiseScale, 0.05, 10)
	p.Bevel = kit.Clamp(p.Bevel, 0, 1)
	p.Contrast = kit.Clamp(p.Contrast, 0.1, 5)
	p.Direction = kit.Clamp(p.Direction, -360, 360)
	return p
}

// Radius is the corner radius to draw at: BorderRadius clamped to half the
// shorter side, as reacticx does.
func Radius(p Props) float64 {
	half := math.Min(float64(p.Width), float64(p.Height)) / 2
	return math.Max(math.Min(p.BorderRadius, half), 0)
}

// Bleed is how many DIPs the canvas grows past the view on every side to give
// the glow room: max(BorderWidth*4, 8) when Glow is on, else 0.
func Bleed(p Props) float64 {
	if p.Glow <= 0 {
		return 0
	}
	return math.Max(p.BorderWidth*4, 8)
}

// Palette resolves the six palette stops of already-normalized props.
func Palette(p Props) [6]kit.RGB {
	var out [6]kit.RGB
	c0, _ := kit.ParseHex(p.Color0)
	c1, _ := kit.ParseHex(p.Color1)
	c2, _ := kit.ParseHex(p.Color2)
	c3, _ := kit.ParseHex(p.Color3)
	c4, _ := kit.ParseHex(p.Color4)
	c5, _ := kit.ParseHex(p.Color5)
	out[0], out[1], out[2], out[3], out[4], out[5] = c0, c1, c2, c3, c4, c5
	return out
}
