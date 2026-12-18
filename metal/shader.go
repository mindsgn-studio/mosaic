package metal

import "github.com/egoist/mygo/ui/shader"

// metalShader is the full Metal border: a rounded-box ring whose palette is
// swept around the perimeter with noise, bevel shading and an orbiting
// specular. It is written in MyGo's shader language (Go syntax, forked from
// Ebitengine's Kage) and runs on the GPU.
var metalShader = shader.MustCompile(`package main

var Time float
var BorderWidth float
var BorderRadius float
var Softness float
var Opacity float
var Glow float
var Sheen float
var Bands float
var Sharpness float
var Distortion float
var NoiseScale float
var Bevel float
var Contrast float
var Direction float
var Color0 vec3
var Color1 vec3
var Color2 vec3
var Color3 vec3
var Color4 vec3
var Color5 vec3

func wrap289v3(value vec3) vec3 {
	return value - floor(value*(1.0/289.0))*vec3(289.0, 289.0, 289.0)
}

func wrap289v2(value vec2) vec2 {
	return value - floor(value*(1.0/289.0))*vec2(289.0, 289.0)
}

func hashPermute(value vec3) vec3 {
	return wrap289v3(((value*34.0)+vec3(1.0, 1.0, 1.0))*value)
}

// simplexNoise is 2D simplex noise from the original shader, in the same
// range and with the same hash.
func simplexNoise(point vec2) float {
	c1 := 0.366025403784439
	c2 := 0.211324865405187
	cell := floor(point + dot(point, vec2(c1, c1)))
	local := point - cell + dot(cell, vec2(c2, c2))
	offset := vec2(0.0, 1.0)
	if local.x > local.y {
		offset = vec2(1.0, 0.0)
	}
	cx := local.x + c2
	cy := local.y + c2
	cz := local.x - 0.577350269189626
	cw := local.y - 0.577350269189626
	cx = cx - offset.x
	cy = cy - offset.y
	cell = wrap289v2(cell)
	perm := hashPermute(
		hashPermute(
			vec3(cell.y, cell.y, cell.y)+vec3(0.0, offset.y, 1.0),
		)+vec3(cell.x, cell.x, cell.x)+vec3(0.0, offset.x, 1.0),
	)
	a0 := max(0.5-dot(local, local), 0.0)
	a1 := max(0.5-dot(vec2(cx, cy), vec2(cx, cy)), 0.0)
	a2 := max(0.5-dot(vec2(cz, cw), vec2(cz, cw)), 0.0)
	att := vec3(a0, a1, a2)
	att = att * att
	att = att * att
	gradValue := 2.0*fract(perm*0.024390243902439) - vec3(1.0, 1.0, 1.0)
	gradHeight := abs(gradValue) - vec3(0.5, 0.5, 0.5)
	gradOffset := floor(gradValue + vec3(0.5, 0.5, 0.5))
	gradBase := gradValue - gradOffset
	att = att * (vec3(1.79284291400159, 1.79284291400159, 1.79284291400159) - 0.85373472095314*(gradBase*gradBase+gradHeight*gradHeight))
	gx := gradBase.x*local.x + gradHeight.x*local.y
	gy := gradBase.y*cx + gradHeight.y*cz
	gz := gradBase.z*cy + gradHeight.z*cw
	return 130.0 * dot(att, vec3(gx, gy, gz))
}

func paletteStop(i float) vec3 {
	c := Color0
	if i == 1.0 {
		c = Color1
	}
	if i == 2.0 {
		c = Color2
	}
	if i == 3.0 {
		c = Color3
	}
	if i == 4.0 {
		c = Color4
	}
	if i == 5.0 {
		c = Color5
	}
	return c
}

// palette ramps across the six stops with a hardened transition: sharpness
// tightens each stop so the border reads as banded metal.
func palette(t float) vec3 {
	position := clamp(t, 0.0, 1.0) * 5.0
	index := floor(position)
	mixAmount := position - index
	sh := max(Sharpness, 0.001)
	mixAmount = clamp((mixAmount-0.5)*sh+0.5, 0.0, 1.0)
	mixAmount = mixAmount * mixAmount * (3.0 - 2.0*mixAmount)
	from := paletteStop(index)
	to := paletteStop(index + 1.0)
	return mix(from, to, mixAmount)
}

// roundedBox is the signed distance to a rounded rectangle centred on the
// origin.
func roundedBox(point vec2, halfSize vec2, radius float) float {
	r := clamp(radius, 0.0, min(halfSize.x, halfSize.y))
	q := abs(point) - halfSize + vec2(r, r)
	return min(max(q.x, q.y), 0.0) + length(max(q, vec2(0.0, 0.0))) - r
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	thickness := max(BorderWidth, 0.5)
	softness := max(Softness, 0.001)
	bleed := 0.0
	if Glow > 0.0 {
		bleed = max(BorderWidth*4.0, 8.0)
	}
	center := rs * 0.5
	point := pos - center
	inset := vec2(bleed+thickness*0.5, bleed+thickness*0.5)
	halfSize := max(center-inset, vec2(0.5, 0.5))

	distance := roundedBox(point, halfSize, BorderRadius-thickness*0.5)
	across := clamp(distance/thickness+0.5, 0.0, 1.0)
	normalized := point / halfSize
	along := atan2(normalized.y, normalized.x)/6.283185307179586 + 0.5

	rimNoise := simplexNoise(vec2(along*3.0*NoiseScale, Time*0.35))
	bodyNoise := simplexNoise(normalized*(2.0*NoiseScale) + vec2(Time*0.2, Time*0.2))

	sweep := (along+Direction/6.283185307179586)*Bands
	sweep = sweep + Time*0.5
	sweep = sweep + (rimNoise*0.35+bodyNoise*0.65)*Distortion
	sweep = sweep + (across-0.5)*0.6

	ramp := abs(fract(sweep)*2.0 - 1.0)
	color := palette(ramp)

	micro := abs(fract(sweep*3.0+bodyNoise*0.4)*2.0 - 1.0)
	color = color * (0.88 + 0.24*micro)

	curve := 1.0 - abs(across*2.0-1.0)
	shade := mix(1.0, 0.3+0.7*pow(curve, 0.45), Bevel)
	color = color * shade

	sheenPhase := fract(along - Time*0.12)
	sheenDistance := min(sheenPhase, 1.0-sheenPhase)
	spec := exp(-sheenDistance*sheenDistance*400.0) * Sheen * (0.55 + 0.45*curve)
	color = color + vec3(spec, spec, spec)

	gamma := max(Contrast, 0.001)
	color = vec3(
		pow(max(color.x, 0.0), gamma),
		pow(max(color.y, 0.0), gamma),
		pow(max(color.z, 0.0), gamma),
	)
	color = clamp(color, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	band := 1.0 - smoothstep(thickness*0.5-softness, thickness*0.5+softness, abs(distance))
	glowRadius := max(thickness*3.0, 6.0)
	glowFalloff := clamp(1.0-max(distance-thickness*0.5, 0.0)/glowRadius, 0.0, 1.0)
	glow := Glow * glowFalloff * glowFalloff * step(0.0, distance)
	alpha := clamp(band+glow, 0.0, 1.0) * Opacity
	color = color * alpha
	return vec4(color, alpha)
}
`)

// fallbackShader is a still, cheap version of the ring for CPU renderers: no
// noise, no palette sweep, no time. Drawn once and not animated.
var fallbackShader = shader.MustCompile(`package main

var BorderWidth float
var BorderRadius float
var Softness float
var Opacity float
var Glow float
var Color0 vec3
var Color1 vec3

func roundedBox(point vec2, halfSize vec2, radius float) float {
	r := clamp(radius, 0.0, min(halfSize.x, halfSize.y))
	q := abs(point) - halfSize + vec2(r, r)
	return min(max(q.x, q.y), 0.0) + length(max(q, vec2(0.0, 0.0))) - r
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	thickness := max(BorderWidth, 0.5)
	softness := max(Softness, 0.001)
	bleed := 0.0
	if Glow > 0.0 {
		bleed = max(BorderWidth*4.0, 8.0)
	}
	center := rs * 0.5
	point := pos - center
	inset := vec2(bleed+thickness*0.5, bleed+thickness*0.5)
	halfSize := max(center-inset, vec2(0.5, 0.5))
	d := roundedBox(point, halfSize, BorderRadius-thickness*0.5)
	band := 1.0 - smoothstep(thickness*0.5-softness, thickness*0.5+softness, abs(d))
	across := clamp(d/thickness+0.5, 0.0, 1.0)
	col := mix(Color0, Color1, across)
	alpha := band * Opacity
	return vec4(col*alpha, alpha)
}
`)
