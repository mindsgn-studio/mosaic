// Package auroraconf holds the pure-Go parts of the Aurora: its props,
// defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package auroraconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's Aurora.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset").
type Props struct {
	Width          float32 // width in DIPs
	Height         float32 // height in DIPs
	AuroraColor0   string  // first aurora colour, "#rgb" or "#rrggbb"
	AuroraColor1   string  // second aurora colour
	AuroraColor2   string  // third aurora colour
	SkyTop         string  // sky colour at the top
	SkyBottom      string  // sky colour toward the bottom
	Speed          float64 // animation speed multiplier, 0 to 10
	Intensity      float64 // brightness of the aurora bands, 0 to 3
	WaveDirectionX float64 // horizontal drift of the waves, -20 to 20
	WaveDirectionY float64 // vertical drift of the waves, -20 to 20
	Paused         bool    // freezes the animation
}

// Defaults returns the default look: a 320 by 180 DIP night sky with green,
// cyan and violet curtains, reacticx's own colours and speed.
func Defaults() Props {
	return Props{
		Width:          320,
		Height:         180,
		AuroraColor0:   "#00ff87",
		AuroraColor1:   "#60efff",
		AuroraColor2:   "#b967ff",
		SkyTop:         "#020308",
		SkyBottom:      "#0d1b2a",
		Speed:          0.5,
		Intensity:      1,
		WaveDirectionX: 9,
		WaveDirectionY: -9,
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
		{&p.AuroraColor0, d.AuroraColor0},
		{&p.AuroraColor1, d.AuroraColor1},
		{&p.AuroraColor2, d.AuroraColor2},
		{&p.SkyTop, d.SkyTop},
		{&p.SkyBottom, d.SkyBottom},
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Intensity = kit.Clamp(p.Intensity, 0, 3)
	p.WaveDirectionX = kit.Clamp(p.WaveDirectionX, -20, 20)
	p.WaveDirectionY = kit.Clamp(p.WaveDirectionY, -20, 20)
	return p
}

// AuroraColors resolves the three curtain colours of already-normalized props.
func AuroraColors(p Props) (c0, c1, c2 kit.RGB) {
	c0, _ = kit.ParseHex(p.AuroraColor0)
	c1, _ = kit.ParseHex(p.AuroraColor1)
	c2, _ = kit.ParseHex(p.AuroraColor2)
	return c0, c1, c2
}

// SkyColors resolves the two sky colours of already-normalized props.
func SkyColors(p Props) (top, bottom kit.RGB) {
	top, _ = kit.ParseHex(p.SkyTop)
	bottom, _ = kit.ParseHex(p.SkyBottom)
	return top, bottom
}
