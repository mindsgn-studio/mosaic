"""Approximate CPU preview of the Nebula Orb shader (numpy port of nebula/shader.go).

This is NOT a MyGo render: it re-implements the same maths in numpy so the look
can be checked without a GPU. Run: python3 docs/preview_render.py
"""
import numpy as np
from PIL import Image

def fract(x): return x - np.floor(x)
def smoothstep(a, b, x):
    t = np.clip((x - a) / (b - a), 0, 1); return t * t * (3 - 2 * t)
def mix(a, b, t): return a + (b - a) * t
def dot3(a, b): return (a * b).sum(-1)
def norm3(v): return v / np.maximum(np.linalg.norm(v, axis=-1, keepdims=True), 1e-9)
def V(x, y, z):
    x, y, z = np.broadcast_arrays(x, y, z); return np.stack([x, y, z], -1).astype(np.float64)

def hash3(p):
    q = fract(p * 0.1031)
    d = dot3(q, V(q[..., 1] + 33.33, q[..., 2] + 33.33, q[..., 0] + 33.33))
    q = q + d[..., None]
    return fract((q[..., 0] + q[..., 1]) * q[..., 2])

def vnoise(p):
    i = np.floor(p); f = fract(p); u = f * f * (3 - f * 2)
    h = lambda dx, dy, dz: hash3(i + np.array([dx, dy, dz], float))
    x1 = mix(mix(h(0,0,0), h(1,0,0), u[...,0]), mix(h(0,1,0), h(1,1,0), u[...,0]), u[...,1])
    x2 = mix(mix(h(0,0,1), h(1,0,1), u[...,0]), mix(h(0,1,1), h(1,1,1), u[...,0]), u[...,1])
    return mix(x1, x2, u[...,2])

def fbm(p, detail):
    s = n = 0.0; amp = 0.5; q = p
    for i in range(6):
        w = np.clip(detail - i, 0, 1)
        s = s + vnoise(q) * amp * w; n += amp * w
        q = q * 2.03 + np.array([17.1, 9.2, 5.7]); amp *= 0.5
    return s / max(n, 1e-4)

def hexrgb(h): h = h.lstrip('#'); return np.array([int(h[i:i+2], 16) / 255 for i in (0, 2, 4)])

def render(size=260, time=0.0, color='#1a73f2', hl=None, turb=1.0, detail=4.0, contrast=1.5, edge=0.08):
    C = hexrgb(color); H = mix(C, np.ones(3), 0.62) if hl is None else hexrgb(hl)
    ys, xs = np.mgrid[0:size, 0:size]
    pos = np.stack([xs + 0.5, ys + 0.5], -1)
    uv = (pos - size / 2) / (size / 2); r = np.linalg.norm(uv, axis=-1)
    soft = max(edge * 0.5, 1.5 * 2 / size)
    cover = 1 - smoothstep(1 - soft, 1, r)
    z = np.sqrt(np.maximum(1 - r * r, 0))
    n = norm3(V(uv[..., 0], uv[..., 1], z))
    a = time * 0.12; ca, sa = np.cos(a), np.sin(a)
    q = V(n[...,0]*ca + n[...,2]*sa, n[...,1], n[...,2]*ca - n[...,0]*sa) * 1.7
    tw = (1 - r) * turb * 1.4 + time * 0.05; ct, st = np.cos(tw), np.sin(tw)
    q = V(q[...,0]*ct - q[...,1]*st, q[...,0]*st + q[...,1]*ct, q[...,2])
    t = time * 0.35
    w1 = fbm(q + np.array([0, t, 0]), detail)
    w2 = fbm(q * 1.3 + np.array([5.2, 1.3 - t * 0.8, 2.8]), detail)
    warp = V(w1, w2, w1 * w2) - np.array([0.5, 0.5, 0.25])
    f = fbm(q + warp * (turb * 2.2) + np.array([t * 0.6, 0, t * 0.3]), detail)
    tt = np.clip((f - 0.5) * contrast + 0.5, 0, 1)[..., None]
    col = mix(C * 0.12, C, tt)
    h_ = (smoothstep(0.6, 1, tt[..., 0]) * (0.4 + 0.6 * w1))[..., None]
    col = mix(col, H, h_)
    ld = norm3(np.array([-0.5, -0.6, 0.65]))
    diff = np.maximum(dot3(n, ld), 0)[..., None]
    col = col * (0.3 + 0.85 * diff)
    col = col + mix(C, H, 0.5) * (np.power(1 - z, 3) * 0.6)[..., None]
    hv = norm3(ld + np.array([0, 0, 1.0]))
    col = col + H * (np.power(np.maximum(dot3(n, hv), 0), 40) * 0.22)[..., None]
    col = np.clip(col, 0, 1)
    return col, cover, tt[..., 0]

def to_img(col, cover, bg=(10, 12, 20)):
    rgb = col * cover[..., None] * 255 + np.array(bg) * (1 - cover[..., None])
    return Image.fromarray(np.clip(rgb, 0, 255).astype(np.uint8))

if __name__ == '__main__':
    variants = [dict(color='#1a73f2', time=3.0), dict(color='#8b5cf6', time=9.0),
                dict(color='#f97316', time=15.0), dict(color='#10b981', time=21.0)]
    imgs = []
    for v in variants:
        col, cover, tt = render(**v)
        print(v['color'], 'cloud t range %.2f..%.2f mean %.2f' % (tt[cover > .99].min(), tt[cover > .99].max(), tt[cover > .99].mean()),
              'nan?', bool(np.isnan(col).any()))
        imgs.append(to_img(col, cover))
    sheet = Image.new('RGB', (260 * 4, 260), (10, 12, 20))
    for i, im in enumerate(imgs): sheet.paste(im, (260 * i, 0))
    sheet.save('docs/preview.png'); print('saved docs/preview.png')
