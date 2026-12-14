package spectral

import "github.com/egoist/mygo/ui/shader"

// waveShader is the full Spectral Wave: a Julia-set-like iteration whose
// output is coloured by wavelength (or by three custom colours), inside a
// rounded rectangle with an optional border and glow. It is written in MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage) and runs on the
// GPU.
var waveShader = shader.MustCompile(`package main

var Time float
var Iterations float
var Scale float
var WavelengthOffset float
var WavelengthRange float
var BorderRadius float
var BorderWidth float
var BorderColor vec3
var BorderGlow float
var GlowRadius float
var Brightness float
var UseCustom float
var Color0 vec3
var Color1 vec3
var Color2 vec3

// spectral is the colour of a wavelength of light, in nanometres, from the
// piecewise curves of the original: outside the visible band it is black.
func spectral(l float) vec3 {
	r := 0.0
	g := 0.0
	b := 0.0

	if l >= 400.0 && l < 410.0 {
		t := (l - 400.0) / 10.0
		r = 0.33*t - 0.20*t*t
	} else if l >= 410.0 && l < 475.0 {
		t := (l - 410.0) / 65.0
		r = 0.14 - 0.13*t*t
	} else if l >= 545.0 && l < 595.0 {
		t := (l - 545.0) / 50.0
		r = 1.98*t - t*t
	} else if l >= 595.0 && l < 650.0 {
		t := (l - 595.0) / 55.0
		r = 0.98 + 0.06*t - 0.40*t*t
	} else if l >= 650.0 && l < 700.0 {
		t := (l - 650.0) / 50.0
		r = 0.65 - 0.84*t + 0.20*t*t
	}

	if l >= 415.0 && l < 475.0 {
		t := (l - 415.0) / 60.0
		g = 0.80*t*t
	} else if l >= 475.0 && l < 590.0 {
		t := (l - 475.0) / 115.0
		g = 0.8 + 0.76*t - 0.80*t*t
	} else if l >= 585.0 && l < 639.0 {
		t := (l - 585.0) / 54.0
		g = 0.82 - 0.80*t
	}

	if l >= 400.0 && l < 475.0 {
		t := (l - 400.0) / 75.0
		b = 2.20*t - 1.50*t*t
	} else if l >= 475.0 && l < 560.0 {
		t := (l - 475.0) / 85.0
		b = 0.7 - t + 0.30*t*t
	}
	return vec3(r, g, b)
}

// custom blends the three custom colours along v.
func custom(v float) vec3 {
	s := clamp(v*0.5+0.5, 0.0, 1.0)
	c := mix(Color0, Color1, clamp(s*2.0, 0.0, 1.0))
	if s >= 0.5 {
		c = mix(Color1, Color2, (s-0.5)*2.0)
	}
	return c
}

// roundBox is the signed distance, in DIPs, to a rounded rectangle centred
// at p with the given half size: negative inside.
func roundBox(p vec2, half vec2, radius float) float {
	q := abs(p) - half + vec2(radius, radius)
	return length(max(q, vec2(0.0, 0.0))) + min(max(q.x, q.y), 0.0) - radius
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)

	// The original's coordinates: centred, scaled by the shorter side.
	p := (2.0*pos - rs) / m * Scale

	// Iterate the pattern. The loop bound is constant because shader loops
	// need one; a fractional Iterations fades the next step in instead of
	// popping (the original stopped at int(Iterations)).
	t := Time
	for i := 0; i < 16; i++ {
		w := clamp(Iterations-float(i), 0.0, 1.0)
		np := vec2(
			p.y+cos(p.x+t)-sin(p.y*cos(t*0.2)),
			p.x-sin(p.y-t)-cos(p.x*sin(t*0.3)),
		)
		p = mix(p, np, w)
	}

	col := spectral(p.y*WavelengthRange + WavelengthOffset + sin(t*0.8))
	if UseCustom > 0.5 {
		col = custom(p.y + sin(t*0.8)*0.3)
	}
	col = col * Brightness

	// The rounded rectangle: coverage is anti-aliased over one DIP.
	half := rs / 2.0
	radius := min(BorderRadius, min(half.x, half.y))
	d := roundBox(pos-half, half, radius)
	cover := 1.0 - smoothstep(-0.5, 0.5, d)
	if cover <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}

	// Border and glow measured inward from the rounded edge (the original
	// measured from the square edges).
	edge := -d
	border := 0.0
	if BorderWidth > 0.0 {
		border = 1.0 - smoothstep(0.0, BorderWidth, edge)
	}
	glow := (1.0 - smoothstep(BorderWidth, BorderWidth+GlowRadius, edge)) * (1.0 - border)
	final := mix(col, BorderColor, border)
	final = final + BorderColor*glow*BorderGlow
	final = clamp(final, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	// Premultiplied, as Fragment must return.
	return vec4(final*cover, cover)
}
`)

// fallbackShader is the same look without the iteration loop: a still,
// cheap pattern for renderers that draw on the CPU, where waveShader would
// take seconds a frame. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var WavelengthOffset float
var WavelengthRange float
var BorderRadius float
var BorderWidth float
var BorderColor vec3
var BorderGlow float
var GlowRadius float
var Brightness float
var UseCustom float
var Color0 vec3
var Color1 vec3
var Color2 vec3

func spectral(l float) vec3 {
	r := 0.0
	g := 0.0
	b := 0.0

	if l >= 400.0 && l < 410.0 {
		t := (l - 400.0) / 10.0
		r = 0.33*t - 0.20*t*t
	} else if l >= 410.0 && l < 475.0 {
		t := (l - 410.0) / 65.0
		r = 0.14 - 0.13*t*t
	} else if l >= 545.0 && l < 595.0 {
		t := (l - 545.0) / 50.0
		r = 1.98*t - t*t
	} else if l >= 595.0 && l < 650.0 {
		t := (l - 595.0) / 55.0
		r = 0.98 + 0.06*t - 0.40*t*t
	} else if l >= 650.0 && l < 700.0 {
		t := (l - 650.0) / 50.0
		r = 0.65 - 0.84*t + 0.20*t*t
	}

	if l >= 415.0 && l < 475.0 {
		t := (l - 415.0) / 60.0
		g = 0.80*t*t
	} else if l >= 475.0 && l < 590.0 {
		t := (l - 475.0) / 115.0
		g = 0.8 + 0.76*t - 0.80*t*t
	} else if l >= 585.0 && l < 639.0 {
		t := (l - 585.0) / 54.0
		g = 0.82 - 0.80*t
	}

	if l >= 400.0 && l < 475.0 {
		t := (l - 400.0) / 75.0
		b = 2.20*t - 1.50*t*t
	} else if l >= 475.0 && l < 560.0 {
		t := (l - 475.0) / 85.0
		b = 0.7 - t + 0.30*t*t
	}
	return vec3(r, g, b)
}

func custom(v float) vec3 {
	s := clamp(v*0.5+0.5, 0.0, 1.0)
	c := mix(Color0, Color1, clamp(s*2.0, 0.0, 1.0))
	if s >= 0.5 {
		c = mix(Color1, Color2, (s-0.5)*2.0)
	}
	return c
}

func roundBox(p vec2, half vec2, radius float) float {
	q := abs(p) - half + vec2(radius, radius)
	return length(max(q, vec2(0.0, 0.0))) + min(max(q.x, q.y), 0.0) - radius
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)
	q := (2.0*pos - rs) / m

	// A still slice of the wave: two crossing bands, no loop, no time.
	v := sin(q.x*3.1+q.y*2.3)*0.5 + sin(q.y*1.7-q.x*1.3)*0.5
	col := spectral(v*WavelengthRange*0.5 + WavelengthOffset)
	if UseCustom > 0.5 {
		col = custom(v*0.5)
	}
	col = col * Brightness

	half := rs / 2.0
	radius := min(BorderRadius, min(half.x, half.y))
	d := roundBox(pos-half, half, radius)
	cover := 1.0 - smoothstep(-0.5, 0.5, d)
	if cover <= 0.0 {
		return vec4(0.0, 0.0, 0.0, 0.0)
	}

	edge := -d
	border := 0.0
	if BorderWidth > 0.0 {
		border = 1.0 - smoothstep(0.0, BorderWidth, edge)
	}
	glow := (1.0 - smoothstep(BorderWidth, BorderWidth+GlowRadius, edge)) * (1.0 - border)
	final := mix(col, BorderColor, border)
	final = final + BorderColor*glow*BorderGlow
	final = clamp(final, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	return vec4(final*cover, cover)
}
`)
