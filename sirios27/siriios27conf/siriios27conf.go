// Package siriios27conf holds the pure-Go parts of Siri iOS 27: its props,
// defaults and clamping. It does not import MyGo, so `go test` runs it
// anywhere.
package siriios27conf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's SiriIOS27, with the optional colours
// array spread into three colours (Color0 to Color2).
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width       float32 // width in DIPs
	Height      float32 // height in DIPs
	Speed       float64 // animation speed multiplier, 0 to 10
	Level       float64 // energy level of the strands, 0 to 1
	Amplitude   float64 // vertical amplitude of the waves, 0 to 3
	Thickness   float64 // thickness of each strand, 0.1 to 4
	StrandCount float64 // how many strands to draw, 1 to 8
	HueShift    float64 // shifts the colour along each strand, -1 to 1
	Exposure    float64 // exposure of the glow, 0.1 to 5
	Color0      string  // first custom colour; "" uses the rainbow spectrum
	Color1      string  // second custom colour; "" fills the default palette
	Color2      string  // third custom colour; "" fills the default palette
	Paused      bool    // freezes the animation
}

// Defaults returns the default look: a 320 by 160 DIP glowing wave with four
// rainbow strands, reacticx's own defaults.
func Defaults() Props {
	return Props{
		Width:       320,
		Height:      160,
		Speed:       1,
		Level:       0.5,
		Amplitude:   1,
		Thickness:   1,
		StrandCount: 4,
		HueShift:    0,
		Exposure:    1.45,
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
	for _, c := range []*string{&p.Color0, &p.Color1, &p.Color2} {
		if *c != "" {
			if _, err := kit.ParseHex(*c); err != nil {
				*c = ""
			}
		}
	}
	p.Speed = kit.Clamp(p.Speed, 0, 10)
	p.Level = kit.Clamp(p.Level, 0, 1)
	p.Amplitude = kit.Clamp(p.Amplitude, 0, 3)
	p.Thickness = kit.Clamp(p.Thickness, 0.1, 4)
	p.StrandCount = kit.Clamp(p.StrandCount, 1, 8)
	p.HueShift = kit.Clamp(p.HueShift, -1, 1)
	p.Exposure = kit.Clamp(p.Exposure, 0.1, 5)
	return p
}

// Palette resolves the three custom colours of already-normalized props. It
// reports custom=false when all three are empty and the rainbow spectrum
// should be used. When only some are set, the empty ones take the default
// ocean palette, so the mix always has three stops.
func Palette(p Props) (c0, c1, c2 kit.RGB, custom bool) {
	if p.Color0 == "" && p.Color1 == "" && p.Color2 == "" {
		return kit.RGB{}, kit.RGB{}, kit.RGB{}, false
	}
	defs := [3]string{"#00c6ff", "#0072ff", "#00ffa3"}
	fields := [3]string{p.Color0, p.Color1, p.Color2}
	var out [3]kit.RGB
	for i, s := range fields {
		if s == "" {
			s = defs[i]
		}
		c, err := kit.ParseHex(s)
		if err != nil {
			c, _ = kit.ParseHex(defs[i])
		}
		out[i] = c
	}
	return out[0], out[1], out[2], true
}
