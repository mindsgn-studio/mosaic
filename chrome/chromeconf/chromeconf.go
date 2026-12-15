// Package chromeconf holds the pure-Go parts of the Chrome Backdrop: its
// props, defaults, clamping and colour parsing. It does not import MyGo, so
// `go test` runs it anywhere.
package chromeconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// The variants of Variant, named as reacticx names them.
const (
	VariantSolid  = 0.0
	VariantStudio = 1.0
	VariantPool   = 2.0
	VariantGrid   = 3.0
)

// Props mirrors the props of reacticx's ChromeBackdrop.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look (Width 0 and Height 0 are clamped, not "unset").
type Props struct {
	Width        float32 // width in DIPs
	Height       float32 // height in DIPs
	BorderRadius float64 // corner radius in DIPs, 0 to 2048
	Variant      float64 // pattern: 0 solid, 1 studio, 2 pool, 3 grid
	AccentColor  string  // colour of the reflections, "#rgb" or "#rrggbb"
	BaseColor    string  // colour under them, "#rgb" or "#rrggbb"
	BaseOpacity  float64 // opacity of the backdrop, 0 to 1
	Intensity    float64 // brightness of the pattern, 0 to 4
	Grain        float64 // film grain, 0 to 1
	Speed        float64 // animation speed multiplier, 0 to 10
	Paused       bool    // freezes the animation
}

// Defaults returns the default look: a 320 by 260 DIP studio backdrop in
// teal over near-black, reacticx's own defaults.
func Defaults() Props {
	return Props{
		Width:        320,
		Height:       260,
		BorderRadius: 0,
		Variant:      1, // studio, one of the constants above
		AccentColor:  "#1A5766",
		BaseColor:    "#080F14",
		BaseOpacity:  1,
		Intensity:    1,
		Grain:        0.012,
		Speed:        1,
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
	p.BorderRadius = kit.Clamp(p.BorderRadius, 0, 2048)
	p.Variant = kit.Clamp(p.Variant, 0, 3)
	p.BaseOpacity = kit.Clamp(p.BaseOpacity, 0, 1)
	p.Intensity = kit.Clamp(p.Intensity, 0, 4)
	p.Grain = kit.Clamp(p.Grain, 0, 1)
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	for _, c := range []struct {
		field *string
		def   string
	}{
		{&p.AccentColor, d.AccentColor},
		{&p.BaseColor, d.BaseColor},
	} {
		if _, err := kit.ParseHex(*c.field); err != nil {
			*c.field = c.def
		}
	}
	return p
}

// Colors resolves the accent and base colours of already-normalized props.
func Colors(p Props) (accent, base kit.RGB) {
	accent, _ = kit.ParseHex(p.AccentColor)
	base, _ = kit.ParseHex(p.BaseColor)
	return accent, base
}
