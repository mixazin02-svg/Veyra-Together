# SPDX-License-Identifier: GPL-3.0-only
# 11.5: turns signed distance functions into compact meshes for Qt Quick 3D
# (ProceduralMesh in together/Pad3D.qml). Needs numpy, scikit-image, pyfqmr.
import numpy as np
from skimage.measure import marching_cubes
import pyfqmr


def grad(f, pts, eps):
    out = np.zeros_like(pts)
    for i in range(3):
        d = np.zeros(3)
        d[i] = eps
        out[:, i] = f(pts + d) - f(pts - d)
    n = np.linalg.norm(out, axis=1, keepdims=True)
    return out / np.maximum(n, 1e-12)


def evaluate(f, lo, hi, step):
    xs = np.arange(lo[0], hi[0] + step, step)
    ys = np.arange(lo[1], hi[1] + step, step)
    zs = np.arange(lo[2], hi[2] + step, step)
    vol = np.empty((len(xs), len(ys), len(zs)), np.float32)
    yy, zz = np.meshgrid(ys, zs, indexing="ij")
    for i, x in enumerate(xs):
        pts = np.stack([np.full(yy.size, x), yy.ravel(), zz.ravel()], axis=1)
        vol[i] = f(pts).reshape(yy.shape)
    return vol


def extract(f, lo, hi, step, tris):
    """Mesh of the zero set of f inside the box lo..hi, about `tris` triangles."""
    lo = np.asarray(lo, float) - 2 * step
    hi = np.asarray(hi, float) + 2 * step
    vol = evaluate(f, lo, hi, step)
    if vol.min() >= 0 or vol.max() <= 0:
        raise ValueError("no surface in the box")
    v, fc, _, _ = marching_cubes(vol, 0.0, spacing=(step, step, step))
    v = v + lo
    if tris and len(fc) > tris:
        s = pyfqmr.Simplify()
        s.setMesh(v, fc)
        s.simplify_mesh(target_count=int(tris), aggressiveness=5, preserve_border=True, verbose=False)
        v, fc, _ = s.getMesh()
    v = np.asarray(v, float)
    fc = np.asarray(fc, np.int64)
    # pull the decimated vertices back onto the surface, then smooth normals
    for _ in range(2):
        n = grad(f, v, step * 0.25)
        v = v - n * f(v)[:, None]
    n = grad(f, v, step * 0.25)
    # outward winding
    a, b, c = v[fc[:, 0]], v[fc[:, 1]], v[fc[:, 2]]
    fn = np.cross(b - a, c - a)
    flip = np.sum(fn * (n[fc[:, 0]] + n[fc[:, 1]] + n[fc[:, 2]]), axis=1) < 0
    fc[flip] = fc[flip][:, [0, 2, 1]]
    return v, n, fc


def split(v, n, fc, inside):
    """Two meshes: triangles whose centre (and normal) `inside` accepts, and the rest."""
    c = (v[fc[:, 0]] + v[fc[:, 1]] + v[fc[:, 2]]) / 3
    cn = n[fc[:, 0]] + n[fc[:, 1]] + n[fc[:, 2]]
    cn = cn / np.maximum(np.linalg.norm(cn, axis=1, keepdims=True), 1e-9)
    m = inside(c, cn)
    return compact(v, n, fc[m]), compact(v, n, fc[~m])


def compact(v, n, fc):
    used = np.unique(fc)
    remap = np.full(len(v), -1, np.int64)
    remap[used] = np.arange(len(used))
    return v[used], n[used], remap[fc]


ALPHA = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789+/"


def pack(values):
    """Non-negative ints below 2^18 as three base-64 characters each."""
    vals = np.asarray(values, np.int64).ravel()
    if vals.size and (vals.min() < 0 or vals.max() >= 1 << 18):
        raise ValueError("value out of range")
    a = np.array(list(ALPHA))
    return "".join(np.stack([a[(vals >> 12) & 63], a[(vals >> 6) & 63], a[vals & 63]], axis=1).ravel())


def pack2(values):
    """Ints 0..4095 as two base-64 characters each."""
    vals = np.asarray(values, np.int64).ravel()
    a = np.array(list(ALPHA))
    return "".join(np.stack([a[(vals >> 6) & 63], a[vals & 63]], axis=1).ravel())


def encode(v, n, fc, origin=(0, 0, 0)):
    p = np.round((v - np.asarray(origin, float)) * 50).astype(np.int64) + 32768  # 0.02 mm
    q = np.clip(np.round((n + 1) * 2047.5), 0, 4095).astype(np.int64)  # normals in 1/2048
    return {"p": pack(p), "n": pack2(q), "i": pack(fc), "v": int(len(v)), "t": int(len(fc))}
