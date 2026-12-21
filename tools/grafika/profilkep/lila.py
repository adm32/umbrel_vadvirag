import asyncio, random, math
from playwright.async_api import async_playwright
random.seed(21)
import os
from pathlib import Path
HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
os.chdir(HERE)
F = str(REPO / 'src/weboldal/site/fonts')
def floor():
    # perspektivikus fénypadló: soronként nagyobb, ritkább pöttyök (mint a régi logón)
    out = []; y = 640; row = 0
    while y < 1120:
        k = (y - 600) / 480; r = 6 + 34 * k * k; gap = r * 2.5
        off = (gap / 2) if row % 2 else 0; x = -gap + off
        while x < 1080 + gap:
            c = random.choice(['224,64,208', '160,90,255', '200,120,255', '255,140,230', '120,110,255'])
            if random.random() < .12: c = '245,225,255'
            op = random.uniform(.35, .85) * (.5 + .5 * k)
            out.append(f'<circle cx="{x:.0f}" cy="{y:.0f}" r="{r:.1f}" fill="rgba({c},{op:.2f})"/>')
            x += gap
        y += r * 2.1; row += 1
    return ''.join(out)
def sparks(n):
    o = []
    for _ in range(n):
        x, y, r = random.uniform(0, 1080), random.uniform(0, 1080), random.uniform(2, 5)
        if 160 < x < 920 and 330 < y < 780: continue
        o.append(f'<circle cx="{x:.0f}" cy="{y:.0f}" r="{r:.1f}" fill="#fbeaff" opacity="{random.uniform(.5, 1):.2f}"/>')
    return ''.join(o)
html = f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
@font-face{{font-family:Inter;font-weight:700;src:url(file://{F}/inter-700.woff2)}}
html,body{{margin:0;width:1080px;height:1080px;overflow:hidden;background:#12041f}}
.bg{{position:absolute;inset:0;background:radial-gradient(70% 55% at 50% 100%,#c21aa8 0%,#7a1690 40%,#3a0c5e 70%,#16052a 100%),#16052a}}
.ball{{position:absolute;filter:hue-rotate(205deg) saturate(1.25) brightness(1.05) blur(var(--b))}}
svg{{position:absolute;inset:0}}
.halo{{position:absolute;left:50%;top:46%;width:1000px;height:640px;transform:translate(-50%,-50%);border-radius:50%;background:radial-gradient(closest-side,#0c0218e8 0%,#14042aa8 48%,#0000 100%)}}
.logo{{position:absolute;left:50%;top:46%;width:820px;transform:translate(-50%,-50%);filter:drop-shadow(0 18px 30px #000c) drop-shadow(0 0 44px #c060ff45)}}
.sub{{position:absolute;left:0;right:0;top:728px;text-align:center;font:700 46px/1 Inter;letter-spacing:.32em;padding-left:.32em;color:#f5cf86;text-shadow:0 2px 0 #4a2a08,0 6px 18px #000a}}
.sub:before,.sub:after{{content:"";display:inline-block;width:70px;height:3px;margin:0 22px;vertical-align:middle;background:linear-gradient(90deg,#0000,#f5cf86);transform:translateY(-6px)}}
.sub:after{{background:linear-gradient(270deg,#0000,#f5cf86)}}
.ring{{position:absolute;left:8px;top:8px;width:1064px;height:1064px;border-radius:50%;box-shadow:inset 0 0 0 5px #e8b85c,inset 0 0 0 9px #3a0c5e88,inset 0 0 90px #000b}}
</style></head><body><div class="bg"></div>
<img class="ball" src="../disco-plakat/assets/ball.webp" style="left:-40px;top:-30px;width:620px;--b:2.5px;opacity:.85">
<img class="ball" src="../disco-plakat/assets/ball.webp" style="left:760px;top:40px;width:420px;--b:4px;opacity:.7;transform:scaleX(-1)">
<svg viewBox="0 0 1080 1080"><defs><filter id="fb"><feGaussianBlur stdDeviation="3.2"/></filter><filter id="sb"><feGaussianBlur stdDeviation="1.2"/></filter>
<linearGradient id="fm" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff" stop-opacity="0"/><stop offset=".25" stop-color="#fff"/></linearGradient><mask id="m"><rect x="0" y="560" width="1080" height="560" fill="url(#fm)"/></mask></defs>
<g filter="url(#fb)" mask="url(#m)" style="mix-blend-mode:screen">{floor()}</g><g filter="url(#sb)">{sparks(70)}</g></svg>
<div class="halo"></div><img class="logo" src="../../../src/weboldal/site/img/disco/logo.webp"><div class="sub">RENDEZVÉNYEK</div><div class="ring"></div></body></html>"""
open('prof2.html', 'w').write(html)
async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(); pg = await b.new_page(viewport={'width': 1080, 'height': 1080})
        await pg.goto((HERE / 'prof2.html').as_uri()); await pg.wait_for_timeout(600); await pg.screenshot(path='prof2.png'); await b.close()
asyncio.run(main())
