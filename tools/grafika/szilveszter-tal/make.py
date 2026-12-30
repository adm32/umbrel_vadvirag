"""Szilveszteri hidegtálak: Facebook-plakát 2160×2700 (4:5). A tányér egy óra: a kaszinótojások a számok,
a kés és a villa a mutatók, öt perccel éjfél előtt. Futtatás: python3 make.py → kesz/*.jpg
A szövegek és árak a src/weboldal/ajanlatok.json "holiday" részéből jönnek, így mindig egyeznek a weboldallal."""
import asyncio, base64, json, math, pathlib, random, re, sys
from playwright.async_api import async_playwright
H = pathlib.Path(__file__).resolve().parent; R = H.parents[2]
sys.path.insert(0, str(H.parent / 'disco-plakat')); from deco import streamer, confetti, sparkle
b64 = lambda p: base64.b64encode(pathlib.Path(p).read_bytes()).decode()
hol = json.loads((R / 'src/weboldal/ajanlatok.json').read_text(encoding='utf-8'))['holiday']
huf = lambda n: f'{n:,}'.replace(',', '\u00a0')

def egg(cx, cy, rot, s, seed):
    """Fél kaszinótojás: fehérje, csavart sárgájakrém, petrezselyem, pirospaprika."""
    r = random.Random(seed); g = [f'<g transform="translate({cx:.1f},{cy:.1f}) rotate({rot:.1f}) scale({s})">',
        '<ellipse cx="2" cy="7" rx="25" ry="33" fill="#2b2a35" opacity=".34" filter="url(#b5)"/>',
        '<path d="M0-34C14-34 25-12 25 5 25 22 14 32 0 32S-25 22-25 5C-25-12-14-34 0-34Z" fill="url(#white)"/>',
        '<path d="M0-34C14-34 25-12 25 5 25 22 14 32 0 32S-25 22-25 5C-25-12-14-34 0-34Z" fill="none" stroke="#d8cdb9" stroke-width="1"/>',
        '<path d="M-17-8C-14-20-7-28 0-29" fill="none" stroke="#fff" stroke-width="3" stroke-linecap="round" opacity=".9"/>',
        '<ellipse cx="0" cy="7" rx="18.5" ry="19" fill="#a8641a" opacity=".28" filter="url(#b2)"/>']
    for k, (R1, n, rot) in enumerate(((19, 9, 0), (13.6, 8, 17), (8.2, 7, 40), (3.6, 5, 10))):  # habzsákból nyomott rózsa, lentről felfelé
        d, m = '', n * 12
        for i in range(m + 1):
            a = 2 * math.pi * i / m; q = R1 * (.86 + .14 * abs(math.cos(a * n / 2)) ** .7); a += math.radians(rot)
            d += f"{'L' if i else 'M'}{math.cos(a)*q:.2f} {5.5 - k*1.1 + math.sin(a)*q:.2f}"
        g.append(f'<path d="{d}Z" transform="translate(0,1.6)" fill="#b8701a" opacity=".42" filter="url(#b1)"/><path d="{d}Z" fill="url(#yolk)" stroke="#dd9a2c" stroke-width=".6" stroke-opacity=".7"/>')
        for i in range(n):
            a = math.radians(rot) + 2 * math.pi * (i + .5) / n; y0 = 5.5 - k * 1.1
            g.append(f'<path d="M{math.cos(a)*R1*.84:.2f} {y0+math.sin(a)*R1*.84:.2f}Q{math.cos(a+.35)*R1*.6:.2f} {y0+math.sin(a+.35)*R1*.6:.2f} {math.cos(a+.6)*R1*.42:.2f} {y0+math.sin(a+.6)*R1*.42:.2f}" stroke="#cf861e" stroke-width="1" stroke-linecap="round" fill="none" opacity=".6"/>')
    for _ in range(12):
        a, q = r.uniform(0, 6.28), r.uniform(4, 17); g.append(f'<circle cx="{math.cos(a)*q:.1f}" cy="{5+math.sin(a)*q:.1f}" r="{r.uniform(.5,1.05):.1f}" fill="#b9260f"/>')
    k = r.uniform(-35, 35); g.append(f'<g transform="translate(1,4) rotate({k:.0f})"><path d="M0 7C-1 2 0-4 0-9M0-2C-3-4-5-5-7-5M0-3C3-5 5-6 7-6" stroke="#2f6b22" stroke-width="1.3" stroke-linecap="round" fill="none"/>')
    for x, y, q in ((0, -13, 3.4), (-3, -10.5, 2.7), (3.2, -10.8, 2.7), (0, -9, 2.4), (-8.4, -6.6, 2.8), (-6.2, -8.2, 2.2), (-8, -3.8, 2.1), (8.4, -7.6, 2.8), (6, -8.8, 2.2), (8, -4.6, 2.1)):
        g.append(f'<circle cx="{x}" cy="{y}" r="{q}" fill="url(#leaf)" stroke="#2c641f" stroke-width=".45"/>')
    g.append('</g></g>')
    return ''.join(g)

FORK = 'M-5 30C-7 8-4-40-4-78-4-92-18-98-18-118L-19-168C-19-172-14-172-14-168L-12.5-128C-12.5-124-8.6-124-8.6-128L-8-169C-8-173-3-173-3-169L-2.4-128C-2.4-124 2.4-124 2.4-128L3-169C3-173 8-173 8-169L8.6-128C8.6-124 12.5-124 12.5-128L14-168C14-172 19-172 19-168L18-118C18-98 4-92 4-78 4-40 7 8 5 30 4 38-4 38-5 30Z'
KNIFE = 'M-6 34C-8 10-6-36-6-62L-7-70C-9-120-6-176 6-204 13-206 13-170 11-120L8-70 6-62C6-36 8 10 6 34 4 42-4 42-6 34Z'

def burst(cx, cy, R1, seed, op=1):
    rnd = random.Random(seed); g = []
    for i in range(44):
        a = 2 * math.pi * i / 44 + rnd.uniform(-.06, .06); q = R1 * rnd.uniform(.62, 1); c = rnd.choice(['#ffe3a0', '#ffd06a', '#fff4d6', '#ffbd62'])
        x, y = math.cos(a), math.sin(a)
        for f0, f1, o, w in ((.1, .45, .28, 1.3), (.42, .78, .55, 1.8), (.75, 1, .95, 2.4)):
            g.append(f'<path d="M{cx+x*q*f0:.1f} {cy+y*q*f0:.1f}L{cx+x*q*f1:.1f} {cy+y*q*f1:.1f}" stroke="{c}" stroke-width="{w}" stroke-linecap="round" opacity="{o}"/>')
        g.append(f'<circle cx="{cx+x*q:.1f}" cy="{cy+y*q:.1f}" r="{rnd.uniform(1.8,3.4):.1f}" fill="#fff6dc"/>')
    return f'<g filter="url(#fwGlow)" opacity="{op}">{"".join(g)}</g>'

def clock(cx, cy, R0, web=False):
    e = []
    for i in range(12):
        a = math.radians(i * 30 - 90); e.append(egg(cx + math.cos(a) * R0 * .762, cy + math.sin(a) * R0 * .762, i * 30, R0 / 268 * 1.36, i + 3))
    hand = lambda d, ang, s: f'<g transform="translate({cx},{cy}) rotate({ang}) scale({s})"><path d="{d}" transform="translate(5,9)" fill="#20222f" opacity=".32" filter="url(#b5)"/><path d="{d}" fill="url(#gold)" stroke="#8a5f1c" stroke-width="1"/><path d="{d}" fill="url(#shine)"/></g>'
    k = R0 / 268
    sh = '' if web else f'<circle cx="{cx+4}" cy="{cy+20}" r="{R0}" fill="#02050f" opacity=".6" filter="url(#b22)"/>'
    hands = '' if web else f'{hand(FORK, -2.5, .76*k)}{hand(KNIFE, -30, .74*k)}<circle cx="{cx}" cy="{cy}" r="{11*k}" fill="url(#gold)" stroke="#8a5f1c"/><circle cx="{cx-2}" cy="{cy-3}" r="{4*k}" fill="#fff3cf"/>'
    return f'''{sh}
<circle cx="{cx}" cy="{cy}" r="{R0}" fill="url(#rim)"/><circle cx="{cx}" cy="{cy}" r="{R0-5}" fill="none" stroke="url(#gold)" stroke-width="6"/><circle cx="{cx}" cy="{cy}" r="{R0-15}" fill="none" stroke="url(#gold)" stroke-width="1.6"/>
<circle cx="{cx}" cy="{cy}" r="{R0*.555}" fill="#8d8a92" opacity=".5" filter="url(#b5)"/><circle cx="{cx}" cy="{cy+2}" r="{R0*.545}" fill="url(#well)"/><circle cx="{cx}" cy="{cy}" r="{R0*.545}" fill="none" stroke="#c99b45" stroke-width="1.6" opacity=".8"/>
{''.join(e)}
<image href="data:image/webp;base64,{b64(R/'src/weboldal/site/img/logo.webp')}" x="{cx-96*k}" y="{cy+26*k}" width="{192*k}" height="{65*k}"/>
{hands}'''

DEFS = '''<defs>
<linearGradient id="gold" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fbe7ae"/><stop offset=".3" stop-color="#d9a94b"/><stop offset=".5" stop-color="#fff0c0"/><stop offset=".72" stop-color="#c48f34"/><stop offset="1" stop-color="#f3d083"/></linearGradient>
<linearGradient id="goldS" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#ffe9b0"/><stop offset="1" stop-color="#c68f33"/></linearGradient>
<linearGradient id="shine" x1="0" x2="1"><stop offset="0" stop-color="#fff" stop-opacity=".55"/><stop offset=".4" stop-color="#fff" stop-opacity="0"/><stop offset="1" stop-color="#5a3705" stop-opacity=".25"/></linearGradient>
<radialGradient id="rim" cx=".38" cy=".28" r=".85"><stop offset="0" stop-color="#fff"/><stop offset=".6" stop-color="#f7f1e6"/><stop offset="1" stop-color="#d8cebf"/></radialGradient>
<radialGradient id="well" cx=".42" cy=".34" r=".8"><stop offset="0" stop-color="#fff"/><stop offset=".75" stop-color="#fbf6ec"/><stop offset="1" stop-color="#ece2d1"/></radialGradient>
<radialGradient id="white" cx=".4" cy=".3" r=".8"><stop offset="0" stop-color="#fff"/><stop offset=".7" stop-color="#fbf7ef"/><stop offset="1" stop-color="#e3d8c5"/></radialGradient>
<radialGradient id="yolk" cx=".4" cy=".25" r=".9"><stop offset="0" stop-color="#ffe794"/><stop offset=".55" stop-color="#fbc741"/><stop offset="1" stop-color="#e59a22"/></radialGradient>
<linearGradient id="leaf" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#79b84a"/><stop offset="1" stop-color="#357a26"/></linearGradient>
<filter id="b1"><feGaussianBlur stdDeviation="1.1"/></filter><filter id="b2"><feGaussianBlur stdDeviation="2"/></filter><filter id="b5" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="4.5"/></filter><filter id="b22" x="-30%" y="-30%" width="160%" height="160%"><feGaussianBlur stdDeviation="22"/></filter>
<filter id="fwGlow" x="-40%" y="-40%" width="180%" height="180%"><feGaussianBlur stdDeviation="3.2" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
<filter id="soft" x="-100%" y="-100%" width="300%" height="300%"><feGaussianBlur stdDeviation="16"/></filter><filter id="spk"><feGaussianBlur stdDeviation=".5"/></filter>
<filter id="stSh" x="-20%" y="-20%" width="140%" height="140%"><feDropShadow dx="2" dy="7" stdDeviation="5" flood-color="#02050f" flood-opacity=".55"/></filter><filter id="cblur"><feGaussianBlur stdDeviation="2.6"/></filter></defs>'''

L = lambda o: re.sub(r'\([^)]*\)', lambda m: f'<span class="nb">{m.group()}</span>', o['hu'])
def card(p):
    return f'''<section class="card{'' if p.get('extra') else ' laza'}"><h2>{L(p['name'])}</h2><ul>{''.join(f'<li>{L(i)}</li>' for i in p['items'])}</ul>
<div class="mell"><b>{L(p['side_label'])}</b><ul>{''.join(f'<li>{L(i)}</li>' for i in p['sides'])}</ul></div>
{f'<p class="ex"><b>Extrák:</b> {L(p["extra"])}</p>' if p.get('extra') else ''}<div class="ar"><strong>{huf(p['p1'])} Ft</strong><span>{L(p['serves'])}</span></div></section>'''

def html():
    rnd = random.Random(8)
    bokeh = ''.join(f'<circle cx="{rnd.uniform(0,1080):.0f}" cy="{rnd.uniform(0,520):.0f}" r="{rnd.uniform(5,26):.0f}" fill="{rnd.choice(["#ffd27a","#ffe7b5","#7f9be0"])}" opacity="{rnd.uniform(.05,.2):.2f}"/>' for _ in range(46))
    cf = ['url(#goldS)', 'url(#goldS)', '#f7efe0', '#d9261b', '#ffd77e']
    art = f'''<svg class="art" viewBox="0 0 1080 1350" width="1080" height="1350">{DEFS}<g filter="url(#b2)">{bokeh}</g>
{burst(478, 34, 128, 5)}{burst(586, 470, 62, 9)}
{streamer(1068, 1130, 960, 1390, 3.2, 26, 15, 4)}{streamer(10, 1112, 96, 1400, 3, 24, 14, 9)}
{clock(822, 262, 252)}
{confetti(16, (930, 1140, 1075, 1340), 21, False, cf)}{confetti(14, (6, 1150, 150, 1340), 8, False, cf)}
{sparkle(1052, 500, 16)}{sparkle(604, 74, 13)}</svg>'''
    return f'''<!doctype html><meta charset="utf-8"><style>
@font-face{{font-family:Lo;src:url(file:///usr/share/fonts/truetype/google-fonts/Lora-Variable.ttf);font-weight:400 700}}
@font-face{{font-family:Lo;src:url(file:///usr/share/fonts/truetype/google-fonts/Lora-Italic-Variable.ttf);font-weight:400 700;font-style:italic}}
*{{box-sizing:border-box;margin:0;padding:0}}body{{width:1080px;height:1350px;position:relative;overflow:hidden;font-family:Lo;color:#fdf3dd;
background:radial-gradient(760px 560px at 78% 18%,#35508f 0%,transparent 70%),radial-gradient(900px 700px at 10% 100%,#24386b,transparent 70%),linear-gradient(#111d3f,#0c1530 60%,#0f1a3a)}}
.art{{position:absolute;inset:0}}.fej{{position:absolute;left:54px;top:74px;width:560px}}
.nap{{display:inline-block;font-weight:700;font-size:29px;color:#1a2547;background:linear-gradient(100deg,#fbe7ae,#dcae52 60%,#f6dc98);padding:7px 22px 9px;border-radius:40px}}
h1{{font-style:italic;font-weight:700;font-size:95px;line-height:.98;letter-spacing:-.022em;margin:22px 0 0 -4px;color:#fff6df;text-shadow:0 4px 26px #060b1cbb}}
.al{{font-size:34px;line-height:1.32;margin-top:24px;color:#f7e6bf;font-weight:500}}
.cards{{position:absolute;left:40px;right:40px;top:530px;display:grid;grid-template-columns:1fr 1fr;gap:20px;height:612px}}
.card{{background:linear-gradient(#fffaf0,#fbefd8);color:#1c2747;border-radius:28px;padding:25px 26px 20px 30px;display:flex;flex-direction:column;box-shadow:0 22px 44px -14px #02050fcc,inset 0 0 0 2px #fff,inset 0 0 0 4px #dcb25c}}
h2{{font-weight:700;font-size:37px;line-height:1.08;letter-spacing:-.012em;color:#1c2f63;text-wrap:balance}}
ul{{list-style:none}}.card>ul{{margin-top:13px}}li{{position:relative;padding-left:25px;font-size:27px;line-height:1.2;font-weight:500;margin-top:7px;text-wrap:pretty}}
li::before{{content:"";position:absolute;left:3px;top:.44em;width:10px;height:10px;background:#cf9a3a;border-radius:2px;transform:rotate(45deg)}}
.mell{{margin-top:12px;padding-top:9px;border-top:2px solid #e5c98d}}.mell>b,.ex b{{color:#b3271a}}.mell>b{{font-size:25px;font-style:italic}}.mell li{{margin-top:4px}}
.nb{{white-space:nowrap}}.laza li{{margin-top:12px}}.laza .mell{{margin-top:20px;padding-top:14px}}.laza .mell li{{margin-top:10px}}
.ex{{font-size:24px;line-height:1.22;margin-top:9px;font-weight:500}}
.ar{{margin-top:auto;display:flex;align-items:baseline;justify-content:space-between}}.ar strong{{font-size:59px;line-height:1;letter-spacing:-.02em;color:#c21f13;font-variant-numeric:lining-nums}}.ar span{{font-size:29px;font-style:italic;font-weight:600;color:#1c2f63}}
.tel{{position:absolute;left:0;right:0;top:1158px;text-align:center}}.tel p{{font-size:33px;font-weight:600;color:#fdf0cf}}
.tel strong{{display:flex;align-items:center;justify-content:center;gap:18px;font-size:86px;line-height:1.06;letter-spacing:-.005em;font-variant-numeric:lining-nums;color:#ffdf94;white-space:nowrap}}.tel svg{{width:66px;height:66px;fill:#ffdf94}}
.tel small{{display:block;font-size:28px;font-weight:500;margin-top:4px;color:#f3e6c9}}
</style>{art}<div class="fej"><span class="nap">December 31-re</span><h1>Szilveszteri<br>hidegtálak</h1><p class="al">Két tál közül választhatsz,<br>elvitelre vagy kiszállítással.</p></div>
<div class="cards">{''.join(card(p) for p in hol['platters'])}</div>
<div class="tel"><p>Csak telefonon rendelhető</p><strong><svg viewBox="0 0 24 24"><path d="M6.6 3h3l1.5 4.5-2 1.4a12 12 0 0 0 6 6l1.4-2 4.5 1.5v3a2 2 0 0 1-2.2 2A17 17 0 0 1 4.4 5.2 2 2 0 0 1 6.6 3Z"/></svg>06 20 339 5099</strong><small>Vadvirág Étterem, Zalaudvarnok</small></div>'''

async def main():
    out = H / 'kesz'; out.mkdir(exist_ok=True); (H / 'kesz/o.html').write_text(html(), encoding='utf-8')
    async with async_playwright() as p:
        b = await p.chromium.launch(executable_path='/usr/bin/google-chrome' if pathlib.Path('/usr/bin/google-chrome').exists() else None)
        if '--web' in sys.argv:  # a weboldal tányérja (site/img/szilveszter-tanyer.webp)
            from PIL import Image
            w = await b.new_page(viewport={'width': 640, 'height': 640}, device_scale_factor=2); await w.set_content(f'<style>body{{margin:0}}</style><svg width="640" height="640" viewBox="-268 -268 536 536">{DEFS}{clock(0, 0, 267, True)}</svg>'); await w.wait_for_timeout(300)
            await w.screenshot(path=str(out / 'tanyer.png'), omit_background=True); Image.open(out / 'tanyer.png').resize((640, 640), Image.LANCZOS).save(R / 'src/weboldal/site/img/szilveszter-tanyer.webp', quality=84, method=6)
        g = await b.new_page(viewport={'width': 1080, 'height': 1350}, device_scale_factor=2); await g.goto(f'file://{out}/o.html'); await g.evaluate('document.fonts.ready'); await g.wait_for_timeout(300)
        over = await g.evaluate("[...document.querySelectorAll('.card')].map(c=>c.scrollHeight-c.clientHeight+Math.max(0,c.querySelector('.ar').previousElementSibling.getBoundingClientRect().bottom+8-c.querySelector('.ar').getBoundingClientRect().top))")
        print('túlfolyás kártyánként (0 legyen):', over); await g.screenshot(path=str(out / 'szilveszteri-hidegtalak.jpg'), type='jpeg', quality=93); await b.close()
asyncio.run(main())
