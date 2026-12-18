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


# --- 11.6: outlines drawn as smooth curves, for bodies with a true silhouette ---

def catmull(pts, per=10, closed=True):
    """Centripetal Catmull-Rom curve through the points, as a polyline."""
    p = np.asarray(pts, float)
    if closed:
        p = np.concatenate([p[-1:], p, p[:2]])
    else:
        p = np.concatenate([p[:1], p, p[-1:]])
    out = []
    for i in range(1, len(p) - 2):
        p0, p1, p2, p3 = p[i - 1], p[i], p[i + 1], p[i + 2]
        t0 = 0.0
        t1 = t0 + max(np.linalg.norm(p1 - p0), 1e-6) ** 0.5
        t2 = t1 + max(np.linalg.norm(p2 - p1), 1e-6) ** 0.5
        t3 = t2 + max(np.linalg.norm(p3 - p2), 1e-6) ** 0.5
        for t in np.linspace(t1, t2, per, endpoint=False):
            a1 = (t1 - t) / (t1 - t0) * p0 + (t - t0) / (t1 - t0) * p1
            a2 = (t2 - t) / (t2 - t1) * p1 + (t - t1) / (t2 - t1) * p2
            a3 = (t3 - t) / (t3 - t2) * p2 + (t - t2) / (t3 - t2) * p3
            b1 = (t2 - t) / (t2 - t0) * a1 + (t - t0) / (t2 - t0) * a2
            b2 = (t3 - t) / (t3 - t1) * a2 + (t - t1) / (t3 - t1) * a3
            out.append((t2 - t) / (t2 - t1) * b1 + (t - t1) / (t2 - t1) * b2)
    if not closed:
        out.append(p[-2])
    return np.array(out)


def mirrored(half):
    """A symmetric outline from its right half, drawn from the top middle
    (x = 0) clockwise down to the bottom middle (x = 0)."""
    h = np.asarray(half, float)
    left = h[-2:0:-1] * np.array([-1.0, 1.0])
    return np.concatenate([h, left])


class Outline:
    """Signed distance to a closed outline in the xy plane, kept on a fine
    grid (exact distances to the polyline) and read back with cubic splines.
    The polyline is dense (at least 16 points per span) so its corners do not
    show as bands in the shading."""

    def __init__(self, pts, per=10, lo=(-95, -80), hi=(95, 60), step=0.2):
        from scipy.ndimage import map_coordinates
        self._mc = map_coordinates
        poly = catmull(pts, max(per, 16))
        a, b = poly, np.roll(poly, -1, axis=0)
        self.lo, self.step = np.asarray(lo, float), step
        xs = np.arange(lo[0], hi[0] + step, step)
        ys = np.arange(lo[1], hi[1] + step, step)
        X, Y = np.meshgrid(xs, ys, indexing="ij")
        P = np.stack([X.ravel(), Y.ravel()], 1)
        d = np.full(len(P), np.inf)
        inside = np.zeros(len(P), bool)
        for i in range(0, len(P), 5000):
            q = P[i:i + 5000, None, :]
            ab = b - a
            t = np.clip(np.sum((q - a) * ab, -1) / np.maximum(np.sum(ab * ab, -1), 1e-12), 0, 1)
            proj = a + t[..., None] * ab
            d[i:i + 5000] = np.sqrt(np.min(np.sum((q - proj) ** 2, -1), 1))
            yq = q[..., 1]
            cross = ((a[:, 1] > yq) != (b[:, 1] > yq)) & (q[..., 0] < (b[:, 0] - a[:, 0]) * (yq - a[:, 1]) / (b[:, 1] - a[:, 1] + 1e-12) + a[:, 0])
            inside[i:i + 5000] = np.sum(cross, 1) % 2 == 1
        from scipy.ndimage import spline_filter
        self.grid = spline_filter(np.where(inside, -d, d).reshape(X.shape), order=3).astype(np.float32)
        self.shape = X.shape

    def __call__(self, x, y):
        x = np.asarray(x, float)
        y = np.asarray(y, float)
        i = (x - self.lo[0]) / self.step
        j = (y - self.lo[1]) / self.step
        v = self._mc(self.grid, [np.ravel(i), np.ravel(j)], order=3, mode="nearest", prefilter=False).reshape(np.shape(x))
        # beyond the grid: add how far outside it the point is
        ox = np.maximum(np.maximum(-i, i - (self.shape[0] - 1)), 0) * self.step
        oy = np.maximum(np.maximum(-j, j - (self.shape[1] - 1)), 0) * self.step
        return v + np.hypot(ox, oy)
