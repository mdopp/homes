#!/usr/bin/env python3
"""Draws bilder/*.png, what the test shows. Run by hand: python3 bilder.py <font.ttf> <bold.ttf>"""
import sys
from PIL import Image, ImageDraw, ImageFont
N, F = sys.argv[1:3]
def text(d, x, y, s, size, bold=False, fill=0):
    for l in s.split("\n"):
        d.text((x, y), l, font=ImageFont.truetype(F if bold else N, size), fill=fill); y += int(size * 1.35)
def seite(name, titel, satz, punkt=None):
    m = Image.new("L", (600, 800), 255); d = ImageDraw.Draw(m)
    text(d, 60, 330, titel, 44, True); text(d, 60, 345 + 59 * (1 + titel.count("\n")), satz, 26)
    if punkt:
        x, y = punkt; d.ellipse((x-34, y-34, x+34, y+34), fill=0); d.ellipse((x-8, y-8, x+8, y+8), fill=255)
    m.save(f"bilder/{name}.png", optimize=True)
for i, p in enumerate([(90, 110), (510, 110), (90, 690)]):
    seite(f"punkt{i}", "Tippe mit dem Finger\nauf den Punkt", f"{i+1} von 3", p)
seite("wlan", "Ich suche das WLAN", "Das dauert bis zu einer Minute.")
m = Image.new("L", (600, 800), 255); d = ImageDraw.Draw(m)
text(d, 60, 90, "Fertig", 52, True)
text(d, 60, 610, "Mach ein Foto davon. Gleich startet\nder Kobo neu und ist wie vorher.", 26); m.save("bilder/fertig.png", optimize=True)
for k, s in {"schirm": "Bildschirm", "finger": "Finger", "wlan": "WLAN", "homes": "Homes antwortet"}.items():
    for a in ("ja", "nein"):
        m = Image.new("L", (600, 90), 255); d = ImageDraw.Draw(m)
        text(d, 130, 22, s if a == "ja" else s + ": nein", 34)
        if a == "ja": d.line((64, 46, 80, 62, 106, 28), fill=0, width=7)
        else: d.line((68, 30, 100, 62), fill=0, width=7); d.line((100, 30, 68, 62), fill=0, width=7)
        m.save(f"bilder/{k}-{a}.png", optimize=True)
