package chromaring

import "github.com/egoist/mygo/ui/shader"

// chromaShader is the full Chroma Ring: a rounded-rect ring whose border
// carries three travelling lights, a rainbow tint and a soft sparkle, with
// reacticx's SkSL ported to MyGo's shader language (Go syntax, forked from
// Ebitengine's Kage). It runs on the GPU.
//
// The noise is value noise as in the original; its hash is reimplemented
// without sin, because the GPU and the CPU renderer disagree on sin-based
// hashes. atan2 stands in for GLSL's two-argument atan, which this language
// does not have.
var chromaShader = shader.MustCompile(`package main

var Time float
var BorderWidth float
var BorderRadius float
var BaseColor vec3
var GlowColor vec3

const PI = 3.14159265359

// sdRoundedBox is the signed distance to a rounded box centred on p: negative
// inside, positive outside, in DIPs.
func sdRoundedBox(p vec2, b vec2, r float) float {
	q := abs(p) - b + vec2(r, r)
	return min(max(q.x, q.y), 0) + length(max(q, vec2(0, 0))) - r
}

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

// atan2 is GLSL's two-argument atan(y, x), which this language spells atan
// with one argument.
func atan2(y float, x float) float {
	if x == 0 && y == 0 {
		return 0
	}
	a := atan(y / x)
	if x < 0 {
		if y >= 0 {
			return a + PI
		}
		return a - PI
	}
	return a
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	pixelPos := pos - rs*0.5
	halfSize := rs*0.5 - vec2(1, 1)
	r := min(BorderRadius, min(halfSize.x, halfSize.y))
	dist := sdRoundedBox(pixelPos, halfSize, r)

	// The ring is the band where the distance is between -BorderWidth and 0,
	// with one pixel of antialiasing on each side.
	borderMask := 1 - smoothstep(0, 1, dist) - (1 - smoothstep(-BorderWidth-1, -BorderWidth, dist))
	borderMask = clamp(borderMask, 0, 1)

	angle := atan2(pixelPos.y, pixelPos.x)
	normalizedAngle := (angle + PI) / (2 * PI)

	// reacticx's clock runs at PI radians a second (a 200 second repeat of
	// PI*200); Time here is already seconds at Speed, so recover its t.
	t := Time * PI

	// Three lights travel around the perimeter at different rates.
	lights := 0.0
	p1 := fract(normalizedAngle - t*0.15)
	lights = lights + pow(max(0, 1-abs(p1-0.5)*8), 2)
	p2 := fract(normalizedAngle - t*0.12 + 0.33)
	lights = lights + pow(max(0, 1-abs(p2-0.5)*8), 2)
	p3 := fract(normalizedAngle - t*0.1 + 0.66)
	lights = lights + pow(max(0, 1-abs(p3-0.5)*8), 2)

	// Two octaves of noise make the sparkle.
	sparkle := noise(vec2(normalizedAngle*20, t*2)) * 0.5
	sparkle = sparkle + noise(vec2(normalizedAngle*40+100, t*3)) * 0.3

	// A rainbow that shifts around the ring and with time.
	hue := (normalizedAngle*2 + t*0.5) * PI * 2
	rainbow := vec3(
		0.5+0.5*sin(hue),
		0.5+0.5*sin(hue+PI*0.66),
		0.5+0.5*sin(hue+PI*1.33))

	borderColor := BaseColor
	lightColor := mix(GlowColor, rainbow, 0.6)
	borderColor = borderColor + lightColor*lights*1.5
	borderColor = borderColor + GlowColor*sparkle*0.3
	borderColor = borderColor + BaseColor*0.3

	finalColor := borderColor * borderMask
	alpha := borderMask * (0.4 + lights*0.6 + sparkle*0.2)
	alpha = clamp(alpha, 0, 1)

	// Premultiplied, as MyGo's shaders return colour.
	return vec4(finalColor*alpha, alpha)
}
`)

// fallbackShader is a still, cheap ring for renderers that draw on the CPU,
// where chromaShader would be slow: the same rounded-rect band, shaded from
// the base colour to the glow top to bottom, with no noise, no lights and no
// time. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var BorderWidth float
var BorderRadius float
var BaseColor vec3
var GlowColor vec3

func sdRoundedBox(p vec2, b vec2, r float) float {
	q := abs(p) - b + vec2(r, r)
	return min(max(q.x, q.y), 0) + length(max(q, vec2(0, 0))) - r
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	halfSize := rs*0.5 - vec2(1, 1)
	r := min(BorderRadius, min(halfSize.x, halfSize.y))
	dist := sdRoundedBox(pos-rs*0.5, halfSize, r)

	mask := 1 - smoothstep(0, 1, dist) - (1 - smoothstep(-BorderWidth-1, -BorderWidth, dist))
	mask = clamp(mask, 0, 1)

	col := mix(BaseColor, GlowColor, 0.35+0.45*(pos.y/rs.y))
	a := mask * 0.85
	return vec4(col*a, a)
}
`)
