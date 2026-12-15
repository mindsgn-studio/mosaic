package chrome

import "github.com/egoist/mygo/ui/shader"

// chromeShader is the full Chrome Backdrop: liquid metallic reflections over a
// dark base, in one of four variants, with reacticx's SkSL ported to MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage). It runs on the
// GPU.
//
// The noise is value noise as in the original; its hash is reimplemented
// without sin, because the GPU and the CPU renderer disagree on sin-based
// hashes.
var chromeShader = shader.MustCompile(`package main

var Time float
var Aspect float
var Variant float
var Intensity float
var Grain float
var BaseOpacity float
var Accent vec3
var Base vec3

const GRID_HORIZON = 0.60
const GRID_DEPTH = 0.40

// hash2 is a cheap hash of a lattice point, from 0 to 1, without sin.
func hash2(p vec2) float {
	q := fract(p * vec2(0.1031, 0.1030))
	q = q + vec2(dot(q, vec2(q.y+33.33, q.x+33.33)))
	return fract((q.x + q.y) * q.y)
}

func noise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (vec2(3, 3) - f*2)
	a := hash2(i)
	b := hash2(i + vec2(1, 0))
	c := hash2(i + vec2(0, 1))
	d := hash2(i + vec2(1, 1))
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
}

func fbm(p vec2) float {
	return noise(p)*0.6 + noise(p*2.1+vec2(4, 4))*0.3 + noise(p*4.3+vec2(9, 9))*0.1
}

func baseCol() vec3 {
	return Base * BaseOpacity
}

// studio is a soft spotlight over the base colour.
func studio(uv vec2) vec3 {
	c := (uv - vec2(0.5, 0.44)) * vec2(Aspect, 1)
	radial := 1 - smoothstep(0, 0.95, length(c))

	col := baseCol() * 0.30
	col = col + Accent*0.42*radial*radial

	horizon := 1 - smoothstep(0, 0.18, abs(uv.y-0.32))
	col = col + Accent*0.14*horizon

	ray := uv.x*Aspect*0.5 + uv.y - fract(Time*0.03)*2
	col = col + Accent*0.10*(1-smoothstep(0, 0.24, abs(ray-0.4)))*radial

	return col * mix(0.35, 1.0, radial)
}

// pool is the studio with drifting, pooling liquid.
func pool(uv vec2) vec3 {
	col := studio(uv)

	p := uv * vec2(Aspect, 1)
	t := Time * 0.08
	f1 := fbm(p*1.4 + vec2(t, -t*0.7))
	f2 := fbm(p*1.9 + vec2(-t*0.8, t) + vec2(f1, f1))

	col = mix(col, baseCol()*1.6, smoothstep(0.35, 0.75, f1))
	col = mix(col, Accent*0.55, smoothstep(0.4, 0.85, f2))
	col = mix(col, mix(Accent, vec3(1, 1, 1), 0.6)*0.16, smoothstep(0.6, 0.95, f1*f2*1.6))

	return col
}

// grid is a perspective floor running to a horizon.
func grid(uv vec2) vec3 {
	sky := smoothstep(GRID_HORIZON, 0, uv.y)
	col := mix(Accent*0.16, baseCol()*0.22, sky)

	centre := 1 - smoothstep(0, 0.8, abs(uv.x-0.5)*Aspect)
	glow := 1 - smoothstep(0, 0.26, abs(uv.y-GRID_HORIZON))
	col = col + Accent*pow(glow, 2)*(0.30+centre*0.70)*1.3

	line := 1 - smoothstep(0, 0.006, abs(uv.y-GRID_HORIZON))
	col = col + mix(Accent, vec3(1, 1, 1), 0.5)*line*centre*0.7

	d := uv.y - GRID_HORIZON
	if d > 0 {
		z := GRID_DEPTH / d
		gx := (uv.x - 0.5) * Aspect * z * 3.5
		gz := z - Time*0.55

		wz := min(0.006*z*z/GRID_DEPTH, 0.5)
		wx := min(0.006*Aspect*z*3.5, 0.5)

		lz := 1 - smoothstep(0, wz, abs(fract(gz+0.5)-0.5))
		lx := 1 - smoothstep(0, wx, abs(fract(gx+0.5)-0.5))

		col = col + Accent*max(lx, lz)*smoothstep(0, 0.05, d)*1.25
	}

	return col
}

func Fragment(dst vec4, pos vec2) vec4 {
	uv := pos / rectSize()

	col := baseCol()
	if Variant > 2.5 {
		col = grid(uv)
	} else if Variant > 1.5 {
		col = pool(uv)
	} else if Variant > 0.5 {
		col = studio(uv)
	}

	col = col * Intensity

	// The backdrop shows where it is bright, over its own opacity.
	lum := max(col.r, max(col.g, col.b))
	alpha := clamp(BaseOpacity+lum*8, 0, 1)

	// Film grain, then a dither of a bit and a half.
	g := vec2(fract(Time), fract(Time))
	col = col + (noise(uv*vec2(Aspect, 1)*520) - 0.5) * Grain
	col = col + (hash2(uv*1024+g) - 0.5) * (1.5 / 255.0)
	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))

	// Premultiplied, as MyGo's shaders return colour.
	return vec4(col*alpha, alpha)
}
`)

// fallbackShader is a still, cheap backdrop for renderers that draw on the
// CPU, where chromeShader would be slow: the studio spotlight, without the
// drifting ray or the grain. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Aspect float
var Intensity float
var BaseOpacity float
var Accent vec3
var Base vec3

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	c := (uv - vec2(0.5, 0.44)) * vec2(Aspect, 1)
	radial := 1 - smoothstep(0, 0.95, length(c))

	col := Base*BaseOpacity*0.30 + Accent*0.42*radial*radial
	col = col + Accent*0.14*(1-smoothstep(0, 0.18, abs(uv.y-0.32)))
	col = col * mix(0.35, 1.0, radial) * Intensity
	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))

	alpha := clamp(BaseOpacity+max(col.r, max(col.g, col.b))*8, 0, 1)
	return vec4(col*alpha, alpha)
}
`)
