"""Természetesebb karácsonyi díszek SVG-ben: fenyőág, toboz, szárított narancs, fahéj, csillagánizs,
mézeskalács, fa csillag, üveggömb, fényfüzér, hópehely, koszorú gyertyákkal."""
import math, random

DEFS = '''
<linearGradient id="gold" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#f1d58f"/><stop offset=".55" stop-color="#cfa253"/><stop offset="1" stop-color="#9c7130"/></linearGradient>
<radialGradient id="pcs" cx=".5" cy=".25" r=".9"><stop offset="0" stop-color="#9a6233"/><stop offset=".6" stop-color="#6e3f1c"/><stop offset="1" stop-color="#3f220e"/></radialGradient>
<radialGradient id="seg" cx=".5" cy=".5" r=".7"><stop offset="0" stop-color="#fbbf5c"/><stop offset=".7" stop-color="#ee8a25"/><stop offset="1" stop-color="#cf5f14"/></radialGradient>
<linearGradient id="cin" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#c07a43"/><stop offset=".45" stop-color="#9a5527"/><stop offset="1" stop-color="#5e2c10"/></linearGradient>
<radialGradient id="berry" cx=".35" cy=".3" r=".8"><stop offset="0" stop-color="#ff6b6b"/><stop offset=".5" stop-color="#d3121f"/><stop offset="1" stop-color="#7c0710"/></radialGradient>
<linearGradient id="ging" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#cf8a4a"/><stop offset=".6" stop-color="#ad6228"/><stop offset="1" stop-color="#83431a"/></linearGradient>
<linearGradient id="wood" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#ecc996"/><stop offset=".6" stop-color="#d2a46a"/><stop offset="1" stop-color="#b3824a"/></linearGradient>
<radialGradient id="gRedB" cx=".36" cy=".32" r=".8"><stop offset="0" stop-color="#f0485a"/><stop offset=".55" stop-color="#b8101d"/><stop offset="1" stop-color="#5e050c"/></radialGradient>
<radialGradient id="gGreenB" cx=".36" cy=".32" r=".8"><stop offset="0" stop-color="#5fa07a"/><stop offset=".55" stop-color="#1f5a3c"/><stop offset="1" stop-color="#0c2a1b"/></radialGradient>
<radialGradient id="gChamp" cx=".36" cy=".32" r=".8"><stop offset="0" stop-color="#fbeccc"/><stop offset=".55" stop-color="#d9b779"/><stop offset="1" stop-color="#8c6a33"/></radialGradient>
<radialGradient id="bulb" cx=".5" cy=".5" r=".5"><stop offset="0" stop-color="#fff6d8" stop-opacity=".95"/><stop offset=".35" stop-color="#ffd98a" stop-opacity=".45"/><stop offset="1" stop-color="#ffcf70" stop-opacity="0"/></radialGradient>
<radialGradient id="glow"><stop offset="0" stop-color="#ffd27a" stop-opacity=".6"/><stop offset=".5" stop-color="#ffc35e" stop-opacity=".18"/><stop offset="1" stop-color="#ffc35e" stop-opacity="0"/></radialGradient>
<linearGradient id="flame" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff3c4"/><stop offset=".45" stop-color="#ffc144"/><stop offset=".85" stop-color="#f07a1e"/><stop offset="1" stop-color="#c5501b"/></linearGradient>
<linearGradient id="cdl" x1="0" x2="1"><stop offset="0" stop-color="#d93441"/><stop offset=".35" stop-color="#c41c2a"/><stop offset=".8" stop-color="#93101b"/><stop offset="1" stop-color="#6c0a12"/></linearGradient>
<filter id="soft" x="-30%" y="-30%" width="160%" height="160%"><feDropShadow dx="3" dy="7" stdDeviation="6" flood-color="#5b3a14" flood-opacity=".28"/></filter>
<filter id="softs" x="-30%" y="-30%" width="160%" height="160%"><feDropShadow dx="2" dy="4" stdDeviation="3" flood-color="#5b3a14" flood-opacity=".3"/></filter>
<filter id="grain" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".85" numOctaves="3" seed="4" stitchTiles="stitch"/><feColorMatrix type="matrix" values="0 0 0 0 .36  0 0 0 0 .27  0 0 0 0 .17  0 0 0 .11 0"/></filter>
<filter id="mottle" x="0" y="0" width="100%" height="100%"><feTurbulence type="fractalNoise" baseFrequency=".0035" numOctaves="3" seed="11"/><feColorMatrix type="matrix" values="0 0 0 0 .62  0 0 0 0 .48  0 0 0 0 .28  0 0 0 .16 -.03"/></filter>
'''

DARK = ['#173a26', '#1d4a31', '#22553a', '#1a4229', '#2a5f40']
LIGHT = ['#2f6b46', '#3a7b52', '#468a5c', '#356f4b', '#52976a', '#2b623f']


class Needles:
    """Fenyőtűk rétegekben; azonos színű vonalak egy path-ban (gyors)."""
    def __init__(self):
        self.layers = []

    def layer(self):
        self.layers.append({})
        return self.layers[-1]

    def svg(self, lid):
        L = self.layers[lid]
        return ''.join(f'<path d="{"".join(segs)}" stroke="{c}" stroke-width="{w}" stroke-linecap="round" fill="none"/>'
                       for (c, w), segs in L.items())


def branch(lay, rng, x, y, ang, length, s=1.0, pal=LIGHT, bend=None, stem=True):
    """Egy fenyőág: görbülő szár, két oldalt előre álló tűk, a vége felé rövidebbek."""
    a = math.radians(ang)
    bend = rng.uniform(-.35, .35) if bend is None else bend
    n = max(6, int(length / (4.2 * s)))
    pts = []
    for i in range(n + 1):
        t = i / n
        aa = a + bend * t
        if not pts:
            px, py = x, y
        else:
            px, py = pts[-1][0] + math.cos(aa) * length / n, pts[-1][1] + math.sin(aa) * length / n
        pts.append((px, py, aa, t))
    if stem:
        d = 'M' + ' L'.join(f'{p[0]:.1f} {p[1]:.1f}' for p in pts)
        lay.setdefault(('#4b3a20', round(2.4 * s, 1)), []).append(d)
    for px, py, aa, t in pts[1:]:
        for side in (-1, 1, 0) if rng.random() < .35 else (-1, 1):
            spread = rng.uniform(.55, 1.05) if side else rng.uniform(-.25, .25)
            na = aa + side * spread
            nl = rng.uniform(15, 24) * s * (1 - .38 * t ** 1.6)
            ex, ey = px + math.cos(na) * nl, py + math.sin(na) * nl
            # a tű kicsit ívelt
            cx, cy = px + math.cos(na + side * .12) * nl * .55, py + math.sin(na + side * .12) * nl * .55
            col = rng.choice(pal)
            lay.setdefault((col, round(rng.choice([2.2, 2.6, 3.0]) * s, 1)), []).append(
                f'M{px:.1f} {py:.1f}Q{cx:.1f} {cy:.1f} {ex:.1f} {ey:.1f}')
    return pts


def sprig(lay, rng, x, y, ang, length, s=1.0, pal=LIGHT):
    """Elágazó ág: főág + 2–4 oldalág."""
    pts = branch(lay, rng, x, y, ang, length, s, pal)
    for _ in range(rng.randint(2, 4)):
        px, py, aa, t = pts[rng.randint(len(pts) // 5, len(pts) * 3 // 4)]
        side = rng.choice((-1, 1))
        branch(lay, rng, px, py, math.degrees(aa) + side * rng.uniform(28, 48), length * rng.uniform(.35, .55), s * .92, pal)


def pinecone(x, y, s, rot, rng):
    rows, out = 9, []
    L, W = 92 * s, 30 * s
    for i in range(rows):
        t = (i + .5) / rows
        yy = -L / 2 + t * L
        w = W * math.sin(math.pi * (.12 + .82 * t)) ** .7
        k = 3 if i % 2 == 0 else 4
        for j in range(k):
            u = (j + (.5 if i % 2 else 0)) / (k - (0 if i % 2 else 1)) if k > 1 else .5
            xx = -w + 2 * w * (j + .5) / k + rng.uniform(-1.5, 1.5) * s
            sw, sh = w / k * 1.25 + 4 * s, L / rows * 1.45
            out.append(f'<path d="M{xx-sw:.1f} {yy-sh*.25:.1f} Q{xx:.1f} {yy-sh*.6:.1f} {xx+sw:.1f} {yy-sh*.25:.1f} '
                       f'Q{xx+sw*.8:.1f} {yy+sh*.55:.1f} {xx:.1f} {yy+sh*.62:.1f} Q{xx-sw*.8:.1f} {yy+sh*.55:.1f} {xx-sw:.1f} {yy-sh*.25:.1f}Z" '
                       f'fill="url(#pcs)" stroke="#2f180a" stroke-width="{1.2*s:.1f}"/>'
                       f'<path d="M{xx-sw*.55:.1f} {yy+sh*.38:.1f} Q{xx:.1f} {yy+sh*.62:.1f} {xx+sw*.55:.1f} {yy+sh*.38:.1f}" stroke="#c48a52" stroke-width="{1.6*s:.1f}" fill="none" opacity=".8"/>')
    stem = f'<path d="M0 {-L/2-2:.1f} q{3*s:.1f} {-10*s:.1f} {-2*s:.1f} {-18*s:.1f}" stroke="#4a2c14" stroke-width="{4*s:.1f}" fill="none" stroke-linecap="round"/>'
    return f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})" filter="url(#softs)">{stem}{"".join(out)}</g>'


def orange(x, y, r, rot, rng, hole=False):
    n = rng.choice([9, 10, 11])
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})" filter="url(#softs)">'
    # kicsit szabálytalan, száradt kerület
    rim = []
    for k in range(48):
        a = k / 48 * 2 * math.pi
        rr = r * (1 + .035 * math.sin(3 * a + rot) + rng.uniform(-.015, .015))
        rim.append(f'{rr*math.cos(a):.1f} {rr*math.sin(a):.1f}')
    s += f'<path d="M{" L".join(rim)}Z" fill="#b9480f"/>'
    s += f'<circle r="{r*.9:.1f}" fill="#f2d9a2"/>'
    for k in range(n):
        a0 = (k + .1) / n * 2 * math.pi
        a1 = (k + .9) / n * 2 * math.pi
        am = (a0 + a1) / 2
        r1 = r * .82 * rng.uniform(.93, 1.02)
        r0 = r * .1
        s += (f'<path d="M{r0*math.cos(am):.1f} {r0*math.sin(am):.1f} L{r1*math.cos(a0):.1f} {r1*math.sin(a0):.1f} '
              f'Q{r1*1.06*math.cos(am):.1f} {r1*1.06*math.sin(am):.1f} {r1*math.cos(a1):.1f} {r1*math.sin(a1):.1f}Z" fill="url(#seg)" opacity="{rng.uniform(.82,.97):.2f}"/>')
        # rost
        s += f'<path d="M{r*.2*math.cos(am):.1f} {r*.2*math.sin(am):.1f} L{r*.65*math.cos(am):.1f} {r*.65*math.sin(am):.1f}" stroke="#fde2a8" stroke-width="{r*.025:.1f}" opacity=".6"/>'
    s += f'<circle r="{r*.11:.1f}" fill="#f5dfaf"/>'
    s += f'<ellipse cx="{-r*.35:.1f}" cy="{-r*.4:.1f}" rx="{r*.3:.1f}" ry="{r*.12:.1f}" transform="rotate(-35 {-r*.35:.1f} {-r*.4:.1f})" fill="#fff" opacity=".18"/>'
    if hole:
        s += f'<circle cy="{-r*.72:.1f}" r="{r*.06:.1f}" fill="#7a3a10"/>'
    return s + '</g>'


def cinnamon(x, y, length, rot, w=18):
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})" filter="url(#softs)">'
    s += f'<rect x="{-length/2:.1f}" y="{-w/2:.1f}" width="{length:.1f}" height="{w}" rx="{w*.25:.1f}" fill="url(#cin)"/>'
    for k in range(5):
        xx = -length / 2 + length * (k + .6) / 5.4
        s += f'<path d="M{xx:.1f} {-w/2+2:.1f} q4 {w/2-2:.1f} -1 {w-4:.1f}" stroke="#6a3416" stroke-width="1.3" fill="none" opacity=".5"/>'
    s += f'<ellipse cx="{length/2:.1f}" cy="0" rx="{w*.28:.1f}" ry="{w/2:.1f}" fill="#7a3b17"/>'
    s += f'<path d="M{length/2:.1f} {-w*.3:.1f} a{w*.16:.1f} {w*.3:.1f} 0 1 1 0 {w*.5:.1f} a{w*.1:.1f} {w*.18:.1f} 0 1 1 0 {-w*.3:.1f}" stroke="#c98a55" stroke-width="1.6" fill="none"/>'
    return s + '</g>'


def cinnamon_bundle(x, y, rot, rng, length=150):
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})">'
    for k, dy in enumerate((-17, 0, 17)):
        s += cinnamon(rng.uniform(-6, 6), dy + rng.uniform(-1, 1), length + rng.uniform(-12, 8), rng.uniform(-3, 3))
    # zsineg köteg
    for dx in (-6, 0, 6):
        s += f'<path d="M{dx-3} -32 Q{dx+4} 0 {dx-2} 32" stroke="#d8c09a" stroke-width="4" fill="none" stroke-linecap="round"/>'
        s += f'<path d="M{dx-3} -32 Q{dx+4} 0 {dx-2} 32" stroke="#a88f68" stroke-width="1.2" fill="none" stroke-dasharray="3 4"/>'
    s += '<path d="M0 30 q-22 22 -30 40 M0 30 q18 24 34 34" stroke="#d8c09a" stroke-width="4" fill="none" stroke-linecap="round"/>'
    return s + '</g>'


def anise(x, y, r, rot):
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})" filter="url(#softs)">'
    for k in range(8):
        a = k * 45
        s += (f'<g transform="rotate({a})"><path d="M0 0 C{r*.25:.1f} {-r*.25:.1f} {r*.35:.1f} {-r*.8:.1f} 0 {-r:.1f} C{-r*.35:.1f} {-r*.8:.1f} {-r*.25:.1f} {-r*.25:.1f} 0 0Z" fill="#6b3a1d" stroke="#3e1f0d" stroke-width="1.2"/>'
              f'<ellipse cy="{-r*.55:.1f}" rx="{r*.09:.1f}" ry="{r*.16:.1f}" fill="#c88a4f"/></g>')
    return s + f'<circle r="{r*.13:.1f}" fill="#4a2510"/></g>'


def berries(x, y, n, rng, r=11):
    s = ''
    for _ in range(n):
        bx, by = x + rng.uniform(-r * 1.6, r * 1.6), y + rng.uniform(-r * 1.4, r * 1.4)
        rr = r * rng.uniform(.8, 1.15)
        s += (f'<circle cx="{bx:.1f}" cy="{by:.1f}" r="{rr:.1f}" fill="url(#berry)" filter="url(#softs)"/>'
              f'<ellipse cx="{bx-rr*.35:.1f}" cy="{by-rr*.38:.1f}" rx="{rr*.28:.1f}" ry="{rr*.18:.1f}" fill="#fff" opacity=".7"/>'
              f'<circle cx="{bx+rr*.25:.1f}" cy="{by+rr*.55:.1f}" r="{rr*.12:.1f}" fill="#3a0a0a" opacity=".7"/>')
    return s


def holly(x, y, s, rot):
    p = ('M0 0 C8 -6 10 -14 18 -14 C16 -8 24 -6 30 -10 C28 -2 34 2 40 0 C34 6 36 12 30 14 C24 10 18 16 18 22 '
         'C12 16 6 18 2 14 C6 8 0 4 0 0Z')
    return (f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f}) scale({s:.2f})" filter="url(#softs)">'
            f'<path d="{p}" fill="#21502f" stroke="#143520" stroke-width="1.2"/><path d="M2 2 Q18 4 38 2" stroke="#5f9a6f" stroke-width="1.4" fill="none"/></g>')


def twine(x0, y0, x1, y1, sway=6):
    mx, my = (x0 + x1) / 2 + sway, (y0 + y1) / 2
    return (f'<path d="M{x0:.1f} {y0:.1f} Q{mx:.1f} {my:.1f} {x1:.1f} {y1:.1f}" stroke="#bc9d6d" stroke-width="2.6" fill="none" stroke-linecap="round"/>'
            f'<path d="M{x0:.1f} {y0:.1f} Q{mx:.1f} {my:.1f} {x1:.1f} {y1:.1f}" stroke="#8a6c42" stroke-width="1" fill="none" stroke-dasharray="2 5"/>')


def bauble(x, y, r, fill, rng):
    s = f'<g filter="url(#soft)"><circle cx="{x:.1f}" cy="{y:.1f}" r="{r:.1f}" fill="url(#{fill})"/></g>'
    s += f'<rect x="{x-r*.24:.1f}" y="{y-r-15:.1f}" width="{r*.48:.1f}" height="17" rx="3" fill="url(#gold)"/>'
    for k in range(4):
        s += f'<line x1="{x-r*.24+r*.12*(k+.5):.1f}" y1="{y-r-15:.1f}" x2="{x-r*.24+r*.12*(k+.5):.1f}" y2="{y-r+2:.1f}" stroke="#8d6426" stroke-width="1" opacity=".6"/>'
    # ablakos tükröződés és apró csillámok
    s += f'<path d="M{x-r*.62:.1f} {y-r*.05:.1f} A{r*.62:.1f} {r*.62:.1f} 0 0 1 {x-r*.05:.1f} {y-r*.62:.1f}" stroke="#fff" stroke-width="{r*.08:.1f}" fill="none" opacity=".45" stroke-linecap="round"/>'
    s += f'<ellipse cx="{x-r*.38:.1f}" cy="{y-r*.42:.1f}" rx="{r*.16:.1f}" ry="{r*.09:.1f}" transform="rotate(-40 {x-r*.38:.1f} {y-r*.42:.1f})" fill="#fff" opacity=".85"/>'
    for _ in range(14):
        a, d = rng.uniform(0, 6.28), rng.uniform(.15, .9) * r
        s += f'<circle cx="{x+d*math.cos(a):.1f}" cy="{y+d*math.sin(a)+r*.15:.1f}" r="{rng.uniform(.8,2.2):.1f}" fill="#fff" opacity="{rng.uniform(.2,.6):.2f}"/>'
    return s


def heart_pts(cx, cy, size, n=90):
    out = []
    for k in range(n):
        t = k / n * 2 * math.pi
        hx = 16 * math.sin(t) ** 3
        hy = -(13 * math.cos(t) - 5 * math.cos(2 * t) - 2 * math.cos(3 * t) - math.cos(4 * t))
        out.append((cx + hx * size / 32, cy + hy * size / 32))
    return out


def gingerbread_heart(x, y, size, rot, rng):
    pts = heart_pts(0, 0, size)
    body = 'M' + ' L'.join(f'{a:.1f} {b:.1f}' for a, b in pts) + 'Z'
    ic = []
    for k, (a, b) in enumerate(heart_pts(0, 0, size * .8, 140)):
        w = 1 + .035 * math.sin(k * 0.9) + rng.uniform(-.008, .008)
        ic.append(f'{a*w:.1f} {b*w:.1f}')
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})">'
    s += f'<g filter="url(#soft)"><path d="{body}" fill="url(#ging)" stroke="#7a3d17" stroke-width="2.5"/></g>'
    s += f'<path d="{body}" fill="none" stroke="#e3a86c" stroke-width="2" opacity=".5" transform="translate(-2 -2)"/>'
    s += f'<path d="M{" L".join(ic)}Z" fill="none" stroke="#fffaf2" stroke-width="5.5" stroke-linejoin="round"/>'
    for dx, dy in ((-size * .22, -size * .05), (size * .22, -size * .05), (0, size * .2)):
        s += f'<circle cx="{dx:.1f}" cy="{dy:.1f}" r="{size*.045:.1f}" fill="#fffaf2"/>'
    s += f'<path d="M{-size*.18:.1f} {size*.06:.1f} q{size*.18:.1f} {size*.1:.1f} {size*.36:.1f} 0" stroke="#fffaf2" stroke-width="4.5" fill="none" stroke-linecap="round"/>'
    s += f'<circle cy="{-size*.28:.1f}" r="{size*.05:.1f}" fill="#5a2a0e"/>'
    return s + '</g>'


def star_pts(r, inner=.47, n=5, rot=-90):
    out = []
    for i in range(n * 2):
        a = math.radians(rot + i * 180 / n)
        rr = r if i % 2 == 0 else r * inner
        out.append((rr * math.cos(a), rr * math.sin(a)))
    return out


def wood_star(x, y, r, rot, rng, cid):
    pts = star_pts(r)
    d = 'M' + ' L'.join(f'{a:.1f} {b:.1f}' for a, b in pts) + 'Z'
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})"><clipPath id="{cid}"><path d="{d}"/></clipPath>'
    s += f'<g filter="url(#soft)"><path d="{d}" fill="url(#wood)" stroke="url(#wood)" stroke-width="9" stroke-linejoin="round"/></g>'
    for k in range(11):
        yy = -r + k * r * .2 + rng.uniform(-3, 3)
        s += f'<path clip-path="url(#{cid})" d="M{-r:.1f} {yy:.1f} C{-r*.3:.1f} {yy+rng.uniform(-8,8):.1f} {r*.3:.1f} {yy+rng.uniform(-8,8):.1f} {r:.1f} {yy+rng.uniform(-4,4):.1f}" stroke="#a87840" stroke-width="1.4" fill="none" opacity=".55"/>'
    s += f'<path d="{d}" fill="none" stroke="#8f6331" stroke-width="2" stroke-linejoin="round" opacity=".7"/>'
    s += f'<circle cy="{-r*.62:.1f}" r="{r*.06:.1f}" fill="#6b4520"/>'
    return s + '</g>'


def gingerbread_star(x, y, r, rot, rng):
    pts = star_pts(r, .5)
    d = 'M' + ' L'.join(f'{a:.1f} {b:.1f}' for a, b in pts) + 'Z'
    ic = star_pts(r * .78, .5)
    di = 'M' + ' L'.join(f'{a+rng.uniform(-1.2,1.2):.1f} {b+rng.uniform(-1.2,1.2):.1f}' for a, b in ic) + 'Z'
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})"><g filter="url(#soft)"><path d="{d}" fill="url(#ging)" stroke="url(#ging)" stroke-width="12" stroke-linejoin="round"/></g>'
    s += f'<path d="{di}" fill="none" stroke="#fffaf2" stroke-width="5" stroke-linejoin="round" stroke-dasharray="1 9" stroke-linecap="round"/>'
    s += f'<circle r="{r*.12:.1f}" fill="#fffaf2"/><circle cy="{-r*.66:.1f}" r="{r*.06:.1f}" fill="#5a2a0e"/>'
    return s + '</g>'


def lights(path_pts, rng, step=64):
    """Fényfüzér: drót + meleg fényű izzók."""
    d = 'M' + ' L'.join(f'{a:.1f} {b:.1f}' for a, b in path_pts)
    s = f'<path d="{d}" stroke="#3a3423" stroke-width="2.6" fill="none" stroke-linejoin="round"/>'
    acc = 0
    for (x0, y0), (x1, y1) in zip(path_pts, path_pts[1:]):
        seg = math.hypot(x1 - x0, y1 - y0)
        while acc < seg:
            t = acc / seg
            bx, by = x0 + (x1 - x0) * t, y0 + (y1 - y0) * t
            rot = rng.uniform(-25, 25)
            bright = rng.uniform(.55, 1)
            s += f'<circle cx="{bx:.1f}" cy="{by+12:.1f}" r="{30*bright:.1f}" fill="url(#bulb)"/>'
            s += (f'<g transform="translate({bx:.1f} {by:.1f}) rotate({rot:.1f})"><rect x="-3.5" y="0" width="7" height="7" rx="1.5" fill="#3a3423"/>'
                  f'<ellipse cy="15" rx="6.5" ry="10" fill="#fff3cf"/><ellipse cy="15" rx="3.2" ry="6" fill="#fffdf3"/></g>')
            acc += step * rng.uniform(.85, 1.15)
        acc -= seg
    return s


def sag(x0, y0, x1, y1, depth, n=40):
    return [(x0 + (x1 - x0) * k / n, y0 + (y1 - y0) * k / n + depth * math.sin(math.pi * k / n)) for k in range(n + 1)]


def flake(x, y, r, rot, op):
    s = f'<g transform="translate({x:.1f} {y:.1f}) rotate({rot:.1f})" stroke="#c4d2da" stroke-width="{max(1.6, r*.09):.1f}" stroke-linecap="round" opacity="{op:.2f}" fill="none">'
    for k in range(6):
        s += (f'<g transform="rotate({k*60})"><path d="M0 0 L0 {-r:.1f} M0 {-r*.55:.1f} L{-r*.22:.1f} {-r*.75:.1f} M0 {-r*.55:.1f} L{r*.22:.1f} {-r*.75:.1f}'
              f' M0 {-r*.3:.1f} L{-r*.15:.1f} {-r*.42:.1f} M0 {-r*.3:.1f} L{r*.15:.1f} {-r*.42:.1f}"/></g>')
    return s + '</g>'


def candle(x, base, h, rng, w=27):
    top = base - h
    s = f'<g filter="url(#softs)"><rect x="{x-w/2:.1f}" y="{top:.1f}" width="{w}" height="{h:.1f}" rx="3" fill="url(#cdl)"/></g>'
    # megolvadt perem és tó
    s += f'<path d="M{x-w/2:.1f} {top+3:.1f} Q{x-w*.3:.1f} {top-4:.1f} {x:.1f} {top-2:.1f} Q{x+w*.35:.1f} {top-5:.1f} {x+w/2:.1f} {top+2:.1f} L{x+w/2:.1f} {top+6:.1f} L{x-w/2:.1f} {top+6:.1f}Z" fill="#e2414e"/>'
    s += f'<ellipse cx="{x:.1f}" cy="{top+3:.1f}" rx="{w*.36:.1f}" ry="3.2" fill="#8f0f19"/>'
    # viaszcsorgások
    for _ in range(rng.randint(2, 3)):
        dx = rng.uniform(-w * .42, w * .42)
        ln = rng.uniform(h * .12, h * .42)
        dw = rng.uniform(3.5, 6)
        s += f'<path d="M{x+dx-dw/2:.1f} {top+2:.1f} L{x+dx-dw/2:.1f} {top+ln:.1f} A{dw/2:.1f} {dw/2:.1f} 0 0 0 {x+dx+dw/2:.1f} {top+ln:.1f} L{x+dx+dw/2:.1f} {top+2:.1f}Z" fill="#d22b39"/>'
        s += f'<line x1="{x+dx-dw*.15:.1f}" y1="{top+4:.1f}" x2="{x+dx-dw*.15:.1f}" y2="{top+ln-1:.1f}" stroke="#f07a83" stroke-width="1.2" opacity=".6"/>'
    s += f'<line x1="{x-w*.3:.1f}" y1="{top+8:.1f}" x2="{x-w*.3:.1f}" y2="{base-4:.1f}" stroke="#ff8f98" stroke-width="2" opacity=".35"/>'
    # kanóc és láng
    lean = rng.uniform(-7, 7)
    s += f'<path d="M{x:.1f} {top:.1f} q2 -6 {lean*.25:.1f} -11" stroke="#2a1a10" stroke-width="2.6" fill="none" stroke-linecap="round"/>'
    fx, fy = x + lean * .25, top - 11
    s += f'<circle cx="{fx:.1f}" cy="{fy-16:.1f}" r="46" fill="url(#glow)"/>'
    fh = rng.uniform(36, 44)
    s += (f'<g transform="rotate({lean:.1f} {fx:.1f} {fy:.1f})"><path d="M{fx:.1f} {fy-fh:.1f} C{fx+11:.1f} {fy-fh*.55:.1f} {fx+10:.1f} {fy-6:.1f} {fx:.1f} {fy+3:.1f} '
          f'C{fx-10:.1f} {fy-6:.1f} {fx-10:.1f} {fy-fh*.55:.1f} {fx:.1f} {fy-fh:.1f}Z" fill="url(#flame)"/>'
          f'<ellipse cx="{fx:.1f}" cy="{fy-8:.1f}" rx="4" ry="9" fill="#fffbe8" opacity=".9"/>'
          f'<ellipse cx="{fx:.1f}" cy="{fy:.1f}" rx="4.5" ry="3" fill="#5b7fd1" opacity=".45"/></g>')
    return s


def wreath(cx, cy, rx, ry, rng, heights=(50, 62, 72, 84)):
    """Adventi koszorú enyhe felülnézetből: a gyertyák a koszorúba állítva, a hátsók mögötte, az elsők előtte.
    Az első gyertya égett a legtöbbet (legrövidebb), a negyedik a leghosszabb."""
    N = Needles()
    back, front, overlay, boverlay = N.layer(), N.layer(), N.layer(), N.layer()
    for i in range(330):
        t = rng.uniform(0, 2 * math.pi)
        off = rng.uniform(-1, 1)
        px = cx + (rx + off * 16) * math.cos(t)
        py = cy + (ry + off * 6) * math.sin(t) - rng.uniform(0, 8)
        tang = math.degrees(math.atan2(ry * math.cos(t), -rx * math.sin(t))) + rng.choice((0, 180)) + rng.uniform(-35, 35)
        lay, pal = (back, DARK + LIGHT[:3]) if math.sin(t) < 0 else (front, LIGHT)
        branch(lay, rng, px, py, tang, rng.uniform(36, 58), .66, pal, stem=rng.random() < .5)
    # gyertyák helye (hátsó bal/jobb, első jobb/bal); égési sorrend: 1 = első bal
    pos = {1: 150, 2: -120, 3: -60, 4: 30}
    cand = {}
    for k, a in pos.items():
        r = math.radians(a)
        cand[k] = (cx + rx * .97 * math.cos(r), cy + ry * .97 * math.sin(r) - 4)
    s = f'<ellipse cx="{cx}" cy="{cy+12}" rx="{rx+40}" ry="{ry+20}" fill="#6b4a1f" opacity=".12"/>'
    s += N.svg(0)
    for k in (2, 3):
        s += candle(cand[k][0], cand[k][1], heights[k - 1], rng)
        bx, by = cand[k]
        for j in range(6):
            branch(boverlay, rng, bx + rng.uniform(-24, 24), by + rng.uniform(-2, 6), rng.choice((0, 180)) + rng.uniform(-30, 30), rng.uniform(22, 32), .56, DARK + LIGHT[:3], stem=False)
    s += N.svg(3)
    s += N.svg(1)
    for k in (1, 4):
        s += candle(cand[k][0], cand[k][1], heights[k - 1], rng)
    # tűk a gyertyák tövére
    for k in (1, 4):
        bx, by = cand[k]
        for j in range(7):
            branch(overlay, rng, bx + rng.uniform(-26, 26), by + rng.uniform(2, 10), rng.choice((0, 180)) + rng.uniform(-25, 25), rng.uniform(24, 36), .58, LIGHT, stem=False)
    s += N.svg(2)
    # díszek a koszorún
    s += pinecone(cx - rx * .42, cy + ry * .95, .42, -70, rng) + pinecone(cx + rx * .5, cy + ry * .9, .38, 64, rng)
    s += orange(cx - rx * .02, cy + ry * 1.0, 24, 12, rng)
    s += berries(cx + rx * .2, cy + ry * 1.05, 4, rng, 7) + berries(cx - rx * .7, cy + ry * .55, 3, rng, 7) + berries(cx + rx * .86, cy + ry * .2, 3, rng, 6.5)
    s += anise(cx - rx * .22, cy + ry * 1.12, 13, 18)
    return s


def corner_cluster(N, rng, ox, oy, sx, sy, n_back=16, n_front=11, reach=(190, 330)):
    """Sarokból kinyúló fenyőágak. sx, sy: irány (+1/-1)."""
    back, front = N.layer(), N.layer()
    for i in range(n_back):
        a = rng.uniform(8, 82)
        ang = math.degrees(math.atan2(sy * math.sin(math.radians(a)), sx * math.cos(math.radians(a))))
        sprig(back, rng, ox + sx * rng.uniform(-30, 50), oy + sy * rng.uniform(-30, 50), ang, rng.uniform(*reach), 1.0, DARK)
    for i in range(n_front):
        a = rng.uniform(10, 80)
        ang = math.degrees(math.atan2(sy * math.sin(math.radians(a)), sx * math.cos(math.radians(a))))
        sprig(front, rng, ox + sx * rng.uniform(-20, 70), oy + sy * rng.uniform(-20, 70), ang, rng.uniform(reach[0] * .6, reach[1] * .75), .95, LIGHT)
    return len(N.layers) - 2
