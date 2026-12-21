#!/usr/bin/env python3
"""Heti menü Facebook-kép (2160x2700) a src/weboldal/ajanlatok.json egy hetéből, magyarul és németül."""
import json, os, random, sys, asyncio, html as H

REPO = '/home/claude/umbrel_vadvirag'
FROM = sys.argv[1] if len(sys.argv) > 1 else '2026-12-21'
OUT = '/tmp/fbimg/out'
os.makedirs(OUT, exist_ok=True)

d = json.load(open(f'{REPO}/src/weboldal/ajanlatok.json', encoding='utf-8'))
week = next(w for w in d['weeks'] if w['from'] == FROM)
LOGO = f'file://{REPO}/src/weboldal/site/img/logo.png'
LATO = '/tmp/fbimg/fonts/lato/package/files/'

T = {
    'hu': dict(title='Heti menü', sub='Advent negyedik hete', date='2026. December 21–23.',
               daily='Minden nap választható:', days=['Hétfő', 'Kedd', 'Szerda', 'Csütörtök', 'Péntek'],
               prices='Menüáraink', two=('Kétfogásos', 'leves + főétel'), three=('Háromfogásos', 'leves + főétel + desszert'),
               free='Ingyenes kiszállítás', towns='Zalaszentgrótra, Zalaudvarnokra és Zalaszentlászlóra',
               cond='a 9:30 és 11:00 között leadott menürendeléseknél', file='vadvirag-heti-menu-dec-21-23',
               xt='Karácsony', xd='December 24–25.', xn='csak az előrendelt karácsonyi sültestálakat készítjük', xw='Boldog, békés karácsonyt kívánunk!'),
    'de': dict(title='Wochenmenü', sub='Vierte Adventswoche', date='21.–23. Dezember 2026',
               daily='Täglich wählbar:', days=['Montag', 'Dienstag', 'Mittwoch', 'Donnerstag', 'Freitag'],
               prices='Menüpreise', two=('Zwei Gänge', 'Suppe + Hauptgericht'), three=('Drei Gänge', 'mit Dessert'),
               free='Kostenlose Lieferung', towns='nach Zalaszentgrót, Zalaudvarnok und Zalaszentlászló',
               cond='bei Menübestellungen zwischen 9:30 und 11:00 Uhr', file='vadvirag-wochenmenue-21-23-dez',
               xt='Weihnachten', xd='24.–25. Dezember', xn='nur vorbestellte Weihnachtsbratenplatten', xw='Frohe und besinnliche Weihnachten!'),
}

GOLD = '<linearGradient id="gold" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#f1d58f"/><stop offset=".55" stop-color="#cfa253"/><stop offset="1" stop-color="#9c7130"/></linearGradient>'


def ball(x, y, r, kind, string_top=0):
    """Karácsonyfadísz zsinórral, kupakkal, fénnyel."""
    g = {'red': ('#f0485a', '#c3121f', '#6f0710'), 'gold': ('#f6dc9c', '#cfa251', '#8d6426'),
         'white': ('#ffffff', '#f3ece0', '#c9b99d')}[kind]
    gid = f'b{x}{y}'
    s = f'<radialGradient id="{gid}" cx=".38" cy=".33" r=".75"><stop offset="0" stop-color="{g[0]}"/><stop offset=".55" stop-color="{g[1]}"/><stop offset="1" stop-color="{g[2]}"/></radialGradient>'
    cap = y - r - 14
    s += f'<line x1="{x}" y1="{string_top}" x2="{x}" y2="{cap-12}" stroke="#b98b3e" stroke-width="3"/>'
    s += f'<circle cx="{x}" cy="{cap-7}" r="7" fill="none" stroke="#b98b3e" stroke-width="3"/>'
    s += f'<rect x="{x-r*.28}" y="{cap}" width="{r*.56}" height="18" rx="3" fill="url(#gold)"/>'
    s += f'<circle cx="{x}" cy="{y}" r="{r}" fill="url(#{gid})" filter="url(#sh)"/>'
    if kind in ('red', 'white'):
        band = '#e9c56f' if kind == 'red' else '#c9202c'
        s += f'<ellipse cx="{x}" cy="{y+r*.12}" rx="{r*.97}" ry="{r*.17}" fill="none" stroke="{band}" stroke-width="{max(3, r*.07):.1f}"/>'
        s += f'<ellipse cx="{x}" cy="{y+r*.12}" rx="{r*.97}" ry="{r*.17}" fill="none" stroke="#fff" stroke-opacity=".45" stroke-width="1.5" stroke-dasharray="2 9"/>'
    s += f'<ellipse cx="{x-r*.36}" cy="{y-r*.42}" rx="{r*.2}" ry="{r*.12}" transform="rotate(-35 {x-r*.36} {y-r*.42})" fill="#fff" opacity=".75"/>'
    return s


def star(x, y, r, string_top=0):
    import math
    pts = []
    for i in range(10):
        a = -math.pi / 2 + i * math.pi / 5
        rr = r if i % 2 == 0 else r * .45
        pts.append(f'{x+rr*math.cos(a):.1f},{y+rr*math.sin(a):.1f}')
    return (f'<line x1="{x}" y1="{string_top}" x2="{x}" y2="{y-r+2}" stroke="#b98b3e" stroke-width="3"/>'
            f'<polygon points="{" ".join(pts)}" fill="url(#gold)" stroke="#a87b33" stroke-width="2" stroke-linejoin="round" filter="url(#sh)"/>')


def candle(x, top, bottom, lit):
    s = f'<rect x="{x-12}" y="{top}" width="24" height="{bottom-top}" rx="3" fill="url(#cdl)"/>'
    s += f'<ellipse cx="{x}" cy="{top+1}" rx="12" ry="4" fill="#e0303d"/>'
    s += f'<line x1="{x}" y1="{top}" x2="{x}" y2="{top-9}" stroke="#3a2a1e" stroke-width="2.5"/>'
    if lit:
        s += f'<circle cx="{x}" cy="{top-26}" r="30" fill="url(#glow)"/>'
        s += f'<path d="M{x} {top-42} C{x+10} {top-27} {x+9} {top-14} {x} {top-8} C{x-9} {top-14} {x-10} {top-27} {x} {top-42}Z" fill="url(#flame)"/>'
    return s


def wreath(cx, cy, lit):
    random.seed(7)
    s = ''
    xs = [cx - 92, cx - 44, cx + 43, cx + 91]
    tops = [cy - 62, cy - 77, cy - 77, cy - 62]
    # hátsó gyertyák a koszorú mögött
    for i in (1, 2):
        s += candle(xs[i], tops[i], cy + 2, i < lit)
    s += f'<ellipse cx="{cx}" cy="{cy}" rx="146" ry="30" fill="none" stroke="#1d4a32" stroke-width="26"/>'
    import math
    for k in range(70):
        a = k / 70 * 2 * math.pi
        px, py = cx + 146 * math.cos(a), cy + 30 * math.sin(a)
        col = random.choice(['#2f6b45', '#3d7d52', '#24583a', '#4a8a5c'])
        s += f'<ellipse cx="{px:.1f}" cy="{py:.1f}" rx="15" ry="6" transform="rotate({random.randint(-50,50)} {px:.1f} {py:.1f})" fill="{col}"/>'
    for i in (0, 3):
        s += candle(xs[i], tops[i], cy + 18, i < lit)
    for k in range(11):
        a = (k + .5) / 11 * 2 * math.pi
        px, py = cx + 140 * math.cos(a), cy + 28 * math.sin(a)
        if math.sin(a) > -.2:
            s += f'<circle cx="{px:.1f}" cy="{py:.1f}" r="6.5" fill="#c3121f"/>'
    return s


def gift(x, y, w, h, body, ribbon, bow):
    lid = 22
    s = f'<g filter="url(#sh2)"><rect x="{x}" y="{y+lid-4}" width="{w}" height="{h-lid+4}" rx="5" fill="{body}"/>'
    s += f'<rect x="{x-6}" y="{y}" width="{w+12}" height="{lid}" rx="4" fill="{body}"/><rect x="{x-6}" y="{y+lid-5}" width="{w+12}" height="5" fill="#000" opacity=".12"/>'
    rw = w * .16
    s += f'<rect x="{x+w/2-rw/2}" y="{y}" width="{rw}" height="{h}" fill="{ribbon}"/>'
    bx, by = x + w / 2, y
    s += f'<path d="M{bx} {by} C{bx-w*.32} {by-w*.38} {bx-w*.42} {by-w*.02} {bx} {by}Z M{bx} {by} C{bx+w*.32} {by-w*.38} {bx+w*.42} {by-w*.02} {bx} {by}Z" fill="{bow}"/>'
    s += f'<circle cx="{bx}" cy="{by-3}" r="{w*.07}" fill="{bow}"/></g>'
    return s


def snow():
    random.seed(3)
    s = ''
    for _ in range(70):
        x, y = random.randint(40, 2120), random.randint(40, 2660)
        r = random.choice([6, 7, 8, 10, 12, 14])
        col = random.choice(['#e6d6bd', '#e6d6bd', '#d4dde3'])
        s += f'<circle cx="{x}" cy="{y}" r="{r}" fill="{col}" opacity="{random.choice([.5,.7,.9])}"/>'
    return s


import natural as NT


def build_deco():
    rng = random.Random(2026)
    N = NT.Needles()
    o = [f'<svg class="deco" viewBox="0 0 2160 2700" xmlns="http://www.w3.org/2000/svg"><defs>{NT.DEFS}</defs>',
         '<rect width="2160" height="2700" filter="url(#mottle)"/>',
         '<rect width="2160" height="2700" filter="url(#grain)"/>',
         '<rect x="46" y="46" width="2068" height="2608" rx="34" fill="none" stroke="#c9ab74" stroke-width="3" stroke-dasharray="16 11" stroke-linecap="round" opacity=".75"/>']
    # hópelyhek, szabálytalanul
    fr = random.Random(5)
    placed = 0
    while placed < 22:
        x, y = fr.uniform(80, 2080), fr.uniform(420, 2650)
        if (560 < x < 1600 and y < 660) or (60 < x < 2100 and 650 < y < 2350) or (400 < x < 1760 and y > 2340):
            continue
        o.append(NT.flake(x, y, fr.uniform(14, 30), fr.uniform(0, 60), fr.uniform(.35, .7)))
        placed += 1
    # fényfüzér két ívben, a logó két oldalán
    o.append(NT.lights(NT.sag(380, 26, 900, 34, 74), rng))
    o.append(NT.lights(NT.sag(1262, 34, 1790, 24, 66), rng))
    # felső sarkok: fenyőágak
    lt = NT.corner_cluster(N, rng, 0, 0, 1, 1)
    o.append(N.svg(lt))
    # lógó díszek bal oldalt (a fenyő mögül)
    o.append(NT.twine(296, 96, 304, 296, 8) + NT.gingerbread_heart(304, 336, 108, 4, rng))
    o.append(NT.twine(478, 40, 482, 118, -4) + NT.bauble(482, 160, 42, 'gRedB', rng))
    o.append(NT.twine(150, 230, 158, 390, 6) + NT.wood_star(158, 420, 50, -8, rng, 'ws1'))
    o.append(N.svg(lt + 1))
    o.append(NT.pinecone(212, 150, .95, -38, rng) + NT.orange(96, 262, 50, 20, rng) + NT.berries(262, 78, 6, rng, 12)
             + NT.holly(300, 128, 1.3, 20) + NT.holly(250, 40, 1.1, 140) + NT.anise(352, 196, 24, 10))
    rt = NT.corner_cluster(N, rng, 2160, 0, -1, 1)
    o.append(N.svg(rt))
    o.append(NT.twine(1872, 92, 1880, 290, -7) + NT.gingerbread_star(1880, 338, 58, -6, rng))
    o.append(NT.twine(1690, 36, 1694, 122, 5) + NT.bauble(1694, 166, 40, 'gGreenB', rng))
    o.append(NT.twine(2010, 220, 2016, 356, -5) + NT.orange(2016, 392, 44, 0, rng, hole=True))
    o.append(N.svg(rt + 1))
    o.append(NT.pinecone(1958, 142, .9, 42, rng) + NT.cinnamon_bundle(2050, 236, 62, rng, 140) + NT.berries(1790, 70, 5, rng, 12)
             + NT.holly(1840, 120, 1.2, 160) + NT.anise(1796, 196, 22, -12))
    # alsó sarkok
    lb = NT.corner_cluster(N, rng, 0, 2700, 1, -1, 13, 9, (150, 270))
    o.append(N.svg(lb) + N.svg(lb + 1))
    o.append(NT.cinnamon_bundle(196, 2588, -24, rng, 150) + NT.orange(318, 2630, 50, 30, rng) + NT.pinecone(88, 2470, .9, 24, rng)
             + NT.anise(232, 2500, 24, 20) + NT.berries(140, 2620, 5, rng, 12) + NT.holly(118, 2548, 1.1, -30))
    rb = NT.corner_cluster(N, rng, 2160, 2700, -1, -1, 13, 9, (150, 270))
    o.append(N.svg(rb) + N.svg(rb + 1))
    o.append(NT.orange(1862, 2606, 56, -12, rng) + NT.pinecone(2062, 2474, .95, -26, rng) + NT.anise(1952, 2500, 24, 5)
             + NT.berries(2000, 2610, 5, rng, 12) + NT.holly(1790, 2534, 1.2, 200))
    # adventi koszorú és a két vonal mellette
    o.append('<line x1="470" y1="462" x2="880" y2="462" stroke="#cfae6e" stroke-width="3" stroke-linecap="round"/>'
             '<line x1="1280" y1="462" x2="1690" y2="462" stroke="#cfae6e" stroke-width="3" stroke-linecap="round"/>')
    o.append(NT.wreath(1080, 458, 150, 30, random.Random(44), (40, 48, 56, 64)))
    o.append('</svg>')
    return ''.join(o)


def _twine_svg():
    # zsineg a kraft címke lyukából felfelé
    return ('<path d="M213 77 C206 50 196 24 186 -4 M213 77 C226 48 242 22 252 -4" stroke="#7d6340" stroke-width="8" fill="none" stroke-linecap="round" opacity=".55"/>'
            '<path d="M213 77 C206 50 196 24 186 -4" stroke="#f1e2c4" stroke-width="5.5" fill="none" stroke-linecap="round"/>'
            '<path d="M213 77 C226 48 242 22 252 -4" stroke="#e8d6b2" stroke-width="5.5" fill="none" stroke-linecap="round"/>'
            '<path d="M213 77 C206 50 196 24 186 -4 M213 77 C226 48 242 22 252 -4" stroke="#9b7f55" stroke-width="1.4" fill="none" stroke-dasharray="3 5"/>')


def _sprig_svg():
    rng = random.Random(9)
    N = NT.Needles(); L = N.layer()
    D = N.layer()
    NT.sprig(D, rng, 262, 14, 150, 220, .82, NT.DARK)
    NT.sprig(D, rng, 266, 26, 122, 170, .78, NT.DARK)
    NT.sprig(L, rng, 250, 20, 162, 205, .8, NT.LIGHT)
    NT.sprig(L, rng, 258, 36, 136, 150, .75, NT.LIGHT)
    return f'<defs>{NT.DEFS}</defs>' + N.svg(1) + N.svg(0) + NT.berries(168, 84, 5, rng, 11) + NT.holly(130, 56, 1.1, 170) + NT.pinecone(214, 112, .5, 60, rng)


def _still_svg():
    rng = random.Random(31)
    N = NT.Needles(); a, b = N.layer(), N.layer()
    for k in range(8):
        NT.sprig(a, rng, 545, rng.uniform(20, 360), rng.uniform(165, 215), rng.uniform(260, 370), .95, NT.DARK)
    for k in range(6):
        NT.sprig(b, rng, 545, rng.uniform(60, 330), rng.uniform(170, 205), rng.uniform(200, 290), .9, NT.LIGHT)
    return (f'<defs>{NT.DEFS}</defs>' + N.svg(0) + N.svg(1) + NT.cinnamon_bundle(318, 250, -14, rng, 170)
            + NT.orange(420, 128, 64, 18, rng) + NT.orange(282, 116, 44, -30, rng) + NT.anise(226, 226, 30, 12)
            + NT.berries(352, 196, 6, rng, 13) + NT.holly(476, 292, 1.4, 200) + NT.pinecone(486, 238, .8, 70, rng)
            + NT.holly(210, 150, 1.2, 160))


def _xsprig_svg():
    rng = random.Random(17)
    N = NT.Needles(); D, L = N.layer(), N.layer()
    NT.sprig(D, rng, 345, 6, 160, 230, .85, NT.DARK)
    NT.sprig(D, rng, 345, 30, 140, 180, .8, NT.DARK)
    NT.sprig(L, rng, 340, 16, 152, 190, .8, NT.LIGHT)
    return (f'<defs>{NT.DEFS}</defs>' + N.svg(0) + N.svg(1) + NT.orange(232, 62, 44, 14, rng)
            + NT.cinnamon_bundle(150, 104, -18, rng, 120) + NT.berries(300, 108, 4, rng, 11) + NT.anise(78, 70, 22, 8))


TWINE_SVG, SPRIG_SVG, STILL_SVG, XSPRIG_SVG = _twine_svg(), _sprig_svg(), _still_svg(), _xsprig_svg()


def page(lang):
    t = T[lang]
    days = week['days']
    daily = days[0]['soups'][0][lang]
    deco = build_deco()

    def li(letter, text, dim=False):
        return f'<li class="{ "c" if dim else ""}"><i>{letter}</i><span>{H.escape(text)}</span></li>'

    SHORT = {'Holzofen-Fladenbrot mit Gyros-gewürzten Hähnchenbruststreifen, Knoblauch-Sauerrahm und frischem gemischtem Salat':
             'Holzofen-Fladenbrot mit Gyros-Hähnchenstreifen, Knoblauch-Sauerrahm, frischem Salat',
             'Goldene Nockerl (Aranygaluska) mit Vanillesauce': 'Goldene Nockerl mit Vanillesauce',
             'Estragon-Innereiensuppe (Hühnermagen, Hühnerleber)': 'Estragon-Innereiensuppe',
             'Lebbencs-Suppe (Kartoffelsuppe mit Teigflecken)': 'Lebbencs-Kartoffelsuppe',
             'Schweineschnitzel in Vadas-Soße (Rahm-Gemüsesoße) mit hausgemachten Knödeln':
             'Schweineschnitzel in Vadas-Soße mit hausgemachten Knödeln',
             'Mohn-Brotauflauf (Mákos guba) mit Vanillesauce': 'Mohn-Brotauflauf mit Vanillesauce'}
    def tx(o):
        return SHORT.get(o[lang], o[lang]) if lang == 'de' else o[lang]
    cards = ''
    for i, dd in enumerate(days):
        n = int(dd['date'][-2:])
        cards += f"""<div class="card day"><div class="tape"></div><div class="in"><div class="dh"><b>{n}</b><em>{t['days'][i]}</em></div>
<div class="body"><div class="soup">{H.escape(tx(dd['soups'][1]))}</div><ul>{li('A', tx(dd['mains'][0]))}{li('B', tx(dd['mains'][1]))}{li('C', tx(dd['dessert']), True)}</ul></div></div></div>"""
    two, three = week['two'], week['three']
    cards += f"""<div class="card price"><svg class="kraft" viewBox="0 0 980 600" preserveAspectRatio="none"><defs><filter id="kf"><feTurbulence type="fractalNoise" baseFrequency=".55 .08" numOctaves="3" seed="7"/><feColorMatrix type="matrix" values="0 0 0 0 .35  0 0 0 0 .22  0 0 0 0 .1  0 0 0 .22 0"/></filter></defs><rect width="980" height="600" filter="url(#kf)"/></svg>
<div class="hole"></div><svg class="tw" viewBox="0 0 300 200">{TWINE_SVG}</svg><svg class="sprig" viewBox="0 0 340 260">{SPRIG_SVG}</svg>
<div class="in"><h3>{t['prices']}</h3><div class="prs">
<div class="pr"><div><b>{two//1000} {two%1000:03d}</b><s>Ft</s></div><strong>{t['two'][0]}</strong><span>{t['two'][1]}</span></div>
<div class="pr"><div><b>{three//1000} {three%1000:03d}</b><s>Ft</s></div><strong>{t['three'][0]}</strong><span>{t['three'][1]}</span></div></div></div></div>"""
    cards += f"""<div class="card xmas"><svg class="xs" viewBox="0 0 340 200">{XSPRIG_SVG}</svg><div class="in"><h3>{t['xt']}</h3><div class="xd">{t['xd']}</div>
<p>{t['xn']}</p><em>{t['xw']}</em></div></div>"""

    phone = '<svg viewBox="0 0 24 24" fill="none" stroke="#c3121f" stroke-width="1.9" stroke-linejoin="round"><path d="M5 3.5h3.2l1.6 4.2-2.2 1.5a11 11 0 0 0 5.2 5.2l1.5-2.2 4.2 1.6V17a2.5 2.5 0 0 1-2.7 2.5A15.5 15.5 0 0 1 2.5 6.2 2.5 2.5 0 0 1 5 3.5z"/></svg>'
    globe = '<svg viewBox="0 0 24 24" fill="none" stroke="#c3121f" stroke-width="1.9"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.6 2.6 3.8 5.6 3.8 9s-1.2 6.4-3.8 9c-2.6-2.6-3.8-5.6-3.8-9S9.4 5.6 12 3z"/></svg>'

    import base64
    def ff(w, st, sub, rng):
        b = base64.b64encode(open(f'{LATO}lato-{sub}-{w}-{st}.woff2', 'rb').read()).decode()
        return f"@font-face{{font-family:Lato;font-weight:{w};font-style:{st};src:url(data:font/woff2;base64,{b});unicode-range:{rng}}}\n"
    faces = ''.join(ff(w, st, sub, rng) for w, st in ((400, 'normal'), (400, 'italic'), (700, 'normal'))
                    for sub, rng in (('latin', 'U+0000-00FF,U+2000-206F,U+20AC'), ('latin-ext', 'U+0100-024F,U+1E00-1EFF')))
    css = faces + """
*{box-sizing:border-box;margin:0;padding:0}
html,body{width:2160px;height:2700px;overflow:hidden}
body{--k:1;position:relative;background:radial-gradient(ellipse at 50% 30%,#fdf9f1 0%,#f8f0e2 60%,#f3e8d5 100%);font-family:Lato,sans-serif;color:#2c241d}
.deco{position:absolute;inset:0;width:2160px;height:2700px}
.top{position:absolute;left:0;right:0;top:42px;text-align:center}
.logo{height:76px}
h1{font:400 152px/1 'TeX Gyre Chorus',serif;color:#b3121f;letter-spacing:-1px}
.sub{font:400 38px/1 Lato;letter-spacing:.42em;text-transform:uppercase;color:#1f4a35;margin-top:-6px;padding-left:.42em}
.date{position:absolute;left:0;right:0;top:518px;text-align:center;font:400 62px/1 Lato;letter-spacing:.14em;text-transform:uppercase;color:#a8141d;padding-left:.14em}
.daily{position:absolute;left:0;right:0;top:594px;text-align:center;font:italic 400 48px/1.1 Lato;color:#71685c}
.daily b{font-style:normal;font-weight:700;color:#1e4b35}
.grid{position:absolute;left:66px;top:670px;width:2028px;height:1668px;display:grid;grid-template-columns:1fr 1fr;grid-template-rows:auto auto auto auto;gap:26px 26px;align-content:stretch}
.card{position:relative;border-radius:14px;background:linear-gradient(176deg,#fffdf9,#fbf4e6);border:1.5px solid #e3d2ae;box-shadow:0 12px 26px #6b4a1f24,0 2px 5px #6b4a1f1c;overflow:hidden}
.day{grid-column:1 / span 2}
.day:nth-child(1){transform:rotate(-.18deg)}.day:nth-child(2){transform:rotate(.15deg)}.day:nth-child(3){transform:rotate(-.1deg)}
.tape{position:absolute;top:-6px;left:74px;width:200px;height:48px;z-index:3;background:repeating-linear-gradient(-45deg,#c3202d5e 0 12px,#fff6e866 12px 24px),#efdcb8b3;
clip-path:polygon(0 10%,3% 0,6% 12%,9% 2%,12% 10%,15% 0,85% 0,88% 10%,91% 1%,94% 11%,97% 0,100% 9%,100% 92%,97% 100%,94% 89%,91% 99%,88% 90%,85% 100%,15% 100%,12% 90%,9% 99%,6% 88%,3% 100%,0 91%);transform:rotate(-2deg)}
.day:nth-child(2) .tape{transform:rotate(2.4deg);left:90px}.day:nth-child(3) .tape{transform:rotate(-1deg);left:66px}
.day .in{display:flex;align-items:center;gap:0;padding:calc(24px * var(--k)) 40px calc(22px * var(--k)) 20px;height:100%}
.dh{flex:none;width:330px;text-align:center;padding-right:18px;border-right:2.5px dashed #dcc596;align-self:stretch;display:flex;flex-direction:column;justify-content:center}
.dh b{display:block;font:700 calc(118px * var(--k))/1 'TeX Gyre Pagella',serif;color:#b3121f;text-shadow:4px 4px 0 #f1d79e;letter-spacing:-4px}
.dh em{display:block;font:400 min(calc(84px * var(--k)), 80px)/1.05 'TeX Gyre Chorus',serif;color:#9e101c;margin-top:2px}
.body{padding-left:40px;flex:1}
.soup{font:italic 700 calc(58px * var(--k))/1.12 'TeX Gyre Pagella',serif;color:#1e4b35;margin-bottom:calc(6px * var(--k))}
ul{list-style:none}
li{display:flex;gap:16px;font:400 calc(52px * var(--k))/1.18 Lato;margin-top:calc(8px * var(--k))}
li i{flex:none;width:calc(44px * var(--k));height:calc(44px * var(--k));margin-top:calc(8px * var(--k));border-radius:50%;background:#2c221b;color:#fff;font:700 calc(25px * var(--k))/calc(44px * var(--k)) Lato;text-align:center;font-style:normal}
li.c{color:#6f665b}li.c i{background:#dcb46a;color:#3a2a14}
.price{background:linear-gradient(162deg,#dcbc8a,#c9a067 55%,#b58a52);border-color:#a8834f;transform:rotate(-.4deg)}
.kraft{position:absolute;inset:0;width:100%;height:100%;mix-blend-mode:multiply;opacity:.9}
.hole{position:absolute;right:64px;top:54px;width:32px;height:32px;border-radius:50%;background:#f6eee0;box-shadow:inset 0 3px 6px #0005,0 0 0 8px #ead3a6,0 0 0 10px #9f7a45}
.price .tw{position:absolute;right:-6px;top:-6px;width:300px;height:200px;overflow:visible}
.price .sprig{position:absolute;right:104px;top:-14px;width:230px;height:176px}
.price .in{position:relative;padding:calc(26px * var(--k)) 40px calc(26px * var(--k)) 46px}
.price h3{font:400 calc(80px * var(--k))/1 'TeX Gyre Chorus',serif;color:#9e101c;padding-bottom:calc(12px * var(--k));border-bottom:2.5px dashed #8a653599;width:62%}
.prs{display:flex;gap:30px;margin-top:calc(16px * var(--k))}
.pr{flex:1}
.pr+.pr{border-left:2.5px dashed #8a653599;padding-left:30px}
.pr b{font:700 calc(92px * var(--k))/1 'TeX Gyre Pagella',serif;color:#3a2414;letter-spacing:-3px;white-space:nowrap}
.pr s{text-decoration:none;font:400 calc(52px * var(--k))/1 'TeX Gyre Pagella',serif;color:#3a2414;margin-left:10px}
.pr strong{display:block;font:700 calc(42px * var(--k))/1.15 Lato;color:#2a1a0e;margin-top:calc(8px * var(--k))}
.pr span{display:block;font:400 calc(36px * var(--k))/1.2 Lato;color:#5e4024}
.xmas{background:radial-gradient(ellipse at 20% 30%,#2c6447,#1b4430 60%,#13331f);border-color:#0f2a1a}
.xs{position:absolute;right:-8px;top:-10px;width:330px;height:194px;z-index:2}
.xmas .in{position:relative;padding:calc(22px * var(--k)) 40px calc(24px * var(--k)) 46px;color:#f3ead8}
.xmas h3{font:400 calc(100px * var(--k))/1 'TeX Gyre Chorus',serif;color:#f1cf86}
.xd{font:700 calc(40px * var(--k))/1 Lato;letter-spacing:.06em;color:#f6ead2;margin-top:calc(6px * var(--k))}
.xmas p{font:400 calc(40px * var(--k))/1.2 Lato;margin-top:calc(12px * var(--k))}
.xmas em{display:block;margin-top:calc(10px * var(--k));font:italic 700 calc(44px * var(--k))/1.15 'TeX Gyre Pagella',serif;color:#f1cf86}
.foot{position:absolute;left:0;right:0;top:2356px;text-align:center}
.foot h2{font:400 86px/1 'TeX Gyre Chorus',serif;color:#b3121f}
.foot .tw{font:700 46px/1.25 Lato;color:#1e4b35;margin-top:6px}
.foot .cd{font:400 42px/1.25 Lato;color:#5f574c}
.ct{position:absolute;left:0;right:0;top:2560px;display:flex;justify-content:center;align-items:center;gap:24px;font:700 64px/1 Lato;color:#3a2a1e}
.ct svg{width:58px;height:58px}.ct .sep{width:3px;height:58px;background:#dcc08a;margin:0 22px}
"""
    return f"""<!DOCTYPE html><html lang="{lang}"><head><meta charset="utf-8"><style>{css}</style></head><body>{deco}
<div class="top"><img class="logo" src="{LOGO}" alt=""><h1>{t['title']}</h1><div class="sub">{t['sub']}</div></div>
<div class="date">{t['date']}</div>
<div class="daily">{t['daily']} <b>{H.escape(daily)}</b></div>
<div class="grid">{cards}</div>
<div class="foot"><h2>{t['free']}</h2><div class="tw">{t['towns']}</div><div class="cd">{t['cond']}</div></div>
<div class="ct">{phone}<span>06 20 339 5099</span><span class="sep"></span>{globe}<span>vadviragetterem.com</span></div>
</body></html>"""


async def render():
    from playwright.async_api import async_playwright
    async with async_playwright() as p:
        br = await p.chromium.launch()
        for lang in T:
            f = f'{OUT}/{T[lang]["file"]}.html'
            open(f, 'w', encoding='utf-8').write(page(lang))
            pg = await br.new_page(viewport={'width': 2160, 'height': 2700})
            await pg.goto('file://' + f)
            await pg.evaluate('document.fonts.ready')
            # ha egy kártya szövege nem fér el, az egész rács betűmérete kisebb lesz (egyformán)
            # a legnagyobb méret, amivel minden kifér (a rács nem lóg túl, és egy kártya sem)
            size = await pg.evaluate('''() => { const g = document.querySelector('.grid'); let k = 1.3;
              const fits = () => { g.style.alignContent = 'start'; const ok = g.scrollHeight <= g.clientHeight + 8 && [...document.querySelectorAll('.card')].every(c => c.scrollHeight <= c.clientHeight + 1); g.style.alignContent = ''; return ok };
              const set = v => document.body.style.setProperty('--k', v);
              set(k); while (!fits() && k > .6) { k = +(k - .01).toFixed(2); set(k) } return k }''')
            await pg.wait_for_timeout(300)
            png = f'{OUT}/{T[lang]["file"]}.png'
            await pg.screenshot(path=png)
            print(lang, 'k', size, 'li px', round(52 * size), 'rows', await pg.evaluate("[...document.querySelectorAll('.card')].map(c=>Math.round(c.getBoundingClientRect().height))"))
            await pg.close()
        await br.close()

asyncio.run(render())
from PIL import Image
for lang in T:
    b = f'{OUT}/{T[lang]["file"]}'
    Image.open(b + '.png').convert('RGB').save(b + '.jpg', quality=92, optimize=True, progressive=True)
print('kész')
