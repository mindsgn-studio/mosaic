package mesh

import "github.com/egoist/mygo/ui/shader"

// meshShader is the full look: four metaball blobs orbiting and wobbling over
// domain-warped fractal noise, written in MyGo's shader language (Go syntax,
// forked from Ebitengine's Kage) and run on the GPU.
//
// It is a reimplementation of reacticx's SkSL shader, not a line-by-line port:
// the noise is value noise with the same smooth interpolation instead of
// simplex noise, because the GPU and the CPU renderer agree on its hash and the
// blend looks the same.
var meshShader = shader.MustCompile(`package main

var Time float
var Noise float
var Blur float
var Contrast float
var Color0 vec3
var Color1 vec3
var Color2 vec3
var Color3 vec3

// hash2 is a cheap hash of a lattice point, from 0 to 1. It uses no sin, so
// the GPU and the CPU renderer agree on it.
func hash2(p vec2) float {
	q := fract(vec3(p.x, p.y, p.x) * 0.1031)
	d := dot(q, vec3(q.y+33.33, q.z+33.33, q.x+33.33))
	q = q + vec3(d, d, d)
	return fract((q.x + q.y) * q.z)
}

// vnoise is smooth 2D value noise, from 0 to 1.
func vnoise(p vec2) float {
	i := floor(p)
	f := fract(p)
	u := f * f * (vec2(3, 3) - f*2)
	a := hash2(i)
	b := hash2(i + vec2(1, 0))
	c := hash2(i + vec2(0, 1))
	d := hash2(i + vec2(1, 1))
	return mix(mix(a, b, u.x), mix(c, d, u.x), u.y)
}

// fbm sums up to six octaves of noise. Octave i weighs clamp(octaves-i, 0, 1),
// so a fractional octave count fades the next one in instead of popping.
func fbm(p vec2, octaves float) float {
	value := 0.0
	amp := 0.5
	freq := 1.0
	maxValue := 0.0
	q := p
	for i := 0; i < 6; i++ {
		w := clamp(octaves-float(i), 0, 1)
		value += amp * vnoise(q*freq) * w
		maxValue += amp * w
		amp *= 0.5
		freq *= 2
	}
	return value / max(maxValue, 0.0001)
}

// warp bends the coordinates through two rounds of noise.
func warp(p vec2, t float) vec2 {
	q := vec2(
		fbm(p+vec2(0.1*t, 0.1*t), 4),
		fbm(p+vec2(5.2, 1.3)+vec2(0.12*t, 0.12*t), 4),
	)
	r := vec2(
		fbm(p+vec2(4, 4)*q+vec2(1.7, 9.2)+vec2(0.15*t, 0.15*t), 4),
		fbm(p+vec2(4, 4)*q+vec2(8.3, 2.8)+vec2(0.13*t, 0.13*t), 4),
	)
	return p + vec2(2, 2)*r*Blur
}

// metaball is a blob's pull at uv: strong near the centre, fading with the
// square of the distance.
func metaball(uv vec2, center vec2, radius float) float {
	d := length(uv - center)
	return radius / (d*d + 0.001)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	aspect := rs.x / rs.y

	st := uv
	st.x = st.x * aspect
	t := Time * 0.15
	warped := warp(st*1.5, t)

	// Four centres orbiting on their own paths.
	p1 := vec2(0.15*aspect+0.2*sin(t*0.7+1)*aspect, 0.3+0.25*cos(t*0.5+0.5))
	p2 := vec2(0.5*aspect+0.25*cos(t*0.4+2)*aspect, 0.2+0.2*sin(t*0.6+1.5))
	p3 := vec2(0.5*aspect+0.3*sin(t*0.3+3)*aspect, 0.55+0.25*cos(t*0.5+2.5))
	p4 := vec2(0.85*aspect+0.2*cos(t*0.5+4)*aspect, 0.75+0.2*sin(t*0.4+3.5))

	// Wobble each centre with noise.
	ns := 0.3 * Noise
	p1 = p1 + ns*vec2(vnoise(p1+vec2(t, t)), vnoise(vec2(p1.y, p1.x)+vec2(t, t)))
	p2 = p2 + ns*vec2(vnoise(p2+vec2(t*1.1, t*1.1)), vnoise(vec2(p2.y, p2.x)+vec2(t*1.1, t*1.1)))
	p3 = p3 + ns*vec2(vnoise(p3+vec2(t*0.9, t*0.9)), vnoise(vec2(p3.y, p3.x)+vec2(t*0.9, t*0.9)))
	p4 = p4 + ns*vec2(vnoise(p4+vec2(t*1.2, t*1.2)), vnoise(vec2(p4.y, p4.x)+vec2(t*1.2, t*1.2)))

	baseRadius := 0.4 + Blur*0.3
	w1 := metaball(st, p1, baseRadius*0.9)
	w2 := metaball(st, p2, baseRadius*1.1)
	w3 := metaball(st, p3, baseRadius*1.2)
	w4 := metaball(st, p4, baseRadius*0.85)

	// Let the warped noise push the weights around, then sharpen them.
	wn := fbm(warped*2, 5) * Noise * 1.5
	w1 *= 1 + wn*0.5
	w2 *= 1 - wn*0.3
	w3 *= 1 + wn*0.4
	w4 *= 1 - wn*0.2

	falloff := 2 - Blur
	w1 = pow(w1, falloff)
	w2 = pow(w2, falloff)
	w3 = pow(w3, falloff)
	w4 = pow(w4, falloff)
	total := w1 + w2 + w3 + w4 + 0.0001
	w1 /= total
	w2 /= total
	w3 /= total
	w4 /= total

	col := Color0*w1 + Color1*w2 + Color2*w3 + Color3*w4
	colorVar := fbm(warped*3+vec2(t*0.5, t*0.5), 3) * 0.08 * Noise
	col = col + colorVar*(Color1-Color3)

	gamma := 1 / (0.8 + Contrast*0.4)
	col = pow(col, vec3(gamma, gamma, gamma))
	gray := dot(col, vec3(0.299, 0.587, 0.114))
	col = mix(vec3(gray, gray, gray), col, 1+Contrast*0.15)

	// Film grain and a soft vignette.
	grain := hash2(pos+vec2(fract(Time*60), fract(Time*60)))*2 - 1
	grain = grain * 0.025 * Noise
	col = col + vec3(grain, grain, grain)
	vignetteUV := uv*2 - vec2(1, 1)
	vignette := 1 - dot(vignetteUV, vignetteUV)*0.15
	col = col * vignette

	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))
	return vec4(col, 1)
}
`)

// fallbackShader is the still, cheap version for renderers that draw on the
// CPU: the four blobs at rest, no warp, no noise, no grain. It is drawn once
// and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Color0 vec3
var Color1 vec3
var Color2 vec3
var Color3 vec3

func blob(uv vec2, center vec2, radius float) float {
	d := length(uv - center)
	return radius / (d*d + 0.001)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	aspect := rs.x / rs.y
	st := uv
	st.x = st.x * aspect

	w1 := blob(st, vec2(0.25*aspect, 0.35), 0.36)
	w2 := blob(st, vec2(0.55*aspect, 0.3), 0.44)
	w3 := blob(st, vec2(0.6*aspect, 0.65), 0.48)
	w4 := blob(st, vec2(0.9*aspect, 0.8), 0.34)
	total := w1 + w2 + w3 + w4 + 0.0001
	col := (Color0*w1 + Color1*w2 + Color2*w3 + Color3*w4) / total

	col = clamp(col, vec3(0, 0, 0), vec3(1, 1, 1))
	return vec4(col, 1)
}
`)
