# SPDX-License-Identifier: GPL-3.0-only
"""11.10: the built-in 3D gamepads from Blender models (glTF binary, .glb).

The project's own models of the Xbox Series, DualSense, DualShock 4 and
DualShock 3 are drawn in Blender, one object per part (named "A", "Stick L",
"R2"...). This turns such a file into together/pad3d/<model>.js part by part,
so buttons sink, sticks tilt and triggers turn with the live input:

    python glb_pads.py series Xbox_Series_XS.glb
    python glb_pads.py ps5 DualSense.glb
    python glb_pads.py ps4 DualShock_4.glb
    python glb_pads.py ps3 DualShock_3.glb
    python glb_pads.py series Xbox_Series_XS.glb OUT/my-pads   # a my-pads folder

No brand marks go into the program: the logos on the home buttons become
plain round buttons, and the names on the backs and fronts are left out.
Needs numpy and pyfqmr.
"""
import json, os, struct, sys
import numpy as np
import pyfqmr
from mesh import encode

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "..", "qml", "Veyra", "together", "pad3d")

# ---------------------------------------------------------------------------
# glTF binary -> parts in millimetres; frame: x right, y up (to the
# shoulders), z out of the face

CT = {5120: np.int8, 5121: np.uint8, 5122: np.int16, 5123: np.uint16, 5125: np.uint32, 5126: np.float32}
NC = {"SCALAR": 1, "VEC2": 2, "VEC3": 3, "VEC4": 4, "MAT4": 16}


def quat(q):
    x, y, z, w = q
    return np.array([[1 - 2 * (y * y + z * z), 2 * (x * y - z * w), 2 * (x * z + y * w)],
                     [2 * (x * y + z * w), 1 - 2 * (x * x + z * z), 2 * (y * z - x * w)],
                     [2 * (x * z - y * w), 2 * (y * z + x * w), 1 - 2 * (x * x + y * y)]])


def local(nd):
    if "matrix" in nd:
        return np.array(nd["matrix"], float).reshape(4, 4).T
    S = np.diag(list(nd.get("scale", [1, 1, 1])) + [1])
    R = np.eye(4)
    R[:3, :3] = quat(nd.get("rotation", [0, 0, 0, 1]))
    T = np.eye(4)
    T[:3, 3] = nd.get("translation", [0, 0, 0])
    return T @ R @ S


def load(path):
    """Triangle lists, one per node and material: node, material, v (mm), f."""
    with open(path, "rb") as fh:
        b = fh.read()
    if b[:4] != b"glTF":
        raise SystemExit(path + ": not a .glb file")
    n = struct.unpack_from("<I", b, 12)[0]
    j = json.loads(b[20:20 + n])
    off = 20 + n
    blob = b[off + 8:off + 8 + struct.unpack_from("<I", b, off)[0]]

    def acc(i):
        a = j["accessors"][i]
        bv = j["bufferViews"][a["bufferView"]]
        dt = np.dtype(CT[a["componentType"]]).newbyteorder("<")
        k = NC[a["type"]]
        start = bv.get("byteOffset", 0) + a.get("byteOffset", 0)
        stride = bv.get("byteStride", 0) or dt.itemsize * k
        raw = np.frombuffer(blob, np.uint8, (a["count"] - 1) * stride + dt.itemsize * k, start)
        rows = np.lib.stride_tricks.as_strided(raw, (a["count"], dt.itemsize * k), (stride, 1))
        return np.ascontiguousarray(rows).view(dt).reshape(a["count"], k)

    mats = []
    for m in j.get("materials", []):
        pb = m.get("pbrMetallicRoughness", {})
        mats.append({"name": m.get("name", ""), "color": pb.get("baseColorFactor", [1, 1, 1, 1]),
                     "metal": pb.get("metallicFactor", 1.0), "rough": pb.get("roughnessFactor", 1.0)})
    out = []

    def walk(i, M):
        nd = j["nodes"][i]
        W = M @ local(nd)
        if "mesh" in nd:
            for p in j["meshes"][nd["mesh"]]["primitives"]:
                if p.get("mode", 4) != 4:
                    continue
                v = acc(p["attributes"]["POSITION"]).astype(float)
                f = acc(p["indices"]).astype(np.int64).reshape(-1, 3) if "indices" in p else np.arange(len(v)).reshape(-1, 3)
                v = v @ W[:3, :3].T + W[:3, 3]
                if np.linalg.det(W[:3, :3]) < 0:
                    f = f[:, [0, 2, 1]]
                mat = mats[p["material"]] if "material" in p else {"name": "", "color": [0.8, 0.8, 0.8, 1], "metal": 0, "rough": 0.5}
                out.append({"node": nd.get("name", ""), "mat": mat, "v": v * 1000.0, "f": f})
        for c in nd.get("children", []):
            walk(c, W)

    for r in j["scenes"][j.get("scene", 0)]["nodes"]:
        walk(r, np.eye(4))
    return out


def srgb(c):
    c = np.clip(np.asarray(c[:3], float), 0, 1)
    s = np.where(c <= 0.0031308, 12.92 * c, 1.055 * c ** (1 / 2.4) - 0.055)
    return "#%02x%02x%02x" % tuple(int(x * 255 + 0.5) for x in s)


# ---------------------------------------------------------------------------
# mesh helpers

def weld(v, f):
    """Blender writes a vertex per corner where the normals split; vertices at
    one place with one normal are one again."""
    key = np.round(v * 1000).astype(np.int64)
    _, first, inv = np.unique(key, axis=0, return_index=True, return_inverse=True)
    return v[first], inv.reshape(-1)[f]


def normals(v, f, crease=55.0):
    """Smooth normals, but sharp where faces meet at more than `crease` degrees
    (the edges of a button, the rim of a shell): the corner gets its own vertex."""
    a, b, c = v[f[:, 0]], v[f[:, 1]], v[f[:, 2]]
    fn = np.cross(b - a, c - a)
    area = np.linalg.norm(fn, axis=1)
    keep = area > 1e-9
    f, fn, area = f[keep], fn[keep], area[keep]
    fu = fn / area[:, None]
    # the corners of every triangle, grouped by vertex
    corner_v = f.reshape(-1)
    corner_t = np.repeat(np.arange(len(f)), 3)
    order = np.argsort(corner_v, kind="stable")
    cos = np.cos(np.radians(crease))
    nv, nn, newf = [], [], np.empty_like(f)
    cv, ct = corner_v[order], corner_t[order]
    starts = np.flatnonzero(np.r_[True, cv[1:] != cv[:-1]])
    ends = np.r_[starts[1:], len(cv)]
    for s, e in zip(starts, ends):
        tris = ct[s:e]
        vid = cv[s]
        left = list(range(len(tris)))
        while left:
            seed = tris[left[0]]
            group = [k for k in left if fu[tris[k]] @ fu[seed] >= cos]
            left = [k for k in left if k not in group]
            g = tris[group]
            n = fn[g].sum(0)
            n /= max(np.linalg.norm(n), 1e-12)
            idx = len(nv)
            nv.append(v[vid])
            nn.append(n)
            for t in g:
                row = f[t]
                newf[t][row == vid] = idx
    return np.array(nv), np.array(nn), newf


def simplify(v, f, tris):
    """About `tris` triangles. Open edges stay where they are, unless that
    keeps the part far above its share (the many small loose pieces of a port)."""
    if not tris or len(f) <= tris:
        return v, f
    for border in (True, False):
        s = pyfqmr.Simplify()
        s.setMesh(v, f)
        s.simplify_mesh(target_count=int(tris), aggressiveness=5, preserve_border=border, verbose=False)
        v2, f2, _ = s.getMesh()
        if len(f2) <= tris * 1.5:
            return np.asarray(v2, float), np.asarray(f2, np.int64)
    return cluster(v, f, tris)


def cluster(v, f, tris):
    """Vertex clustering, for the small dense details (ports, screws) where
    edge collapsing gets stuck: vertices in one cell of a grid become one."""
    size = (v.max(0) - v.min(0)).max()
    best = (v, f)
    for cells in (64, 48, 36, 28, 22, 16, 12):
        q = np.floor((v - v.min(0)) / (size / cells)).astype(np.int64)
        _, first, inv = np.unique(q, axis=0, return_index=True, return_inverse=True)
        inv = inv.reshape(-1)
        g = inv[f]
        g = g[(g[:, 0] != g[:, 1]) & (g[:, 1] != g[:, 2]) & (g[:, 0] != g[:, 2])]
        g = np.unique(g, axis=0)
        # the middle of each cell's vertices
        nv = np.zeros((len(first), 3))
        np.add.at(nv, inv, v)
        nv /= np.bincount(inv, minlength=len(first))[:, None]
        best = (nv, g)
        if len(g) <= tris * 1.5:
            break
    return best


def area(v, f):
    return 0.5 * np.linalg.norm(np.cross(v[f[:, 1]] - v[f[:, 0]], v[f[:, 2]] - v[f[:, 0]]), axis=1).sum()


def components(v, f):
    """Connected pieces of a triangle list (by shared vertices): lists of triangle indices."""
    parent = np.arange(len(v))

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x
    for a, b, c in f:
        ra, rb, rc = find(a), find(b), find(c)
        parent[rb] = ra
        parent[find(rc)] = ra
    root = np.array([find(a) for a in f[:, 0]])
    return [np.flatnonzero(root == r) for r in np.unique(root)]


def disc(cx, cy, z0, top, r, n=56, rings=7):
    """A plain round button, put in place of a logo. top(x, y) is the height
    of its face; the rim has its own vertices, so the edge stays sharp."""
    a = np.linspace(0, 2 * np.pi, n, endpoint=False)
    pts = np.array([[cx, cy]] + [[cx + r * k / rings * np.cos(t), cy + r * k / rings * np.sin(t)]
                                 for k in range(1, rings + 1) for t in a])
    face = np.c_[pts, top(pts[:, 0], pts[:, 1])]
    f = [(0, 1 + i, 1 + (i + 1) % n) for i in range(n)]
    for k in range(rings - 1):
        b0, b1 = 1 + k * n, 1 + (k + 1) * n
        for i in range(n):
            j = (i + 1) % n
            f += [(b0 + i, b1 + i, b1 + j), (b0 + i, b1 + j, b0 + j)]
    rim = face[-n:]
    side = np.concatenate([rim, np.c_[rim[:, :2], np.full(n, z0)]])
    b = len(face)
    for i in range(n):
        j = (i + 1) % n
        f += [(b + i, b + n + i, b + j), (b + j, b + n + i, b + n + j)]
    return np.concatenate([face, side]), np.array(f, np.int64)


def dome(cx, cy, z, r, rise):
    """A face for disc(): flat at the rim, `rise` mm higher in the middle."""
    return lambda x, y: z + rise * np.clip(1 - ((np.asarray(x) - cx) ** 2 + (np.asarray(y) - cy) ** 2) / (r * r), 0, 1)


# ---------------------------------------------------------------------------
# recipes: what each Blender object is

ROLES = dict(a=0, b=1, x=2, y=3, lb=4, rb=5, lt=6, rt=7, view=8, menu=9, ls=10, rs=11, up=12, down=13, left=14, right=15)
HOME = 16  # the home button and the mute button: they never light


def button(role, d=(0, 0, 1), press=1.0):
    return dict(kind="button", role=role, dir=list(d), press=press)


def trigger(role, angle=-16):
    return dict(kind="trigger", role=role, angle=angle)


def stick(role):
    return dict(kind="stick", role=role, ax=[0, 1] if role == ROLES["ls"] else [2, 3])


ROCK = dict(kind="rock", role=-1)

# node -> what it does; material -> paint key (None: keep the model's own
# colour; "drop": not in the program)
RECIPES = {
    "series": {
        "nodes": {
            "A": button(ROLES["a"]), "B": button(ROLES["b"]), "X": button(ROLES["x"]), "Y": button(ROLES["y"]),
            "View": button(ROLES["view"], press=0.8), "Menu": button(ROLES["menu"], press=0.8), "Share": button(-1, press=0.8),
            "LB": button(ROLES["lb"], (0, 1, 0), 0.8), "RB": button(ROLES["rb"], (0, 1, 0), 0.8),
            "LT": trigger(ROLES["lt"]), "RT": trigger(ROLES["rt"]),
            "Stick L": stick(ROLES["ls"]), "Stick R": stick(ROLES["rs"]), "D-pad": ROCK,
        },
        "mats": {"Carbon": "shell", "Black ABS": "shell", "Onyx": "core", "Smoke": "face", "Key": "face",
                 "A": "glyph", "B": "glyph", "X": "glyph", "Y": "glyph", "Logo": "glyph",
                 "Rubber": "stick", "Thumb": "stickTop", "Trigger": "shell"},
        "node_mats": {"D-pad/Gunmetal": "core", "Battery cover/Gunmetal": "core", "Bridge/Onyx": "core"},
        "home": ("Guide", "face"),  # the logo button: a plain one in its place, in this paint (or material)
        "drop": [],
    },
    "ps5": {
        "nodes": {
            "Cross": button(ROLES["a"]), "Circle": button(ROLES["b"]), "Square": button(ROLES["x"]), "Triangle": button(ROLES["y"]),
            "D-pad Up": button(ROLES["up"], press=0.9), "D-pad Down": button(ROLES["down"], press=0.9),
            "D-pad Left": button(ROLES["left"], press=0.9), "D-pad Right": button(ROLES["right"], press=0.9),
            "Create": button(ROLES["view"], (0, 0.08, 1), 0.6), "Options": button(ROLES["menu"], (0, 0.08, 1), 0.6),
            "Mute": button(HOME, (0, -0.42, 0.91), 0.5),
            "L1": button(ROLES["lb"], (0, 1, 0), 0.8), "R1": button(ROLES["rb"], (0, 1, 0), 0.8),
            "L2": trigger(ROLES["lt"]), "R2": trigger(ROLES["rt"]),
            "Stick L": stick(ROLES["ls"]), "Stick R": stick(ROLES["rs"]),
        },
        "mats": {"Porcelain": "shell", "Graphite": "core", "Touch White": "shell", "Frost": "face", "Grey ink": "glyph",
                 "Light": "light", "Rubber": "stick", "Thumb": "stickTop", "Trigger": "core"},
        "node_mats": {"Stick L/Onyx": "stick", "Stick R/Onyx": "stick", "Mute/Soft": "face"},
        "home": ("PS", "@Onyx"),
        "drop": ["Back label"],  # the maker's name on the back
    },
    "ps4": {
        "nodes": {
            "Cross": button(ROLES["a"]), "Circle": button(ROLES["b"]), "Square": button(ROLES["x"]), "Triangle": button(ROLES["y"]),
            "D-pad Up": button(ROLES["up"], press=0.9), "D-pad Down": button(ROLES["down"], press=0.9),
            "D-pad Left": button(ROLES["left"], press=0.9), "D-pad Right": button(ROLES["right"], press=0.9),
            "Share": button(ROLES["view"], press=0.6), "Options": button(ROLES["menu"], press=0.6),
            "L1": button(ROLES["lb"], (0, 1, 0), 0.8), "R1": button(ROLES["rb"], (0, 1, 0), 0.8),
            "L2": trigger(ROLES["lt"], -18), "R2": trigger(ROLES["rt"], -18),
            "Stick L": stick(ROLES["ls"]), "Stick R": stick(ROLES["rs"]),
        },
        "mats": {"Carbon": "shell", "Black ABS": "core", "Key": "face", "Touch": "face", "Dot": "face",
                 "Blue": "glyph", "Red": "glyph", "Pink": "glyph", "Mint": "glyph",
                 "Light": "light", "Thumb": "stick", "Rubber": "stickTop", "Trigger": "shell"},
        "node_mats": {},
        "home": ("PS", "@Onyx"),
        "drop": ["Wordmark", "Back label"],
    },
    "ps3": {
        "nodes": {
            "Cross": button(ROLES["a"]), "Circle": button(ROLES["b"]), "Square": button(ROLES["x"]), "Triangle": button(ROLES["y"]),
            "D-pad Up": button(ROLES["up"], press=0.9), "D-pad Down": button(ROLES["down"], press=0.9),
            "D-pad Left": button(ROLES["left"], press=0.9), "D-pad Right": button(ROLES["right"], press=0.9),
            "Select": button(ROLES["view"], press=0.6), "Start": button(ROLES["menu"], press=0.6),
            "L1": button(ROLES["lb"], (0, 1, 0), 0.8), "R1": button(ROLES["rb"], (0, 1, 0), 0.8),
            "L2": trigger(ROLES["lt"], -18), "R2": trigger(ROLES["rt"], -18),
            "Stick L": stick(ROLES["ls"]), "Stick R": stick(ROLES["rs"]),
        },
        "mats": {"Onyx": "shell", "Black ABS": "core", "PS3 Key": "face",
                 "Blue": "glyph", "Red": "glyph", "Pink": "glyph", "Mint": "glyph",
                 "Thumb": "stickTop", "Trigger": "shell"},
        "node_mats": {"Stick L/Bezel": "stick", "Stick R/Bezel": "stick", "Select/Soft": "face", "Start/Soft": "face",
                      "D-pad Up/Soft": "face", "D-pad Down/Soft": "face", "D-pad Left/Soft": "face", "D-pad Right/Soft": "face",
                      "Back label/Soft": "drop", "Player indicators/Red": ""},  # "": the model's own colour
        "home": ("PS", "@Bezel"),
        "drop": ["Wordmark"],
    },
}


def series_battery(p):
    """The battery cover of the Series carries the maker's name above its
    grip lines: keep only the lines (long and thin pieces)."""
    keep = []
    for t in components(p["v"], p["f"]):
        q = p["v"][p["f"][t].reshape(-1)]
        size = q.max(0) - q.min(0)
        if size[0] > 6 and size[1] < 1.5:  # a line 10 x 0.5 mm; the letters are 4 x 4
            keep.append(t)
    p["f"] = p["f"][np.concatenate(keep)] if keep else p["f"][:0]
    return p


FIX = {("series", "Battery cover", "Gunmetal"): series_battery}


def home_button(parts, node, shell_keys):
    """The home button without its logo: a plain round button where the logo
    was, its face just above the surface around it."""
    pts = np.concatenate([p["v"][p["f"].reshape(-1)] for p in parts if p["node"] == node])
    lo, hi = pts.min(0), pts.max(0)
    c = (lo + hi) / 2
    r = max(hi[:2] - lo[:2]) / 2
    # the surface around: the highest point of the shell just outside the button
    ring = []
    for p in parts:
        if p["node"] == node or p["mat"]["name"] not in shell_keys:
            continue
        q = p["v"][p["f"].reshape(-1)]
        d = np.hypot(q[:, 0] - c[0], q[:, 1] - c[1])
        ring.append(q[(d > r + 0.4) & (d < r + 3)])
    ring = np.concatenate(ring) if ring else np.zeros((0, 3))
    z = min(hi[2], np.median(ring[:, 2]) + 0.8) if len(ring) else hi[2]
    v, f = disc(c[0], c[1], lo[2], dome(c[0], c[1], z, r, 0.4), r)
    return v, f, c


def build(kind, path, budget=70000):
    rec = RECIPES[kind]
    parts = load(path)
    for p in parts:
        fix = FIX.get((kind, p["node"], p["mat"]["name"]))
        if fix:
            fix(p)
    # centre the pad like the other models: the middle of its box at (0, -11, -10)
    allv = np.concatenate([p["v"] for p in parts])
    shift = np.array([0, -11, -10]) - (allv.min(0) + allv.max(0)) / 2
    for p in parts:
        p["v"] = p["v"] + shift
    shell = [m for m, k in rec["mats"].items() if k in ("shell", "core")]
    home, home_paint = rec["home"]
    home_v, home_f, home_c = home_button(parts, home, shell)

    def key(p):
        k = rec["node_mats"].get(p["node"] + "/" + p["mat"]["name"])
        return k if k is not None else rec["mats"].get(p["mat"]["name"])

    keep = [p for p in parts if p["node"] not in rec["drop"] and p["node"] != home and key(p) != "drop" and len(p["f"])]
    for p in keep:
        p["v"], p["f"] = weld(p["v"], p["f"])
        p["area"] = area(p["v"], p["f"])
    # triangles by area (small details keep enough to stay round)
    # moving parts are looked at closely: twice the share
    weight = np.array([p["area"] ** 0.7 * (2 if rec["nodes"].get(p["node"]) else 1) for p in keep])
    share = budget * weight / weight.sum()
    by_node = {}
    for p in keep:
        q = p["v"][p["f"].reshape(-1)]
        n = by_node.setdefault(p["node"], [q.min(0), q.max(0)])
        n[0], n[1] = np.minimum(n[0], q.min(0)), np.maximum(n[1], q.max(0))
    out = []
    for p, tris in zip(keep, share):
        spec = dict(rec["nodes"].get(p["node"], {}))
        lo, hi = by_node[p["node"]]
        mid = (lo + hi) / 2
        k = spec.get("kind", "static")
        if k == "button":
            o = mid
        elif k == "trigger":
            o = [mid[0], hi[1] - 2, hi[2] - 3]
        elif k == "stick":
            o = [mid[0], mid[1], lo[2] - 3]
        elif k == "rock":
            o = [mid[0], mid[1], lo[2] - 1]
        else:
            o = [0, 0, 0]
        # small parts are mostly lettering: simplified, it falls apart
        v, f = simplify(p["v"], p["f"], max(1500, int(tris)))
        v, n, f = normals(v, f)
        mk = key(p)
        part = {"name": p["node"] + " / " + p["mat"]["name"], "mat": mk or "fixed", "kind": k,
                "role": spec.get("role", -1), "o": [round(float(x), 3) for x in o],
                "r": round(float(p["mat"]["rough"]), 2)}
        if p["mat"]["metal"] > 0.05:
            part["m"] = round(float(p["mat"]["metal"]), 2)
        if not mk:
            part["c"] = srgb(p["mat"]["color"])
        for x in ("dir", "press", "angle", "ax"):
            if x in spec:
                part[x] = spec[x]
        part.update(encode(v, n, f, o))
        out.append(part)
    # the plain home button
    v, n, f = normals(home_v, home_f)
    hb = {"name": "home", "mat": home_paint, "kind": "button", "role": HOME, "o": [round(float(x), 3) for x in home_c],
          "dir": [0, 0, 1], "press": 0.6, "r": 0.3}
    if home_paint.startswith("@"):  # the colour of one of the model's materials
        m = next(p["mat"] for p in parts if p["mat"]["name"] == home_paint[1:])
        hb.update(mat="fixed", c=srgb(m["color"]), r=round(float(m["rough"]), 2))
    hb.update(encode(v, n, f, home_c))
    out.append(hb)
    # the model's own colours: the first colour of the 3D view (Pad3D.qml)
    paint = {}
    for p in keep:
        k = key(p)
        if k == "glyph" and rec["nodes"].get(p["node"], {}).get("role", -1) in range(4):
            k = "glyph%d" % rec["nodes"][p["node"]]["role"]  # coloured A B X Y, or the PlayStation symbols
        if k and k not in paint:
            paint[k] = srgb(p["mat"]["color"])
    return {"name": kind, "source": os.path.basename(path), "paint": paint, "parts": out}


def main():
    """glb_pads.py MODEL FILE.glb [OUTDIR]: without OUTDIR the model goes into
    together/pad3d; with it, into a my-pads folder (with its Pad_<model>.qml)."""
    if len(sys.argv) < 3 or sys.argv[1] not in RECIPES:
        raise SystemExit("glb_pads.py %s FILE.glb [OUTDIR]" % "|".join(RECIPES))
    kind, path = sys.argv[1], sys.argv[2]
    outdir = sys.argv[3] if len(sys.argv) > 3 else OUT
    pad = build(kind, path)
    os.makedirs(outdir, exist_ok=True)
    js = os.path.join(outdir, kind + ".js")
    with open(js, "w") as f:
        f.write("// SPDX-License-Identifier: GPL-3.0-only\n"
                "// 11.10: made by studio/pads3d/glb_pads.py from %s; do not edit by hand.\n"
                ".pragma library\nvar pad = %s\n" % (pad["source"], json.dumps(pad, separators=(",", ":"))))
    qml = os.path.join(outdir, "Pad_%s.qml" % kind)
    with open(qml, "w") as f:
        if outdir == OUT:
            f.write("// SPDX-License-Identifier: GPL-3.0-only\n"
                    "// 11.10: made by studio/pads3d/glb_pads.py; do not edit by hand.\n"
                    "import QtQuick3D\nimport \"%s.js\" as D\nPadParts { pad: D.pad }\n" % kind)
        else:
            f.write("// made by studio/pads3d/glb_pads.py: a model of your own from my-pads\n"
                    "import QtQuick3D\nimport \"../app/qml/Veyra/together/pad3d\"\nimport \"%s.js\" as D\nPadParts { pad: D.pad }\n" % kind)
    tris = sum(p["t"] for p in pad["parts"])
    print("wrote", js, os.path.getsize(js) // 1024, "KB,", len(pad["parts"]), "parts,", tris, "triangles")


if __name__ == "__main__":
    main()
