# SPDX-License-Identifier: GPL-3.0-only
# 11.5: signed distance helpers for the 3D gamepads (make_pads3d.py).
# Every shape is a function of points p (N, 3) in millimetres, negative inside.
import numpy as np


def length(v):
    return np.sqrt(np.sum(v * v, axis=-1))


def smin(a, b, k):
    """Polynomial smooth union (Inigo Quilez)."""
    if k <= 0:
        return np.minimum(a, b)
    h = np.clip(0.5 + 0.5 * (b - a) / k, 0.0, 1.0)
    return b * (1 - h) + a * h - k * h * (1 - h)


def smax(a, b, k):
    return -smin(-a, -b, k)


def round_box(p, c, half, r):
    q = np.abs(p - np.asarray(c, float)) - (np.asarray(half, float) - r)
    return length(np.maximum(q, 0.0)) + np.minimum(np.max(q, axis=-1), 0.0) - r


def ellipsoid(p, c, radii):
    # a bound, close enough near the surface for smooth unions
    q = (p - np.asarray(c, float)) / np.asarray(radii, float)
    k0 = length(q)
    k1 = length(q / np.asarray(radii, float))
    return k0 * (k0 - 1.0) / np.maximum(k1, 1e-9)


def round_cone(p, a, b, r1, r2):
    """Cone between spheres a (r1) and b (r2)."""
    a = np.asarray(a, float)
    b = np.asarray(b, float)
    ba = b - a
    l2 = ba @ ba
    rr = r1 - r2
    a2 = l2 - rr * rr
    il2 = 1.0 / l2
    pa = p - a
    y = pa @ ba
    z = y - l2
    x2v = pa * l2 - np.outer(y, ba)
    x2 = np.sum(x2v * x2v, axis=-1)
    y2 = y * y * l2
    z2 = z * z * l2
    k = np.sign(rr) * rr * rr * x2
    out = (np.sqrt(x2 * a2 * il2) + y * rr) * il2 - r1
    m1 = np.sign(z) * a2 * z2 > k
    m2 = np.sign(y) * a2 * y2 < k
    out = np.where(m1, np.sqrt(x2 + z2) * il2 - r2, out)
    out = np.where(~m1 & m2, np.sqrt(x2 + y2) * il2 - r1, out)
    return out


def capsule(p, a, b, r):
    a = np.asarray(a, float)
    b = np.asarray(b, float)
    pa = p - a
    ba = b - a
    h = np.clip((pa @ ba) / (ba @ ba), 0.0, 1.0)
    return length(pa - np.outer(h, ba)) - r


# --- 2D shapes in the xy plane (z ignored), for prisms on a surface ---

def box2(x, y, cx, cy, hx, hy, r=0.0, ang=0.0):
    if ang:
        c, s = np.cos(ang), np.sin(ang)
        dx, dy = x - cx, y - cy
        x, y, cx, cy = c * dx + s * dy, -s * dx + c * dy, 0.0, 0.0
    qx = np.abs(x - cx) - (hx - r)
    qy = np.abs(y - cy) - (hy - r)
    return np.sqrt(np.maximum(qx, 0) ** 2 + np.maximum(qy, 0) ** 2) + np.minimum(np.maximum(qx, qy), 0) - r


def circle2(x, y, cx, cy, r):
    return np.sqrt((x - cx) ** 2 + (y - cy) ** 2) - r


def ring2(x, y, cx, cy, r, w):
    return np.abs(np.sqrt((x - cx) ** 2 + (y - cy) ** 2) - r) - w


def seg2(x, y, ax, ay, bx, by, w):
    px, py = x - ax, y - ay
    dx, dy = bx - ax, by - ay
    h = np.clip((px * dx + py * dy) / (dx * dx + dy * dy), 0, 1)
    return np.sqrt((px - h * dx) ** 2 + (py - h * dy) ** 2) - w


def tri2(x, y, cx, cy, r):
    """Equilateral triangle pointing up, circumradius r."""
    k = np.sqrt(3.0)
    px = np.abs(x - cx)
    py = (y - cy) + r * 0.5
    rr = r * k * 0.5
    px = px - rr
    py = py + rr / k
    m = px + k * py > 0
    npx = np.where(m, (px - k * py) / 2, px)
    npy = np.where(m, (-k * px - py) / 2, py)
    npx = npx - np.clip(npx, -2 * rr, 0)
    return -np.sqrt(npx * npx + npy * npy) * np.sign(npy)


def arc2(x, y, cx, cy, r, w, a0, a1):
    """Ring segment from angle a0 to a1 (radians, counter-clockwise)."""
    ang = np.arctan2(y - cy, x - cx)
    mid = (a0 + a1) / 2
    half = (a1 - a0) / 2
    d = np.abs(np.angle(np.exp(1j * (ang - mid))))
    on = d <= half
    ring = np.abs(np.sqrt((x - cx) ** 2 + (y - cy) ** 2) - r) - w
    e0 = (cx + r * np.cos(a0), cy + r * np.sin(a0))
    e1 = (cx + r * np.cos(a1), cy + r * np.sin(a1))
    cap = np.minimum(np.sqrt((x - e0[0]) ** 2 + (y - e0[1]) ** 2), np.sqrt((x - e1[0]) ** 2 + (y - e1[1]) ** 2)) - w
    return np.where(on, ring, cap)
