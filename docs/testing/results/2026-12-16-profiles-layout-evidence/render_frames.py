"""Project actual synthetic Model.View ANSI frames onto an SVG cell grid.

Uses only Python's standard library. This is a local view renderer, not a
Windows Terminal screenshot. The fixture uses ASCII/CJK, no ambiguous emoji.
"""
import html
import json
import math
import re
import struct
import sys
import unicodedata
import zlib
from pathlib import Path

ESC = re.compile(r"\x1b\[([0-9;]*)m")
PALETTE = ["#000000", "#cc5555", "#55cc55", "#cdcd55", "#5455cb",
           "#cc55cc", "#7acaca", "#cccccc", "#555555", "#ff5555",
           "#55ff55", "#ffff55", "#5555ff", "#ff55ff", "#55ffff", "#ffffff"]
CELL, ROW, HEADER = 12, 25, 48


def color256(n):
    if n < 16:
        return PALETTE[n]
    if n >= 232:
        x = 8 + (n - 232) * 10
        return f"#{x:02x}{x:02x}{x:02x}"
    n -= 16
    levels = [0, 95, 135, 175, 215, 255]
    return "#" + "".join(f"{levels[x]:02x}" for x in [n // 36, n // 6 % 6, n % 6])


def pieces(line):
    fg, bg, bold, offset = "#bbbbbb", "#000000", False, 0
    for match in list(ESC.finditer(line)) + [None]:
        end = match.start() if match else len(line)
        yield line[offset:end], fg, bg, bold
        if match is None:
            break
        values = [int(x or 0) for x in match[1].split(";")]
        i = 0
        while i < len(values):
            n = values[i]
            if n == 0:
                fg, bg, bold = "#bbbbbb", "#000000", False
            elif n == 1:
                bold = True
            elif n == 22:
                bold = False
            elif n in (38, 48) and i + 2 < len(values):
                if values[i + 1] == 2 and i + 4 < len(values):
                    c = "#" + "".join(f"{v:02x}" for v in values[i + 2:i + 5])
                    i += 4
                elif values[i + 1] == 5:
                    c = color256(values[i + 2])
                    i += 2
                else:
                    i += 1
                    continue
                if n == 38:
                    fg = c
                else:
                    bg = c
            elif n == 39:
                fg = "#bbbbbb"
            elif n == 49:
                bg = "#000000"
            elif 30 <= n <= 37:
                fg = PALETTE[n - 30]
            elif 40 <= n <= 47:
                bg = PALETTE[n - 40]
            i += 1
        offset = match.end()


def panel(frame, origin, title):
    out = [f'<text x="{origin + CELL}" y="30" fill="#c0caf5" font-size="18">{html.escape(title)}</text>']
    for y, line in enumerate(frame["Content"].split("\n")):
        x = 0
        for text, fg, bg, bold in pieces(line):
            for char in text:
                width = 0 if unicodedata.combining(char) else 2 if unicodedata.east_asian_width(char) in "WF" else 1
                px, py = origin + x * CELL, HEADER + y * ROW
                if width:
                    out.append(f'<rect x="{px}" y="{py}" width="{width * CELL}" height="{ROW}" fill="{bg}" shape-rendering="crispEdges"/>')
                if char != " ":
                    weight = "bold" if bold else "normal"
                    out.append(f'<text x="{px}" y="{py + 19}" fill="{fg}" font-size="20" textLength="{max(1, width) * CELL}" lengthAdjust="spacingAndGlyphs" font-weight="{weight}">{html.escape(char)}</text>')
                x += width
    caret = frame.get("Cursor")
    if caret:
        # Cursor fields are serialized using their Go names.
        x, y = caret["X"], caret["Y"]
        c = caret["Color"]
        color = f'#{c["R"]:02x}{c["G"]:02x}{c["B"]:02x}'
        out.append(f'<rect x="{origin + x * CELL}" y="{HEADER + y * ROW}" width="2" height="{ROW}" fill="{color}"/>')
    return "\n".join(out)


def compare(before, after, output):
    a, b = json.loads(before.read_text()), json.loads(after.read_text())
    gutter = CELL * 2
    right = a["Width"] * CELL + gutter
    width, height = right + b["Width"] * CELL, HEADER + max(a["Height"], b["Height"]) * ROW
    display_width = min(760, width)
    display_height = height * display_width / width
    svg = f'<svg xmlns="http://www.w3.org/2000/svg" width="{display_width}" height="{display_height}" viewBox="0 0 {width} {height}"><rect width="100%" height="100%" fill="#000000"/><g font-family="Menlo, PingFang SC, monospace">'
    svg += panel(a, 0, "Before · 33f52aaa") + panel(b, right, "After · local View") + "</g></svg>"
    output.write_text(svg)


def crop_top_preview(source, target, ratio):
    """Remove Quick Look's unused square tail; retain original top pixels.

    PNG filters depend only on earlier rows, so a top-only crop can preserve
    filtered scanline bytes without resampling, font changes or image packages.
    """
    data = source.read_bytes()
    assert data[:8] == b"\x89PNG\r\n\x1a\n"
    chunks, offset = [], 8
    while offset < len(data):
        size = struct.unpack(">I", data[offset:offset + 4])[0]
        kind, body = data[offset + 4:offset + 8], data[offset + 8:offset + 8 + size]
        chunks.append((kind, body))
        offset += size + 12
    ihdr = chunks[0][1]
    w, h, depth, color, _, _, interlace = struct.unpack(">IIBBBBB", ihdr)
    assert depth == 8 and color in (2, 6) and interlace == 0
    height = min(h, math.ceil(w * ratio) + 64)
    stride = 1 + w * (4 if color == 6 else 3)
    raw = zlib.decompress(b"".join(body for kind, body in chunks if kind == b"IDAT"))
    compressed, written = zlib.compress(raw[:stride * height]), False
    output = bytearray(data[:8])
    for kind, body in chunks:
        if kind == b"IHDR":
            body = struct.pack(">II", w, height) + ihdr[8:]
        elif kind == b"IDAT":
            if written:
                continue
            body, written = compressed, True
        output += struct.pack(">I", len(body)) + kind + body + struct.pack(">I", zlib.crc32(kind + body))
    target.write_bytes(output)


if __name__ == "__main__":
    before, after, output = map(Path, sys.argv[1:4])
    output.mkdir(parents=True, exist_ok=True)
    for scene in ["063x20-list", "049x12-edit-2", "080x24-new", "028x12-save-error"]:
        compare(before / (scene + ".json"), after / (scene + ".json"), output / (scene + ".svg"))
        if len(sys.argv) > 4:
            frame = json.loads((after / (scene + ".json")).read_text())
            ratio = (HEADER + frame["Height"] * ROW) / (frame["Width"] * CELL * 2 + CELL * 2)
            crop_top_preview(Path(sys.argv[4]) / (scene + ".svg.png"), output / (scene + ".png"), ratio)
