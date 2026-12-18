#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, offline, deterministic).

Mirrors the real UI: dark indigo glass dashboard, the vast Oort sphere
with log rings, a marker travelling outward as the zoom slider moves,
and large readouts on the side.
"""
import math
import os
from PIL import Image, ImageDraw, ImageFont

ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
ACCENT = "#a5b4fc"
ACCENT2 = "#6366f1"


def font(size, bold=False):
    name = "DejaVuSans-Bold.ttf" if bold else "DejaVuSans.ttf"
    path = "/usr/share/fonts/truetype/dejavu/" + name
    if os.path.exists(path):
        return ImageFont.truetype(path, size)
    return ImageFont.load_default()


def hx(c):
    return tuple(int(c[i:i + 2], 16) for i in (1, 3, 5))


def log_fraction(au):
    return max(0.0, min(1.0, math.log10(max(au, 1)) / math.log10(268000)))


def frame(t=0.0):
    """t in 0..1 drives the log zoom from Neptune to the outer Oort edge."""
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (7, 8, 24))
    d = ImageDraw.Draw(img, "RGBA")
    for y in range(H):
        d.line([(0, y), (W, y)], fill=(7 + int(10 * y / H), 8 + int(8 * y / H), 24 + int(28 * y / H)))
    d.ellipse([760, -260, 1340, 320], fill=hx(ACCENT2) + (52,))
    d.ellipse([-220, 460, 360, 940], fill=hx(ACCENT) + (34,))

    # top bar
    d.rounded_rectangle([48, 34, 620, 92], 28, fill=(255, 255, 255, 18), outline=hx(ACCENT) + (110,))
    d.text((74, 49), "ARA 1456 · Oort Cloud Explorer", font=font(25, True), fill=(238, 240, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 928 + i * 74
        d.rounded_rectangle([x, 34, x + 62, 92], 28, fill=hx(ACCENT) if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True), fill=(20, 18, 51) if i == 0 else (220, 226, 255))

    au = 10 ** (math.log10(30) + t * (math.log10(100000) - math.log10(30)))
    frac = log_fraction(au)
    if au < 55:
        zone = "Kuiper belt"
    elif au < 2000:
        zone = "Scattered disc"
    elif au < 20000:
        zone = "Hills / inner Oort"
    else:
        zone = "Outer Oort cloud"

    # hero sphere panel
    d.rounded_rectangle([48, 128, 700, 706], 32, fill=(255, 255, 255, 14), outline=hx(ACCENT) + (90,), width=2)
    d.text((80, 152), "Vast sphere zoom · log scale", font=font(27, True), fill=(238, 240, 255))
    cx, cy, R = 374, 428, 218
    for rr in range(R, 0, -4):
        shade = int(18 + 40 * (1 - rr / R))
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr], fill=(shade, shade - 4, shade + 46))
    for ring_au in (30, 55, 2000, 20000, 100000, 268000):
        rr = log_fraction(ring_au) * R
        hot = abs(math.log10(ring_au) - math.log10(au)) < 0.45
        d.ellipse([cx - rr, cy - rr, cx + rr, cy + rr],
                  outline=hx(ACCENT) + (255 if hot else 130,), width=4 if hot else 2)
    for i in range(70):
        a = i * 2.399963
        rad = 26 + (i * 37) % 182
        x, y = cx + rad * math.cos(a), cy + rad * math.sin(a)
        d.ellipse([x - 2, y - 2, x + 2, y + 2], fill=(224, 231, 255, 210))
    d.ellipse([cx - 13, cy - 13, cx + 13, cy + 13], fill=(250, 204, 21), outline=(255, 247, 204), width=3)
    ang = -0.65
    mx, my = cx + frac * R * math.cos(ang), cy + frac * R * math.sin(ang)
    d.line([(cx, cy), (mx, my)], fill=hx(ACCENT) + (150,), width=3)
    d.ellipse([mx - 13, my - 13, mx + 13, my + 13], fill=(255, 255, 255), outline=hx(ACCENT), width=5)
    # slider
    d.rounded_rectangle([96, 664, 652, 678], 7, fill=(255, 255, 255, 40))
    sx = 96 + frac * 556
    d.rounded_rectangle([96, 664, sx, 678], 7, fill=hx(ACCENT))
    d.ellipse([sx - 13, 658, sx + 13, 684], fill=(255, 255, 255), outline=hx(ACCENT), width=4)

    # readouts
    ly = au / 63241.077
    voyager = au * 149597870.7 / 17 / (365.25 * 86400)
    cards = [
        ("DISTANCE", f"{au:,.0f} AU"),
        ("ZONE", zone),
        ("LIGHT-YEARS", f"{ly:.4f}"),
        ("VOYAGER ≈17 KM/S", f"{voyager:,.0f} years"),
    ]
    for i, (lab, val) in enumerate(cards):
        y = 128 + i * 146
        d.rounded_rectangle([732, y, 1152, y + 128], 28, fill=(255, 255, 255, 16), outline=hx(ACCENT) + (80,))
        d.text((762, y + 18), lab, font=font(18, True), fill=hx(ACCENT))
        size = 40 if len(val) < 16 else 31
        d.text((762, y + 52), val, font=font(size, True), fill=(255, 255, 255))
    return img


def main():
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(0.82).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=150, loop=0)
    print("assets ok")


if __name__ == "__main__":
    main()
