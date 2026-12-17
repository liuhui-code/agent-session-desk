"""Render workspace Model.View evidence as an SVG character grid."""
import argparse
import html
import json
import re
import unicodedata
from pathlib import Path

SGR = re.compile(r"\x1b\[([0-9;]*)m")
CELL, ROW, HOST = 13, 23, 48


def cells(text):
    # The approved four-session fixture only uses single-cell ASCII and symbols.
    return sum(0 if unicodedata.combining(c) else
               2 if unicodedata.east_asian_width(c) in "WF" else 1 for c in text)


def pieces(line, default_fg, default_bg):
    fg, bg, bold, offset = default_fg, default_bg, False, 0
    for match in [*SGR.finditer(line), None]:
        end = match.start() if match else len(line)
        yield line[offset:end], fg, bg, bold
        if match is None:
            break
        codes = [int(c or 0) for c in match[1].split(";")]
        i = 0
        while i < len(codes):
            code = codes[i]
            if code == 0:
                fg, bg, bold = default_fg, default_bg, False
            elif code == 1:
                bold = True
            elif code == 22:
                bold = False
            elif code == 39:
                fg = default_fg
            elif code == 49:
                bg = default_bg
            elif code in (38, 48) and len(codes) > i + 4 and codes[i + 1] == 2:
                value = "#" + "".join(f"{n:02x}" for n in codes[i + 2:i + 5])
                if code == 38:
                    fg = value
                else:
                    bg = value
                i += 4
            else:
                raise ValueError(f"unexpected style in this TrueColor fixture: {codes}")
            i += 1
        offset = match.end()


def rect(x, y, w, h, color):
    return f'<rect x="{x}" y="{y}" width="{w}" height="{h}" fill="{color}"/>'


def draw(frame):
    width, height = frame["width"] * CELL, frame["height"] * ROW + HOST
    parts = [
        f'<svg xmlns="http://www.w3.org/2000/svg" width="{max(width, height)}" height="{max(width, height)}" viewBox="0 0 {max(width, height)} {max(width, height)}">',
        rect(0, 0, width, height, frame["background"]),
        rect(0, 0, width, HOST, "#282a2e"),
        '<g xml:space="preserve" font-family="Menlo, monospace" font-size="19">',
        '<text x="16" y="30" fill="#e5e7eb">Model.View</text>',
    ]
    for y, line in enumerate(frame["content"].split("\n")):
        x = 0
        for text, fg, bg, bold in pieces(line, frame["foreground"], frame["background"]):
            w = cells(text) * CELL
            py = HOST + y * ROW
            if w and bg != frame["background"]:
                parts.append(rect(x, py, w, ROW, bg))
            if w and text.strip():
                weight = "bold" if bold else "normal"
                offset = x
                for glyph in text:
                    if glyph != " ":
                        parts.append(f'<text x="{offset}" y="{py + 18}" fill="{fg}" '
                                     f'font-weight="{weight}">{html.escape(glyph)}</text>')
                    offset += cells(glyph) * CELL
            x += w
    if cursor := frame.get("cursor"):
        parts.append(rect(cursor["x"] * CELL, HOST + cursor["y"] * ROW, 2, ROW, frame["foreground"]))
    return "\n".join([*parts, "</g>", "</svg>"])


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("frames", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    args.output.mkdir(parents=True, exist_ok=True)
    for fixture in sorted(args.frames.glob("*.json")):
        frame = json.loads(fixture.read_text(encoding="utf-8"))
        (args.output / (fixture.stem + ".svg")).write_text(draw(frame), encoding="utf-8")


if __name__ == "__main__":
    main()
