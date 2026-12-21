import asyncio, random
from playwright.async_api import async_playwright
random.seed(11)
import os
from pathlib import Path
HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
os.chdir(HERE)
F = str(REPO / 'src/weboldal/site/fonts')
def bokeh(n, rmin, rmax, blur, op):
    out = []
    for _ in range(n):
        x, y = random.uniform(0, 1080), random.uniform(0, 1080)
        if 230 < x < 850 and 330 < y < 700 and random.random() < .8: continue   # a logó mögött kevesebb
        r = random.uniform(rmin, rmax); c = random.choice(['255,196,110', '255,226,170', '255,120,90', '255,170,80', '255,240,210'])
        out.append(f'<circle cx="{x:.0f}" cy="{y:.0f}" r="{r:.0f}" fill="rgba({c},{random.uniform(*op):.2f})" filter="url(#b{blur})"/>')
    return ''.join(out)
def page(sub):
    return f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
@font-face{{font-family:Inter;font-weight:700;src:url(file://{F}/inter-700.woff2)}}
html,body{{margin:0;width:1080px;height:1080px;overflow:hidden;background:#1a0204}}
.bg{{position:absolute;inset:0;background:radial-gradient(62% 62% at 50% 46%,#b3121c 0%,#7d0a12 38%,#3f0408 72%,#1d0203 100%)}}
.rays{{position:absolute;inset:0;mix-blend-mode:screen;opacity:.55;background:repeating-conic-gradient(from 0deg at 50% 47%,#0000 0deg 7deg,#ffcf7a22 8deg 10deg,#0000 11deg 18deg)}}
.rays{{-webkit-mask-image:radial-gradient(closest-side at 50% 47%,#000 30%,#0000 100%)}}
.tiles{{position:absolute;inset:0;opacity:.35;background:repeating-linear-gradient(0deg,#0000 0 17px,#ffffff12 17px 18px),repeating-linear-gradient(90deg,#0000 0 17px,#ffffff12 17px 18px);
  -webkit-mask-image:radial-gradient(48% 48% at 50% 50%,#0000 55%,#000 100%)}}
svg{{position:absolute;inset:0}}
.halo{{position:absolute;left:50%;top:{'48%' if sub else '50%'};width:980px;height:600px;transform:translate(-50%,-50%);border-radius:50%;background:radial-gradient(closest-side,#1c0205e6 0%,#2a0307a8 45%,#0000 100%)}}
.logo{{position:absolute;left:50%;top:{'47%' if sub else '50%'};width:{'860px' if not sub else '820px'};transform:translate(-50%,-50%);filter:drop-shadow(0 18px 30px #000c) drop-shadow(0 0 40px #ffb35a40)}}
.sub{{position:absolute;left:0;right:0;top:728px;text-align:center;font:700 46px/1 Inter;letter-spacing:.32em;padding-left:.32em;color:#f5cf86;text-shadow:0 2px 0 #6b3a08,0 6px 18px #000a}}
.sub:before,.sub:after{{content:"";display:inline-block;width:70px;height:3px;margin:0 22px;vertical-align:middle;background:linear-gradient(90deg,#0000,#f5cf86);transform:translateY(-6px)}}
.sub:after{{background:linear-gradient(270deg,#0000,#f5cf86)}}
.ring{{position:absolute;left:8px;top:8px;width:1064px;height:1064px;border-radius:50%;box-shadow:inset 0 0 0 5px #e8b85c,inset 0 0 0 9px #6b3a0866,inset 0 0 80px #000a}}
</style></head><body><div class="bg"></div><div class="tiles"></div><div class="rays"></div>
<svg viewBox="0 0 1080 1080"><defs><filter id="b14"><feGaussianBlur stdDeviation="14"/></filter><filter id="b6"><feGaussianBlur stdDeviation="6"/></filter><filter id="b2"><feGaussianBlur stdDeviation="1.6"/></filter></defs>
{bokeh(26, 40, 90, 14, (.10, .26))}{bokeh(30, 14, 34, 6, (.18, .45))}{bokeh(40, 2, 5, 2, (.55, .95))}</svg>
<div class="halo"></div><img class="logo" src="../../../src/weboldal/site/img/disco/logo.webp">{f'<div class="sub">{sub}</div>' if sub else ''}<div class="ring"></div></body></html>"""
async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(); pg = await b.new_page(viewport={'width': 1080, 'height': 1080})
        for name, sub in (('vadvirag-rendezvenyek-profilkep', 'RENDEZVÉNYEK'), ('vadvirag-disco-profilkep', '')):
            open(f'{name}.html', 'w').write(page(sub))
            await pg.goto((HERE / f'{name}.html').as_uri()); await pg.wait_for_timeout(500)
            await pg.screenshot(path=f'{name}.png')
        await b.close()
asyncio.run(main())
