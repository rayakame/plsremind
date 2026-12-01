#!/usr/bin/env python3

import math
import re
import struct
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

EXPORT = Path(__file__).resolve().parent / "export"
SVG_NS = "{http://www.w3.org/2000/svg}"

SVGS = {
    "icon.svg": (512, 512),
    "icon-small.svg": (64, 64),
    "wordmark.svg": (1127, 440),
    "wordmark-dark.svg": (1127, 440),
    "avatar.svg": (1024, 1024),
}
PNGS = {
    "favicon-16.png": (16, 16),
    "favicon-32.png": (32, 32),
    "icon-180.png": (180, 180),
    "icon-192.png": (192, 192),
    "icon-512.png": (512, 512),
    "avatar-1024.png": (1024, 1024),
    "avatar-180.png": (180, 180),
    "wordmark@2x.png": (2254, 880),
    "wordmark-dark@2x.png": (2254, 880),
}
INDIGO = "#5b5bf0"
LIGHT = "#f4f4f5"
LAYERS = ["icon", "icon-small", "wordmark", "wordmark-dark", "avatar"]


def png_size(path):
    with open(path, "rb") as f:
        head = f.read(24)
    if head[:8] != b"\x89PNG\r\n\x1a\n":
        return None
    return struct.unpack(">II", head[16:24])


def parse_transform(text):
    m = [1.0, 0.0, 0.0, 1.0, 0.0, 0.0]
    for name, args in re.findall(r"(\w+)\s*\(([^)]*)\)", text or ""):
        v = [float(x) for x in re.findall(r"-?[\d.]+(?:e-?\d+)?", args)]
        if name == "matrix":
            t = v
        elif name == "translate":
            t = [1, 0, 0, 1, v[0], v[1] if len(v) > 1 else 0]
        elif name == "scale":
            t = [v[0], 0, 0, v[1] if len(v) > 1 else v[0], 0, 0]
        else:
            raise ValueError(f"unsupported transform {name}")
        a, b, c, d, e, f = m
        m = [
            a * t[0] + c * t[1],
            b * t[0] + d * t[1],
            a * t[2] + c * t[3],
            b * t[2] + d * t[3],
            a * t[4] + c * t[5] + e,
            b * t[4] + d * t[5] + f,
        ]
    return m


def path_points(d):
    # Arcs contribute their whole radius box, so the bounds can only come out too large.
    tokens = re.findall(r"[A-Za-z]|-?(?:\d+\.?\d*|\.\d+)(?:e-?\d+)?", d)
    pts, i, cmd = [], 0, None
    x = y = sx = sy = 0.0
    sizes = {"M": 2, "L": 2, "H": 1, "V": 1, "C": 6, "S": 4, "Q": 4, "T": 2, "A": 7, "Z": 0}
    while i < len(tokens):
        if tokens[i].isalpha():
            cmd = tokens[i]
            i += 1
            if cmd in "Zz":
                x, y = sx, sy
                continue
        up, rel = cmd.upper(), cmd.islower()
        args = [float(t) for t in tokens[i : i + sizes[up]]]
        i += sizes[up]
        ox, oy = (x, y) if rel else (0.0, 0.0)
        if up == "H":
            x = args[0] + (x if rel else 0)
        elif up == "V":
            y = args[0] + (y if rel else 0)
        elif up == "A":
            rx, ry = abs(args[0]), abs(args[1])
            nx, ny = args[5] + ox, args[6] + oy
            for px, py in ((x, y), (nx, ny)):
                pts += [(px - rx, py - ry), (px + rx, py + ry)]
            x, y = nx, ny
        else:
            for k in range(0, len(args) - 2, 2):
                pts.append((args[k] + ox, args[k + 1] + oy))
            x, y = args[-2] + ox, args[-1] + oy
        pts.append((x, y))
        if up == "M":
            sx, sy = x, y
            cmd = "l" if rel else "L"
    return pts


def element_points(el):
    tag = el.tag.replace(SVG_NS, "")
    if tag == "path":
        return path_points(el.get("d", ""))
    if tag == "rect":
        x, y = float(el.get("x", 0)), float(el.get("y", 0))
        return [(x, y), (x + float(el.get("width")), y + float(el.get("height")))]
    pts = []
    for child in el:
        pts += [apply(parse_transform(child.get("transform")), p) for p in element_points(child)]
    return pts


def apply(m, p):
    return (m[0] * p[0] + m[2] * p[1] + m[4], m[1] * p[0] + m[3] * p[1] + m[5])


def find_with_matrix(root, wanted_id):
    def walk(el, m):
        here = parse_transform(el.get("transform"))
        m = [
            m[0] * here[0] + m[2] * here[1],
            m[1] * here[0] + m[3] * here[1],
            m[0] * here[2] + m[2] * here[3],
            m[1] * here[2] + m[3] * here[3],
            m[0] * here[4] + m[2] * here[5] + m[4],
            m[1] * here[4] + m[3] * here[5] + m[5],
        ]
        if el.get("id") == wanted_id:
            return el, m
        for child in el:
            found = walk(child, m)
            if found:
                return found
        return None

    return walk(root, [1.0, 0.0, 0.0, 1.0, 0.0, 0.0])


def check():
    problems = []
    for name in list(SVGS) + list(PNGS):
        if not (EXPORT / name).is_file():
            problems.append(f"missing: export/{name}")
    if problems:
        return problems

    for name, want in PNGS.items():
        got = png_size(EXPORT / name)
        if got != want:
            problems.append(f"{name}: size {got}, want {want}")

    texts = {name: (EXPORT / name).read_text() for name in SVGS}
    for name, text in texts.items():
        if "<text" in text or "font-family" in text:
            problems.append(f"{name}: contains live text")
        root = ET.fromstring(text)
        size = tuple(float(root.get(k, "0").removesuffix("px")) for k in ("width", "height"))
        if size != SVGS[name]:
            problems.append(f"{name}: size {size}, want {SVGS[name]}")

    icon_ids = re.findall(r'\bid="([^"]+)"', texts["icon.svg"])
    for wanted in ("bubble", "p", "l", "s"):
        if icon_ids.count(wanted) != 1:
            problems.append(f'icon.svg: id "{wanted}" appears {icon_ids.count(wanted)} times, want 1')
    for layer in LAYERS:
        if layer != "icon" and any(i == layer or i.startswith(layer + "_") for i in icon_ids):
            problems.append(f"icon.svg: contains art from layer {layer}")

    # At 32 px one pixel is 16 units; letters merge unless a whole pixel column lies between them.
    icon_root = ET.fromstring(texts["icon.svg"])
    spans = []
    for letter in ("p", "l", "s"):
        found = find_with_matrix(icon_root, letter)
        if found:
            xs = [apply(found[1], p)[0] for p in element_points(found[0])]
            spans.append((letter, min(xs), max(xs)))
    for (a, _, right), (b, left, _) in zip(spans, spans[1:]):
        if math.floor(left / 16 + 1e-3) * 16 < math.ceil(right / 16 - 1e-3) * 16 + 16:
            problems.append(f"icon.svg: no free pixel column at 32 px between {a} and {b}")

    for name in ("icon.svg", "avatar.svg"):
        root = ET.fromstring(texts[name])
        ys = []
        for letter in ("p", "l", "s"):
            found = find_with_matrix(root, letter)
            if found:
                ys += [apply(found[1], p)[1] for p in element_points(found[0])]
        if ys and abs((min(ys) + max(ys)) / 2 - SVGS[name][1] / 2) > 2:
            problems.append(f"{name}: pls is not vertically centred")

    for name, colour in (
        ("icon.svg", INDIGO),
        ("wordmark.svg", INDIGO),
        ("avatar.svg", INDIGO),
        ("wordmark-dark.svg", LIGHT),
    ):
        if colour not in texts[name].lower():
            problems.append(f"{name}: colour {colour} not used")

    found = find_with_matrix(ET.fromstring(texts["avatar.svg"]), "bubble")
    if found is None:
        problems.append('avatar.svg: no element with id "bubble"')
    else:
        el, m = found
        pts = [apply(m, p) for p in element_points(el)]
        xs, ys = [p[0] for p in pts], [p[1] for p in pts]
        for cx, cy in ((min(xs), min(ys)), (max(xs), min(ys)), (min(xs), max(ys)), (max(xs), max(ys))):
            if math.hypot(cx - 512, cy - 512) > 512:
                problems.append(f"avatar.svg: bubble corner ({cx:.0f}, {cy:.0f}) outside the round crop")
    return problems


def main():
    problems = check()
    for p in problems:
        print(p)
    if problems:
        return 1
    print("ok")
    return 0


if __name__ == "__main__":
    sys.exit(main())
