// Package meshgradientconf holds the pure-Go parts of the Mesh Gradient: its
// props, defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package meshgradientconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's AnimatedMeshGradient.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset").
type Props struct {
	Width    float32 // width in DIPs
	Height   float32 // height in DIPs
	Color0   string  // first blob colour, "#rgb" or "#rrggbb"
	Color1   string  // second blob colour
	Color2   string  // third blob colour
	Color3   string  // fourth blob colour
	Speed    float64 // animation speed multiplier, 0 to 10
	Noise    float64 // amount of texture and wobble, 0 to 1
	Blur     float64 // softness of the blend, 0 to 1
	Contrast float64 // contrast of the colours, 0 to 2
	Paused   bool    // freezes the animation
}

// Defaults returns the default look: a 320 by 200 DIP field of teal, yellow,
// pale green and deep blue, reacticx's own colours.
func Defaults() Props {
	return Props{
		Width:    320,
		Height:   200,
		Color0:   "#008c8c",
		Color1:   "#f2d94d",
		Color2:   "#d9f2d9",
		Color3:   "#1a5973",
		Speed:    1,
		Noise:    0.15,
		Blur:     0.4,
		Contrast: 1,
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
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Noise = kit.Clamp(p.Noise, 0, 1)
	p.Blur = kit.Clamp(p.Blur, 0, 1)
	p.Contrast = kit.Clamp(p.Contrast, 0, 2)
	return p
}

// Colors resolves the four blob colours of already-normalized props.
func Colors(p Props) [4]kit.RGB {
	var out [4]kit.RGB
	for i, hex := range [4]string{p.Color0, p.Color1, p.Color2, p.Color3} {
		out[i], _ = kit.ParseHex(hex)
	}
	return out
}
