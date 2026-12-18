package appleintelligence

import "github.com/egoist/mygo/ui/shader"

// siriShader is the Apple Intelligence glow overlay: a wavy distortion of the
// foreground, a simplex-noise-roughened glow border sampled around the
// perimeter, an HSL or custom palette, a shimmer and a rounded clip. It is
// written in MyGo's shader language (Go syntax, forked from Ebitengine's
// Kage) and runs on the GPU.
var siriShader = shader.MustCompile(`package main

var Time float
var Intensity float
var BorderMargin float
var BorderSpread float
var BorderRadius float
var WaveSpeed float
var WaveStrength float
var WaveOrigin vec2
var NoiseScale float
var NoiseSpeed float
var NoiseStrength float
var GlowSpeed float
var GlowSaturation float
var GlowLightness float
var ShimmerAmount float
var ShimmerSpeed float
var UsePalette float
var Color0 vec3
var Color1 vec3
var Color2 vec3

func hash33(p vec3) vec3 {
	q := fract(p*vec3(0.1031, 0.11369, 0.13787))
	d := dot(q, vec3(q.y+19.19, q.x+19.19, q.z+19.19))
	q = q + vec3(d, d, d)
	return vec3(-1.0, -1.0, -1.0) + 2.0*fract(vec3(q.x+q.y, q.x+q.z, q.y+q.z)*vec3(q.z, q.y, q.x))
}

func snoise3(p vec3) float {
	k1 := 0.333333333
	k2 := 0.166666667
	i := floor(p + vec3((p.x+p.y+p.z)*k1, (p.x+p.y+p.z)*k1, (p.x+p.y+p.z)*k1))
	s0 := (i.x + i.y + i.z) * k2
	d0 := p - (i - vec3(s0, s0, s0))
	d0yzx := vec3(d0.y, d0.z, d0.x)
	e := step(vec3(0.0, 0.0, 0.0), d0-d0yzx)
	ezxy := vec3(e.z, e.x, e.y)
	i1 := e * (vec3(1.0, 1.0, 1.0) - ezxy)
	i2 := vec3(1.0, 1.0, 1.0) - ezxy*(vec3(1.0, 1.0, 1.0)-e)
	d1 := d0 - (i1 - vec3(k2, k2, k2))
	d2 := d0 - (i2 - vec3(k1, k1, k1))
	d3 := d0 - vec3(0.5, 0.5, 0.5)
	h := max(
		vec4(0.6, 0.6, 0.6, 0.6)-vec4(dot(d0, d0), dot(d1, d1), dot(d2, d2), dot(d3, d3)),
		vec4(0.0, 0.0, 0.0, 0.0),
	)
	n := h * h * h * h * vec4(
		dot(d0, hash33(i)),
		dot(d1, hash33(i+i1)),
		dot(d2, hash33(i+i2)),
		dot(d3, hash33(i+vec3(1.0, 1.0, 1.0))),
	)
	return dot(vec4(31.316, 31.316, 31.316, 31.316), n)
}

func circle(st vec2, center vec2, radius float) float {
	dist := st - center
	dd := dot(dist, dist) * 4.0
	return smoothstep(radius-radius*0.5, radius, dd)
}

func hsl2rgb(h float, s float, l float) vec3 {
	rgb := clamp(abs(mod(h*6.0+vec3(0.0, 4.0, 2.0), vec3(6.0, 6.0, 6.0))-vec3(3.0, 3.0, 3.0))-vec3(1.0, 1.0, 1.0), vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	return vec3(l, l, l) + vec3(s, s, s)*(rgb-vec3(0.5, 0.5, 0.5))*(1.0-abs(2.0*l-1.0))
}

func palStop(i float) vec3 {
	j := mod(i, 3.0)
	c := Color0
	if j > 0.5 {
		c = Color1
	}
	if j > 1.5 {
		c = Color2
	}
	return c
}

func sampleGradient(t float) vec3 {
	ft := fract(t) * 3.0
	i0 := floor(ft)
	f := fract(ft)
	f = f * f * (3.0 - 2.0*f)
	return mix(palStop(i0), palStop(i0+1.0), f)
}

// panel is the built-in foreground when no image is given: a dark glass card
// with two soft colour pools.
func panel(uv vec2) vec4 {
	col := mix(vec3(0.05, 0.06, 0.13), vec3(0.10, 0.07, 0.20), uv.y)
	d1 := length(uv - vec2(0.28, 0.32))
	col = col + vec3(0.19, 0.10, 0.32)*exp(-d1*d1*7.0)
	d2 := length(uv - vec2(0.72, 0.68))
	col = col + vec3(0.06, 0.16, 0.28)*exp(-d2*d2*8.0)
	col = clamp(col, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	return vec4(col, 1.0)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	uv := pos / rs
	rng := Intensity
	margin := vec2(BorderMargin, BorderMargin) / rs
	excess := vec2(BorderSpread, BorderSpread) / rs
	radius := vec2(BorderRadius, BorderRadius) / rs
	point := abs(uv - vec2(0.5, 0.5))
	corner := vec2(0.5, 0.5) - margin - radius - excess
	offset := max(point-corner, vec2(0.0, 0.0))
	dist := length(offset/radius) - 1.0

	st := uv
	r := WaveSpeed * rng
	c1 := circle(st, WaveOrigin, r)
	wpct := 1.0 - (c1 * (1.0 - c1))
	cc := vec3(
		pow(mix(1.069, 1.0, wpct), 8.0),
		pow(mix(1.077, 1.0, wpct), 8.0),
		pow(mix(1.100, 1.0, wpct), 8.0),
	)
	wS := st.y * WaveStrength * rng * (wpct - st.y)
	st.y = st.y + wS*(1.0-rng)

	var foreground vec4
	isz := image0Size()
	if isz.x > 0.5 {
		fit := max(rs.x/isz.x, rs.y/isz.y)
		src := isz * fit
		off := (src - rs) * 0.5
		px := (st*rs + off) / fit
		foreground = image0Sample(px)
	} else {
		foreground = panel(uv)
	}

	vol := 0.35 + 0.15*sin(Time*2.0)
	noise := max(0.0, snoise3(vec3(uv*NoiseScale, Time/NoiseSpeed))*(vol*NoiseStrength))
	alpha := smoothstep(BorderMargin/BorderRadius, (BorderMargin+BorderSpread)/BorderRadius, dist+noise)

	angle := atan2(uv.y-0.5, uv.x-0.5)
	t := fract(angle/6.2832 + Time*GlowSpeed)
	glow := hsl2rgb(t, GlowSaturation, GlowLightness)
	if UsePalette > 0.5 {
		glow = sampleGradient(t)
	}

	shimmer := 0.5 + 0.5*sin(angle*3.0+Time*ShimmerSpeed)
	glow = mix(glow, glow*1.4, shimmer*ShimmerAmount)
	edge := alpha * (1.0 - c1)
	bgMask := 1.0 - (1.0-edge)*(1.0-(1.0-c1)*(1.0-rng)*0.5)

	q := abs(pos-rs*0.5) - rs*0.5 + vec2(BorderRadius, BorderRadius)
	boxSDF := length(max(q, vec2(0.0, 0.0))) + min(max(q.x, q.y), 0.0) - BorderRadius
	clip := 1.0 - smoothstep(-1.0, 0.5, boxSDF)

	mixAmt := clamp(bgMask*Intensity*clip, 0.0, 1.0)
	rgb := mix(foreground.rgb, glow, mixAmt) * cc
	rgb = clamp(rgb, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))
	a := mix(foreground.a, 1.0, mixAmt)
	return vec4(rgb*a, a)
}
`)

// fallbackShader is a still, cheap version for CPU renderers: a dark rounded
// panel with a soft glowing rim, no noise, no wave, no time.
var fallbackShader = shader.MustCompile(`package main

var BorderMargin float
var BorderSpread float
var BorderRadius float
var Intensity float
var UsePalette float
var Color0 vec3
var Color1 vec3
var Color2 vec3

func roundBox(point vec2, halfSize vec2, radius float) float {
	r := clamp(radius, 0.0, min(halfSize.x, halfSize.y))
	q := abs(point) - halfSize + vec2(r, r)
	return min(max(q.x, q.y), 0.0) + length(max(q, vec2(0.0, 0.0))) - r
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	center := rs * 0.5
	halfSize := max(center-vec2(BorderMargin, BorderMargin), vec2(1.0, 1.0))
	sdf := roundBox(pos-center, halfSize, BorderRadius)
	inside := 1.0 - smoothstep(-1.0, 0.5, sdf)
	ring := 1.0 - smoothstep(0.0, max(BorderSpread, 0.001), abs(sdf))
	base := vec3(0.06, 0.07, 0.15)
	glow := mix(vec3(0.86, 0.18, 0.33), vec3(0.20, 0.40, 0.95), clamp(pos.y/max(rs.y, 1.0), 0.0, 1.0))
	if UsePalette > 0.5 {
		glow = mix(Color0, Color2, clamp(pos.x/max(rs.x, 1.0), 0.0, 1.0))
	}
	col := mix(base, glow, clamp(ring*Intensity, 0.0, 1.0))
	alpha := inside
	return vec4(col*alpha, alpha)
}
`)
