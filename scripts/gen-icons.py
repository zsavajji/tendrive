#!/usr/bin/env -S uv run --script
# /// script
# dependencies = ["pillow"]
# ///
"""Draws Tendrive's images into app/assets/images/, from code only (no fonts):

  icon-{86,90,96,110,144}.png    the app icon: a white cloud on a blue rounded square
  splash-<w>x<h>.png             the cloud in the same blue, centred on black
  ic_*.png                       action bar glyphs, 81 x 81, white on transparent
  svc_{webdav,ftp,sftp,smb}.png  service glyphs for the protocols, 81 x 81, white on transparent
  ../../public/icons/<choice>/   the File Manager's icon of a source (one folder per service and `tendrive`): the
                                 four files it reads, 81 x 81, a grey glyph on transparent: dark grey under the colour
                                 names, light grey under the grayscale ones (see FM_NAMES)

and turns the owner's logos, art/services/svc_*.svg (black for ink, white for the gaps between parts), into
svc_*.png of the same kind. That step needs ImageMagick's `magick`.

    uv run --script scripts/gen-icons.py

Every shape is drawn SS times larger and box-averaged down (Image.reduce), so the edges carry the exact
coverage. The output is the same on every run. Sizes and margins come from BlackBerry's 10.3 UI Guidelines:
the app tile is a rounded square at 94 % of the icon (the guide's square beside its circle, p.118) with
corners of 8 % and the symbol at about the guide's 62 % (p.118-119); an action glyph keeps to the 5.5 du
focal area of its 8 du box (about 56 of 81 px, p.130, 152), lines of 5 px so the thinnest silhouette stays
over 4 px when Cascades draws it at 72 px (p.144), 3 px gaps between objects, hard arrow stems.
"""
import io
import math
import pathlib
import subprocess

from PIL import Image, ImageChops, ImageDraw

BLUE = (0x00, 0x98, 0xF0)    # BlackBerry's app icon palette blue (guide p.119); also CASCADES_THEME's primary
SPLASH_BG = (0, 0, 0)        # the dark theme's page on the Q10's OLED
SS = 16                      # supersampling
ROOT = pathlib.Path(__file__).resolve().parent.parent
OUT = ROOT / "app" / "assets" / "images"
PUBLIC = ROOT / "app" / "public" / "icons"   # packed as a public asset: the File Manager and todtm read it
ART = ROOT / "art" / "services"


class Pen:
    """A white-on-black mask n units square, drawn SS times larger; 255 draws, 0 cuts. Points are in units."""

    def __init__(self, w, h=None, k=SS):
        self.k = k
        self.img = Image.new("L", (round(w * k), round((h or w) * k)), 0)
        self.d = ImageDraw.Draw(self.img)

    def _p(self, pts):
        return [(x * self.k, y * self.k) for x, y in pts]

    def _box(self, x0, y0, x1, y1):   # Pillow's boxes include their last pixel: stop one short
        return [x0 * self.k, y0 * self.k, x1 * self.k - 1, y1 * self.k - 1]

    def disc(self, cx, cy, r, ink=255):
        self.d.ellipse(self._box(cx - r, cy - r, cx + r, cy + r), ink)

    def ring(self, cx, cy, r, w, ink=255):   # r: to the middle of the line
        self.d.ellipse(self._box(cx - r - w / 2, cy - r - w / 2, cx + r + w / 2, cy + r + w / 2),
                       outline=ink, width=round(w * self.k))

    def line(self, pts, w, ink=255, caps=True):     # round joints; round or hard (butt) ends
        self.d.line(self._p(pts), ink, round(w * self.k), joint="curve")
        if caps:
            for x, y in (pts[0], pts[-1]):
                self.disc(x, y, w / 2, ink)

    def poly(self, pts, ink=255):
        self.d.polygon(self._p(pts), ink)

    def oval(self, cx, cy, rx, ry, w, ink=255):   # rx, ry: to the middle of the line
        self.d.ellipse(self._box(cx - rx - w / 2, cy - ry - w / 2, cx + rx + w / 2, cy + ry + w / 2),
                       outline=ink, width=round(w * self.k))

    def rect(self, x0, y0, x1, y1, r=0, ink=255):
        self.d.rounded_rectangle(self._box(x0, y0, x1, y1), r * self.k, ink)

    def chevron(self, tx, ty, angle, arm, w, ink=255):
        """An arrowhead of two arms at right angles, mitred at its tip (tx, ty), pointing `angle` degrees
        (0 right, -90 up); arm: each arm's length along its outer edge. Round ends on the arms."""
        a = math.radians(angle)
        fx, fy = math.cos(a), math.sin(a)          # forward
        nx, ny = -fy, fx                           # normal
        h = 1 / math.sqrt(2)

        def at(back, side):                        # back along the axis, side along the normal
            return tx - back * fx + side * nx, ty - back * fy + side * ny
        L = arm * h
        notch = w * math.sqrt(2)
        pts = [at(0, 0), at(L, L), at(L + w * h, L - w * h), at(notch, 0),
               at(L + w * h, -(L - w * h)), at(L, -L)]
        self.poly(pts, ink)
        for s in (1, -1):
            self.disc(*at(L + w * h / 2, s * (L - w * h / 2)), w / 2, ink)

    def arrow(self, x0, y0, tx, ty, arm, w, ink=255):
        """A hard stem from (x0, y0) to the chevron's tip (tx, ty)."""
        ang = math.degrees(math.atan2(ty - y0, tx - x0))
        d = math.hypot(tx - x0, ty - y0)
        e = (d - w * 0.75) / d                      # the stem ends inside the tip
        self.line([(x0, y0), (x0 + (tx - x0) * e, y0 + (ty - y0) * e)], w, ink, caps=False)
        self.chevron(tx, ty, ang, arm, w, ink)

    def arc(self, cx, cy, r, a0, a1, w, ink=255):   # clockwise from a0 to a1 degrees (0 right, 90 down)
        self.d.arc(self._box(cx - r - w / 2, cy - r - w / 2, cx + r + w / 2, cy + r + w / 2), a0, a1, ink,
                   round(w * self.k))

    def mask(self):
        return self.img.reduce(self.k)


def cloud(pen, x, y, w, ink=255):
    """The cloud, w wide with its top left at (x, y), CLOUD_H * w high: a pill for its foot, three bumps."""
    s = w / 100

    def disc(cx, cy, r):
        pen.disc(x + cx * s, y + cy * s, r * s, ink)
    pen.rect(x + 17 * s, y + 28 * s, x + 83 * s, y + 62 * s, 0, ink)   # the foot: a bar with round ends
    disc(17, 45, 17)
    disc(83, 45, 17)
    disc(29, 36, 19)    # left bump
    disc(57, 27, 27)    # the big one
    disc(83, 41, 17)    # right bump, over the foot's round end so that side is one smooth curve


CLOUD_H = 0.62


def white(mask, path):
    """White everywhere (no dark fringe when scaled), the mask as alpha."""
    img = Image.new("RGBA", mask.size, (255, 255, 255, 0))
    img.putalpha(mask)
    img.save(path, optimize=True)


# ---- the app icon and the splash screens ------------------------------------------------------------------
def tile_icon(px, base, sym):
    """A rounded square in `base` (lit from the upper left, faintly) with the white mask `sym` (px square) on it."""
    m = round(0.03 * px)                         # the tile at 94 % of the icon, whole pixels for sharp sides
    side = px - 2 * m
    tile = Pen(px)
    tile.rect(m, m, px - m, px - m, 0.08 * side)
    # A light from the upper left (guide p.118), kept faint: 10.3 icons are flat. `base` is the tile's middle.
    v = Image.linear_gradient("L")                 # 0 at the top, 255 at the bottom
    shade = ImageChops.add(v, v.rotate(90), scale=2).resize((px, px), Image.BILINEAR)   # 0 top left, 255 bottom right
    lo = tuple(min(255, round(c * 1.05 + 6)) for c in base)   # top left
    hi = tuple(round(c * 0.94) for c in base)                  # bottom right
    grad = Image.composite(Image.new("RGB", (px, px), hi), Image.new("RGB", (px, px), lo), shade)
    img = Image.composite(Image.new("RGB", (px, px), (255, 255, 255)), grad, sym).convert("RGBA")
    img.putalpha(tile.mask())
    return img


def app_icon(px):
    cw = 0.76 * px                               # the cloud, as wide as the guide's wide symbols (p.118)
    sym = Pen(px)
    cloud(sym, (px - cw) / 2, (px - CLOUD_H * cw) / 2 + 0.01 * px, cw)
    return tile_icon(px, BLUE, sym.mask())


def splash(w, h):
    cw = 0.40 * min(w, h)
    ch = CLOUD_H * cw
    x0, y0 = math.floor((w - cw) / 2) - 1, math.floor((h - ch) / 2) - 1
    bw, bh = math.ceil(cw) + 3, math.ceil(ch) + 3
    pen = Pen(bw, bh, k=8)
    cloud(pen, (w - cw) / 2 - x0, (h - ch) / 2 - y0, cw)
    img = Image.new("RGB", (w, h), SPLASH_BG)
    img.paste(Image.new("RGB", (bw, bh), BLUE), (x0, y0), pen.mask())
    # Flat colours and one antialiased edge: an indexed PNG is a fraction of the RGB one.
    img.quantize(64, method=Image.Quantize.MEDIANCUT, dither=Image.Dither.NONE).save(OUT / f"splash-{w}x{h}.png", optimize=True)


# ---- action bar glyphs: 81 x 81, 5 px lines, inside the focal area (about 13..68) -------------------------
W = 5        # line, on half pixels so straight lines land sharp
C = 40.5     # the middle of an 81 px box


def ic_add(p):
    p.line([(C, 19.5), (C, 61.5)], W)
    p.line([(19.5, C), (61.5, C)], W)


def ic_ok(p):               # a check mark: Save
    p.line([(19, 42), (34, 57), (62, 25)], W)


def ic_cancel(p):
    p.line([(24, 24), (57, 57)], W)
    p.line([(57, 24), (24, 57)], W)


def ic_info(p):
    p.ring(C, C, 25.5, W)
    p.disc(C, 27.5, 3.6)
    p.rect(38, 35, 43, 55)


def ic_delete(p):           # a bin: lid with its handle, a tapered body with three ribs
    p.rect(17, 18, 64, 23, 1.5)
    p.line([(34.5, 19), (34.5, 13.5), (46.5, 13.5), (46.5, 19)], 4, caps=False)
    p.poly([(21.5, 26), (59.5, 26), (56.5, 68), (24.5, 68)])
    p.poly([(26.5, 26), (54.5, 26), (52, 63), (29, 63)], 0)
    for x in (34.5, 40.5, 46.5):
        p.rect(x - 1.5, 32, x + 1.5, 57, 1.5)


def ic_signin(p):           # an arrow going in through a door
    p.line([(45, 15.5), (64.5, 15.5), (64.5, 65.5), (45, 65.5)], W)
    p.arrow(13, C, 49, C, 16, W)


def ic_browser(p):          # a ring and an arrow leaving it, upper right, as the stock Open in browser
    p.ring(38.5, 42.5, 24.5, W)
    p.arrow(38.5, 42.5, 64, 17, 16, W + 6, ink=0)           # a 3 px gap where the arrow crosses
    p.arrow(38.5, 42.5, 64, 17, 16, W)


def ic_up(p):               # Move up: a plain arrow
    p.arrow(C, 64, C, 16, 18, W)


def ic_down(p):             # Move down
    p.arrow(C, 17, C, 65, 18, W)


def ic_upload(p):           # an arrow rising out of a tray
    p.line([(15.5, 49), (15.5, 65.5), (65.5, 65.5), (65.5, 49)], W)
    p.arrow(C, 56, C, 13, 17, W)


def ic_clear(p):            # a broom, at 45 degrees: frees the cached copies
    def rot(pts, o=-8):     # drawn upright, head down, o higher, then turned so the head ends low left
        a = math.radians(45)
        return [(C + (x - C) * math.cos(a) - (y + o - C) * math.sin(a), C + (x - C) * math.sin(a) + (y + o - C) * math.cos(a))
                for x, y in pts]
    p.line(rot([(C, 14), (C, 36)]), W)
    p.poly(rot([(33, 39), (48, 39), (48, 44), (33, 44)]))                      # the collar
    p.poly(rot([(31, 47), (50, 47), (55.5, 71), (25.5, 71)]))                  # the brush
    for x0, x1 in ((37.1, 36), (43.9, 45)):                                     # bristle cuts
        p.poly(rot([(x0 - 1.5, 58), (x0 + 1.5, 58), (x1 + 1.5, 72), (x1 - 1.5, 72)]), 0)


def ic_edit(p):             # a pencil at 45 degrees, tip low left: eraser, body and tip with 3 px gaps
    def rot(pts):           # drawn upright, tip down, then turned
        a = math.radians(45)
        return [(C + (x - C) * math.cos(a) - (y - C) * math.sin(a), C + (x - C) * math.sin(a) + (y - C) * math.cos(a))
                for x, y in pts]
    p.poly(rot([(34.5, 11), (46.5, 11), (46.5, 18), (34.5, 18)]))
    p.poly(rot([(34.5, 21), (46.5, 21), (46.5, 50), (34.5, 50)]))
    p.poly(rot([(34.5, 53), (46.5, 53), (40.5, 70)]))


def ic_folder(p):           # solid, for a list row: the back with its tab, a 3 px cut, the front
    p.rect(13, 14, 34, 24, 2.5)
    p.poly([(30, 14), (34, 14), (40, 20), (34, 20)])
    p.rect(13, 19, 68, 66, 3)
    p.rect(13, 26, 68, 29, 0, ink=0)


def sync_arrows(p, r):     # two arcs chasing each other clockwise, each with its head
    for a0, a1 in ((200, 318), (20, 138)):
        p.arc(C, C, r, a0, a1, W)
        t = math.radians(a1 + 9)
        p.chevron(C + r * math.cos(t), C + r * math.sin(t), a1 + 9 + 90, 13, W)


def ic_sync(p):             # Sync now
    sync_arrows(p, 23.5)


def ic_resync(p):           # Full sync: the arrows round an arrow coming down (the cloud's version wins)
    sync_arrows(p, 26.5)
    p.arrow(C, 28, C, 53, 11, W)


def ic_conflict(p):         # Resolve conflicts: a warning sign, the file needs the user
    p.line([(C, 14), (67, 63), (14, 63), (C, 14)], W)
    p.rect(38, 31, 43, 48, 1)
    p.disc(C, 54.5, 3.2)


# ---- service glyphs: 81 x 81, drawn at 54 px in a list row (two thirds), so they fill more of the box
# (about 6..75) with heavier lines than the action glyphs -----------------------------------------------
WS = 6.5
SVC = 69     # the side of the square a service glyph keeps to
LIST_SHRINK = 0.78   # the service glyphs in lists (svc_*.png): a margin so they do not touch the row's edges (owner)


def svc_webdav(p):          # a globe: the web
    p.ring(C, C, 31, WS)
    p.oval(C, C, 13, 31, WS)
    p.line([(9.5, C), (71.5, C)], WS, caps=False)


def svc_ftp(p):             # up and down: plain transfer
    p.arrow(26.5, 73, 26.5, 8, 17, WS)
    p.arrow(54.5, 8, 54.5, 73, 17, WS)


def svc_sftp(p):            # a key: transfer over SSH
    def rot(pts):           # drawn lying flat, bow on the left, then turned so the bow ends upper right
        a = math.radians(-45)
        return [(C + (x - C) * math.cos(a) - (y - C) * math.sin(a), C + (x - C) * math.sin(a) + (y - C) * math.cos(a))
                for x, y in pts]
    (bx, by), = rot([(64, C)])
    p.ring(bx, by, 13, WS)
    p.line(rot([(51, C), (0, C)]), WS)
    p.line(rot([(13, C), (13, C + 13)]), WS)
    p.line(rot([(1, C), (1, C + 13)]), WS)


def svc_smb(p):             # a folder on a network line: a share of the local network
    p.rect(6, 8, 30, 18, 2.5)
    p.poly([(26, 8), (30, 8), (37, 15), (30, 15)])
    p.rect(6, 13, 75, 50, 3)
    p.rect(6, 20, 75, 23, 0, ink=0)
    p.line([(C, 50), (C, 72)], WS, caps=False)
    p.line([(9.5, 72), (71.5, 72)], WS)


SERVICES = [svc_webdav, svc_ftp, svc_sftp, svc_smb]


def logo(svg, f=1.0):
    """One of the owner's logos as a glyph mask, 81 px square: black is ink, white (and the page) is not; fitted
    in SVC, times f."""
    png = subprocess.run(["magick", "-background", "white", "-density", "1200", str(svg), "-alpha", "remove",
                          "-colorspace", "gray", "-depth", "8", "png:-"], check=True, capture_output=True).stdout
    ink = ImageChops.invert(Image.open(io.BytesIO(png)).convert("L"))
    ink = ink.crop(ink.getbbox())
    f = SVC * f / max(ink.size)
    ink = ink.resize((max(1, round(ink.width * f)), max(1, round(ink.height * f))), Image.LANCZOS)
    mask = Image.new("L", (81, 81), 0)
    mask.paste(ink, ((81 - ink.width) // 2, (81 - ink.height) // 2))
    return mask


def drawn(fn, f=1.0):
    """A glyph function's mask, 81 px square, scaled by f about the middle (before the box average)."""
    p = Pen(81)
    fn(p)
    if f != 1.0:
        n = round(81 * SS * f)
        big = Image.new("L", p.img.size, 0)
        big.paste(p.img.resize((n, n), Image.LANCZOS), ((p.img.width - n) // 2, (p.img.height - n) // 2))
        p.img = big
    return p.mask()


# ---- the File Manager's icon of a source: the service's glyph in grey on transparent ---------------------------
# The File Manager reads icon_path::<folder>/ of the source's record and takes four files from it by fixed name. The
# sources list (dark) uses the grayscale-named ones: light grey like its own sources' (todtm's: (220, 222, 223), no
# tile). The active frame (white) uses the colour-named ones: dark grey, so the glyph shows there.
FM_NAMES = {"81x81-color-transparent.png": "dark", "81x81-color-transparent-etched.png": "dark",
            "81x81-grayscale-transparent.png": "light", "81x81-grayscale-transparent-balance.png": "light"}
FM_GREY = {"light": (220, 222, 223), "dark": (80, 80, 80)}
FM_SHRINK = (SVC - 5) / SVC   # 5 px smaller than the app's service glyphs: they looked too big in the list (owner)
FM_TYPES = ["drive", "onedrive", "dropbox", "box", "yandex", "mega", "webdav", "ftp", "sftp", "smb", "s3"]


def fm_icon(name, mask):
    d = PUBLIC / name
    d.mkdir(parents=True, exist_ok=True)
    for f, shade in FM_NAMES.items():
        img = Image.new("RGBA", mask.size, FM_GREY[shade] + (0,))
        img.putalpha(mask)
        img.save(d / f, optimize=True)


def fm_icons():
    drawn_by_name = {f.__name__: f for f in SERVICES}
    for t in FM_TYPES:
        svg = ART / f"svc_{t}.svg"
        fm_icon(t, logo(svg, FM_SHRINK) if svg.exists() else drawn(drawn_by_name[f"svc_{t}"], FM_SHRINK))
    sym = Pen(81)
    cw = 0.80 * 81 - 5                            # the app's cloud alone, 5 px narrower like the glyphs
    cloud(sym, (81 - cw) / 2, (81 - CLOUD_H * cw) / 2, cw)
    fm_icon("tendrive", sym.mask())


ACTIONS = [ic_add, ic_clear, ic_info, ic_signin, ic_delete, ic_browser, ic_upload, ic_cancel, ic_folder, ic_edit, ic_ok,
           ic_up, ic_down, ic_sync, ic_resync, ic_conflict]


def main():
    OUT.mkdir(parents=True, exist_ok=True)
    for px in (86, 90, 96, 110, 144):
        app_icon(px).save(OUT / f"icon-{px}.png", optimize=True)
    for w, h in ((720, 720), (720, 1280), (768, 1280), (1440, 1440)):   # Q10 Q5 Classic, Z30, Z10, Passport
        splash(w, h)
    for svg in sorted(ART.glob("svc_*.svg")):
        white(logo(svg, LIST_SHRINK), OUT / (svg.stem + ".png"))
    for f in ACTIONS:
        white(drawn(f), OUT / f"{f.__name__}.png")
    for f in SERVICES:
        white(drawn(f, LIST_SHRINK), OUT / f"{f.__name__}.png")
    fm_icons()
    print(OUT)
    print(PUBLIC)


if __name__ == "__main__":
    main()
