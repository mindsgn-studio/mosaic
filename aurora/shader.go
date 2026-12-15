package aurora

import "github.com/egoist/mygo/ui/shader"

// auroraShader is the full Aurora: flowing curtains of noise-driven light over
// a soft sky gradient, reacticx's SkSL ported to MyGo's shader language (Go
// syntax, forked from Ebitengine's Kage). It runs on the GPU.
//
// The noise is value noise with smoothstep interpolation, as in the original;
// its hash is reimplemented without sin, because the GPU and the CPU renderer
// disagree on sin-based hashes.
var auroraShader = shader.MustCompile(`package main

var Time float
var Color1 vec3
var Color2 vec3
var Color3 vec3
var SkyTop vec3
var SkyBottom vec3
var Intensity float
var WaveDirection vec2

// hash2 is a cheap hash of a lattice point, from 0 to 1, without sin.
func hash2(p vec2) float {
	q := fract(p * vec2(0.1031, 0.1030))
	q = q + vec2(dot(q, vec2(q.y+33.33, q.x+33.33)))
	return fract((q.x + q.y) * q.y)
}

// noise is smooth 2D value noise, from 0 to 1.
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

// auroraLayer adds one flowing curtain: noise warped by noise, brighter where
// it sits high in the frame.
func auroraLayer(uv vec2, layerSpeed float, layerIntensity float, color vec3) vec3 {
	t := Time * layerSpeed
	q := uv*2 + WaveDirection*t
	w := noise(color.xy + q + vec2(t, t))
	n := noise(q + vec2(w, w))
	band := n - uv.y*0.5
	return color * band * layerIntensity * Intensity * 2
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	uv = vec2(uv.x*(rs.x/rs.y), uv.y)

	col := vec3(0, 0, 0)
	col = col + auroraLayer(uv, 0.05, 0.3, Color1)
	col = col + auroraLayer(uv, 0.1, 0.4, Color2)
	col = col + auroraLayer(uv, 0.15, 0.2, Color3)
	col = col + auroraLayer(uv, 0.25, 0.3, Color1*0.5+Color3*0.2)

	col = col + SkyTop*(1-smoothstep(0.4, 1, uv.y))
	col = col + SkyBottom*(1-smoothstep(0.5, 0.9, uv.y))

	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))

	// Opaque, like the original, which paints its own sky.
	return vec4(col, 1)
}
`)

// fallbackShader is the same sky without the noise: a gradient with three
// still bands, for renderers that draw on the CPU, where auroraShader would be
// slow. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Color1 vec3
var Color2 vec3
var Color3 vec3
var SkyTop vec3
var SkyBottom vec3

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs

	col := mix(SkyTop, SkyBottom, uv.y)
	col = col + Color1*max(1-abs(uv.y-0.30)*3, 0)*0.30
	col = col + Color2*max(1-abs(uv.y-0.52)*2.5, 0)*0.22
	col = col + Color3*max(1-abs(uv.y-0.72)*3, 0)*0.18
	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))

	return vec4(col, 1)
}
`)
