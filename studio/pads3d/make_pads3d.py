# SPDX-License-Identifier: GPL-3.0-only
# 11.5: builds the 3D gamepads of «Проверка геймпада» (together/Pad3D.qml).
# The models are our own: shapes made of signed distance functions, no
# scanned or downloaded meshes and no brand logos. Run:
#   python make_pads3d.py            -> ../qml/Veyra/together/pad3d/pads.js
# Needs numpy, scikit-image and pyfqmr (see README-RU.md here).
import json
import os
import sys
import time

import numpy as np

import sdf as S
from mesh import extract, split, encode, grad

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "..", "qml", "Veyra", "together", "pad3d")

# roles = bits of padview.go: a b x y lb rb lt rt view menu ls rs up down left right
A, B, X, Y, LB, RB, LT, RT, VIEW, MENU, LS, RS, UP, DOWN, LEFT, RIGHT = range(16)
HOME = 16  # no bit: lights only


def xy(p):
    return p[:, 0], p[:, 1]


class Pad:
    def __init__(self, name, body):
        self.name = name
        self.body = body
        self.parts = []
        self.fine = 0.22

    def surface(self, x, y, z0=60.0):
        """Front surface point and normal of the body above (x, y)."""
        p = np.array([[x, y, z0]], float)
        for _ in range(400):
            d = self.body(p)[0]
            if abs(d) < 1e-3:
                break
            p[0, 2] -= d * 0.9
            if p[0, 2] < -60:
                raise ValueError("no surface at %.1f, %.1f" % (x, y))
        return p[0].copy(), grad(self.body, p, 0.05)[0]

    def add(self, name, mat, f, lo, hi, step=None, tris=4000, kind="static", role=-1, origin=(0, 0, 0), **extra):
        t = time.time()
        v, n, fc = extract(f, lo, hi, step or self.fine, tris)
        part = {"name": name, "mat": mat, "kind": kind, "role": role, "o": [round(float(c), 3) for c in origin]}
        part.update(extra)
        part.update(encode(v, n, fc, origin))
        self.parts.append(part)
        print(f"  {self.name}/{name}: {len(v)} v, {len(fc)} t, {time.time() - t:.1f}s", flush=True)
        return v, n, fc

    def add_mesh(self, name, mat, v, n, fc, kind="static", role=-1, origin=(0, 0, 0), **extra):
        part = {"name": name, "mat": mat, "kind": kind, "role": role, "o": [round(float(c), 3) for c in origin]}
        part.update(extra)
        part.update(encode(v, n, fc, origin))
        self.parts.append(part)
        print(f"  {self.name}/{name}: {len(v)} v, {len(fc)} t", flush=True)

    # --- parts that sit on the body surface ---

    def on_surface(self, shape2d, lift, round_=0.6):
        """A plate: the 2D shape cut from the body grown by `lift` mm."""
        body = self.body

        def f(p):
            x, y = xy(p)
            return S.smax(shape2d(x, y), body(p) - lift, round_)
        return f

    def button(self, name, mat, shape2d, cx, cy, r, lift, role, glyph=None, glyph_mat="glyph", tris=700, press=1.0):
        c, nrm = self.surface(cx, cy)
        lo = (cx - r - 1, cy - r - 1, c[2] - 4)
        hi = (cx + r + 1, cy + r + 1, c[2] + lift + 3)
        f = self.on_surface(shape2d, lift, min(1.2, lift * 0.6))
        self.add(name, mat, f, lo, hi, tris=tris, kind="button", role=role, origin=c, dir=[round(float(v), 4) for v in nrm], press=press)
        if glyph is not None:
            body = self.body

            def g(p):
                x, y = xy(p)
                return S.smax(glyph(x, y), body(p) - lift - 0.25, 0.15)
            self.add(name + "-glyph", glyph_mat, g, lo, (hi[0], hi[1], hi[2] + 0.5), step=0.12, tris=500, kind="button", role=role, origin=c, dir=[round(float(v), 4) for v in nrm], press=press)

    def stick(self, name, cx, cy, role, ax, cap_r=10.5, height=9.0, mat="stick", dome=0.0, knurl=True):
        """dome: radius of the rounded skirt under the cap (DualSense, Xbox)."""
        c, nrm = self.surface(cx, cy)
        pivot = c - np.array([0, 0, 7.0])

        def f(p):
            q = p - c
            shaft = S.round_box(q, (0, 0, height * 0.35), (5.2, 5.2, height * 0.45), 0.8)
            shaft = np.maximum(S.length(q[:, :2]) - 5.0, np.abs(q[:, 2] - height * 0.3) - height * 0.55)
            r2 = S.length(q[:, :2])
            cap = np.maximum(r2 - cap_r, np.abs(q[:, 2] - height) - 2.6)
            cap = S.smax(cap, -(S.length(q - np.array([0, 0, height + 34.0])) - 34.6), 0.8)  # dish
            if knurl:
                cap = S.smin(cap, np.maximum(np.abs(r2 - cap_r + 0.6) - 0.9, np.abs(q[:, 2] - height - 1.6) - 0.9), 0.6)  # rim
            else:  # one smooth piece: a fat rounded rim round a shallow dish (DualSense)
                cap = np.maximum(r2 - cap_r + 2.0, np.abs(q[:, 2] - height) - 2.6)
                cap = S.smax(cap, -(S.length(q - np.array([0, 0, height + 34.0])) - 34.6), 0.8)
                cap = S.smin(cap, S.length(np.c_[r2 - (cap_r - 2.0), q[:, 2] - (height + 0.5)]) - 2.0, 0.8)
            if dome:
                skirt = np.maximum(S.length(q - np.array([0, 0, -dome * 0.45])) - dome, -q[:, 2] - 1.0)
                shaft = S.smin(shaft, skirt, 1.0)
            return S.smin(shaft, cap, 2.2)
        rr = max(cap_r, dome)
        lo = (cx - rr - 2, cy - rr - 2, c[2] - 6)
        hi = (cx + rr + 2, cy + rr + 2, c[2] + height + 4)
        self.add(name, mat, f, lo, hi, step=0.2, tris=3000 if knurl else 8000, kind="stick", role=role, origin=pivot, ax=ax)

        if not knurl:
            return
        # the rubber ring around the cap: dots of grip
        def g(p):
            q = p - c
            r2 = S.length(q[:, :2])
            ang = np.arctan2(q[:, 1], q[:, 0])
            ring = np.maximum(np.abs(r2 - cap_r) - 0.35, np.abs(q[:, 2] - height + 0.6) - 1.3)
            bump = np.abs(np.angle(np.exp(1j * (ang * 18)))) / 18 * r2 - 0.55
            return np.maximum(ring, bump)
        self.add(name + "-grip", "stickTop", g, lo, hi, step=0.12, tris=2500, kind="stick", role=role, origin=pivot, ax=ax)

    def write(self):
        return {"name": self.name, "parts": self.parts}


# ---------------------------------------------------------------------------
# Glyphs drawn with strokes (2D signed distances), h = letter height.

def letter(ch, cx, cy, h=3.8, w=0.42):
    a = h * 0.5
    seg = lambda x, y, x0, y0, x1, y1: S.seg2(x, y, cx + x0 * a, cy + y0 * a, cx + x1 * a, cy + y1 * a, w)
    if ch == "A":
        return lambda x, y: np.minimum(np.minimum(seg(x, y, -0.7, -1, 0, 1), seg(x, y, 0, 1, 0.7, -1)), seg(x, y, -0.4, -0.3, 0.4, -0.3))
    if ch == "X":
        return lambda x, y: np.minimum(seg(x, y, -0.65, -1, 0.65, 1), seg(x, y, -0.65, 1, 0.65, -1))
    if ch == "Y":
        return lambda x, y: np.minimum(np.minimum(seg(x, y, -0.65, 1, 0, 0), seg(x, y, 0.65, 1, 0, 0)), seg(x, y, 0, 0, 0, -1))
    if ch == "B":
        def f(x, y):
            st = seg(x, y, -0.55, -1, -0.55, 1)
            bars = np.minimum(np.minimum(seg(x, y, -0.55, 1, 0.05, 1), seg(x, y, -0.55, 0.02, 0.1, 0.02)), seg(x, y, -0.55, -1, 0.1, -1))
            top = S.arc2(x, y, cx + 0.05 * a, cy + 0.51 * a, 0.49 * a, w, -np.pi / 2, np.pi / 2)
            bot = S.arc2(x, y, cx + 0.1 * a, cy - 0.49 * a, 0.51 * a, w, -np.pi / 2, np.pi / 2)
            return np.minimum(np.minimum(st, bars), np.minimum(top, bot))
        return f
    raise ValueError(ch)


def sony_symbols(bx, by, sp):
    return {
        A: (bx, by - sp, lambda x, y, c: np.minimum(S.seg2(x, y, c[0] - 2.6, c[1] - 2.6, c[0] + 2.6, c[1] + 2.6, 0.45), S.seg2(x, y, c[0] - 2.6, c[1] + 2.6, c[0] + 2.6, c[1] - 2.6, 0.45))),
        B: (bx + sp, by, lambda x, y, c: S.ring2(x, y, c[0], c[1], 2.8, 0.45)),
        X: (bx - sp, by, lambda x, y, c: np.abs(S.box2(x, y, c[0], c[1], 2.6, 2.6, 0.2)) - 0.45),
        Y: (bx, by + sp, lambda x, y, c: np.abs(S.tri2(x, y, c[0], c[1] - 0.2, 3.3)) - 0.45),
    }


def arrows(pad, dx, dy, mat, lift=1.6, size=1.0, glyphs=True, hw=3.7):
    """Four separate direction buttons pointing out of (dx, dy)."""
    for role, ang in ((UP, 90), (RIGHT, 0), (DOWN, -90), (LEFT, 180)):
        a = np.radians(ang)
        cx, cy = dx + np.cos(a) * 8.6 * size, dy + np.sin(a) * 8.6 * size

        def arrow(x, y, a=a):
            c, s = np.cos(-a), np.sin(-a)
            u = (c * (x - dx) - s * (y - dy)) / size
            w = (s * (x - dx) + c * (y - dy)) / size
            box = S.box2(u, w, 8.6, 0, 5.2, hw, 1.4)
            return S.smax(box, np.abs(w) - (u - 1.6) * 1.0, 0.7) * size
        g = None
        if glyphs:
            g = lambda x, y, a=a, cx=cx, cy=cy: S.tri2(np.cos(-a + np.pi / 2) * (x - cx) - np.sin(-a + np.pi / 2) * (y - cy) + cx,
                                                  np.sin(-a + np.pi / 2) * (x - cx) + np.cos(-a + np.pi / 2) * (y - cy) + cy, cx, cy + 0.3, 1.2)
        pad.button("dpad%d" % role, mat, arrow, cx, cy, 9.5 * size, lift, role, glyph=g)


def cross_dpad(pad, dx, dy, mat="core", size=1.0, base_r=10.5, full=False):
    """A disc with a plus on it: the arms are the buttons. full: broad round-ended
    arms that reach the rim of the disc (the Xbox Series one-piece look)."""
    pad.button("dpadBase", mat, lambda x, y: S.circle2(x, y, dx, dy, base_r), dx, dy, base_r + 1, 1.2 if full else 0.9, -1)
    if full:
        for role, ang in ((UP, 90), (RIGHT, 0), (DOWN, -90), (LEFT, 180)):
            a = np.radians(ang)
            cx, cy = dx + np.cos(a) * 6.5, dy + np.sin(a) * 6.5

            def arm(x, y, a=a):
                c, s = np.cos(-a), np.sin(-a)
                u = c * (x - dx) - s * (y - dy)
                w = s * (x - dx) + c * (y - dy)
                tip = S.box2(u, w, 7.0, 0, 5.4, 4.6, 3.2)
                return S.smax(np.maximum(tip, S.circle2(x, y, dx, dy, base_r - 0.6)), np.abs(w) - (u + 0.4), 0.8)
            pad.button("dpad%d" % role, mat, arm, cx, cy, 7.5, 2.3, role, press=0.8)
        return
    for role, ang in ((UP, 90), (RIGHT, 0), (DOWN, -90), (LEFT, 180)):
        a = np.radians(ang)
        cx, cy = dx + np.cos(a) * 5.5 * size, dy + np.sin(a) * 5.5 * size

        def arm(x, y, a=a):
            c, s = np.cos(-a), np.sin(-a)
            u = (c * (x - dx) - s * (y - dy)) / size
            w = (s * (x - dx) + c * (y - dy)) / size
            return S.smax(S.box2(u, w, 5.4, 0, 4.4, 3.3, 1.0), np.abs(w) - (u + 0.6), 0.5) * size
        pad.button("dpad%d" % role, mat, arm, cx, cy, 6.5 * size, 2.0, role, press=0.8)


def shoulders(pad, cx_abs, corner, bump_y, bump_z, mat_b="core", mat_t="core", reach=(-0.3, 1.2), width=11.0):
    body = pad.body
    yc, zc = corner
    for s, rb, rt in ((-1, LB, LT), (1, RB, RT)):
        cx = s * cx_abs

        def bumper(p, cx=cx):
            q = p - np.array([cx, bump_y, bump_z])
            return S.round_box(q, (0, 0, 0), (width + 2.5, 3.2, 6.2), 2.8)
        pad.add("bumper" + ("L" if s < 0 else "R"), mat_b, bumper, (cx - width - 5, bump_y - 5, bump_z - 9), (cx + width + 5, bump_y + 5, bump_z + 9),
                step=0.25, tris=1200, kind="button", role=rb, origin=(cx, bump_y, bump_z), dir=[0, 1, 0], press=0.8)

        def trigger(p, cx=cx):
            # a paddle 2 mm off the body, wrapped round its top back edge
            ang = np.arctan2(p[:, 1] - yc, -(p[:, 2] - zc))  # 0 = straight back, pi/2 = up
            band = np.abs(body(p) - 3.6) - 1.9
            cut = np.maximum(ang - reach[1], reach[0] - ang) * 16.0
            w = np.abs(p[:, 0] - cx) - width
            return S.smax(S.smax(band, cut, 1.2), w, 2.2)
        pad.add("trigger" + ("L" if s < 0 else "R"), mat_t, trigger, (cx - width - 3, yc - 18, zc - 26), (cx + width + 3, yc + 22, zc + 4),
                step=0.25, tris=1800, kind="trigger", role=rt, origin=(cx, yc + 15, zc - 4.5), angle=-16)


def profile_trigger(pad, prof, x, pivot, mat="core", angle=-16.0, round_=1.6):
    """11.6.3: a trigger drawn as its side profile (z, y), measured off a real
    pad, run straight across x = x0..x1 on both sides with rounded ends."""
    out = S.Outline(prof, per=8, lo=(-55, 5), hi=(10, 55), step=0.1)
    x0, x1 = x
    for s, role in ((-1, LT), (1, RT)):
        def f(p, s=s):
            ax = p[:, 0] * s
            return S.smax(out(p[:, 2], p[:, 1]), np.maximum(x0 - ax, ax - x1), round_)
        zs, ys = [q[0] for q in prof], [q[1] for q in prof]
        lo = (min(s * x0, s * x1) - 2, min(ys) - 2, min(zs) - 2)
        hi = (max(s * x0, s * x1) + 2, max(ys) + 2, max(zs) + 2)
        pad.add("trigger" + ("L" if s < 0 else "R"), mat, f, lo, hi, step=0.25, tris=2400, kind="trigger", role=role,
                origin=(s * (x0 + x1) / 2, pivot[0], pivot[1]), angle=angle)


def box_bumpers(pad, centre, half, r, mat="core"):
    """Flat-topped L1/R1 blocks sitting on the top edge (PlayStation pads)."""
    cx, cy, cz = centre
    for s, role in ((-1, LB), (1, RB)):
        c = (s * cx, cy, cz)
        pad.add("bumper" + ("L" if s < 0 else "R"), mat, lambda p, c=c: S.round_box(p, c, half, r),
                (c[0] - half[0] - 2, cy - half[1] - 2, cz - half[2] - 2), (c[0] + half[0] + 2, cy + half[1] + 2, cz + half[2] + 2),
                step=0.25, tris=1200, kind="button", role=role, origin=(c[0], cy + half[1], cz), dir=[0, 1, 0], press=0.8)


# side profiles of the triggers (z, y), measured on real pads
DS_L2 = [(-12, 40.4), (-16, 41.0), (-21, 40.8), (-25.5, 40.0), (-28.4, 38.6), (-29.0, 36.5), (-28.6, 33), (-27.6, 29.5),
         (-26.0, 26.5), (-24.2, 24.6), (-22.2, 24.4), (-21.6, 26.0), (-23.0, 29.0), (-23.6, 32.0), (-23.2, 34.6),
         (-21, 36.2), (-16, 36.0), (-12, 34.5)]
DS4_L2 = [(-15, 34.0), (-20.5, 35.0), (-25, 35.2), (-28.6, 34.6), (-29.2, 33.2), (-28.3, 31.4), (-26.4, 29.0),
          (-24.8, 27.0), (-24.6, 24.8), (-25.6, 22.4), (-26.4, 20.0), (-25.4, 18.6), (-23.4, 19.2), (-22.2, 21.2),
          (-21.6, 24.0), (-21.2, 27.0), (-19.6, 29.6), (-17, 31.0), (-15, 31.6)]
XB_LT = [(-13.5, 41.5), (-19, 40.7), (-22.5, 39.1), (-26, 37.5), (-29, 36.4), (-33, 35.9), (-36.5, 36.6), (-39.0, 38.0),
         (-39.9, 37.0), (-39.8, 33), (-39.4, 29), (-38.6, 26.6), (-36.5, 26.3), (-31, 27.6), (-25, 29.0), (-20, 30.2),
         (-16, 31.0), (-13.5, 32.0)]


def shell_shoulders(pad, top, bumper, trigger=None, mat_b="core", mat_t="core", angle=-16.0, round_=1.0, bridge=None):
    """11.6: bumpers and triggers as curved shells that follow the body.

    bumper / trigger: dict(x=(x0, x1), z=(z0, z1), y=ymin, off=(near, far)),
    x measured outwards from the middle; trigger also takes pivot=(y, z)."""
    body = pad.body

    def piece(d):
        (x0, x1), (z0, z1), ymin, (a, b) = d["x"], d["z"], d["y"], d["off"]

        def f(p, s):
            ax = p[:, 0] * s
            region = np.maximum(np.maximum(x0 - ax, ax - x1), np.maximum(np.maximum(p[:, 2] - z1, z0 - p[:, 2]), ymin - p[:, 1]))
            band = np.abs(body(p) - (a + b) / 2) - (b - a) / 2
            return S.smax(band, region, round_)
        return f

    if bridge is not None:  # a fixed strip between the bumpers, so they read as one band along the top
        f = piece(bridge)
        (x0, x1), (z0, z1), ymin, (a, b) = bridge["x"], bridge["z"], bridge["y"], bridge["off"]
        pad.add("topband", mat_b, lambda p: f(p, 1), (-x1 - 2, ymin - 2, z0 - 2), (x1 + 2, top + b + 2, z1 + 2), step=0.3, tris=1500)

    for s, rb, rt in ((-1, LB, LT), (1, RB, RT)):
        side = "L" if s < 0 else "R"
        for d, nm, role, mat in ((bumper, "bumper", rb, mat_b), (trigger, "trigger", rt, mat_t)):
            if d is None:
                continue
            f = piece(d)
            (x0, x1), (z0, z1), ymin, (a, b) = d["x"], d["z"], d["y"], d["off"]
            lo = (min(s * x0, s * x1) - 2, ymin - 2, z0 - 2)
            hi = (max(s * x0, s * x1) + 2, top + b + 2, z1 + 2)
            cx = s * (x0 + x1) / 2
            g = lambda p, f=f, s=s: f(p, s)
            if nm == "bumper":
                pad.add(nm + side, mat, g, lo, hi, step=0.25, tris=1600, kind="button", role=role,
                        origin=(cx, top, (z0 + z1) / 2), dir=[0, 1, 0], press=0.8)
            else:
                py, pz = d["pivot"]
                pad.add(nm + side, mat, g, lo, hi, step=0.25, tris=2000, kind="trigger", role=role,
                        origin=(cx, py, pz), angle=angle)


# ---------------------------------------------------------------------------
# 11.6: the DualSense drawn again, closer to the real pad: a true front
# outline, grips that are deeper than wide and lean back, swellings round the
# sticks, white plates over a dark middle and underside. All shapes are ours.

DS_HALF = [(0, 40.6), (16, 40.8), (28, 40.7), (36, 39.2), (45, 37.6), (54, 36.2), (60, 34.6), (64.5, 31.5),
           (67.5, 25), (70.5, 17), (73.5, 9), (76, 0), (78, -10), (79.3, -20), (80, -32), (80, -44),
           (79.2, -53), (77.6, -59.5), (73.5, -63.3), (67, -64.6), (61, -63.6), (57, -60.6), (54, -56.5),
           (50.5, -50), (47, -43), (43.5, -35.5), (39.5, -30.5), (31, -28.3), (20, -27.3), (9, -26.4), (0, -26.2)]
# the inner edge of the right white plate, from the top down to below the grip
DS_PLATE = [(34.2, 46), (33.6, 38), (32.4, 28), (31.0, 17), (30.6, 9), (33.2, 3.5), (38.5, -2.5), (42.6, -9),
            (47.2, -19), (51.4, -30), (55.8, -41), (60.2, -51), (63.4, -60), (65.5, -70), (95, -70), (95, 46)]


def dualsense():
    out = S.Outline(S.mirrored(DS_HALF), per=8)

    def body(p):
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        ax = np.abs(x)
        mid = S.round_box(p, (0, 10, -4), (66, 31, 20), 15)
        mid = S.smax(mid, -(z + 18 + 0.002 * x * x), 8)  # the back deepens towards the grips
        k = 0.83  # the grips are deeper than wide
        grip = S.round_cone(np.c_[ax, y, z * k], (62, -2, -9 * k), (65, -51, -25 * k), 21.0, 12.5)  # thick, then a quick round end
        d = S.smin(mid, grip, 16)
        boss = S.ellipsoid(np.c_[ax, y, z], (25.6, -12, 1), (17, 15, 11))  # round the sticks
        d = S.smin(d, boss, 6)
        horn = S.round_box(np.c_[ax, y, z], (50, 29, -13), (13, 10, 14), 8)  # the deep back of the shoulders
        d = S.smin(d, horn, 7)
        d = S.smax(d, out(x, y), 3.5)
        slot = S.round_box(np.c_[ax, y, z], (49.5, 40, -24), (11.6, 14.5, 13.5), 1.5)  # where L2/R2 swing
        d = S.smax(d, -slot, 1.5)
        well = S.length(np.c_[ax - 25.6, y + 11.5, z - 40.6]) - 34.0  # the bowls the sticks sit in
        d = S.smax(d, -well, 2.5)
        d2 = np.maximum(-y + 12, 0)
        zf = 16 - 0.0006 * x * x - 0.0058 * d2 * d2 - 5.5 * np.exp(-(x / 26) ** 2) * np.clip((4 - y) / 14, 0, 1)
        return S.smax(d, z - zf, 9)

    pad = Pad("ps5", body)
    print("ps5", flush=True)
    box = ((-84, -68, -46), (84, 45, 18))
    plate = S.Outline(DS_PLATE, per=8)

    def core_region(p):  # dark: the front middle under the touchpad, the inner sides of the grips, the grip ends
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        zc = -5 - 0.3 * soft_lin(-y - 10, 6)
        front = np.maximum(np.maximum(-plate(np.abs(x), y), y - 6), zc - z)
        return np.minimum(front, y + 59.0)

    def shell(p):  # the white shell: plates, top, back
        return S.smax(body(p) - 0.4, -core_region(p), 0.5)
    pad.add("core", "core", body, *box, step=0.5, tris=9000)
    pad.add("shell", "shell", shell, *box, step=0.4, tris=14000)

    # the touchpad: wider at the top, a little proud of the dark frame round it
    tp = S.Outline(S.mirrored([(0, 40.2), (20, 40.3), (30.8, 39.4), (31.4, 36), (29.4, 20), (27.6, 7.5),
                                (25.5, 5.2), (14, 4.9), (0, 4.8)]), per=6)
    def flat(p):  # a flat plate standing proud of the dark frame, rolled only over the top edge
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        top = 14.5 - 0.09 * soft_lin(y - 31, 2) ** 2
        return S.smax(tp(x, y), np.abs(z - top + 2.4) - 2.4, 0.8)
    pad.add("touchpad", "shell", flat, (-34, 2, -2), (34, 44, 20), step=0.16, tris=3000)
    for s_ in (-1, 1):  # the light strips along its sides
        strip = S.Outline([(30.4, 39.6), (32.4, 39.4), (30.6, 20), (28.9, 7.2), (27.0, 6.2), (28.6, 20)], per=6)
        pad.add("light" + ("L" if s_ < 0 else "R"), "light", pad.on_surface(lambda x, y, s_=s_: strip(x * s_, y), 0.7, 0.25),
                (min(s_ * 34, s_ * 24) - 1, 4, -2), (max(s_ * 34, s_ * 24) + 1, 43, 20), step=0.12, tris=900)
    # speaker holes, the PS position: a plain round button, mute
    dots = lambda x, y: np.min(np.stack([S.circle2(x, y, i * 2.9 + (1.45 if j else 0), 0.9 - j * 2.7, 0.75)
                                          for j in range(2) for i in range(-3, 4) if not (j and i == 3)]), axis=0)
    pad.add("speaker", "dark", pad.on_surface(dots, 0.5, 0.1), (-12, -4, -2), (12, 4, 20), step=0.1, tris=1400)
    pad.button("home", "core", lambda x, y: S.circle2(x, y, 0, -10.2, 4.4), 0, -10.2, 5, 0.9, HOME, press=0.6)
    pad.button("mute", "face", lambda x, y: S.box2(x, y, 0, -19.4, 4.2, 1.2, 1.2), 0, -19.4, 5, 0.9, HOME, press=0.5)
    for s_, role, nm in ((-1, VIEW, "create"), (1, MENU, "options")):
        pad.button(nm, "face", lambda x, y, s_=s_: S.box2(x, y, s_ * 37.3, 28.4, 1.9, 3.6, 1.9, s_ * -0.12),
                   s_ * 37.3, 28.4, 5, 1.0, role, press=0.6)
    for role, (cx, cy, g) in sony_symbols(49.8, 11.0, 11.7).items():
        pad.button("btn%d" % role, "face", lambda x, y, cx=cx, cy=cy: S.circle2(x, y, cx, cy, 4.95), cx, cy, 5.5, 1.7, role,
                   glyph=lambda x, y, g=g, cx=cx, cy=cy: g(x, y, (cx, cy)))
    arrows(pad, -49.8, 11.0, "face", lift=1.8, size=0.95, hw=4.6)
    pad.stick("stickL", -25.6, -11.0, LS, [0, 1], cap_r=9.6, height=12.6, dome=11.0, knurl=False)
    pad.stick("stickR", 25.6, -11.0, RS, [2, 3], cap_r=9.6, height=12.6, dome=11.0, knurl=False)
    box_bumpers(pad, (49.4, 37.8, 2.5), (11.2, 2.6, 5.6), 2.2)
    profile_trigger(pad, DS_L2, (38.5, 60.5), (38.0, -13.0))
    return pad


def soft_lin(t, k=2.0):
    """max(t, 0) with a rounded knee k mm wide."""
    return 0.5 * (t + np.sqrt(t * t + k * k))


def dish(x, y, cx, cy, r, depth, wall=1.2):
    """How far a round recess lowers the face at (x, y)."""
    return depth * np.clip((r - np.sqrt((x - cx) ** 2 + (y - cy) ** 2)) / wall, 0, 1)


DS4_HALF = [(0, 28.6), (18, 28.8), (25, 29.3), (30, 30.8), (36, 33.6), (44, 34.9), (52, 34.9), (57, 33.6),
            (61.5, 28.5), (65, 22), (68.4, 9.5), (70.6, -6), (72.1, -22), (72.6, -36), (72, -42), (70.4, -48),
            (68, -52), (65.5, -54.4), (62, -56.1), (58, -56.9), (53.5, -56.6), (50, -55.2), (45.6, -51.5),
            (42.6, -47.2), (40, -42), (37.6, -35.5), (35.4, -30.2), (31, -30.8), (25, -31.4), (17, -29.6),
            (11, -25.8), (0, -24.6)]


def dualshock4():
    out = S.Outline(S.mirrored(DS4_HALF), per=8)
    TP = (0, 17, 25.6, 13.2)  # touchpad box: centre x, y, half sizes

    def face(x, y):
        ax = np.abs(x)
        zf = 7.2 - 0.0005 * x * x - 0.42 * soft_lin(-y - 12, 6) - 0.3 * soft_lin(y - 22, 4)
        zf = zf - 0.28 * soft_lin(ax - 62, 3) ** 1.5
        zf = zf - 2.0 * np.exp(-((y + 16) / 6) ** 2)  # lower between the stick collars and the grips
        zf = zf - 6.5 * np.exp(-(x / 19) ** 2) * np.clip((-2 - y) / 14, 0, 1)  # the valley round the PS button
        zf = zf - 3.0 * np.clip(-S.box2(x, y, TP[0], TP[1], TP[2] + 1.4, TP[3] + 1.4, 3.8) / 1.6, 0, 1)
        return zf

    def body(p):
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        ax = np.abs(x)
        mid = S.round_box(p, (0, 6, -10), (63, 27, 17.5), 7)  # a flat back with a firm edge
        zb = -23.5 - 4.0 * np.clip((ax - 34) / 14, 0, 1) ** 2 * (3 - 2 * np.clip((ax - 34) / 14, 0, 1))
        mid = S.smax(mid, zb - z, 4)  # the middle of the back sits between the deeper grips
        k = 0.9  # the grips are deeper than wide, and lean back
        grip = S.round_cone(np.c_[ax, y, z * k], (53, -8, -10 * k), (57, -48, -21 * k), 19.0, 13.0)
        d = S.smin(mid, grip, 8)  # a visible seam between the back plate and the grips
        pods = S.circle2(ax, y, 49.9, 6.6, 17.6)  # the round pods under the buttons and the d-pad
        d = S.smax(d, np.minimum(out(x, y), pods), 3.0)
        d = S.smax(d, z - face(x, y), 6)
        # the pods: flat discs with a crisp edge, a touch above the face
        pod = S.smax(S.smax(pods, z - (7.6 - 0.0006 * (ax - 49.9) ** 2 - 0.01 * (y - 6.6) ** 2), 1.0), -(z + 14), 4)
        d = S.smin(d, pod, 1.2)
        # collars round the sticks
        r = np.sqrt((ax - 25.0) ** 2 + (y + 13.4) ** 2)
        collar = S.smax(S.smax(r - 16.2, z - (7.4 - 0.3 * soft_lin(r - 9.5, 2)), 1.2), -(z + 18), 4)  # a raised cone
        d = S.smin(d, collar, 1.0)
        return S.smax(d, np.minimum(9.3 - r, z - 2.5), 0.8)  # and the hole the stick stands in

    pad = Pad("ps4", body)
    print("ps4", flush=True)
    pad.add("shell", "shell", body, (-78, -62, -42), (78, 40, 12), step=0.45, tris=15000)
    tp = lambda x, y: S.box2(x, y, TP[0], TP[1], TP[2], TP[3], 3.0)
    tpf = pad.on_surface(tp, 0.8, 0.4)
    flat = lambda p: S.smax(tpf(p), p[:, 2] - (4.7 - 0.0005 * p[:, 0] ** 2 - 0.12 * np.maximum(p[:, 1] - 17, 0)), 0.4)
    pad.add("touchpad", "core", flat, (-28, 2, -6), (28, 32, 10), step=0.16, tris=2600)

    def bar(p):  # the light bar along the top edge, behind the touchpad
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        band = np.abs(body(p) - 0.25) - 0.45
        trap = S.smax((np.abs(x) - (21.8 + 1.0 * (z + 13))) * 0.7, np.abs(z + 13) - 3.0, 2.2)  # wider at the front, round ends
        return S.smax(band, np.maximum(trap, 22 - y), 0.5)
    pad.add("lightbar", "light", bar, (-27, 18, -24), (27, 34, -4), step=0.2, tris=1500)
    dots = lambda x, y: np.min(np.stack([S.circle2(x, y, i * 2.3 + (1.15 if j % 2 else 0), -1.0 - j * 2.0, 0.78)
                                          for j in range(3) for i in range(-3 + j % 2, 3 + (0 if j % 2 else 1)) if abs(i) + j < 5]), axis=0)
    pad.add("speaker", "dark", pad.on_surface(dots, 0.4, 0.1), (-12, -7, -6), (12, 1, 12), step=0.1, tris=1300)
    pad.button("home", "face", lambda x, y: S.circle2(x, y, 0, -14.0, 4.3), 0, -14.0, 5, 1.0, HOME)
    for s_, role, nm in ((-1, VIEW, "share"), (1, MENU, "options")):
        pad.button(nm, "face", lambda x, y, s_=s_: S.box2(x, y, s_ * 32.0, 21.1, 1.6, 3.6, 1.5, s_ * -0.3),
                   s_ * 32.0, 21.1, 5, 1.0, role, press=0.6)
    for role, (cx, cy, g) in sony_symbols(49.9, 6.6, 11.5).items():
        pad.button("btn%d" % role, "face", lambda x, y, cx=cx, cy=cy: S.circle2(x, y, cx, cy, 5.2), cx, cy, 5.8, 2.4, role,
                   glyph=lambda x, y, g=g, cx=cx, cy=cy: g(x, y, (cx, cy)))
    arrows(pad, -49.9, 6.6, "face", lift=1.7, size=1.0, hw=4.5)
    pad.stick("stickL", -25.0, -13.4, LS, [0, 1], cap_r=8.5, height=10.2, dome=8.4, knurl=False)
    pad.stick("stickR", 25.0, -13.4, RS, [2, 3], cap_r=8.5, height=10.2, dome=8.4, knurl=False)
    box_bumpers(pad, (47.5, 33.0, -5.5), (9.6, 2.0, 4.6), 1.7, mat="shell")
    profile_trigger(pad, DS4_L2, (38.0, 56.5), (32.5, -15.0), mat="shell")
    return pad


# ---------------------------------------------------------------------------

# 11.6: the offset pads drawn again from a true outline and side profile
XB_HALF = [(0, 43.6), (21.5, 43.6), (32.2, 42.9), (43, 40.1), (54.8, 35.1), (58, 32.5), (59.5, 29.5), (60, 26),
           (61.4, 17), (63.6, 7), (67.8, -5), (72.6, -18.2), (76.1, -32), (77.2, -38.5), (77.4, -45.2), (76.4, -51.5),
           (73.6, -58), (70.9, -62), (67.5, -65.6), (64, -67.9), (60.2, -67), (56.6, -63.8), (50, -56.5), (42, -47.5),
           (35, -39.6), (30.5, -37.4), (22, -36.6), (13.8, -35.9), (0, -35.6)]
# Xbox 360: lower and rounder in the middle (a plug on top), wide shoulders,
# short round grips; taken off our own 2D picture (studio/qml/Veyra/pads/x360)
X360_HALF = [(0, 33.6), (12, 33.6), (19, 33.9), (26, 34.6), (34, 36.1), (44, 37.2), (51, 36.8), (55.9, 35.5), (59.8, 33.4),
             (62.5, 31.4), (65.5, 27.4), (68.1, 21.4), (70.2, 15.3), (72.5, 9.3), (74.4, 3.2), (76.0, -2.8), (77.3, -8.8),
             (78.0, -14.9), (78.0, -22.9), (77.5, -29.0), (76.0, -37.3), (74.3, -45.9), (71.0, -54.6), (67.6, -60.4),
             (63.2, -64.6), (59.2, -65.6), (55.4, -64.4), (51.7, -61.8), (44.1, -54.6), (37.3, -47.4), (29.3, -40.2),
             (23.1, -36.6), (12, -34.2), (0, -33.6)]
# a Pro-style pad: a flatter top, fuller and rounder grips, 152 mm wide
SW_HALF = [(0, 41.5), (20, 41.6), (34, 41.0), (46, 39.2), (55, 36.0), (61, 31.0), (64.5, 24), (67, 14), (70, 2),
           (73.2, -12), (75.6, -26), (76.2, -38), (75.4, -48), (72.6, -56.5), (68.4, -62.2), (63, -64.8), (57.6, -63.8),
           (53.4, -60.2), (48.2, -52.5), (41.8, -43.2), (35.4, -36.6), (27, -33.6), (14, -32.2), (0, -31.8)]


# The Xbox grip, swept down a curve: at each height y its cross-section is an
# ellipse round (x, z) of half width w and half depth h. The grips keep about
# 40 mm of depth all the way down while the centre slides back, then round off
# quickly: from the side the pad is a banana, deep at the triggers and at the
# grip ends and shallowest at the middle of the back. Sizes measured off a real
# pad (calipers), the shape is ours.
XB_GRIP = np.array([  # y, centre x, centre z, half width, half depth
    (24, 50.0, -9.0, 6.0, 0.5),
    (18, 51.0, -9.0, 9.0, 11.0),
    (10, 52.0, -9.0, 12.0, 18.0),
    (-4, 54.0, -8.5, 13.5, 18.5),
    (-16, 56.0, -9.5, 16.0, 19.5),
    (-28, 57.0, -12.5, 18.0, 20.0),
    (-40, 59.0, -14.0, 18.0, 21.0),
    (-46, 60.0, -15.5, 17.4, 20.5),
    (-52, 62.3, -18.0, 14.3, 20.0),
    (-55, 62.9, -18.7, 12.2, 19.7),  # from here the end rounds off: a quarter ellipse seen from the side
    (-58, 63.4, -19.4, 10.2, 18.6),
    (-61, 63.6, -20.0, 8.4, 16.9),
    (-64, 63.6, -20.6, 6.4, 14.0),
    (-66, 63.5, -20.9, 4.8, 11.0),
    (-67.5, 63.5, -21.0, 3.4, 6.6),
    (-68.5, 63.5, -21.0, 2.5, 0.3)])[::-1]


_XB_SPLINE = []


def xb_grip(ax, y, z):
    if not _XB_SPLINE:  # smooth curves through the rows: a kink between rows would show as a band
        from scipy.interpolate import PchipInterpolator
        t = XB_GRIP
        _XB_SPLINE.extend(PchipInterpolator(t[:, 0], t[:, i], extrapolate=False) for i in range(1, 5))
    yc = np.clip(y, XB_GRIP[0, 0], XB_GRIP[-1, 0])
    cx, cz, w, h = (f(yc) for f in _XB_SPLINE)
    w = w + 1.0  # a touch wider: the outline trims the sides
    h = np.maximum(h, 0.3)
    dx, dz = ax - cx, z - cz
    k0 = np.sqrt((dx / w) ** 2 + (dz / h) ** 2)
    k1 = np.sqrt((dx / (w * w)) ** 2 + (dz / (h * h)) ** 2)
    return k0 * (k0 - 1.0) / np.maximum(k1, 1e-6)  # an ellipse distance that keeps its slope near 1


def offset2(name, kind="series"):
    """Offset-stick pads: Xbox Series and One (one body), Xbox 360, Switch Pro."""
    switch, x360 = kind == "switch", kind == "x360"
    xb = kind in ("series", "one")
    out = S.Outline(S.mirrored(SW_HALF if switch else X360_HALF if x360 else XB_HALF), per=8)
    top = 41.5 if switch else 37.0 if x360 else 43.6
    sticks = ([(-37.5, 9.0), (20.5, -14.5)] if switch else [(-46.0, -3.5), (22.5, -27.0)] if x360
              else [(-40.0, 8.9), (19.8, -12.3)])

    def body(p):
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        ax = np.abs(x)
        zb = -11 - 0.4 * soft_lin(y + 14, 6) - 0.002 * x * x  # the back deepens towards the triggers
        mid = S.smax(S.round_box(p, (0, 4, -12), (64, 40, 25), 14), zb - z, 8)
        if switch:
            k = 0.78
            grip = S.round_cone(np.c_[ax, y, z * k], (52, -4, -8 * k), (63, -58, -19 * k), 15.5, 12.5)
        elif x360:  # short, round and full
            k = 0.8
            grip = S.round_cone(np.c_[ax, y, z * k], (53, -6, -8 * k), (63, -52, -17 * k), 17.0, 13.5)
        else:
            grip = xb_grip(ax, y, z)
        d = S.smin(mid, grip, 14)
        if not xb:
            housing = S.ellipsoid(np.c_[ax, y, z], (46, 25, -24), (14, 14, 16))
            d = S.smin(d, housing, 9)
        d = S.smax(d, out(x, y), 3.5)
        if x360:  # the battery pack clipped onto the back, a separate block with a seam round it
            pack = S.round_box(p, (0, -7, -17.5), (22, 14, 5.5), 3.5)
            d = S.smax(d, -np.maximum(np.abs(pack) - 0.4, -(d + 1.2)), 0.25)
            d = np.minimum(d, pack)
        if xb:
            cheek = S.ellipsoid(np.c_[ax, y, z], (58.5, 30, -28), (7, 15, 14.5))  # the outer wall beside LT/RT
            d = S.smin(d, S.smax(cheek, out(x, y), 2.0), 12)
            slot = S.round_box(np.c_[ax, y, z], (46.5, 46, -27.5), (11.4, 19.5, 14), 1.5)  # where LT/RT swing
            d = S.smax(d, -slot, 1.5)
            door = S.box2(x, y, 0, -8, 29, 38, 7)  # the battery door: a fine seam on the back
            d = S.smax(d, -np.maximum(np.abs(door) - 0.45, np.maximum(z + 12, -(d + 1.0))), 0.25)
        zf = 12 - 0.0008 * x * x - (0.11 if xb else 0.2) * soft_lin(-y - 8, 6) - 0.6 * soft_lin(y - (top - 19.5), 4)
        return S.smax(d, z - zf, 9)

    pad = Pad(name, body)
    print(name, flush=True)
    pad.add("shell", "shell", body, (-82, -72, -48), (82, 48, 16), step=0.45, tris=15000)
    if switch:
        hx, hy = 11.5, 15.5
        pad.button("home", "core", lambda x, y: S.circle2(x, y, hx, hy, 3.6), hx, hy, 4.5, 1.0, HOME,
                   glyph=lambda x, y: S.ring2(x, y, hx, hy, 2.6, 0.32), glyph_mat="glyph")
        pad.button("capture", "core", lambda x, y: S.box2(x, y, -hx, hy, 2.8, 2.8, 0.8), -hx, hy, 4, 1.0, HOME,
                   glyph=lambda x, y: S.circle2(x, y, -hx, hy, 1.6), glyph_mat="dark")
        pad.button("minus", "core", lambda x, y: S.box2(x, y, -15, 26, 3.0, 1.0, 0.9), -15, 26, 4, 1.0, VIEW)
        pad.button("plus", "core", lambda x, y: np.minimum(S.box2(x, y, 15, 26, 3.0, 1.0, 0.9), S.box2(x, y, 15, 26, 1.0, 3.0, 0.9)),
                   15, 26, 4, 1.0, MENU)
        bx, by, sp = 38.5, 9.0, 9.4
        names = {A: "B", B: "A", X: "Y", Y: "X"}
        dp = (-20.5, -14.5)
    elif x360:
        # the big round guide button with its ring of light, Back and Start beside it
        gy = 2.0
        pad.button("home", "guide", lambda x, y: S.circle2(x, y, 0, gy, 7.2), 0, gy, 8.5, 1.6, HOME)
        pad.add("ring", "light", pad.on_surface(lambda x, y: S.ring2(x, y, 0, gy, 9.1, 0.75), 0.5, 0.3),
                (-11, gy - 11, -4), (11, gy + 11, 20), step=0.12, tris=1400)

        def arrow(cx, cy, d):  # a small triangle pointing left (d=-1) or right (d=1)
            return lambda x, y: np.maximum(-d * (x - cx) - 1.2, np.abs(y - cy) - 0.5 * (1.4 - d * (x - cx)))
        for nm, role, cx in (("view", VIEW, -18.5), ("menu", MENU, 18.5)):
            pad.button(nm, "core", lambda x, y, cx=cx: S.box2(x, y, cx, 2.3, 3.6, 2.6, 2.2), cx, 2.3, 4.5, 1.1, role,
                       glyph=arrow(cx, 2.3, -1 if role == VIEW else 1))
        # the plug on top, between the bumpers
        pad.add("plug", "core", lambda p: S.round_box(p, (0, 34.5, -12), (12.5, 3.2, 6.0), 1.6),
                (-15, 29, -20), (15, 40, -4), step=0.25, tris=700)
        bx, by, sp = 48.2, 1.8, 10.8
        names = {A: "A", B: "B", X: "X", Y: "Y"}
        dp = (-23.7, -23.3)
    else:
        hy = 26.6
        pad.button("home", "core", lambda x, y: S.circle2(x, y, 0, hy, 6.6), 0, hy, 8, 1.2, HOME)
        pad.button("view", "core", lambda x, y: S.circle2(x, y, -11.1, 10.6, 3.1), -11.1, 10.6, 4, 1.2, VIEW,
                   glyph=lambda x, y: np.minimum(np.abs(S.box2(x, y, -11.5, 11.0, 1.0, 0.8, 0.1)) - 0.22, np.abs(S.box2(x, y, -10.7, 10.2, 1.0, 0.8, 0.1)) - 0.22))
        pad.button("menu", "core", lambda x, y: S.circle2(x, y, 11.1, 10.6, 3.1), 11.1, 10.6, 4, 1.2, MENU,
                   glyph=lambda x, y: np.minimum(np.minimum(S.seg2(x, y, 10.0, 11.5, 12.2, 11.5, 0.22), S.seg2(x, y, 10.0, 10.6, 12.2, 10.6, 0.22)), S.seg2(x, y, 10.0, 9.7, 12.2, 9.7, 0.22)))
        if kind == "series":  # the One has no Share button
            pad.button("share", "core", lambda x, y: S.box2(x, y, 0, 1.9, 2.6, 1.6, 1.2), 0, 1.9, 4, 1.0, HOME)
        bx, by, sp = 39.3, 10.2, 10.0
        names = {A: "A", B: "B", X: "X", Y: "Y"}
        dp = (-20.15, -14.75)
    pos = {A: (bx, by - sp), B: (bx + sp, by), X: (bx - sp, by), Y: (bx, by + sp)}
    for role, (cx, cy) in pos.items():
        r_ = 5.0 if x360 else 4.5
        pad.button("btn%d" % role, "face%d" % role if x360 else "face", lambda x, y, cx=cx, cy=cy, r_=r_: S.circle2(x, y, cx, cy, r_),
                   cx, cy, r_ + 0.6, 2.4, role, glyph=letter(names[role], cx, cy))
    if switch:
        cross_dpad(pad, *dp, size=1.05, base_r=11.0)
    elif x360:
        cross_dpad(pad, *dp, size=1.2, base_r=13.0)
    elif kind == "one":  # a plain plus in a shallow round well
        cross_dpad(pad, *dp, size=1.15, base_r=11.5)
    else:
        cross_dpad(pad, *dp, size=1.2, base_r=13.6, full=True)
    if x360:  # concave caps with a ribbed rim, no skirt
        pad.stick("stickL", *sticks[0], LS, [0, 1], cap_r=9.8, height=9.0)
        pad.stick("stickR", *sticks[1], RS, [2, 3], cap_r=9.8, height=9.0)
    else:
        pad.stick("stickL", *sticks[0], LS, [0, 1], cap_r=9.4, height=10.5, dome=10.6)
        pad.stick("stickR", *sticks[1], RS, [2, 3], cap_r=9.4, height=10.5, dome=10.6)
    if x360:  # narrow separate bumpers, big triggers over the shoulders
        shell_shoulders(pad, top,
                        dict(x=(28.0, 57.0), z=(-14.5, 1.5), y=24.0, off=(0.2, 3.4)),
                        dict(x=(36.0, 57.0), z=(-48.0, -15.5), y=19.0, off=(1.2, 7.5), pivot=(37.0, -15.0)),
                        mat_b="core", mat_t="core")
    else:
        shell_shoulders(pad, top,
                        dict(x=(20.0, 57.5), z=(-15.5, 2.5), y=27.0, off=(0.2, 3.4)),
                        dict(x=(35.5, 57.5), z=(-52.0, -16.5), y=22.0, off=(1.2, 7.0), pivot=(40.0, -16.0)) if switch else None,
                        mat_b="core", mat_t="core",
                        bridge=None if switch else dict(x=(-19.6, 19.6), z=(-15.5, 1.5), y=30.0, off=(0.2, 2.6)))
    if xb:
        profile_trigger(pad, XB_LT, (35.5, 57.5), (39.0, -30.0), angle=-12.0)  # the pivot sits high, over the finger
    for i, (sx_, sy_) in enumerate(sticks if kind == "series" else []):  # light rims round the stick holes
        rim = lambda x, y, sx_=sx_, sy_=sy_: S.ring2(x, y, sx_, sy_, 12.4, 0.9)
        pad.add("rim%d" % i, "shell", pad.on_surface(rim, 0.9, 0.5), (sx_ - 14, sy_ - 14, -10), (sx_ + 14, sy_ + 14, 20), step=0.15, tris=1600)
    return pad


MODELS = {"ps5": dualsense, "ps4": dualshock4,
          "series": lambda: offset2("series"), "one": lambda: offset2("one", "one"),
          "x360": lambda: offset2("x360", "x360"), "switch": lambda: offset2("switch", "switch")}


def studio_hdr(path, w=256, h=128):
    """A soft photo studio for the reflections: a light grey room, a big
    softbox above the front and two strip lights at the sides."""
    u = (np.arange(w) + 0.5) / w
    v = (np.arange(h) + 0.5) / h
    phi = (u - 0.5) * 2 * np.pi
    th = (0.5 - v) * np.pi
    P, T = np.meshgrid(phi, th)
    d = np.stack([np.cos(T) * np.sin(P), np.sin(T), np.cos(T) * np.cos(P)], axis=-1)
    up = d[..., 1]
    room = 0.55 + 0.35 * np.clip(up, 0, 1) - 0.25 * np.clip(-up, 0, 1)
    img = np.stack([room * 0.98, room * 0.99, room * 1.02], axis=-1)

    def soft(center, size, power):
        c = np.asarray(center, float)
        c /= np.linalg.norm(c)
        cosang = np.clip(np.sum(d * c, axis=-1), -1, 1)
        a = np.arccos(cosang)
        return power * np.clip(1 - (a / size) ** 4, 0, 1)
    img += soft((0.0, 0.85, 0.55), 0.55, 7.0)[..., None]
    img += soft((-1.0, 0.2, 0.15), 0.22, 4.0)[..., None] * np.array([1.0, 1.0, 1.05])
    img += soft((1.0, 0.25, -0.1), 0.22, 3.0)[..., None] * np.array([1.05, 1.0, 0.98])
    img += soft((0.0, 0.1, -1.0), 0.35, 1.6)[..., None]
    # Radiance RGBE with run-length scanlines of literal chunks
    mx = img.max(axis=-1)
    e = np.ceil(np.log2(np.maximum(mx, 1e-32)))
    m = img / np.power(2.0, e)[..., None] * 256.0
    rgbe = np.concatenate([np.clip(m, 0, 255), (e + 128)[..., None]], axis=-1).astype(np.uint8)
    rgbe[mx < 1e-32] = 0
    with open(path, "wb") as f:
        f.write(b"#?RADIANCE\nFORMAT=32-bit_rle_rgbe\n\n-Y %d +X %d\n" % (h, w))
        for row in rgbe:
            f.write(bytes([2, 2, w >> 8, w & 255]))
            for c in range(4):
                ch = row[:, c]
                for i in range(0, w, 128):
                    chunk = ch[i:i + 128]
                    f.write(bytes([len(chunk)]) + chunk.tobytes())


# 11.10: the Series, DualSense and DualShock 4 in the program come from the
# Blender models (glb_pads.py); these drawn ones are made only when named
FROM_GLB = ("series", "ps5", "ps4")


def main():
    names = sys.argv[1:] or [n for n in MODELS if n not in FROM_GLB]
    os.makedirs(OUT, exist_ok=True)
    data = {}
    for n in names:
        data[n] = MODELS[n]().write()
    studio_hdr(os.path.join(OUT, "studio.hdr"))
    for n, d in data.items():
        js = ["// SPDX-License-Identifier: GPL-3.0-only",
              "// 11.6: generated by studio/pads3d/make_pads3d.py; do not edit by hand.",
              ".pragma library",
              "var pad = %s" % json.dumps(d, separators=(",", ":"))]
        path = os.path.join(OUT, n + ".js")
        with open(path, "w") as f:
            f.write("\n".join(js) + "\n")
        with open(os.path.join(OUT, "Pad_%s.qml" % n), "w") as f:
            f.write("// SPDX-License-Identifier: GPL-3.0-only\n"
                    "// 11.5: generated by studio/pads3d/make_pads3d.py; do not edit by hand.\n"
                    "import QtQuick3D\nimport \"%s.js\" as D\nPadParts { pad: D.pad }\n" % n)
        print("wrote", path, os.path.getsize(path) // 1024, "KB")


if __name__ == "__main__":
    main()
