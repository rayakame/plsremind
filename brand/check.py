#!/usr/bin/env python3

import math
import re
import struct
import sys
import zlib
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
GIFS = {
    "avatar-animated.gif": (2048, 2048),
    "banner-animated.gif": (1200, 480),
}
# Discord refuses larger avatars, going by user reports; there is no official number.
GIF_MAX_BYTES = 10 * 1024 * 1024


def png_size(path):
    with open(path, "rb") as f:
        head = f.read(24)
    if head[:8] != b"\x89PNG\r\n\x1a\n":
        return None
    return struct.unpack(">II", head[16:24])


def lzw_decode(data, min_size, count):
    clear, end = 1 << min_size, (1 << min_size) + 1
    table = [bytes([i]) for i in range(clear)] + [b"", b""]
    size, out, prev = min_size + 1, bytearray(), None
    bits = nbits = pos = 0
    while len(out) < count:
        while nbits < size:
            if pos >= len(data):
                return bytes(out)
            bits |= data[pos] << nbits
            nbits += 8
            pos += 1
        code = bits & ((1 << size) - 1)
        bits >>= size
        nbits -= size
        if code == clear:
            table, size, prev = table[: clear + 2], min_size + 1, None
            continue
        if code == end:
            break
        if prev is None:
            entry = table[code]
        else:
            entry = table[code] if code < len(table) else prev + prev[:1]
            table.append(prev + entry[:1])
            if len(table) == 1 << size and size < 12:
                size += 1
        out += entry
        prev = entry
    return bytes(out[:count])


def gif_info(path):
    data = Path(path).read_bytes()
    if data[:6] not in (b"GIF87a", b"GIF89a"):
        raise ValueError("not a GIF")
    width, height, flags, bg = struct.unpack("<HHBB", data[6:12])
    pos, gct = 13, None
    if flags & 0x80:
        n = 3 << ((flags & 7) + 1)
        gct, pos = data[pos : pos + n], pos + n
    loops, frames, disposal, transparent = None, [], 0, None

    def sub_blocks(at):
        chunks = []
        while data[at]:
            chunks.append(data[at + 1 : at + 1 + data[at]])
            at += 1 + data[at]
        return b"".join(chunks), at + 1

    while pos < len(data) and data[pos] != 0x3B:
        kind = data[pos]
        if kind == 0x21:
            label = data[pos + 1]
            body, after = sub_blocks(pos + 2)
            if label == 0xF9:
                packed = body[0]
                disposal = (packed >> 2) & 7
                transparent = body[3] if packed & 1 else None
            elif label == 0xFF and body[:11] == b"NETSCAPE2.0":
                loops = struct.unpack("<H", body[12:14])[0]
            pos = after
        elif kind == 0x2C:
            x, y, w, h, f = struct.unpack("<HHHHB", data[pos + 1 : pos + 10])
            pos += 10
            table = gct
            if f & 0x80:
                n = 3 << ((f & 7) + 1)
                table, pos = data[pos : pos + n], pos + n
            min_size = data[pos]
            raw, pos = sub_blocks(pos + 1)
            frames.append((x, y, w, h, bool(f & 0x40), table, min_size, raw, disposal, transparent))
            disposal, transparent = 0, None
        else:
            raise ValueError(f"unexpected block 0x{kind:02x}")
    if not frames:
        raise ValueError("no frames")

    def composite(canvas, frame):
        x, y, w, h, interlaced, table, min_size, raw, disposal, transparent = frame
        pixels = lzw_decode(raw, min_size, w * h)
        if interlaced:
            order = list(range(0, h, 8)) + list(range(4, h, 8)) + list(range(2, h, 4)) + list(range(1, h, 2))
            lines = [b""] * h
            for r, target in enumerate(order):
                lines[target] = pixels[r * w : (r + 1) * w]
            pixels = b"".join(lines)
        colours = [table[i * 3 : i * 3 + 3] for i in range(len(table) // 3)]
        saved = bytes(canvas) if disposal == 3 else None
        if (x, y, w, h) == (0, 0, width, height) and transparent is None:
            canvas[:] = b"".join(colours[i] for i in pixels)
        else:
            for r in range(h):
                base = ((y + r) * width + x) * 3
                for c, index in enumerate(pixels[r * w : (r + 1) * w]):
                    if index != transparent:
                        canvas[base + c * 3 : base + c * 3 + 3] = colours[index]
        shown = bytes(canvas)
        if disposal == 2:
            fill = bytes(3) if transparent is not None or gct is None else gct[bg * 3 : bg * 3 + 3]
            for r in range(h):
                base = ((y + r) * width + x) * 3
                canvas[base : base + w * 3] = fill * w
        elif disposal == 3:
            canvas[:] = saved
        return shown

    first = composite(bytearray(width * height * 3), frames[0])
    # A full, opaque frame hides everything before it, so the end can be rebuilt from the last one.
    start = max(
        (i for i, f in enumerate(frames) if f[:4] == (0, 0, width, height) and f[9] is None and f[8] != 3),
        default=0,
    )
    canvas = bytearray(width * height * 3)
    for frame in frames[start:]:
        last = composite(canvas, frame)
    return {"frames": len(frames), "loops": loops, "size": (width, height), "first": first, "last": last}


def png_rgb(path):
    data = Path(path).read_bytes()
    pos, idat = 8, b""
    while pos < len(data):
        length, kind = struct.unpack(">I4s", data[pos : pos + 8])
        chunk = data[pos + 8 : pos + 8 + length]
        if kind == b"IHDR":
            width, height, depth, colour, _, _, interlace = struct.unpack(">IIBBBBB", chunk)
            if depth != 8 or colour not in (2, 6) or interlace:
                raise ValueError("only 8-bit RGB or RGBA PNGs without interlacing")
            bpp = 3 if colour == 2 else 4
        elif kind == b"IDAT":
            idat += chunk
        pos += 12 + length
    raw, stride, out, prev = zlib.decompress(idat), width * bpp, bytearray(), bytearray(width * bpp)
    for row in range(height):
        kind, line = raw[row * (stride + 1)], bytearray(raw[row * (stride + 1) + 1 : (row + 1) * (stride + 1)])
        for i in range(stride):
            left = line[i - bpp] if i >= bpp else 0
            up, corner = prev[i], prev[i - bpp] if i >= bpp else 0
            if kind == 1:
                line[i] = (line[i] + left) & 255
            elif kind == 2:
                line[i] = (line[i] + up) & 255
            elif kind == 3:
                line[i] = (line[i] + (left + up) // 2) & 255
            elif kind == 4:
                p = left + up - corner
                pa, pb, pc = abs(p - left), abs(p - up), abs(p - corner)
                line[i] = (line[i] + (left if pa <= pb and pa <= pc else up if pb <= pc else corner)) & 255
        for i in range(0, stride, bpp):
            out += line[i : i + 3]
        prev = line
    return width, height, bytes(out)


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
    for name in list(SVGS) + list(PNGS) + list(GIFS):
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

    for name, want in GIFS.items():
        path = EXPORT / name
        if path.stat().st_size > GIF_MAX_BYTES:
            problems.append(f"{name}: {path.stat().st_size} bytes, more than {GIF_MAX_BYTES}")
        try:
            gif = gif_info(path)
        except (ValueError, struct.error, IndexError) as error:
            problems.append(f"{name}: unreadable GIF ({error})")
            continue
        if gif["size"] != want:
            problems.append(f"{name}: size {gif['size']}, want {want}")
        if gif["loops"] != 0:
            problems.append(f"{name}: does not loop forever")
        if gif["frames"] < 2:
            problems.append(f"{name}: {gif['frames']} frame, want an animation")
        elif gif["first"] != gif["last"]:
            problems.append(f"{name}: the last frame differs from the first, the loop jumps")
        if name != "avatar-animated.gif":
            continue
        # The animation is a hand copy of the avatar in EffectCraft; this catches the two drifting apart.
        width, height, still = png_rgb(EXPORT / "avatar-1024.png")
        step, frame, off = gif["size"][0] // width, gif["first"], 0
        for y in range(height if step else 0):
            for x in range(width):
                at, ref = ((y * step) * gif["size"][0] + x * step) * 3, (y * width + x) * 3
                if max(abs(frame[at + c] - still[ref + c]) for c in range(3)) > 48:
                    off += 1
        if off > width * height // 100:
            problems.append(f"{name}: the first frame differs from avatar-1024.png")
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
