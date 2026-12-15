package unstable

import "github.com/egoist/mygo/ui/shader"

// orbShader is the full Unstable Orb: a soft sphere built from 3D simplex
// noise, lit by two moving highlights and tinted by three hue-shiftable
// colours, with the surface distorted by Intensity. It is written in MyGo's
// shader language (Go syntax, forked from Ebitengine's Kage) and runs on the
// GPU.
var orbShader = shader.MustCompile(`package main

var Time float
var ColorShift float
var Distortion float
var BgColor vec3
var OrbColor1 vec3
var OrbColor2 vec3
var OrbColor3 vec3

// rgb2yiq and yiq2rgb convert to and from the YIQ colour space, where a hue
// rotation is a rotation of the I and Q axes, as in the original.
func rgb2yiq(c vec3) vec3 {
	y := dot(c, vec3(0.299, 0.587, 0.114))
	i := dot(c, vec3(0.596, -0.274, -0.322))
	q := dot(c, vec3(0.211, -0.523, 0.312))
	return vec3(y, i, q)
}

func yiq2rgb(c vec3) vec3 {
	r := c.x + 0.956*c.y + 0.621*c.z
	g := c.x - 0.272*c.y - 0.647*c.z
	b := c.x - 1.106*c.y + 1.703*c.z
	return vec3(r, g, b)
}

func adjustHue(color vec3, hueDeg float) vec3 {
	hueRad := hueDeg * 3.14159265 / 180.0
	yiq := rgb2yiq(color)
	cosA := cos(hueRad)
	sinA := sin(hueRad)
	i := yiq.y*cosA - yiq.z*sinA
	q := yiq.y*sinA + yiq.z*cosA
	return yiq2rgb(vec3(yiq.x, i, q))
}

// hash33 hashes a lattice point to a vector in -1..1. It uses no sin, so the
// GPU and the CPU renderer agree on it.
func hash33(p vec3) vec3 {
	p = fract(p * vec3(0.1031, 0.11369, 0.13787))
	d := dot(p, p.yxz + vec3(19.19, 19.19, 19.19))
	p = p + vec3(d, d, d)
	q := fract(vec3(p.x+p.y, p.x+p.z, p.y+p.z) * p.zyx)
	return 2.0*q - vec3(1.0, 1.0, 1.0)
}

// snoise3 is 3D simplex noise, from about -1 to 1.
func snoise3(p vec3) float {
	k1 := 0.333333333
	k2 := 0.166666667
	i := floor(p + vec3(p.x+p.y+p.z, p.x+p.y+p.z, p.x+p.y+p.z)*k1)
	d := p - (i - vec3(i.x+i.y+i.z, i.x+i.y+i.z, i.x+i.y+i.z)*k2)
	e := step(vec3(0.0, 0.0, 0.0), d-d.yzx)
	i1 := e * (vec3(1.0, 1.0, 1.0) - e.zxy)
	i2 := vec3(1.0, 1.0, 1.0) - e.zxy*(vec3(1.0, 1.0, 1.0)-e)
	d1 := d - (i1 - vec3(k2, k2, k2))
	d2 := d - (i2 - vec3(k1, k1, k1))
	d3 := d - vec3(0.5, 0.5, 0.5)
	h := max(
		vec4(0.6, 0.6, 0.6, 0.6) - vec4(dot(d, d), dot(d1, d1), dot(d2, d2), dot(d3, d3)),
		vec4(0.0, 0.0, 0.0, 0.0),
	)
	n := h*h*h*h * vec4(
		dot(d, hash33(i)),
		dot(d1, hash33(i+i1)),
		dot(d2, hash33(i+i2)),
		dot(d3, hash33(i+vec3(1.0, 1.0, 1.0))),
	)
	return dot(vec4(31.316, 31.316, 31.316, 31.316), n)
}

// extractAlpha returns the colour unpremultiplied, with its brightest channel
// as the alpha.
func extractAlpha(c vec3) vec4 {
	a := max(max(c.r, c.g), c.b)
	return vec4(c*(1.0/(a+0.00001)), a)
}

func light1(intensity float, attenuation float, dist float) float {
	return intensity / (1.0 + dist*attenuation)
}

func light2(intensity float, attenuation float, dist float) float {
	return intensity / (1.0 + dist*dist*attenuation)
}

func draw(uv vec2) vec4 {
	innerRadius := 0.6
	noiseScale := 0.65

	color1 := adjustHue(OrbColor1, ColorShift)
	color2 := adjustHue(OrbColor2, ColorShift)
	color3 := adjustHue(OrbColor3, ColorShift)

	l := length(uv)
	invLen := 0.0
	if l > 0.0 {
		invLen = 1.0 / l
	}

	bgLum := dot(BgColor, vec3(0.299, 0.587, 0.114))

	n0 := snoise3(vec3(uv.x*noiseScale, uv.y*noiseScale, Time*0.5))*0.5 + 0.5
	r0 := mix(mix(innerRadius, 1.0, 0.4), mix(innerRadius, 1.0, 0.6), n0)
	d0 := distance(uv, uv*r0*invLen)
	v0 := light1(1.0, 10.0, d0)

	v0 = v0 * (1.0 - smoothstep(r0, r0*1.05, l))
	innerFade := smoothstep(r0*0.8, r0*0.95, l)
	v0 = v0 * mix(innerFade, 1.0, bgLum*0.7)

	// cos(ang + t) without atan: cos(ang) and sin(ang) are uv over its length.
	cl := ((uv.x*invLen)*cos(Time*2.0) - (uv.y*invLen)*sin(Time*2.0))*0.5 + 0.5

	a := Time * -1.0
	pos := vec2(cos(a), sin(a)) * r0
	d := distance(uv, pos)
	v1 := light2(1.5, 5.0, d)
	v1 = v1 * light1(1.0, 50.0, d0)

	// The original wrote these smoothsteps with the edges reversed, which is
	// undefined; these are the same curves with a lower edge first.
	v2 := 1.0 - smoothstep(mix(innerRadius, 1.0, n0*0.5), 1.0, l)
	v3 := smoothstep(innerRadius, mix(innerRadius, 1.0, 0.5), l)

	colBase := mix(color1, color2, cl)
	fadeAmount := mix(1.0, 0.1, bgLum)

	darkCol := mix(color3, colBase, v0)
	darkCol = (darkCol + vec3(v1, v1, v1)) * v2 * v3
	darkCol = clamp(darkCol, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	lightCol := (colBase + vec3(v1, v1, v1)) * mix(1.0, v2*v3, fadeAmount)
	lightCol = mix(BgColor, lightCol, v0)
	lightCol = clamp(lightCol, vec3(0.0, 0.0, 0.0), vec3(1.0, 1.0, 1.0))

	finalCol := mix(darkCol, lightCol, bgLum)
	return extractAlpha(finalCol)
}

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	center := rs * 0.5
	m := min(rs.x, rs.y)
	uv := (pos - center) / m * 2.0

	uv = vec2(uv.x+Distortion*0.1*sin(uv.y*10.0+Time), uv.y)
	uv = vec2(uv.x, uv.y+Distortion*0.1*sin(uv.x*10.0+Time))

	col := draw(uv)
	// Premultiplied, as Fragment must return.
	return vec4(col.rgb*col.a, col.a)
}
`)

// fallbackShader is the same palette without the noise: a soft, still sphere
// for renderers that draw on the CPU, where orbShader would take seconds a
// frame. It is drawn once and does not animate.
var fallbackShader = shader.MustCompile(`package main

var BgColor vec3
var OrbColor1 vec3
var OrbColor2 vec3
var OrbColor3 vec3

func Fragment(dst vec4, pos vec2) vec4 {
	rs := rectSize()
	m := min(rs.x, rs.y)
	uv := (pos - rs*0.5) / m * 2.0
	l := length(uv)

	core := 1.0 - smoothstep(0.35, 1.0, l)
	ring := 1.0 - smoothstep(0.9, 1.0, l)
	orb := mix(OrbColor3, OrbColor1, core)
	orb = mix(orb, OrbColor2, clamp(1.0-abs(l-0.55)*2.5, 0.0, 1.0)*0.6)

	col := mix(BgColor, orb, ring)
	a := max(max(col.r, col.g), col.b)
	final := col * (1.0 / (a + 0.00001))
	return vec4(final*a, a)
}
`)
