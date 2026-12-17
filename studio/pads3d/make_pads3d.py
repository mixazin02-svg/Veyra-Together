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

    def stick(self, name, cx, cy, role, ax, cap_r=10.5, height=9.0, mat="stick"):
        c, nrm = self.surface(cx, cy)
        pivot = c - np.array([0, 0, 7.0])

        def f(p):
            q = p - c
            shaft = S.round_box(q, (0, 0, height * 0.35), (5.2, 5.2, height * 0.45), 0.8)
            shaft = np.maximum(S.length(q[:, :2]) - 5.0, np.abs(q[:, 2] - height * 0.3) - height * 0.55)
            r2 = S.length(q[:, :2])
            cap = np.maximum(r2 - cap_r, np.abs(q[:, 2] - height) - 2.6)
            cap = S.smax(cap, -(S.length(q - np.array([0, 0, height + 34.0])) - 34.6), 0.8)  # dish
            cap = S.smin(cap, np.maximum(np.abs(r2 - cap_r + 0.6) - 0.9, np.abs(q[:, 2] - height - 1.6) - 0.9), 0.6)  # rim
            return S.smin(shaft, cap, 2.2)
        lo = (cx - cap_r - 2, cy - cap_r - 2, c[2] - 6)
        hi = (cx + cap_r + 2, cy + cap_r + 2, c[2] + height + 4)
        self.add(name, mat, f, lo, hi, step=0.25, tris=3000, kind="stick", role=role, origin=pivot, ax=ax)

        # the rubber ring around the cap: dots of grip
        def g(p):
            q = p - c
            r2 = S.length(q[:, :2])
            ang = np.arctan2(q[:, 1], q[:, 0])
            bump = np.abs(np.angle(np.exp(1j * (ang * 18)))) / 18 * r2 - 0.55
            ring = np.maximum(np.abs(r2 - cap_r) - 0.35, np.abs(q[:, 2] - height + 0.6) - 1.3)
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


def arrows(pad, dx, dy, mat, lift=1.6, size=1.0, glyphs=True):
    """Four separate direction buttons pointing out of (dx, dy)."""
    for role, ang in ((UP, 90), (RIGHT, 0), (DOWN, -90), (LEFT, 180)):
        a = np.radians(ang)
        cx, cy = dx + np.cos(a) * 8.6 * size, dy + np.sin(a) * 8.6 * size

        def arrow(x, y, a=a):
            c, s = np.cos(-a), np.sin(-a)
            u = (c * (x - dx) - s * (y - dy)) / size
            w = (s * (x - dx) + c * (y - dy)) / size
            box = S.box2(u, w, 8.6, 0, 5.2, 3.7, 1.4)
            return S.smax(box, np.abs(w) - (u - 1.6) * 1.0, 0.7) * size
        g = None
        if glyphs:
            g = lambda x, y, a=a, cx=cx, cy=cy: S.tri2(np.cos(-a + np.pi / 2) * (x - cx) - np.sin(-a + np.pi / 2) * (y - cy) + cx,
                                                  np.sin(-a + np.pi / 2) * (x - cx) + np.cos(-a + np.pi / 2) * (y - cy) + cy, cx, cy + 0.3, 1.2)
        pad.button("dpad%d" % role, mat, arrow, cx, cy, 9.5 * size, lift, role, glyph=g)


def cross_dpad(pad, dx, dy, mat="core"):
    """A disc with a plus on it: the arms are the buttons."""
    pad.button("dpadBase", mat, lambda x, y: S.circle2(x, y, dx, dy, 10.5), dx, dy, 11.5, 0.9, -1)
    for role, ang in ((UP, 90), (RIGHT, 0), (DOWN, -90), (LEFT, 180)):
        a = np.radians(ang)
        cx, cy = dx + np.cos(a) * 5.5, dy + np.sin(a) * 5.5

        def arm(x, y, a=a):
            c, s = np.cos(-a), np.sin(-a)
            u = c * (x - dx) - s * (y - dy)
            w = s * (x - dx) + c * (y - dy)
            return S.smax(S.box2(u, w, 5.4, 0, 4.4, 3.3, 1.0), np.abs(w) - (u + 0.6), 0.5)
        pad.button("dpad%d" % role, mat, arm, cx, cy, 6.5, 2.0, role, press=0.8)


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


# ---------------------------------------------------------------------------
# Pads in the style of the PlayStation 5 and PlayStation 4 controllers.

def sony(name, ds4=False):
    def body(p):
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        if ds4:
            mid = S.round_box(p, (0, 13, -6), (54, 29, 14.5), 12)
            g1 = S.round_cone(p, (-42, 2, -7), (-56, -44, -22), 21.0, 16.0)
            g2 = S.round_cone(p, (42, 2, -7), (56, -44, -22), 21.0, 16.0)
        else:
            mid = S.round_box(p, (0, 12, -6), (58, 30, 14.5), 12)
            g1 = S.round_cone(p, (-44, 4, -6), (-61, -45, -20), 22.5, 16.5)
            g2 = S.round_cone(p, (44, 4, -6), (61, -45, -20), 22.5, 16.5)
        d = S.smin(mid, S.smin(g1, g2, 1), 14 if not ds4 else 11)
        cut = np.sqrt(x * x + (y + 63) ** 2) - (40 if not ds4 else 39)
        d = S.smax(d, -cut, 9)
        face = z - (8.5 - 0.0009 * x * x - 0.006 * np.maximum(-y - 2, 0) ** 2)
        return S.smax(d, face, 7)

    pad = Pad(name, body)
    print(name, flush=True)
    box = ((-84, -66, -42), (84, 44, 16))
    if ds4:
        pad.add("shell", "shell", body, *box, step=0.5, tris=12000)
    else:
        # the dark body and, 0.35 mm above it, the light shell plates with a seam
        def core_region(p):
            x, y, z = p[:, 0], p[:, 1], p[:, 2]
            mid = S.box2(x, y, 0, -16, 29.5, 20.5, 6)
            legs = np.minimum(S.seg2(x, y, -27, -8, -43, -58, 8.5), S.seg2(x, y, 27, -8, 43, -58, 8.5))
            front = S.smin(mid, legs, 6)
            back = np.maximum(S.box2(x, y, 0, -22, 40, 17, 10), z + 9)
            top = np.maximum(S.box2(x, y, 0, 46, 40, 6, 3), z + 2)
            return np.minimum(np.minimum(front, back), top)

        def shell(p):
            return S.smax(body(p) - 0.35, -core_region(p), 0.35)
        pad.add("core", "core", body, *box, step=0.55, tris=7000)
        pad.add("shell", "shell", shell, *box, step=0.4, tris=11000)

    if ds4:
        tp = lambda x, y: S.box2(x, y, 0, 26, 24.5, 12.5, 3)
        pad.add("touchpad", "core", pad.on_surface(tp, 1.0, 0.6), (-27, 11, -4), (27, 41, 14), step=0.18, tris=2400)

        def bar(p):
            x, y, z = p[:, 0], p[:, 1], p[:, 2]
            return S.smax(np.abs(body(p) - 0.3) - 0.5, np.maximum(np.abs(x) - 20, np.maximum(-(z + 13) , np.abs(y - 37) - 4.5)), 0.6)
        pad.add("lightbar", "light", bar, (-24, 28, -32), (24, 46, -8), step=0.2, tris=1500)
    else:
        tp = lambda x, y: S.box2(x, y, 0, 27, 21, 12.5, 3.5)
        pad.add("touchpad", "shell", pad.on_surface(tp, 1.3, 0.8), (-24, 12, -4), (24, 42, 14), step=0.18, tris=2400)
        for s in (-1, 1):
            strip = lambda x, y, s=s: S.arc2(x * s, y, -2, 27, 24.8, 0.7, -0.5, 0.5)
            pad.add("light" + ("L" if s < 0 else "R"), "light", pad.on_surface(strip, 0.9, 0.3),
                    (min(s * 26, s * 18) - 3, 12, -4), (max(s * 26, s * 18) + 3, 42, 14), step=0.15, tris=700)
    # speaker dots
    dots = lambda x, y: np.min(np.stack([S.circle2(x, y, i * 3.2, 8.6 - j * 2.6, 0.7) for i in range(-3, 4) for j in range(2) if abs(i) + j < 4]), axis=0)
    pad.add("speaker", "dark", pad.on_surface(dots, 0.6, 0.1), (-12, 4, -4), (12, 12, 12), step=0.12, tris=1200)
    pad.button("home", "face", lambda x, y: S.circle2(x, y, 0, -4.5, 4.6), 0, -4.5, 5, 1.2, HOME,
               glyph=lambda x, y: S.ring2(x, y, 0, -4.5, 2.4, 0.35))
    if not ds4:
        pad.button("mute", "face", lambda x, y: S.box2(x, y, 0, -12.5, 4.5, 1.4, 1.3), 0, -12.5, 5, 0.9, HOME)
    ox = 33 if ds4 else 34
    pad.button("create", "face", lambda x, y: S.box2(x, y, -ox, 31, 1.6, 4.4, 1.5, -0.35), -ox, 31, 6, 1.1, VIEW)
    pad.button("options", "face", lambda x, y: S.box2(x, y, ox, 31, 1.6, 4.4, 1.5, 0.35), ox, 31, 6, 1.1, MENU)

    bx = 43.5 if ds4 else 45.5
    for role, (cx, cy, g) in sony_symbols(bx, 12.5, 10.2).items():
        pad.button("btn%d" % role, "face", lambda x, y, cx=cx, cy=cy: S.circle2(x, y, cx, cy, 4.9), cx, cy, 5.5, 2.4, role,
                   glyph=lambda x, y, g=g, cx=cx, cy=cy: g(x, y, (cx, cy)))
    arrows(pad, -bx, 12.5, "face")
    sx = 23 if ds4 else 24.5
    pad.stick("stickL", -sx, -9.5, LS, [0, 1])
    pad.stick("stickR", sx, -9.5, RS, [2, 3])
    shoulders(pad, 43 if ds4 else 45, (30.0, -8.5), 41.5, -5.5)
    return pad


# ---------------------------------------------------------------------------
# Pads in the style of the Xbox Series controller and the Switch Pro controller.

def offset_pad(name, switch=False):
    def body(p):
        x, y, z = p[:, 0], p[:, 1], p[:, 2]
        mid = S.round_box(p, (0, 10, -9), (53, 28, 16), 16)
        g1 = S.round_cone(p, (-40, 0, -9), (-53, -40, -21), 24.5, 18.5)
        g2 = S.round_cone(p, (40, 0, -9), (53, -40, -21), 24.5, 18.5)
        d = S.smin(mid, S.smin(g1, g2, 1), 16)
        cut = np.sqrt(x * x + (y + 60) ** 2) - 36
        d = S.smax(d, -cut, 11)
        face = z - (8.0 - 0.0008 * x * x - 0.0045 * np.maximum(-y - 4, 0) ** 2 - 0.004 * np.maximum(y - 24, 0) ** 2)
        return S.smax(d, face, 9)

    pad = Pad(name, body)
    print(name, flush=True)
    pad.add("shell", "shell", body, (-82, -66, -44), (82, 44, 16), step=0.5, tris=12000)
    # home button with a plain ring, then view / menu / share
    hy = 24.5
    pad.button("home", "core", lambda x, y: S.circle2(x, y, 0, hy, 7.0), 0, hy, 8, 1.4, HOME,
               glyph=lambda x, y: np.minimum(S.ring2(x, y, 0, hy, 4.2, 0.45), S.circle2(x, y, 0, hy, 1.3)), glyph_mat="glyph")
    if switch:
        pad.button("minus", "core", lambda x, y: S.box2(x, y, -13, 25, 3.2, 1.1, 1.0), -13, 25, 4, 1.0, VIEW)
        pad.button("plus", "core", lambda x, y: np.minimum(S.box2(x, y, 13, 25, 3.2, 1.1, 1.0), S.box2(x, y, 13, 25, 1.1, 3.2, 1.0)), 13, 25, 4, 1.0, MENU)
        pad.button("capture", "core", lambda x, y: S.box2(x, y, -12, 15, 2.6, 2.6, 0.8), -12, 15, 4, 1.0, HOME)
    else:
        pad.button("view", "core", lambda x, y: S.circle2(x, y, -10.5, 12.5, 3.0), -10.5, 12.5, 4, 1.2, VIEW,
                   glyph=lambda x, y: np.minimum(np.abs(S.box2(x, y, -10.9, 12.9, 1.0, 0.8, 0.1)) - 0.22, np.abs(S.box2(x, y, -10.1, 12.1, 1.0, 0.8, 0.1)) - 0.22))
        pad.button("menu", "core", lambda x, y: S.circle2(x, y, 10.5, 12.5, 3.0), 10.5, 12.5, 4, 1.2, MENU,
                   glyph=lambda x, y: np.minimum(np.minimum(S.seg2(x, y, 9.4, 13.4, 11.6, 13.4, 0.22), S.seg2(x, y, 9.4, 12.5, 11.6, 12.5, 0.22)), S.seg2(x, y, 9.4, 11.6, 11.6, 11.6, 0.22)))
        pad.button("share", "core", lambda x, y: S.box2(x, y, 0, 8.5, 2.6, 1.7, 1.2), 0, 8.5, 4, 1.0, HOME)
    # face buttons by position: south, east, west, north
    bx, by, sp = 36.5, 11.5, 8.4
    names = {A: "B", B: "A", X: "Y", Y: "X"} if switch else {A: "A", B: "B", X: "X", Y: "Y"}
    pos = {A: (bx, by - sp), B: (bx + sp, by), X: (bx - sp, by), Y: (bx, by + sp)}
    for role, (cx, cy) in pos.items():
        pad.button("btn%d" % role, "face", lambda x, y, cx=cx, cy=cy: S.circle2(x, y, cx, cy, 4.6), cx, cy, 5.2, 2.6, role,
                   glyph=letter(names[role], cx, cy))
    cross_dpad(pad, -20, -10.5)
    pad.stick("stickL", -35.5, 11.5, LS, [0, 1], cap_r=10.0, height=10.0)
    pad.stick("stickR", 20, -10.5, RS, [2, 3], cap_r=10.0, height=10.0)
    shoulders(pad, 41, (28.0, -11.0), 39.5, -8.0, mat_b="shell", mat_t="shell" if not switch else "core", reach=(-0.4, 1.15), width=12.0)
    return pad


MODELS = {"ps5": lambda: sony("ps5"), "ps4": lambda: sony("ps4", ds4=True),
          "series": lambda: offset_pad("series"), "switch": lambda: offset_pad("switch", switch=True)}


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


def main():
    names = sys.argv[1:] or list(MODELS)
    os.makedirs(OUT, exist_ok=True)
    data = {}
    for n in names:
        data[n] = MODELS[n]().write()
    studio_hdr(os.path.join(OUT, "studio.hdr"))
    for n, d in data.items():
        js = ["// SPDX-License-Identifier: GPL-3.0-only",
              "// 11.5: generated by studio/pads3d/make_pads3d.py; do not edit by hand.",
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
