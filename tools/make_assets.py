#!/usr/bin/env python3
"""Generate print.png and demo.gif for ARA 1100 (PIL only, offline)."""
import math, os, random
from PIL import Image, ImageDraw, ImageFont
ROOT = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..")
def font(size, bold=False):
    p = "/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if bold else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"
    return ImageFont.truetype(p, size) if os.path.exists(p) else ImageFont.load_default()
INDIGO = (129, 140, 248)
NIGHTS = [("12-10", 7.50, 4), ("12-11", 6.92, 3), ("12-12", 6.83, 3), ("12-13", 7.75, 4),
          ("12-14", 8.00, 5), ("12-15", 6.83, 3), ("12-16", 7.75, 4)]
def frame(t=0.0):
    W, H = 1200, 750
    img = Image.new("RGB", (W, H), (11, 14, 36)); d = ImageDraw.Draw(img, "RGBA")
    rnd = random.Random(1100)
    for _ in range(140):
        x, y, r = rnd.randrange(W), rnd.randrange(430), rnd.choice([1, 1, 2])
        d.ellipse([x, y, x + r, y + r], fill=(224, 231, 255, rnd.randrange(60, 200)))
    d.ellipse([880, -190, 1330, 260], fill=INDIGO + (60,))
    # crescent moon
    mx, my = 1010, 128
    d.ellipse([mx - 62, my - 62, mx + 62, my + 62], fill=INDIGO)
    d.ellipse([mx - 28, my - 74, mx + 88, my + 44], fill=(17, 19, 51))
    d.rounded_rectangle([48, 34, 320, 90], 28, fill=(255, 255, 255, 18), outline=(255, 255, 255, 45))
    d.text((74, 49), "ARA 1100 · Sleep", font=font(24, True), fill=(224, 231, 255))
    for i, lab in enumerate(["EN", "PT", "ES"]):
        x = 640 + i * 72
        d.rounded_rectangle([x, 34, x + 60, 90], 28, fill=INDIGO if i == 0 else (255, 255, 255, 20))
        d.text((x + 15, 50), lab, font=font(20, True), fill=(17, 17, 51) if i == 0 else (199, 210, 254))
    d.text((52, 112), "Healthy Sleep Companion", font=font(42, True), fill=(224, 231, 255))
    d.rounded_rectangle([48, 172, 1152, 224], 18, fill=(251, 191, 36, 26), outline=(251, 191, 36, 150), width=2)
    d.text((72, 187), "General wellness log — not medical advice; does not replace a health professional.",
           font=font(20, True), fill=(253, 224, 171))
    stats = [("7.37", "AVG HOURS"), ("74", "CONSISTENCY"), ("23:36", "MEAN BEDTIME"), ("06:58", "MEAN WAKE")]
    for i, (v, lab) in enumerate(stats):
        x = 48 + i * 282
        d.rounded_rectangle([x, 244, x + 262, 340], 24, fill=(255, 255, 255, 15), outline=(255, 255, 255, 42))
        d.text((x + 22, 258), v, font=font(44, True), fill=INDIGO)
        d.text((x + 22, 312), lab, font=font(15, True), fill=(165, 180, 252))
    d.rounded_rectangle([48, 364, 1152, 712], 28, fill=(255, 255, 255, 12), outline=(255, 255, 255, 40))
    d.text((76, 384), "Sleep log — last nights", font=font(24, True), fill=(224, 231, 255))
    tx = 250 + int(8 / 10 * 640)
    d.line([(tx, 424), (tx, 696)], fill=(251, 191, 36, 200), width=2)
    d.text((tx - 34, 700 - 2), "", font=font(12), fill=(251, 191, 36))
    for i, (date, dur, q) in enumerate(NIGHTS):
        y = 434 + i * 38
        d.text((76, y), date, font=font(19, True), fill=(199, 210, 254))
        d.rounded_rectangle([250, y, 890, y + 22], 11, fill=(255, 255, 255, 26))
        w = int(640 * dur / 10 * (0.35 + 0.65 * min(1, t * 1.4)))
        d.rounded_rectangle([250, y, 250 + w, y + 22], 11, fill=INDIGO)
        d.text((910, y), f"{dur:.2f} h  ★{q}", font=font(19, True), fill=(224, 231, 255))
    return img

if __name__ == "__main__":
    os.makedirs(os.path.join(ROOT, "assets"), exist_ok=True)
    frame(1.0).save(os.path.join(ROOT, "assets", "print.png"))
    frames = [frame(i / 11) for i in range(12)]
    frames[0].save(os.path.join(ROOT, "assets", "demo.gif"), save_all=True,
                   append_images=frames[1:], duration=220, loop=0)
    print("wrote assets/print.png assets/demo.gif")
