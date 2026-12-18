// Package appleintelligenceconf holds the pure-Go parts of Apple Intelligence:
// its props, defaults, clamping and palette. It does not import MyGo, so
// `go test` runs it anywhere.
package appleintelligenceconf

import "github.com/mindsgn-studio/mosaic/internal/kit"

// Props mirrors the props of reacticx's Apple Intelligence, flattened from its
// nested wave, noise, glow, shimmer and border configs. The glow's optional
// colours array is spread into Color0 to Color2.
//
// Start from Defaults() and change what you need: the zero Props is not the
// default look.
type Props struct {
	Width          float32 // width in DIPs
	Height         float32 // height in DIPs
	Speed          float64 // animation speed multiplier, 0 to 10
	Intensity      float64 // strength of the overlay glow, 0 to 1
	WaveSpeed      float64 // wave sweep speed, 0 to 50
	WaveStrength   float64 // wave strength, 0 to 2
	WaveOriginX    float64 // wave origin x as a fraction of the width, 0 to 1
	WaveOriginY    float64 // wave origin y as a fraction of the height, 0 to 1
	NoiseScale     float64 // noise frequency, 0.1 to 10
	NoiseSpeed     float64 // noise drift speed, 0.1 to 20
	NoiseStrength  float64 // noise amount in the border, 0 to 2
	GlowSpeed      float64 // glow rotation speed, 0 to 5
	GlowSaturation float64 // HSL saturation of the glow, 0 to 1
	GlowLightness  float64 // HSL lightness of the glow, 0 to 1
	ShimmerAmount  float64 // shimmer mix amount, 0 to 2
	ShimmerSpeed   float64 // shimmer oscillation speed, 0 to 20
	BorderMargin   float64 // inset of the glow border in DIPs, 0 to 200
	BorderSpread   float64 // softness of the glow border in DIPs, 0 to 200
	BorderRadius   float64 // corner radius in DIPs, 8 to 512
	Color0         string  // first glow colour; "" (with the others) uses the HSL rainbow
	Color1         string  // second glow colour; "" fills the default palette
	Color2         string  // third glow colour; "" fills the default palette
	Paused         bool    // freezes the animation
}

// Defaults returns reacticx's default wave, noise, glow, shimmer and border
// settings, sized 320 by 200 DIPs.
func Defaults() Props {
	return Props{
		Width:          320,
		Height:         200,
		Speed:          1,
		Intensity:      1,
		WaveSpeed:      10,
		WaveStrength:   0.3,
		WaveOriginX:    0.5,
		WaveOriginY:    1,
		NoiseScale:     2,
		NoiseSpeed:     4,
		NoiseStrength:  0.6,
		GlowSpeed:      0.15,
		GlowSaturation: 0.85,
		GlowLightness:  0.6,
		ShimmerAmount:  0.3,
		ShimmerSpeed:   2.5,
		BorderMargin:   8,
		BorderSpread:   16,
		BorderRadius:   44,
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
	p.Intensity = kit.Clamp(p.Intensity, 0, 1)
	p.WaveSpeed = kit.Clamp(p.WaveSpeed, 0, 50)
	p.WaveStrength = kit.Clamp(p.WaveStrength, 0, 2)
	p.WaveOriginX = kit.Clamp(p.WaveOriginX, 0, 1)
	p.WaveOriginY = kit.Clamp(p.WaveOriginY, 0, 1)
	p.NoiseScale = kit.Clamp(p.NoiseScale, 0.1, 10)
	p.NoiseSpeed = kit.Clamp(p.NoiseSpeed, 0.1, 20)
	p.NoiseStrength = kit.Clamp(p.NoiseStrength, 0, 2)
	p.GlowSpeed = kit.Clamp(p.GlowSpeed, 0, 5)
	p.GlowSaturation = kit.Clamp(p.GlowSaturation, 0, 1)
	p.GlowLightness = kit.Clamp(p.GlowLightness, 0, 1)
	p.ShimmerAmount = kit.Clamp(p.ShimmerAmount, 0, 2)
	p.ShimmerSpeed = kit.Clamp(p.ShimmerSpeed, 0, 20)
	p.BorderMargin = kit.Clamp(p.BorderMargin, 0, 200)
	p.BorderSpread = kit.Clamp(p.BorderSpread, 0, 200)
	p.BorderRadius = kit.Clamp(p.BorderRadius, 8, 512)
	return p
}

// Palette resolves the three custom glow colours. It reports custom=false when
// all three are empty and the HSL rainbow should be used. When only some are
// set, the empty ones take the default palette (#ff2d55, #af52de, #0a84ff).
func Palette(p Props) (c0, c1, c2 kit.RGB, custom bool) {
	if p.Color0 == "" && p.Color1 == "" && p.Color2 == "" {
		return kit.RGB{}, kit.RGB{}, kit.RGB{}, false
	}
	defs := [3]string{"#ff2d55", "#af52de", "#0a84ff"}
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
