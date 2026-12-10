#!/usr/bin/env python3
"""Draw docko's containers screen as docs/images/screenshot.svg.

Usage: scripts/make-screenshot-svg.py

The README shows this instead of a real screenshot: it stays sharp at any
zoom, follows light and dark mode (Catppuccin Latte and Frappe, read from the
frontend), and holds made-up containers rather than anyone's machine. Colours,
icons and fonts come from the frontend, so a change there needs only a rerun.
Fonts are embedded because an SVG used as an image cannot load anything.
"""
import base64
import json
import os
import re
from xml.sax.saxutils import escape

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
FRONT = os.path.join(ROOT, "frontend")
OUT = os.path.join(ROOT, "docs/images/screenshot.svg")


def read(path):
    with open(os.path.join(ROOT, path), encoding="utf-8") as f:
        return f.read()


# --- From the frontend ---------------------------------------------------------

css = read("frontend/src/style.css")
light_block = css[css.index(":root {"):css.index("@media (prefers-color-scheme: dark)")]
dark_block = css[css.index("@media (prefers-color-scheme: dark)"):]
dark_block = dark_block[:dark_block.index("\n}\n")]


def tokens(block):
    return {k: v.strip() for k, v in re.findall(r"--([a-z0-9-]+):\s*([^;]+);", block)
            if k not in ("head", "body", "mono", "radius", "shadow", "scrim", "danger-soft")}


LIGHT, DARK = tokens(light_block), tokens(dark_block)


def icon_nodes(name):
    src = read(f"frontend/node_modules/@lucide/svelte/dist/icons/{name}.svelte")
    data = re.search(r"__iconData = (\{.*?\});", src).group(1)
    return json.loads(data)["node"]


def font(family, weight, file):
    b64 = base64.b64encode(open(os.path.join(FRONT, "src/assets/fonts", file), "rb").read()).decode()
    return (f"@font-face{{font-family:'{family}';font-weight:{weight};"
            f"src:url(data:font/woff2;base64,{b64}) format('woff2')}}")


FONTS = "".join([
    font("Space Grotesk", 700, "space-grotesk-latin-700-normal.woff2"),
    font("Work Sans", 400, "WorkSans-Regular-latin.woff2"),
    font("Work Sans", 500, "WorkSans-Medium-latin.woff2"),
    font("Work Sans", 600, "WorkSans-SemiBold-latin.woff2"),
    font("Space Mono", 400, "SpaceMono-Regular-latin.woff2"),
])

# --- Drawing helpers -----------------------------------------------------------

out = []


def vars_css(t):
    return ";".join(f"--{k}:{v}" for k, v in t.items())


def text(x, y, s, size=13, fill="ink", weight=400, family="body", anchor="start"):
    fam = {"body": "'Work Sans',system-ui,sans-serif", "head": "'Space Grotesk',system-ui,sans-serif",
           "mono": "'Space Mono',ui-monospace,Menlo,monospace",
           "sys": "-apple-system,'Helvetica Neue',sans-serif"}[family]
    out.append(f'<text x="{x}" y="{y}" font-family="{fam}" font-size="{size}" font-weight="{weight}" '
               f'text-anchor="{anchor}" style="fill:var(--{fill})">{escape(s)}</text>')


def rect(x, y, w, h, r=8, fill="surface", stroke=None, raw_fill=None):
    style = f"fill:{raw_fill}" if raw_fill else f"fill:var(--{fill})"
    if stroke:
        style += f";stroke:var(--{stroke});stroke-width:1"
    out.append(f'<rect x="{x}" y="{y}" width="{w}" height="{h}" rx="{r}" style="{style}"/>')


def hline(x1, x2, y):
    out.append(f'<line x1="{x1}" y1="{y}" x2="{x2}" y2="{y}" style="stroke:var(--line);stroke-width:1"/>')


def circle(cx, cy, r, fill=None, raw=None, halo=None):
    if halo:
        out.append(f'<circle cx="{cx}" cy="{cy}" r="{r + 3}" style="fill:var(--{halo});opacity:.2"/>')
    style = f"fill:{raw}" if raw else f"fill:var(--{fill})"
    out.append(f'<circle cx="{cx}" cy="{cy}" r="{r}" style="{style}"/>')


def icon(name, cx, cy, size=15, color="ink-2"):
    s = size / 24
    parts = []
    for tag, attrs in icon_nodes(name):
        a = " ".join(f'{k}="{v}"' for k, v in attrs.items() if k != "key")
        parts.append(f"<{tag} {a}/>")
    out.append(f'<g transform="translate({cx - size / 2},{cy - size / 2}) scale({s})" fill="none" '
               f'stroke-width="2" stroke-linecap="round" stroke-linejoin="round" '
               f'style="stroke:var(--{color})">{"".join(parts)}</g>')


# --- The screen ----------------------------------------------------------------

W, H = 840, 470
HEAD = 51

rect(0.5, 0.5, W - 1, H - 1, r=12, fill="bg", stroke="line")

# title bar: traffic lights, logo, tabs, actions
for cx, colour in ((26, "#ff5f57"), (48, "#febc2e"), (70, "#28c840")):
    circle(cx, 25.5, 6, raw=colour)
out.append('<g transform="translate(88 14.5)">'
           '<rect width="22" height="22" rx="5.2" fill="#eff1f5"/>'
           '<g transform="translate(11 11) scale(.268) translate(-32 -31)">'
           '<rect x="19" y="9" width="26" height="19" rx="4" fill="#fe640b"/>'
           '<rect x="4" y="34" width="26" height="19" rx="4" fill="#4c4f69"/>'
           '<rect x="34" y="34" width="26" height="19" rx="4" fill="#4c4f69"/></g></g>')
text(116, 31.5, "docko", size=17, weight=700, family="head")

rect(186, 9.5, 280, 32, r=10, fill="surface-2")
rect(189.5, 13, 106, 25, r=7, fill="surface")
text(204, 30, "Containers", size=13, weight=500)
text(282, 30, "4", size=11, fill="ink-3", family="mono")
text(312, 30, "Images", size=13, weight=500, fill="ink-2")
text(364, 30, "3", size=11, fill="ink-3", family="mono")
text(388, 30, "Volumes", size=13, weight=500, fill="ink-2")
text(450, 30, "2", size=11, fill="ink-3", family="mono")

icon("search", 492, 25.5, size=14)
text(505, 30, "Actions", size=13, weight=500, fill="ink-2")
rect(560.5, 17.5, 26, 16, r=5, fill="bg", stroke="line")
text(573.5, 29, "⌘K", size=10, fill="ink-3", family="sys", anchor="middle")
rect(598.5, 10.5, 148, 30, r=8, fill="surface", stroke="line")
icon("search", 614, 25.5, size=14, color="ink-3")
text(628, 30, "Filter", size=13, fill="ink-3")
rect(754.5, 10.5, 74, 30, r=8, raw_fill="var(--accent)")
icon("plus", 772, 25.5, size=15, color="accent-ink")
text(784, 30, "Run", size=13, weight=500, fill="accent-ink")
hline(0, W, HEAD)

# rows
ROW = 58


def row(y, name, image, state, status, port=None, health=None, cpu=None, mem=None, first=False, bad=False):
    on = state == "running"
    if not first:
        hline(21, W - 21, y)
    circle(40, y + ROW / 2, 4, fill="danger" if bad else "ok" if on else "ink-3", halo="ok" if on else None)
    text(59, y + 25, name, size=13.5, weight=600, fill="ink" if on else "ink-2")
    text(59, y + 42, image, size=11.5, fill="ink-2", family="mono")
    if port:
        w = 64
        rect(360.5, y + 18.5, w, 22, r=6, fill="bg", stroke="line" if on else "line")
        text(372, y + 33.5, str(port), size=11.5, fill="ink" if on else "ink-3", family="mono")
        if on:
            icon("arrow-up-right", 360 + w - 13, y + 29.5, size=11, color="ink")
    text(500, y + 34, status, size=13, fill="danger" if bad else "ink", weight=500 if bad else 400)
    if health:
        text(500 + len(status) * 6.9 + 8, y + 34, health, size=11.5, weight=600, fill="ok")
    if cpu:
        text(630, y + 26, cpu, size=11, fill="ink-2", family="mono")
        text(630, y + 41, mem, size=11, fill="ink-2", family="mono")
    icons = ["square" if on else "play", "rotate-cw", "scroll-text", "square-terminal", "trash"]
    for i, name_ in enumerate(icons):
        dim = name_ == "square-terminal" and not on
        icon(name_, 692 + i * 28, y + ROW / 2, size=14 if name_ == "square" else 15,
             color="ink-3" if dim else "ink-2")


out.append(
    "<text x=\"22\" y=\"82\" font-family=\"'Work Sans',system-ui,sans-serif\" font-size=\"13\" style=\"fill:var(--ink-2)\">"
    "3 running, 1 not running, "
    "<tspan style=\"fill:var(--danger)\" font-weight=\"500\">1 failed</tspan>"
    "<tspan dx=\"6\" style=\"fill:var(--ink-3)\">·</tspan>"
    "<tspan dx=\"6\" font-family=\"'Space Mono',ui-monospace,Menlo,monospace\" font-size=\"12\">2.3%</tspan> CPU"
    "<tspan dx=\"6\" style=\"fill:var(--ink-3)\">·</tspan>"
    "<tspan dx=\"6\" font-family=\"'Space Mono',ui-monospace,Menlo,monospace\" font-size=\"12\">157 MiB</tspan> memory</text>")

# a compose stack
text(24, 117, "shop", size=15, weight=700, family="head")
text(66, 117, "2/3", size=12, fill="ink-2", family="mono")
icon("play", 670, 112.5, size=13)
text(682, 117, "Start all", size=13, weight=500, fill="ink-2")
icon("square", 757, 112.5, size=12)
text(768, 117, "Stop all", size=13, weight=500, fill="ink-2")
rect(20.5, 130.5, W - 41, ROW * 3, r=12, fill="surface", stroke="line")
y = 131
row(y, "worker", "shop-worker:latest", "exited", "Exited (1) 5 minutes ago", first=True, bad=True)
row(y + ROW, "web", "nginx:alpine", "running", "Up 2 hours", port=8080, cpu="0.02%", mem="12.4MiB")
row(y + ROW * 2, "api", "shop-api:latest", "running", "Up 2 hours", port=3000, health="healthy", cpu="1.84%", mem="96.2MiB")

# a standalone container
text(24, 343, "Standalone", size=15, weight=700, family="head")
text(112, 343, "1/1", size=12, fill="ink-2", family="mono")
rect(20.5, 356.5, W - 41, ROW, r=12, fill="surface", stroke="line")
row(357, "pg", "postgres:16", "running", "Up 3 days", port=5432, cpu="0.41%", mem="48.7MiB", first=True)

# status bar
hline(0, W, H - 28)
circle(20, H - 14, 4, fill="ok")
text(31, H - 10, "Docker", size=12, fill="ink-2")
text(75, H - 10, "29.1.0", size=11, family="mono")
text(124, H - 10, "·", size=12, fill="ink-3")
text(135, H - 10, "context", size=12, fill="ink-2")
text(183, H - 10, "desktop-linux", size=11, family="mono")

svg = (f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {W} {H}" width="{W}" height="{H}" '
       f'role="img" aria-label="docko showing a compose stack and a standalone container">'
       f'<style>{FONTS}svg{{{vars_css(LIGHT)}}}'
       f'@media (prefers-color-scheme: dark){{svg{{{vars_css(DARK)}}}}}</style>'
       f'<defs><clipPath id="w"><rect width="{W}" height="{H}" rx="12"/></clipPath></defs>'
       f'<g clip-path="url(#w)">{"".join(out)}</g></svg>\n')

os.makedirs(os.path.dirname(OUT), exist_ok=True)
with open(OUT, "w", encoding="utf-8") as f:
    f.write(svg)
print(f"wrote {os.path.relpath(OUT, ROOT)} ({len(svg) // 1024} KB)")
