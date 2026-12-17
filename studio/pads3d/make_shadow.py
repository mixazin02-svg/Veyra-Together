# SPDX-License-Identifier: GPL-3.0-only
# 11.5: the soft shadow under the cards of the studio look (together/shadow.png,
# drawn by Card.qml as a BorderImage with 48 px borders). Needs Pillow.
import os
from PIL import Image, ImageDraw, ImageFilter

HERE = os.path.dirname(os.path.abspath(__file__))
OUT = os.path.join(HERE, "..", "qml", "Veyra", "together", "shadow.png")
S, B, R = 160, 48, 24  # size, border, corner radius of the card
img = Image.new("L", (S, S), 0)
d = ImageDraw.Draw(img)
d.rounded_rectangle((B, B + 6, S - B, S - B + 6), R, fill=255)
img = img.filter(ImageFilter.GaussianBlur(14))
out = Image.new("RGBA", (S, S), (16, 22, 34, 0))
out.putalpha(img.point(lambda v: int(v * 0.16)))
out.save(OUT)
print("wrote", OUT)
