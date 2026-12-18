# SPDX-License-Identifier: GPL-3.0-only
"""11.5: your own 3D gamepads from CAD files (STEP or IGES).

Turns a CAD model of a gamepad into the format of together/Pad3D.qml, part by
part, so its buttons, sticks and triggers move with the real input. The result
goes to a folder next to Veyra.exe, not into this repository:

    Veyra-Together/my-pads/<model>.js, Pad_<model>.qml

The program prefers a model from my-pads to its own. Many CAD models on
model-sharing sites are for personal use only: keep them on your PC.

    python cad_pads.py series "Controller Model v32.step" OUT/my-pads
    python cad_pads.py ps4 playstation_com.STEP OUT/my-pads
    python cad_pads.py ps5 "PS5 DUALSCENE CONTROLLER.STEP" OUT/my-pads
    python cad_pads.py debug FILE OUT  # every part in its own colour, numbered

Needs numpy, pyfqmr and OpenCASCADE for Python (pip install cadquery-ocp).
The recipes below know the parts of particular models; another model needs
its own recipe (part names, or positions of the parts).
"""
import colorsys, json, os, sys
import numpy as np
import pyfqmr
from mesh import encode


# ---------------------------------------------------------------------------
# CAD -> triangles, one mesh per solid (or per shell for surface-only IGES)

def load(path, deflection=0.06):
    from OCP.STEPCAFControl import STEPCAFControl_Reader
    from OCP.IGESCAFControl import IGESCAFControl_Reader
    from OCP.TDocStd import TDocStd_Document
    from OCP.TCollection import TCollection_ExtendedString, TCollection_AsciiString
    from OCP.XCAFDoc import XCAFDoc_DocumentTool, XCAFDoc_ColorType
    from OCP.TDF import TDF_Label
    from OCP.OCP.collections import Sequence_TDF_Label
    from OCP.TDataStd import TDataStd_Name
    from OCP.TopLoc import TopLoc_Location
    from OCP.Quantity import Quantity_Color
    from OCP.BRepMesh import BRepMesh_IncrementalMesh
    from OCP.TopExp import TopExp_Explorer
    from OCP.TopAbs import TopAbs_SOLID, TopAbs_SHELL, TopAbs_FACE, TopAbs_REVERSED
    from OCP.TopoDS import TopoDS
    from OCP.BRep import BRep_Tool
    from OCP.IFSelect import IFSelect_RetDone

    doc = TDocStd_Document(TCollection_ExtendedString("XmlOcaf"))
    step = path.lower().endswith((".step", ".stp"))
    r = STEPCAFControl_Reader() if step else IGESCAFControl_Reader()
    r.SetNameMode(True)
    r.SetColorMode(True)
    if r.ReadFile(path) != IFSelect_RetDone:
        raise SystemExit("cannot read " + path)
    r.Transfer(doc)
    st = XCAFDoc_DocumentTool.ShapeTool_s(doc.Main())
    ct = XCAFDoc_DocumentTool.ColorTool_s(doc.Main())
    keep = []

    def name(lab):
        a = TDataStd_Name()
        keep.append(a)
        return TCollection_AsciiString(a.Get()).ToCString() if lab.FindAttribute(TDataStd_Name.GetID_s(), a) else ""

    def colour(lab=None, shape=None):
        c = Quantity_Color()
        for kind in (XCAFDoc_ColorType.XCAFDoc_ColorSurf, XCAFDoc_ColorType.XCAFDoc_ColorGen):
            if (lab is not None and ct.GetColor_s(lab, kind, c)) or (shape is not None and ct.GetColor(shape, kind, c)):
                return (c.Red(), c.Green(), c.Blue())
        return None

    found = []

    def walk(lab, loc, path, col):
        if st.IsReference_s(lab):
            ref = TDF_Label()
            st.GetReferredShape_s(lab, ref)
            walk(ref, loc.Multiplied(st.GetLocation_s(lab)), path + [name(lab)], colour(lab) or col)
            return
        col = colour(lab) or col
        if st.IsAssembly_s(lab):
            kids = Sequence_TDF_Label()
            st.GetComponents_s(lab, kids)
            for i in range(1, kids.Length() + 1):
                walk(kids.Value(i), loc, path, col)
            return
        base = st.GetShape_s(lab)
        n = 0
        for kind in (TopAbs_SOLID, TopAbs_SHELL):
            ex = TopExp_Explorer(base, kind)
            while ex.More():
                s = ex.Current()
                n += 1
                found.append((path + [name(lab), "%d" % n], colour(shape=s) or col, s.Moved(loc)))
                ex.Next()
            if n:
                break
        if not n:
            found.append((path + [name(lab)], col, base.Moved(loc)))

    top = Sequence_TDF_Label()
    st.GetFreeShapes(top)
    for i in range(1, top.Length() + 1):
        walk(top.Value(i), TopLoc_Location(), [], None)

    parts = []
    for path_, col, s in found:
        BRepMesh_IncrementalMesh(s, deflection, False, 0.3, True)
        V, F, FI, base, face = [], [], [], 0, 0
        ex = TopExp_Explorer(s, TopAbs_FACE)
        while ex.More():
            f = TopoDS.Face(ex.Current())
            loc = TopLoc_Location()
            tr = BRep_Tool.Triangulation_s(f, loc)
            if tr is not None:
                T = loc.Transformation()
                for i in range(1, tr.NbNodes() + 1):
                    p = tr.Node(i).Transformed(T)
                    V.append((p.X(), p.Y(), p.Z()))
                rev = f.Orientation() == TopAbs_REVERSED
                for i in range(1, tr.NbTriangles() + 1):
                    a, b, c = tr.Triangle(i).Get()
                    F.append((base + a - 1, base + c - 1, base + b - 1) if rev else (base + a - 1, base + b - 1, base + c - 1))
                    FI.append(face)
                base += tr.NbNodes()
            face += 1
            ex.Next()
        if F:
            parts.append({"name": " / ".join(p for p in path_ if p), "color": col,
                          "v": np.array(V, float), "f": np.array(F, np.int64), "fid": np.array(FI, np.int64)})
    return parts


# ---------------------------------------------------------------------------
# mesh helpers

def normals(v, f):
    """Smooth inside each CAD face patch: OpenCASCADE gives every face its own
    vertices, so the edges between faces stay sharp where the model has them."""
    a, b, c = v[f[:, 0]], v[f[:, 1]], v[f[:, 2]]
    fn = np.cross(b - a, c - a)  # area weighted
    n = np.zeros_like(v)
    for k in range(3):
        np.add.at(n, f[:, k], fn)
    return n / np.maximum(np.linalg.norm(n, axis=1, keepdims=True), 1e-12)


def simplify(v, f, tris):
    if not tris or len(f) <= tris:
        return v, f
    s = pyfqmr.Simplify()
    s.setMesh(v, f)
    s.simplify_mesh(target_count=int(tris), aggressiveness=4, preserve_border=True, verbose=False)
    v2, f2, _ = s.getMesh()
    return np.asarray(v2, float), np.asarray(f2, np.int64)


def finish(v, f, tris=None):
    v, f = simplify(v, f, tris)
    used, f = np.unique(f, return_inverse=True)
    v, f = v[used], f.reshape(-1, 3)
    return v, normals(v, f), f


def hexcol(c):
    return "#%02x%02x%02x" % tuple(int(max(0, min(1, x)) * 255 + 0.5) for x in c)


def disc(name, cx, cy, z0, z1, r, n=48, rings=6):
    """A plain round button: put in place of a logo (the models carry no
    brand logos). Top and side have their own vertices, so the edge stays sharp.
    z1 is a height, or a function (x, y) -> height for a top that follows a
    curved surface."""
    top_z = z1 if callable(z1) else (lambda x, y: np.full(np.shape(x), float(z1)))
    a = np.linspace(0, 2 * np.pi, n, endpoint=False)
    pts = [[cx, cy]] + [[cx + r * k / rings * np.cos(t), cy + r * k / rings * np.sin(t)] for k in range(1, rings + 1) for t in a]
    pts = np.array(pts)
    top = np.c_[pts, top_z(pts[:, 0], pts[:, 1])]
    f = [(0, 1 + i, 1 + (i + 1) % n) for i in range(n)]
    for k in range(rings - 1):
        b0, b1 = 1 + k * n, 1 + (k + 1) * n
        for i in range(n):
            j = (i + 1) % n
            f += [(b0 + i, b1 + i, b1 + j), (b0 + i, b1 + j, b0 + j)]
    rim = top[-n:]
    side = np.concatenate([rim, np.c_[rim[:, :2], np.full(n, z0)]])
    b = len(top)
    for i in range(n):
        j = (i + 1) % n
        f += [(b + i, b + n + i, b + j), (b + j, b + n + i, b + n + j)]
    v = np.concatenate([top, side])
    return {"name": name, "v": v, "f": np.array(f, np.int64), "lo": v.min(0), "hi": v.max(0), "mid": np.array([cx, cy, (z0 + top[:, 2].max()) / 2])}


def logo_disc(name, logo, pad=0.0, over=None, lift=0.35):
    """A disc that covers the logo's parts (several parts allowed); pad widens
    it over the logo's recess. With over (a part), the top follows that part's
    front surface, lift mm above it, instead of standing out flat."""
    lo = np.min([q["lo"] for q in logo], 0)
    hi = np.max([q["hi"] for q in logo], 0)
    c = (lo + hi) / 2
    r = max(hi[:2] - lo[:2]) / 2 + pad
    z1 = hi[2]
    if over is not None:
        # a plane through the front surface just around the disc (the logo
        # hole itself has no surface); inner walls dropped by refitting
        v = over["v"]
        d = np.hypot(v[:, 0] - c[0], v[:, 1] - c[1])
        ring = v[(d > r + 0.3) & (d < r + 2.5)]
        def terms(x, y):  # a quadric: the surface around a button is curved
            x, y = np.asarray(x) - c[0], np.asarray(y) - c[1]
            return np.stack([x * x, y * y, x * y, x, y, np.ones_like(x)], -1)
        k = None
        for _ in range(3):
            A = terms(ring[:, 0], ring[:, 1])
            k = np.linalg.lstsq(A, ring[:, 2], rcond=None)[0]
            ring = ring[ring[:, 2] > A @ k - 0.5]
        z1 = lambda x, y, k=k: terms(x, y) @ k + lift
    return disc(name, c[0], c[1], lo[2], z1, r)


# ---------------------------------------------------------------------------
# recipes: which part is what. Frame: x right, y up (to the shoulders),
# z out of the face; millimetres; the pad roughly centred at (0, -11, -10).

ROLES = dict(a=0, b=1, x=2, y=3, lb=4, rb=5, lt=6, rt=7, view=8, menu=9, ls=10, rs=11, up=12, down=13, left=14, right=15)


def place(parts, rot, width=None):
    """Turn into the frame below; width (mm) rescales models drawn too big."""
    R = np.asarray(rot, float)
    allv = np.concatenate([p["v"] for p in parts]) @ R.T
    lo, hi = allv.min(0), allv.max(0)
    k = width / (hi - lo)[0] if width else 1.0
    shift = np.array([0, -11, -10]) - k * (lo + hi) / 2
    for p in parts:
        p["raw"] = p["v"].min(0), p["v"].max(0)  # bbox in the CAD file's own units
        p["v"] = k * (p["v"] @ R.T) + shift
        p["lo"], p["hi"] = p["v"].min(0), p["v"].max(0)
        p["mid"] = (p["lo"] + p["hi"]) / 2
    return parts


def series(parts):
    """Xbox Series X/S controller (Fusion 360 STEP with named parts)."""
    parts = place(parts, [[1, 0, 0], [0, 0, -1], [0, 1, 0]])
    out = []
    caps = [p for p in parts if p["name"].startswith("Joystick")]
    for p in parts:
        n, lo, hi, mid = p["name"], p["lo"], p["hi"], p["mid"]
        spec = None
        if "Top Face Case" in n or "Bottom Face Case" in n or "Battery Case" in n:
            spec = dict(mat="shell", tris=24000)
        elif "X-Box Logo 1" in n:  # the Xbox button: a plain disc instead of the logo
            d = logo_disc("home", [p])
            out.append((d, dict(mat="face", kind="button", role=16, dir=[0, 0, 1], press=0.6, o=d["mid"], tris=None)))
            continue
        elif "X-Box Logo 2" in n:
            continue  # the logo itself
        elif n.startswith(("Button 1", "Button 2", "Button 3")):
            role = {"Button 1": -1, "Button 2": ROLES["menu"], "Button 3": ROLES["view"]}[n[:8]]
            spec = dict(mat="core", kind="button", role=role, dir=[0, 0, 1], press=0.8)
        elif n[:2] in ("A ", "B ", "X ", "Y "):
            role = ROLES[n[0].lower()]
            same = [q for q in parts if q["name"][:2] == n[:2]]
            cap = max(same, key=lambda q: np.prod(q["hi"] - q["lo"]))
            letter = next(q for q in same if q is not cap)
            # the letter is a flat plate parallel to the top of the cap: its
            # thinnest direction is the axis of the button (B and Y lean)
            c = letter["v"] - letter["v"].mean(0)
            axis = np.linalg.svd(c, full_matrices=False)[2][-1]
            axis = axis if axis[2] > 0 else -axis
            d = [round(float(x), 4) for x in axis]
            if p is cap:
                spec = dict(mat="face", kind="button", role=role, dir=d, press=1.0)
            else:  # the letter sits inside the cap: lift it to the top
                lift = (cap["v"] @ axis).max() - (p["v"] @ axis).max() + 0.04
                spec = dict(mat="glyph", kind="button", role=role, dir=d, press=1.0, o=cap["mid"],
                            shift=list(axis * lift))
        elif n.startswith("Joystick"):
            left = mid[0] < 0
            role = ROLES["ls" if left else "rs"]
            group = [q for q in caps if (q["mid"][0] < 0) == left]
            cx = np.mean([q["mid"][0] for q in group]); cy = np.mean([q["mid"][1] for q in group])
            cz = min(q["lo"][2] for q in group) - 6
            top = "Component1" in n
            spec = dict(mat="stickTop" if top else "stick", kind="stick", role=role, ax=[0, 1] if left else [2, 3], o=[cx, cy, cz])
        elif n.startswith("Direction Button"):
            spec = dict(mat="core", kind="rock", role=-1, o=[mid[0], mid[1], lo[2] - 1])
        elif n.startswith("R and L Buttons"):
            size = hi - lo
            if size[0] > 30:  # the middle bridge
                spec = dict(mat="core")
            elif lo[2] < -25:  # triggers reach to the back
                right = mid[0] > 0
                spec = dict(mat="core", kind="trigger", role=ROLES["rt" if right else "lt"],
                            o=[mid[0], hi[1] - 2, hi[2] - 3], angle=-16)
            else:
                right = mid[0] > 0
                spec = dict(mat="core", kind="button", role=ROLES["rb" if right else "lb"], dir=[0, 1, 0], press=0.8)
        if spec is None:
            print("  skipped", n)
            continue
        out.append((p, spec))
    return out


def carve(p, rules):
    """Split a fused CAD body by its faces: rules are (name, test) pairs, test
    takes the vertices of one CAD face and says whether it belongs there."""
    groups = {}
    for k in np.unique(p["fid"]):
        mask = p["fid"] == k
        pts = p["v"][p["f"][mask].reshape(-1)]
        name = next((n for n, test in rules if test(pts)), "")
        groups.setdefault(name, []).append(mask)
    out = {}
    for name, masks in groups.items():
        m = np.logical_or.reduce(masks)
        q = dict(p, f=p["f"][m], fid=p["fid"][m], name=(p["name"] + " / " + name) if name else p["name"])
        pts = q["v"][q["f"].reshape(-1)]
        q["lo"], q["hi"] = pts.min(0), pts.max(0)
        q["mid"] = (q["lo"] + q["hi"]) / 2
        out[name] = q
    return out


def inside_circle(cx, cy, r):
    return lambda pts: bool(np.all(np.hypot(pts[:, 0] - cx, pts[:, 1] - cy) <= r))


def inside_box(x0, x1, y0, y1, z0=-99, z1=99):
    return lambda pts: bool(np.all((pts[:, 0] >= x0) & (pts[:, 0] <= x1) & (pts[:, 1] >= y0) & (pts[:, 1] <= y1) & (pts[:, 2] >= z0) & (pts[:, 2] <= z1)))


def ps4_parts(parts):
    """DualShock 4 (SolidWorks STEP: buttons, d-pad and shoulders fused into
    the body, so they are cut out by position)."""
    parts = place(parts, [[0, 0, -1], [-1, 0, 0], [0, 1, 0]])
    body = max(parts, key=lambda p: np.prod(p["hi"] - p["lo"]))
    r = 5.6

    def centre(x, y):  # the middle of the button top near (x, y)
        pts = []
        for k in np.unique(body["fid"]):
            q = body["v"][body["f"][body["fid"] == k].reshape(-1)]
            if np.hypot(*(q[:, :2].mean(0) - (x, y))) < 4 and q[:, 2].min() > 5.5:
                pts.append(q)
        q = np.concatenate(pts)
        return (q[:, 0].min() + q[:, 0].max()) / 2, (q[:, 1].min() + q[:, 1].max()) / 2

    rules = [(n, inside_circle(*centre(x, y), r)) for n, x, y in
             (("cross", 50.3, -5.3), ("circle", 61.7, 6.6), ("square", 38.9, 6.6), ("triangle", 50.3, 18.2))]
    rules += [
             ("up", inside_box(-54, -46, 10.2, 20)), ("down", inside_box(-54, -46, -6.5, 3.6)),
             ("left", inside_box(-64, -53.6, 2.5, 11.4)), ("right", inside_box(-46.4, -36.5, 2.5, 11.4)),
             ("l1", inside_box(-60, -36, 30.5, 40, -16, 99)), ("r1", inside_box(36, 60, 30.5, 40, -16, 99)),
             ("l2", inside_box(-60, -36, 18, 40, -40, -16)), ("r2", inside_box(36, 60, 18, 40, -40, -16))]
    rules += [("share", inside_box(-34.4, -29.6, 16.9, 25.2, 3.2, 9)), ("options", inside_box(29.6, 34.4, 16.9, 25.2, 3.2, 9))]
    cut = carve(body, rules)
    return cut, [p for p in parts if p is not body]


def ps4(parts):
    cut, rest = ps4_parts(parts)
    out = []
    sony = {"cross": "a", "circle": "b", "square": "x", "triangle": "y"}
    for name, p in cut.items():
        if name in sony:
            role = ROLES[sony[name]]
            top = p["hi"][2]
            # the symbols are cut 0.5 mm into the top of each button
            sym = carve(p, [("symbol", lambda pts, top=top: pts[:, 2].min() >= top - 0.55 and len(pts) < 900)])
            for k, q in sym.items():
                out.append((q, dict(mat="glyph" if k else "face", kind="button", role=role, dir=[0, 0, 1], press=1.0, o=p["mid"])))
        elif name in ("up", "down", "left", "right"):
            out.append((p, dict(mat="face", kind="button", role=ROLES[name], dir=[0, 0, 1], press=0.9)))
        elif name in ("l1", "r1"):
            out.append((p, dict(mat="shell", kind="button", role=ROLES["lb" if name == "l1" else "rb"], dir=[0, 1, 0], press=0.8)))
        elif name in ("l2", "r2"):
            out.append((p, dict(mat="shell", kind="trigger", role=ROLES["lt" if name == "l2" else "rt"],
                                o=[p["mid"][0], p["hi"][1] - 1.5, p["hi"][2] - 1.5], angle=-18)))
        elif name in ("share", "options"):
            out.append((p, dict(mat="face", kind="button", role=ROLES["view" if name == "share" else "menu"], dir=[0, 0, 1], press=0.6)))
        else:
            out.append((p, dict(mat="shell", tris=30000)))
    for p in rest:
        size = p["hi"] - p["lo"]
        if max(size) < 4 and p["mid"][1] > 25 and abs(p["mid"][0]) < 8:
            continue  # the letters of the brand name above the light bar
        if "usb" in p["name"].lower() or max(size) < 4:
            out.append((p, dict(mat="dark", tris=600)))
        elif size[0] > 30 and size[1] > 20:  # the touchpad
            out.append((p, dict(mat="face", tris=9000)))
        elif size[0] > 30:  # the light bar
            out.append((p, dict(mat="light")))
        elif size[2] > 10 and size[0] > 12:  # sticks
            left = p["mid"][0] < 0
            out.append((p, dict(mat="stick", kind="stick", role=ROLES["ls" if left else "rs"], ax=[0, 1] if left else [2, 3],
                                o=[p["mid"][0], p["mid"][1], p["lo"][2] - 4])))
        elif p["mid"][1] > 5 and p["mid"][0] < -40:  # the up arrow is a solid of its own
            out.append((p, dict(mat="face", kind="button", role=ROLES["up"], dir=[0, 0, 1], press=0.9)))
        elif abs(p["mid"][0]) < 1 and p["mid"][1] < -8 and size[0] > 7:  # the PS button: a plain disc, no logo
            d = logo_disc("home", [p])
            out.append((d, dict(mat="face", kind="button", role=16, dir=[0, 0, 1], press=0.6, o=d["mid"], tris=None)))
        else:
            out.append((p, dict(mat="dark", tris=1500)))
    return out

PS5_WIDTH = 160.0  # the DualSense CAD model below is drawn about 6 times too big


def face_area(p, mask):
    v, f = p["v"], p["f"][mask]
    return 0.5 * np.linalg.norm(np.cross(v[f[:, 1]] - v[f[:, 0]], v[f[:, 2]] - v[f[:, 0]]), axis=1).sum()


def ps5(parts):
    """DualSense (SolidWorks STEP, one product of 71 unnamed solids and
    shells): the parts are told apart by where they are."""
    parts = place(parts, np.eye(3), PS5_WIDTH)
    out = []

    def at(p, x, y, tol=1.5):
        return abs(p["mid"][0] - x) < tol and abs(p["mid"][1] - y) < tol

    def split(p, test):  # (faces passing test, the rest)
        hit = np.zeros(len(p["f"]), bool)
        for k in np.unique(p["fid"]):
            m = p["fid"] == k
            if test(p, m):
                hit |= m
        return [dict(p, f=p["f"][m], fid=p["fid"][m]) for m in (hit, ~hit) if m.any()]

    logo = []
    sony = [("a", 49.8, -0.7), ("b", 61.5, 11.0), ("x", 38.1, 11.0), ("y", 49.8, 22.7)]
    dpad = [("up", -49.8, 19.1), ("down", -49.8, 2.9), ("left", -57.9, 11.0), ("right", -41.7, 11.0)]

    def symbol(p, m):  # the line of the symbol on a face button: a thin flat ring
        q = p["v"][p["f"][m].reshape(-1)]
        a = face_area(p, m)
        return q[:, 2].min() > p["hi"][2] - 1.4 and 5 < a < 12 and np.hypot(*(q[:, :2] - p["mid"][:2]).T).max() <= 4.05

    def arrow(p, m):  # the arrows on the d-pad: one small triangle each
        return m.sum() <= 3 and 2 < face_area(p, m) < 3

    for p in parts:
        lo, hi, mid = p["lo"], p["hi"], p["mid"]
        size = hi - lo
        spec = None
        if size[0] > 150:
            spec = dict(mat="core", tris=30000)  # the black middle and the back
        elif size[0] > 70 and size[1] > 90:
            spec = dict(mat="shell", tris=30000)  # the white halves
        elif size[2] < 0.05:
            continue  # flat lids under the buttons: never seen
        elif size[0] > 60 and size[1] > 30:
            spec = dict(mat="shell", tris=9000)  # the touchpad
        elif lo[1] > 3 and hi[1] > 39 and size[0] > 30:
            # the light strip along the touchpad, and its frames
            spec = dict(mat="light" if len(p["f"]) > 10000 else "dark", tris=3000)
        elif lo[1] > 23 and lo[2] < -25:  # L1+L2 / R1+R2 are one solid
            right = mid[0] > 0
            bump, trig = split(p, lambda q, m: q["v"][q["f"][m].reshape(-1)][:, 2].min() >= -8.8
                               and q["v"][q["f"][m].reshape(-1)][:, 1].min() >= 33.5)
            out.append((bump, dict(mat="core", kind="button", role=ROLES["rb" if right else "lb"], dir=[0, 1, 0], press=0.8,
                                   o=[mid[0], 40, 0])))
            out.append((trig, dict(mat="core", kind="trigger", role=ROLES["rt" if right else "lt"],
                                   o=[mid[0], hi[1] - 2, -10], angle=-16, tris=8000)))
            continue
        elif abs(mid[0]) > 15 and abs(mid[0]) < 36 and abs(mid[1] + 11) < 2.5 and size[0] > 18:
            left = mid[0] < 0
            group = [q for q in parts if abs(q["mid"][0] - mid[0]) < 1 and abs(q["mid"][1] - mid[1]) < 1 and max(q["hi"] - q["lo"]) > 18]
            cz = min(q["lo"][2] for q in group) - 5
            spec = dict(mat="stickTop" if hi[2] > 20 else "stick", kind="stick", role=ROLES["ls" if left else "rs"],
                        ax=[0, 1] if left else [2, 3], o=[mid[0], mid[1], cz], tris=8000)
        elif any(at(p, x, y) for _, x, y in sony) and size[2] > 3 and len(p["f"]) > 1000:
            role = ROLES[next(n for n, x, y in sony if at(p, x, y))]
            for k, q in enumerate(split(p, symbol)):
                glyph = k == 0 and len(split(p, symbol)) == 2
                out.append((q, dict(mat="glyph" if glyph else "face", kind="button", role=role, dir=[0, 0, 1], press=1.0, o=mid)))
            continue
        elif any(at(p, x, y) for _, x, y in dpad) and size[2] > 2.5 and len(p["f"]) > 1000:
            role = ROLES[next(n for n, x, y in dpad if at(p, x, y))]
            for k, q in enumerate(split(p, arrow)):
                glyph = k == 0 and len(split(p, arrow)) == 2
                out.append((q, dict(mat="glyph" if glyph else "face", kind="button", role=role, dir=[0, 0, 1], press=0.9, o=mid)))
            continue
        elif abs(abs(mid[0]) - 37.4) < 1 and abs(mid[1] - 28.4) < 1:  # Create, Options
            spec = dict(mat="face", kind="button", role=ROLES["menu" if mid[0] > 0 else "view"], dir=[0, 0.08, 1], press=0.6,
                        o=[np.sign(mid[0]) * 37.4, 28.4, 13])
        elif abs(mid[0]) < 6 and -14 < mid[1] < -5 and lo[2] > 6:  # the PS button is the logo itself
            logo.append(p)
            continue
        elif abs(mid[0]) < 5 and -21 < mid[1] < -18 and size[0] > 7:  # mute
            spec = dict(mat="face", kind="button", role=16, dir=[0, -0.42, 0.91], press=0.5)
        else:
            spec = dict(mat="dark", tris=1500)  # ports, rims under the buttons, the light under the PS button
        out.append((p, spec))
    if logo:  # a plain round PS button in place of the logo
        core = max(parts, key=lambda q: (q["hi"] - q["lo"])[0])
        d = logo_disc("home", logo, pad=1.2, over=core)
        out.append((d, dict(mat="core", kind="button", role=16, dir=[0, 0, 1], press=0.6, o=d["mid"], tris=None)))
    # the speaker holes go right through: a dark plate behind them, so the
    # inside of the white halves does not show through
    plate = np.array([[-8, -4.5, 9.3], [8, -4.5, 9.3], [8, 3.5, 9.3], [-8, 3.5, 9.3]], float)
    out.append(({"name": "speaker back", "v": plate, "f": np.array([[0, 1, 2], [0, 2, 3]]), "mid": plate.mean(0)},
                dict(mat="dark", tris=None)))
    return out


def debug(parts, frame=None):
    parts = frame(parts) if frame else place(parts, np.eye(3))
    out = []
    for i, p in enumerate(parts):
        h = (i * 0.618) % 1
        out.append((p, dict(mat="fixed", c=hexcol(colorsys.hsv_to_rgb(h, 0.6, 0.9)))))
        print(" ", i, p["name"][-50:], len(p["f"]), np.round(p["lo"], 1), np.round(p["hi"], 1))
    return out


RECIPES = {"series": series, "debug": debug, "ps4": ps4, "ps5": ps5,
           "debug-ps5": lambda parts: debug(parts, lambda q: place(q, np.eye(3), PS5_WIDTH)),
           "debug-ps4": lambda parts: debug(parts, lambda q: (lambda cut, rest: list(cut.values()) + rest)(*ps4_parts(q)))}


def build(kind, path):
    parts = load(path)
    print(kind, len(parts), "parts", sum(len(p["f"]) for p in parts), "triangles", flush=True)
    out = []
    for p, spec in RECIPES[kind](parts):
        v, n, f = finish(p["v"] + np.asarray(spec.pop("shift", (0, 0, 0)), float), p["f"], spec.pop("tris", 6000))
        o = spec.pop("o", None)
        if o is None:
            o = p["mid"] if spec.get("kind") == "button" else (0, 0, 0)
        part = {"name": p["name"], "mat": spec.pop("mat"), "kind": spec.pop("kind", "static"),
                "role": spec.pop("role", -1), "o": [round(float(x), 3) for x in o]}
        part.update(spec)
        part.update(encode(v, n, f, o))
        out.append(part)
    return {"name": kind, "source": os.path.basename(path), "parts": out}


def main():
    """cad_pads.py RECIPE FILE OUTDIR [--by AUTHOR --url PAGE] [--bundled]

    --by/--url: who made the CAD model, shown under the 3D view.
    --bundled: write only <model>.js, for together/pad3d (its Pad_<model>.qml
    is already there); without it the output is a my-pads folder."""
    args = sys.argv[1:]
    opt = {}
    for k in ("--by", "--url"):
        if k in args:
            i = args.index(k)
            opt[k] = args[i + 1]
            del args[i:i + 2]
    bundled = "--bundled" in args
    if bundled:
        args.remove("--bundled")
    kind, path, outdir = args[:3]
    geom = "series" if kind.startswith("debug") else kind
    pad = build(kind, path)
    if "--by" in opt:
        pad["credit"] = {"by": opt["--by"], "url": opt.get("--url", ""), "terms": "non-commercial, with the author's permission"}
    os.makedirs(outdir, exist_ok=True)
    js = os.path.join(outdir, geom + ".js")
    who = " by " + opt["--by"] if "--by" in opt else ""
    with open(js, "w") as f:
        f.write("// made by studio/pads3d/cad_pads.py from %s%s; %s\n.pragma library\nvar pad = %s\n"
                % (pad["source"], who, "non-commercial use only, with the author's permission (see MODELS-RU.md)" if bundled else "for personal use",
                   json.dumps(pad, separators=(",", ":"))))
    if not bundled:
        with open(os.path.join(outdir, "Pad_%s.qml" % geom), "w") as f:
            f.write("// made by studio/pads3d/cad_pads.py: a model of your own from my-pads\n"
                    "import QtQuick3D\nimport \"../app/qml/Veyra/together/pad3d\"\nimport \"%s.js\" as D\nPadParts { pad: D.pad }\n" % geom)
    print("wrote", js, os.path.getsize(js) // 1024, "KB")


if __name__ == "__main__":
    main()
