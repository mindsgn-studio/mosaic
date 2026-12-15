// Package chromaringconf holds the pure-Go parts of the Chroma Ring: its
// props, defaults, clamping, the radius it ends up drawing and colour
// parsing. It does not import MyGo, so `go test` runs it anywhere.
package chromaringconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's ChromaRing.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset").
type Props struct {
	Width        float32 // outer width in DIPs
	Height       float32 // outer height in DIPs
	BorderRadius float64 // corner radius in DIPs, -1 to 2048; -1 follows half the height
	BorderWidth  float64 // ring thickness in DIPs, 0 to 100
	Speed        float64 // animation speed multiplier, 0 to 10
	Base         string  // base ring colour, "#rgb" or "#rrggbb"
	Glow         string  // glow colour, "#rgb" or "#rrggbb"
	Background   string  // colour behind the content
	Paused       bool    // freezes the animation
}

// Defaults returns the default look: a 300 by 56 DIP pill with a steel base,
// a pale glow and near-black content, reacticx's own defaults. BorderRadius
// is -1, which follows half the height as reacticx does when it is unset.
func Defaults() Props {
	return Props{
		Width:        300,
		Height:       56,
		BorderRadius: -1,
		BorderWidth:  2,
		Speed:        1,
		Base:         "#333340",
		Glow:         "#c0c8e0",
		Background:   "#0a0a0a",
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
	p.BorderRadius = kit.Clamp(p.BorderRadius, -1, 2048)
	p.BorderWidth = kit.Clamp(p.BorderWidth, 0, 100)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	for _, c := range []struct {
		field *string
		def   string
	}{
		{&p.Base, d.Base},
		{&p.Glow, d.Glow},
		{&p.Background, d.Background},
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	return p
}

// Radius resolves the corner radius of already-normalized props: BorderRadius,
// or half the height when it is -1, which is reacticx's default.
func Radius(p Props) float64 {
	if p.BorderRadius < 0 {
		return float64(p.Height) / 2
	}
	return p.BorderRadius
}

// InnerRadius is the radius of the background inside the ring, never negative.
func InnerRadius(p Props) float64 {
	r := Radius(p) - p.BorderWidth
	if r < 0 {
		return 0
	}
	return r
}

// RingColors resolves the base and glow colours of already-normalized props.
func RingColors(p Props) (base, glow kit.RGB) {
	base, _ = kit.ParseHex(p.Base)
	glow, _ = kit.ParseHex(p.Glow)
	return base, glow
}
