# The main menu background, drawn as SVG. Styles: "print" (the one in use:
# screenprint, six flat inks, halftone shadows, paper grain), "line" (ink
# outlines, mirrored) and "pixel" (render at 384x216, then snap to a palette).
# Usage: python3 menu_background.py print out.svg && ./render.sh out.svg out.png 1920 1080
# then convert out.png to ../menu.jpg (quality 85).
import random
import sys

STYLE, OUT = sys.argv[1], sys.argv[2]
W, H = 1920, 1080
PAPER, NAVY, DEEP, TEAL, SKIN, ORANGE, OCHRE = "#efe4cc", "#1c2742", "#121a2e", "#2f8a85", "#e2976f", "#d4602c", "#ddab45"
WALL, SEAM, DESK = NAVY, DEEP, DEEP
if STYLE == "line":
    # clean ink outlines, one blue ink for tints, a daylit station
    PAPER, NAVY, DEEP, TEAL, SKIN, ORANGE, OCHRE = "#fbf5e6", "#1d1d22", "#22304d", "#4f88ad", "#f1c6a4", "#c9523a", "#eadba8"
    WALL, SEAM, DESK = "#d5ddd8", "#9fb0ad", "#7f98a6"
if STYLE == "pixel":
    PAPER, NAVY, DEEP, TEAL, SKIN, ORANGE, OCHRE = "#f4e9c8", "#2a2440", "#14112a", "#3d8a7a", "#e8a07a", "#c8502e", "#e8b446"
    WALL, SEAM, DESK = "#3a3358", "#2a2440", "#211c38"
rnd = random.Random(7)
import math


def blob(cx, cy, r, jag):
    """A closed, smooth, irregular shape around (cx, cy), squashed like land seen at a slant."""
    n = 11
    pts = []
    for k in range(n):
        t = 2 * math.pi * k / n
        rr = r * (1 + jag * (rnd.random() - 0.5))
        pts.append((cx + rr * math.cos(t), cy + 0.55 * rr * math.sin(t)))
    d = f"M{(pts[0][0]+pts[1][0])/2:.1f},{(pts[0][1]+pts[1][1])/2:.1f}"
    for k in range(n):
        p1, p2 = pts[(k + 1) % n], pts[(k + 2) % n]
        d += f" Q{p1[0]:.1f},{p1[1]:.1f} {(p1[0]+p2[0])/2:.1f},{(p1[1]+p2[1])/2:.1f}"
    return d + "Z"


def band(cx, cy, r, f0, f1):
    """A cloud band along the planet's curve: an arc of radius r from share f0 to f1 of the visible cap."""
    t0, t1 = math.pi * (1.25 + 0.5 * f0), math.pi * (1.25 + 0.5 * f1)
    x0, y0 = cx + r * math.cos(t0), cy + r * math.sin(t0)
    x1, y1 = cx + r * math.cos(t1), cy + r * math.sin(t1)
    return f"M{x0:.1f},{y0:.1f} A{r},{r} 0 0,1 {x1:.1f},{y1:.1f}"
o = []
a = o.append

a(f'''<svg xmlns="http://www.w3.org/2000/svg" width="{W}" height="{H}" viewBox="0 0 {W} {H}"{' shape-rendering="crispEdges"' if STYLE == "pixel" else ""}>
<defs>
 <pattern id="dots" width="9" height="9" patternUnits="userSpaceOnUse" patternTransform="rotate(30)">
  <circle cx="4.5" cy="4.5" r="2.3" fill="{NAVY}"/></pattern>
 <pattern id="dotsfine" width="6" height="6" patternUnits="userSpaceOnUse" patternTransform="rotate(30)">
  <circle cx="3" cy="3" r="1.3" fill="{NAVY}"/></pattern>
 <pattern id="dotslight" width="9" height="9" patternUnits="userSpaceOnUse" patternTransform="rotate(15)">
  <circle cx="4.5" cy="4.5" r="1.8" fill="{PAPER}"/></pattern>
 <clipPath id="win"><rect x="1190" y="130" width="580" height="560" rx="70"/></clipPath>
 <clipPath id="planet"><circle cx="1560" cy="1290" r="860"/></clipPath>
 <clipPath id="screen"><rect x="640" y="372" width="350" height="262" rx="10"/></clipPath>
 <filter id="grain" x="0" y="0" width="100%" height="100%">
  <feTurbulence type="fractalNoise" baseFrequency="0.9" numOctaves="2" seed="3"/>
  <feColorMatrix values="0 0 0 0 0.1  0 0 0 0 0.08  0 0 0 0 0.05  0 0 0 -2.2 1.25"/>
 </filter>
 <filter id="rough"><feTurbulence type="fractalNoise" baseFrequency="0.04" numOctaves="2" seed="9" result="n"/>
  <feDisplacementMap in="SourceGraphic" in2="n" scale="5"/></filter>
</defs>
''')
if STYLE == "pixel":
    o[-1] = o[-1].replace('id="dots"', 'id="dots_halftone"').replace('id="dotsfine"', 'id="dotsfine_halftone"')
    # checkerboard dithering in place of halftone (2 px after downscaling by 5)
    for pid in ("dots", "dotsfine"):
        a(f'<defs><pattern id="{pid}" width="10" height="10" patternUnits="userSpaceOnUse"><rect width="5" height="5" fill="{NAVY}"/><rect x="5" y="5" width="5" height="5" fill="{NAVY}"/></pattern></defs>')
a(f'<rect width="{W}" height="{H}" fill="{DESK}"/>')
if STYLE == "line":
    a(f'''<style>g.ink [fill]:not([fill="none"]):not([fill^="url"]):not(text) {{ stroke: {NAVY}; stroke-width: 3.5; stroke-linejoin: round }}</style>''')
a({"print": '<g filter="url(#rough)">', "line": '<g class="ink" transform="translate(1920,0) scale(-1,1)">', "pixel": "<g>"}[STYLE])

# Station wall: deep navy with panel seams and rivets.
a(f'<rect width="{W}" height="{H}" fill="{WALL}"/>')
for x in range(80, W, 260):
    a(f'<rect x="{x}" y="0" width="6" height="{H}" fill="{SEAM}"/>')
a(f'<rect x="0" y="0" width="{W}" height="70" fill="{SEAM}"/>')
for x in range(40, W, 130):
    a(f'<circle cx="{x}" cy="35" r="5" fill="{WALL}"/>')

# Window (viewport) with planet.
PX, PY, PR = 1560, 1080, 640
a('<g clip-path="url(#win)">')
a(f'<rect x="1190" y="130" width="580" height="560" fill="{DEEP}"/>')
for _ in range(70):
    x, y, r = 1190 + rnd.random() * 580, 130 + rnd.random() * 420, rnd.choice([1.2, 1.6, 2.4])
    a(f'<circle cx="{x:.0f}" cy="{y:.0f}" r="{r * (2.5 if STYLE == "pixel" else 1)}" fill="{PAPER}" style="stroke:none"/>')
a(f'<circle cx="{PX}" cy="{PY}" r="{PR+18}" fill="{TEAL}" opacity="0.45"/>')
a(f'<circle cx="{PX}" cy="{PY}" r="{PR+7}" fill="{PAPER}" opacity="0.85"/>')
a(f'<circle cx="{PX}" cy="{PY}" r="{PR}" fill="{TEAL}"/>')
a(f'<mask id="night"><circle cx="{PX}" cy="{PY}" r="{PR}" fill="white"/><circle cx="{PX+330}" cy="{PY-60}" r="{PR+40}" fill="black"/></mask>')
a(f'<clipPath id="pl"><circle cx="{PX}" cy="{PY}" r="{PR}"/></clipPath>')
a('<g clip-path="url(#pl)">')
for cx, cy, r, c in [(1320, 590, 75, OCHRE), (1450, 520, 45, OCHRE), (1650, 560, 100, OCHRE), (1770, 490, 50, OCHRE), (1520, 640, 50, OCHRE), (1670, 575, 38, ORANGE), (1330, 600, 30, ORANGE), (1400, 680, 40, OCHRE)]:
    a(f'<path d="{blob(cx, cy, r, 0.55)}" fill="{c}"/>')
for k, (dy, w0, w1) in enumerate([(25, 0.1, 0.5), (55, 0.35, 0.9), (95, 0.05, 0.4), (120, 0.55, 1.0)]):
    a(f'<path d="{band(PX, PY, PR - dy, w0, w1)}" fill="none" stroke="{PAPER}" stroke-width="{10 - k}" stroke-linecap="round"/>')
a(f'<path d="M1585,540 m-34,0 a34,20 0 1,0 68,0 a24,14 0 1,0 -48,0 a13,8 0 1,0 26,0" fill="none" stroke="{PAPER}" stroke-width="7" stroke-linecap="round"/>')
a(f'<rect x="1100" y="400" width="800" height="400" fill="url(#dots)" mask="url(#night)"/>')
a('</g></g>')
# Viewport frame with rivets.
a(f'<rect x="1190" y="130" width="580" height="560" rx="70" fill="none" stroke="{OCHRE}" stroke-width="30"/>')
a(f'<rect x="1172" y="112" width="616" height="596" rx="88" fill="none" stroke="{DEEP}" stroke-width="8"/>')
for i in range(12):
    x = 1240 + i * 44
    a(f'<circle cx="{x}" cy="130" r="5" fill="{DEEP}"/><circle cx="{x}" cy="690" r="5" fill="{DEEP}"/>')

# Desk.
a(f'<path d="M0,770 L1920,734 L1920,786 L0,826Z" fill="{OCHRE}"/>')
a(f'<path d="M0,826 L1920,786 L1920,1080 L0,1080Z" fill="{DESK}"/>')
a(f'<path d="M0,826 L1920,786 L1920,800 L0,842Z" fill="{ORANGE}"/>')
for x in range(240, W, 420):
    a(f'<path d="M{x},{860 - x*0.021:.0f} l300,-6 l0,200 l-300,6Z" fill="none" stroke="{SEAM}" stroke-width="6"/>')

# Terminal: chunky monitor facing the viewer, slightly turned to the man.
a(f'<path d="M760,700 L870,700 L900,760 L730,760Z" fill="{OCHRE}"/>')
a(f'<path d="M760,700 L870,700 L900,760 L730,760Z" fill="url(#dotsfine)" opacity="0.6"/>')
a(f'<path d="M610,340 L1025,330 L1032,672 L604,684Z" fill="{PAPER}"/>')
a(f'<path d="M985,333 L1025,330 L1032,672 L990,675Z" fill="url(#dots)" opacity="0.6"/>')
a(f'<rect x="640" y="372" width="350" height="262" rx="10" fill="{DEEP}"/>')
a('<g transform="translate(1630,0) scale(-1,1)">' if STYLE == "line" else "<g>")
a('<g clip-path="url(#screen)">')
cols = [652, 700, 762, 824, 886, 948]
rowh = 16
y0 = 384
a(f'<rect x="640" y="{y0}" width="350" height="{rowh}" fill="{TEAL}"/>')
for i, x in enumerate(cols):
    a(f'<text x="{x+4}" y="{y0+12}" font-family="DejaVu Sans Mono,monospace" font-size="11" font-weight="bold" fill="{DEEP}">{"ABCDEF"[i]}</text>')
for r in range(1, 15):
    y = y0 + r * rowh
    a(f'<line x1="640" y1="{y}" x2="990" y2="{y}" stroke="{TEAL}" stroke-width="1" opacity="0.5"/>')
    for i, x in enumerate(cols):
        if i == 0:
            txt, col = str(r), TEAL
        else:
            v = rnd.random()
            txt = f"{rnd.randint(-999, 9999):,}" if v > 0.15 else "#REF!"
            col = ORANGE if txt.startswith("-") or txt == "#REF!" else PAPER
        if rnd.random() < 0.06 and i > 0:
            a(f'<rect x="{x-2}" y="{y+1}" width="60" height="{rowh-2}" fill="{OCHRE}"/>')
            col = DEEP
        if STYLE == "pixel":
            a(f'<rect x="{x+2}" y="{y+5}" width="{min(len(txt), 6) * 9}" height="6" fill="{col}"/>')
        else:
            a(f'<text x="{x+2}" y="{y+12}" font-family="DejaVu Sans Mono,monospace" font-size="11" fill="{col}">{txt}</text>')
for x in cols[1:]:
    a(f'<line x1="{x-4}" y1="{y0}" x2="{x-4}" y2="634" stroke="{TEAL}" stroke-width="1" opacity="0.5"/>')
# cursor cell
a(f'<rect x="822" y="{y0+9*rowh}" width="62" height="{rowh}" fill="none" stroke="{ORANGE}" stroke-width="2.5"/>')
a('</g></g>')
a(f'<circle cx="980" cy="660" r="6" fill="{ORANGE}"/>')

# Keyboard, mug, papers.
a(f'<path d="M560,790 L840,782 L860,812 L548,822Z" fill="{PAPER}"/>')
for r in range(3):
    for k in range(13):
        x, y = 566 + k * 21 + r * 4, 792 + r * 9 - k * 0.3
        a(f'<rect x="{x:.0f}" y="{y:.0f}" width="15" height="5" fill="{NAVY}" opacity="0.65"/>')
a(f'<path d="M940,700 L1000,700 L996,770 L944,770Z" fill="{ORANGE}"/>')
a(f'<path d="M1000,715 C1030,715 1030,752 998,752" fill="none" stroke="{ORANGE}" stroke-width="9"/>')
a(f'<path d="M958,690 C948,670 968,660 958,640 M980,690 C970,672 990,662 980,644" fill="none" stroke="{PAPER}" stroke-width="4" stroke-linecap="round" opacity="0.7"/>')
a(f'<path d="M1040,770 L1150,762 L1160,782 L1046,790Z" fill="{PAPER}"/><path d="M1044,760 L1150,750 L1156,768 L1046,778Z" fill="{OCHRE}"/>')

# Chair back.
a(f'<path d="M120,520 C110,480 230,470 250,520 L270,1080 L140,1080Z" fill="{DEEP}"/>')

# The man, in profile facing right.
# Body: cardigan.
a(f'<path d="M250,600 C300,570 400,585 440,610 C500,640 530,700 545,790 L560,1080 L170,1080 C180,900 190,700 250,600Z" fill="{TEAL}"/>')
a('<path d="M250,600 C220,650 200,760 195,1080 L300,1080 C290,900 300,720 330,620Z" fill="url(#dots)" opacity="0.55"/>')
# shirt collar
a(f'<path d="M400,585 L465,595 L452,650 L420,628Z" fill="{PAPER}"/>')
# neck
a(f'<path d="M355,520 L445,540 L450,600 C420,612 380,606 352,590Z" fill="{SKIN}"/>')
a('<path d="M355,520 L410,532 L400,600 C380,604 364,598 352,590Z" fill="url(#dotsfine)" opacity="0.5"/>')
# arm reaching to the keyboard
a(f'<path d="M330,640 C390,640 420,700 450,760 L600,770 L600,812 L430,820 C380,820 350,780 320,720Z" fill="{TEAL}"/>')
a('<path d="M330,700 C350,760 380,815 430,820 L600,812 L600,800 L440,800 C400,790 370,750 340,690Z" fill="url(#dots)" opacity="0.6"/>')
a(f'<path d="M595,768 C625,760 655,768 672,782 C676,792 664,798 650,796 L640,808 L598,812Z" fill="{SKIN}"/>')
a(f'<path d="M640,782 L668,790 M632,790 L660,800" stroke="{NAVY}" stroke-width="2.5" opacity="0.6"/>')
# head (skin)
head = ("M330,520 C300,480 290,420 300,370 C312,310 360,272 420,272 C470,272 498,300 506,340 "
        "L512,382 C513,395 508,400 506,405 L536,452 C540,462 530,468 520,470 L512,474 "
        "L516,486 L510,494 L514,506 C516,520 506,532 500,544 C480,566 450,574 420,570 C390,566 360,550 330,520Z")
a(f'<path d="{head}" fill="{SKIN}"/>')
# shading on the back of the head
a(f'<path d="M330,520 C300,480 290,420 300,370 C312,330 330,310 350,300 C340,350 345,420 370,500 C380,530 400,556 420,570 C390,566 360,550 330,520Z" fill="url(#dotsfine)" opacity="0.55"/>')
# white hair: fringe around the back and side, bald on top
a(f'<path d="M302,350 C296,390 298,440 314,480 C322,500 336,512 352,520 C344,488 346,450 360,430 C372,414 380,400 384,382 C366,370 340,356 330,330 C318,330 308,338 302,350Z" fill="{PAPER}"/>')
a(f'<path d="M384,382 C392,396 400,412 402,430 L392,440 C386,420 380,400 384,382Z" fill="{PAPER}"/>')
# ear
a(f'<path d="M372,420 C350,410 340,440 348,462 C354,480 372,486 384,474 C390,456 388,430 372,420Z" fill="{ORANGE}"/>')
a(f'<path d="M368,436 C358,440 358,460 370,468" fill="none" stroke="{NAVY}" stroke-width="3" opacity="0.6"/>')
# beard and moustache (short, white)
a(f'<path d="M400,440 C404,480 410,520 432,548 C450,566 482,560 500,544 C510,532 516,520 514,508 L506,496 C496,500 486,498 480,492 L470,478 C460,470 440,468 424,460 C412,454 404,446 400,440Z" fill="{PAPER}"/>')
a(f'<path d="M466,470 C480,462 500,462 518,470 L520,480 C506,484 490,484 476,488Z" fill="{PAPER}"/>')
# the tight, polite smile: mouth line pulled back into the beard, cheek pushed up
a(f'<path d="M512,488 C500,492 486,490 472,482" fill="none" stroke="{NAVY}" stroke-width="3.5" stroke-linecap="round"/>')
a(f'<path d="M470,470 C462,452 460,436 470,424" fill="none" stroke="{ORANGE}" stroke-width="4" stroke-linecap="round"/>')
# eye, narrowed, with crow's feet; brow lifted at the inner end
a(f'<path d="M478,392 C486,386 496,388 500,394 C494,398 484,398 478,392Z" fill="{NAVY}"/>')
a(f'<path d="M472,394 L458,388 M472,400 L456,402 M474,406 L462,414" stroke="{ORANGE}" stroke-width="3" stroke-linecap="round"/>')
a(f'<path d="M462,366 C474,358 492,356 506,366" fill="none" stroke="{PAPER}" stroke-width="9" stroke-linecap="round"/>')
# forehead lines
a(f'<path d="M470,322 C482,318 494,322 500,328 M466,338 C480,334 492,338 502,344" fill="none" stroke="{ORANGE}" stroke-width="3" stroke-linecap="round"/>')
# reading glasses on the nose
a(f'<path d="M476,384 L512,384 L510,404 C500,410 486,408 480,402Z" fill="none" stroke="{NAVY}" stroke-width="3.5"/>')
a(f'<path d="M476,388 L390,410" stroke="{NAVY}" stroke-width="3.5"/>')
# nostril / nose line
a(f'<path d="M516,462 C510,458 504,460 502,466" fill="none" stroke="{ORANGE}" stroke-width="3"/>')

a('</g>')
# Paper grain over everything, and a thin paper border like a print.
if STYLE != "pixel":
    a(f'<rect width="{W}" height="{H}" filter="url(#grain)" opacity="{0.55 if STYLE == "print" else 0.3}"/>')
a('</svg>')
svg = "\n".join(o)
if STYLE == "pixel":
    import re
    # thin lines break up at 1/5 scale: make every stroke at least one pixel
    svg = re.sub(r'stroke-width="([\d.]+)"', lambda m: f'stroke-width="{(lambda v: v if v < 2 else max(v, 5.5))(float(m.group(1)))}"', svg)
    svg = svg.replace('opacity="0.5"/>', '/>').replace('opacity="0.55"/>', '/>')
open(OUT, "w").write(svg)
