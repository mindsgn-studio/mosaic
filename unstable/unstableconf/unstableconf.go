// Package unstableconf holds the pure-Go parts of the Unstable Orb: its
// props, defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package unstableconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's UnstableOrb.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 is clamped, not "unset").
type Props struct {
	Width      float32 // orb width in DIPs
	Height     float32 // orb height in DIPs
	ColorShift float64 // hue rotation of the three colours, in degrees, -360 to 360
	Intensity  float64 // distortion of the orb's surface, 0 to 3
	Background string  // background colour behind the orb, "#rgb" or "#rrggbb"
	Color1     string  // first orb colour (reacticx's colors[0])
	Color2     string  // second orb colour (colors[1])
	Color3     string  // third orb colour (colors[2])
	Speed      float64 // animation speed multiplier, 0 to 10
	Paused     bool    // freezes the animation
}

// Defaults returns the default look: a 200 DIP violet, cyan and indigo orb
// on black.
func Defaults() Props {
	return Props{
		Width:      200,
		Height:     200,
		ColorShift: 0,
		Intensity:  0.2,
		Background: "#000000",
		Color1:     "#9C43FE",
		Color2:     "#4CC2E9",
		Color3:     "#101499",
		Speed:      1,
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
	p.ColorShift = kit.Clamp(p.ColorShift, -360, 360)
	p.Intensity = kit.Clamp(p.Intensity, 0, 3)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	for c, def := range map[*string]string{
		&p.Background: d.Background,
		&p.Color1:     d.Color1,
		&p.Color2:     d.Color2,
		&p.Color3:     d.Color3,
	} {
		if _, err := kit.ParseHex(*c); err != nil {
			*c = def
		}
	}
	return p
}

// Colors resolves the four colours of already-normalized props.
func Colors(p Props) (background, c1, c2, c3 kit.RGB) {
	background, _ = kit.ParseHex(p.Background)
	c1, _ = kit.ParseHex(p.Color1)
	c2, _ = kit.ParseHex(p.Color2)
	c3, _ = kit.ParseHex(p.Color3)
	return background, c1, c2, c3
}
