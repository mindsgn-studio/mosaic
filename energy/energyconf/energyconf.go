// Package energyconf holds the pure-Go parts of the Energy Orb: its props,
// defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package energyconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's EnergyOrb.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset").
type Props struct {
	Width      float32 // width in DIPs
	Height     float32 // height in DIPs
	Speed      float64 // animation speed multiplier, 0 to 10
	Intensity  float64 // brightness of the glow, 0 to 5
	GlowRadius float64 // radius the glow fades out at, 0 to 1
	Color0     string  // first colour, "#rgb" or "#rrggbb"
	Color1     string  // second colour; "" or invalid falls back to Color0
	Color2     string  // third colour; "" or invalid falls back to Color0
	Paused     bool    // freezes the animation
}

// Defaults returns the default look: a 400 DIP blue, pink and green orb,
// reacticx's own defaults.
func Defaults() Props {
	return Props{
		Width:      400,
		Height:     400,
		Speed:      1,
		Intensity:  2,
		GlowRadius: 0.45,
		Color0:     "#4D80FF",
		Color1:     "#FF4D80",
		Color2:     "#80FF4D",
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
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Intensity = kit.Clamp(p.Intensity, 0, 5)
	p.GlowRadius = kit.Clamp(p.GlowRadius, 0, 1)

	// As in reacticx, a colour that is missing or invalid falls back: the
	// first to its default, the others to the first.
	if _, err := kit.ParseHex(p.Color0); err != nil {
		p.Color0 = d.Color0
	}
	if _, err := kit.ParseHex(p.Color1); err != nil {
		p.Color1 = p.Color0
	}
	if _, err := kit.ParseHex(p.Color2); err != nil {
		p.Color2 = p.Color0
	}
	return p
}

// Colors resolves the three colours of already-normalized props.
func Colors(p Props) (c0, c1, c2 kit.RGB) {
	c0, _ = kit.ParseHex(p.Color0)
	c1, _ = kit.ParseHex(p.Color1)
	c2, _ = kit.ParseHex(p.Color2)
	return c0, c1, c2
}
