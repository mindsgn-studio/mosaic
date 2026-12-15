package grainy

import "github.com/egoist/mygo/ui/shader"

// grainyShader is the full look: up to five coloured blobs wandering on a
// circle under fine grain, written in MyGo's shader language (Go syntax,
// forked from Ebitengine's Kage) and run on the GPU.
//
// It is a reimplementation of reacticx's SkSL shader, not a line-by-line port:
// the noise is value noise with the same smooth interpolation instead of
// simplex noise, because the GPU and the CPU renderer agree on its hash and
// the look is the same soft wobble.
var grainyShader = shader.MustCompile(`package main

var Time float
var Color0 vec3
var Color1 vec3
var Color2 vec3
var Color3 vec3
var Color4 vec3
var ColorCount float
var Amplitude float
var GrainIntensity float
var GrainSize float
var GrainEnabled float
var Brightness float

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

// blob is the weight of the blob with index fi of count: a gaussian around a
// point on a circle of radius ~0.35 that drifts with time, its position and
// radius wobbled by noise, and the whole weight modulated by more noise.
func blob(uv vec2, t float, fi float, count float) float {
	ang := fi * 6.2831853 / count
	ox := sin(t+ang)*Amplitude + vnoise(vec3(t*0.3, fi, 0))*Amplitude*0.5
	oy := cos(t*0.8+ang)*Amplitude + vnoise(vec3(0, t*0.3, fi))*Amplitude*0.5
	radius := 0.35 + vnoise(vec3(fi, t*0.2, 0))*0.1
	pos := vec2(0.5, 0.5) + vec2(cos(ang), sin(ang))*radius + vec2(ox, oy)
	d := length(uv - pos)
	w := exp(-d*d*6)
	w = w * (1 + vnoise(vec3(uv.x*3, uv.y*3, t*0.5+fi))*0.2)
	return max(w, 0)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	t := Time

	// Weighted blend of the blobs, each colour by its blob's weight.
	color := vec3(0, 0, 0)
	total := 0.0
	if ColorCount >= 1 {
		w := blob(uv, t, 0, ColorCount)
		color = color + Color0*w
		total = total + w
	}
	if ColorCount >= 2 {
		w := blob(uv, t, 1, ColorCount)
		color = color + Color1*w
		total = total + w
	}
	if ColorCount >= 3 {
		w := blob(uv, t, 2, ColorCount)
		color = color + Color2*w
		total = total + w
	}
	if ColorCount >= 4 {
		w := blob(uv, t, 3, ColorCount)
		color = color + Color3*w
		total = total + w
	}
	if ColorCount >= 5 {
		w := blob(uv, t, 4, ColorCount)
		color = color + Color4*w
		total = total + w
	}
	color = color / max(total, 0.001)
	color = color + vec3(Brightness, Brightness, Brightness)

	// Grain, weakest where a channel is near black or white, as in the
	// original: it reads as texture, not as dirt.
	if GrainEnabled > 0.5 {
		scale := rs.x / GrainSize
		g := vnoise(vec3(uv.x*scale, uv.y*scale, t*0.5)) * GrainIntensity
		color = color + vec3(g, g, g)*(vec3(1, 1, 1)-abs(color*2-vec3(1, 1, 1)))
	}

	color = clamp(color, vec3(0, 0, 0), vec3(1, 1, 1))
	return vec4(color, 1)
}
`)

// fallbackShader is the still, cheap version for renderers that draw on the
// CPU: the same blobs at their resting positions, no noise, no grain, no time.
// It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var Color0 vec3
var Color1 vec3
var Color2 vec3
var Color3 vec3
var Color4 vec3
var ColorCount float
var Brightness float

func blob(uv vec2, fi float, count float) float {
	ang := fi * 6.2831853 / count
	pos := vec2(0.5, 0.5) + vec2(cos(ang), sin(ang))*0.35
	d := length(uv - pos)
	return exp(-d*d*6)
}

func Fragment(dst vec4, pos vec2) vec4 {
	uv := pos / rectSize()
	color := vec3(0, 0, 0)
	total := 0.0
	if ColorCount >= 1 {
		w := blob(uv, 0, ColorCount)
		color = color + Color0*w
		total = total + w
	}
	if ColorCount >= 2 {
		w := blob(uv, 1, ColorCount)
		color = color + Color1*w
		total = total + w
	}
	if ColorCount >= 3 {
		w := blob(uv, 2, ColorCount)
		color = color + Color2*w
		total = total + w
	}
	if ColorCount >= 4 {
		w := blob(uv, 3, ColorCount)
		color = color + Color3*w
		total = total + w
	}
	if ColorCount >= 5 {
		w := blob(uv, 4, ColorCount)
		color = color + Color4*w
		total = total + w
	}
	color = color / max(total, 0.001)
	color = color + vec3(Brightness, Brightness, Brightness)
	color = clamp(color, vec3(0, 0, 0), vec3(1, 1, 1))
	return vec4(color, 1)
}
`)
