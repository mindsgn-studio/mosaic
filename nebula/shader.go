package nebula

import "github.com/egoist/mygo/ui/shader"

// orbShader is the full nebula: a lit sphere whose surface is domain-warped
// fractal noise, rotating and twisting over time. It is written in MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage) and runs on the
// GPU: a few hundred noise lookups a pixel, nothing for the CPU.
var orbShader = shader.MustCompile(`package main

var Time float
var Color vec3
var Highlight vec3
var Turbulence float
var Detail float
var Contrast float
var EdgeSoftness float

// hash3 is a cheap hash of a lattice point, from 0 to 1. It uses no sin, so
// the GPU and the CPU renderer agree on it.
func hash3(p vec3) float {
	q := fract(p * 0.1031)
	d := dot(q, vec3(q.y+33.33, q.z+33.33, q.x+33.33))
	q = q + vec3(d, d, d)
	return fract((q.x + q.y) * q.z)
}

// vnoise is smooth 3D value noise, from 0 to 1.
func vnoise(p vec3) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (vec3(3, 3, 3) - f*2)
	a := hash3(i)
	b := hash3(i + vec3(1, 0, 0))
	c := hash3(i + vec3(0, 1, 0))
	d := hash3(i + vec3(1, 1, 0))
	e := hash3(i + vec3(0, 0, 1))
	g := hash3(i + vec3(1, 0, 1))
	h := hash3(i + vec3(0, 1, 1))
	k := hash3(i + vec3(1, 1, 1))
	x1 := mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
	x2 := mix(mix(e, g, u.x), mix(h, k, u.x), u.y)
	return mix(x1, x2, u.z)
}

// fbm sums octaves of noise. Octave i weighs clamp(detail-i, 0, 1), so a
// fractional detail fades the next octave in instead of popping.
func fbm(p vec3, detail float) float {
	sum := 0.0
	norm := 0.0
	amp := 0.5
	q := p
	for i := 0; i < 6; i++ {
		w := clamp(detail-float(i), 0, 1)
		sum += vnoise(q) * amp * w
		norm += amp * w
		q = q*2.03 + vec3(17.1, 9.2, 5.7)
		amp *= 0.5
	}
	return sum / max(norm, 0.0001)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)
	uv := (pos - rs/2) / (m / 2)
	r := length(uv)

	// The rim: coverage falls from 1 to 0 over the soft band, never thinner
	// than 1.5 pixels, so the edge is always anti-aliased.
	px := 2 / m
	soft := max(EdgeSoftness*0.5, px*1.5)
	cover := 1 - smoothstep(1-soft, 1, r)
	if cover <= 0 {
		return vec4(0, 0, 0, 0)
	}

	// The sphere's surface normal, which is also its position on the unit sphere.
	z := sqrt(max(1-r*r, 0))
	n := normalize(vec3(uv.x, uv.y, z))

	// Spin the sphere about its vertical axis, and twist the picture about the
	// view axis, more toward the middle: the swirl.
	a := Time * 0.12
	ca := cos(a)
	sa := sin(a)
	q := vec3(n.x*ca+n.z*sa, n.y, n.z*ca-n.x*sa) * 1.7
	tw := (1-r)*Turbulence*1.4 + Time*0.05
	ct := cos(tw)
	st := sin(tw)
	q = vec3(q.x*ct-q.y*st, q.x*st+q.y*ct, q.z)

	// Domain warping: noise looked up through noise.
	t := Time * 0.35
	w1 := fbm(q+vec3(0, t, 0), Detail)
	w2 := fbm(q*1.3+vec3(5.2, 1.3-t*0.8, 2.8), Detail)
	warp := vec3(w1, w2, w1*w2) - vec3(0.5, 0.5, 0.25)
	f := fbm(q+warp*(Turbulence*2.2)+vec3(t*0.6, 0, t*0.3), Detail)

	// Colour: dark to base by the contrast-stretched cloud, highlight on the crests.
	tt := clamp((f-0.5)*Contrast+0.5, 0, 1)
	col := mix(Color*0.12, Color, tt)
	hl := smoothstep(0.6, 1, tt) * (0.4 + 0.6*w1)
	col = mix(col, Highlight, hl)

	// Depth: a light from the top left, an atmosphere on the limb, a soft glint.
	ldir := normalize(vec3(-0.5, -0.6, 0.65))
	diff := max(dot(n, ldir), 0)
	col = col * (0.3 + 0.85*diff)
	rim := pow(1-z, 3)
	col = col + mix(Color, Highlight, 0.5)*rim*0.6
	hv := normalize(ldir + vec3(0, 0, 1))
	spec := pow(max(dot(n, hv), 0), 40)
	col = col + Highlight*spec*0.22
	col = min(max(col, vec3(0, 0, 0)), vec3(1, 1, 1))

	// Premultiplied, as Fragment must return.
	return vec4(col*cover, cover)
}
`)

// fallbackShader is the same orb without the noise: a lit sphere with the
// same rim, for renderers that draw on the CPU, where orbShader would take
// seconds a frame. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Color vec3
var Highlight vec3
var EdgeSoftness float

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)
	uv := (pos - rs/2) / (m / 2)
	r := length(uv)
	px := 2 / m
	soft := max(EdgeSoftness*0.5, px*1.5)
	cover := 1 - smoothstep(1-soft, 1, r)
	if cover <= 0 {
		return vec4(0, 0, 0, 0)
	}
	z := sqrt(max(1-r*r, 0))
	n := normalize(vec3(uv.x, uv.y, z))
	ldir := normalize(vec3(-0.5, -0.6, 0.65))
	diff := max(dot(n, ldir), 0)
	col := mix(Color*0.5, Highlight, diff*0.6) * (0.3 + 0.85*diff)
	col = col + mix(Color, Highlight, 0.5)*pow(1-z, 3)*0.6
	col = min(max(col, vec3(0, 0, 0)), vec3(1, 1, 1))
	return vec4(col*cover, cover)
}
`)
