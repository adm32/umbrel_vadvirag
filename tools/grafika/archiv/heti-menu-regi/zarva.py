#!/usr/bin/env python3
"""Zárva-értesítés Facebookra (2160x2700), a heti menü képeinek stílusában."""
import asyncio, base64, random

REPO = '/home/claude/umbrel_vadvirag'
LOGO = f'file://{REPO}/src/weboldal/site/img/logo.png'
LATO = '/tmp/fbimg/fonts/lato/package/files/'
OUT = '/tmp/fbimg/out/vadvirag-zarva-dec-15'


def ff(w, st, sub, rng):
    b = base64.b64encode(open(f'{LATO}lato-{sub}-{w}-{st}.woff2', 'rb').read()).decode()
    return f"@font-face{{font-family:Lato;font-weight:{w};font-style:{st};src:url(data:font/woff2;base64,{b});unicode-range:{rng}}}\n"


faces = ''.join(ff(w, st, sub, rng) for w, st in ((400, 'normal'), (400, 'italic'), (700, 'normal'))
                for sub, rng in (('latin', 'U+0000-00FF,U+2000-206F,U+20AC'), ('latin-ext', 'U+0100-024F,U+1E00-1EFF')))

random.seed(3)
snow = ''.join(f'<circle cx="{random.randint(40,2120)}" cy="{random.randint(40,2660)}" r="{random.choice([6,7,8,10,12])}" '
               f'fill="{random.choice(["#e6d6bd","#e6d6bd","#d4dde3"])}" opacity="{random.choice([.45,.6,.8])}"/>' for _ in range(55))

phone = '<svg viewBox="0 0 24 24" fill="none" stroke="#c3121f" stroke-width="1.9" stroke-linejoin="round"><path d="M5 3.5h3.2l1.6 4.2-2.2 1.5a11 11 0 0 0 5.2 5.2l1.5-2.2 4.2 1.6V17a2.5 2.5 0 0 1-2.7 2.5A15.5 15.5 0 0 1 2.5 6.2 2.5 2.5 0 0 1 5 3.5z"/></svg>'
globe = '<svg viewBox="0 0 24 24" fill="none" stroke="#c3121f" stroke-width="1.9"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.6 2.6 3.8 5.6 3.8 9s-1.2 6.4-3.8 9c-2.6-2.6-3.8-5.6-3.8-9S9.4 5.6 12 3z"/></svg>'

html = f'''<!DOCTYPE html><html lang="hu"><head><meta charset="utf-8"><style>{faces}
*{{box-sizing:border-box;margin:0;padding:0}}
html,body{{width:2160px;height:2700px;overflow:hidden}}
body{{position:relative;background:radial-gradient(ellipse at 50% 35%,#fdf9f1 0%,#f8f0e2 60%,#f3e8d5 100%);font-family:Lato,sans-serif;color:#2c241d;text-align:center}}
.deco{{position:absolute;inset:0;width:2160px;height:2700px}}
.wrap{{position:absolute;left:0;right:0;top:70px;bottom:250px;display:flex;flex-direction:column;align-items:center;justify-content:center}}
.logo{{height:150px}}
h1{{font:400 230px/1 'TeX Gyre Chorus',serif;color:#b3121f;margin-top:90px}}
.orn{{display:flex;align-items:center;gap:26px;margin:44px 0 60px}}
.orn i{{width:300px;height:3px;background:linear-gradient(90deg,transparent,#d6b673)}}
.orn i+b+i{{background:linear-gradient(90deg,#d6b673,transparent)}}
.orn b{{width:22px;height:22px;background:#cfa253;transform:rotate(45deg)}}
.msg{{font:400 84px/1.32 Lato;max-width:1640px}}
.msg strong{{font-weight:700;color:#1e4b35}}
.card{{position:relative;margin-top:120px;width:1360px;padding:64px 60px 70px;border-radius:40px;background:linear-gradient(180deg,#fffdf8,#fcf6ea);border:3px solid #e4cf9f;box-shadow:0 16px 40px #7a5a2a26}}
.card::before{{content:"";position:absolute;inset:22px;border:2.5px dashed #dcc596;border-radius:26px}}
.when{{font:700 76px/1.2 Lato;color:#1e4b35}}
.time{{font:700 380px/1 'TeX Gyre Pagella',serif;color:#b3121f;text-shadow:7px 7px 0 #f1d79e;letter-spacing:-8px;margin:22px 0 6px}}
.date{{font:400 64px/1.2 Lato;color:#71685c;letter-spacing:.06em}}
.thanks{{font:400 150px/1 'TeX Gyre Chorus',serif;color:#1e4b35;margin-top:130px}}
.ct{{position:absolute;left:0;right:0;bottom:118px;display:flex;justify-content:center;align-items:center;gap:26px;font:700 60px/1 Lato;color:#3a2a1e}}
.ct svg{{width:54px;height:54px}}.ct .sep{{width:3px;height:56px;background:#dcc08a;margin:0 22px}}
</style></head><body>
<svg class="deco" viewBox="0 0 2160 2700" xmlns="http://www.w3.org/2000/svg">{snow}
<rect x="37" y="37" width="2086" height="2626" rx="70" fill="none" stroke="#d8bd84" stroke-width="2.5"/>
<rect x="52" y="52" width="2056" height="2596" rx="58" fill="none" stroke="#e3cfa3" stroke-width="2"/></svg>
<div class="wrap">
<img class="logo" src="{LOGO}" alt="">
<h1>Kedves Vendégeink!</h1>
<div class="orn"><i></i><b></b><i></i></div>
<p class="msg">Elnézésüket kérjük, de <strong>betegség miatt ma korábban bezártunk.</strong></p>
<div class="card"><div class="when">Holnap, szerdán nyitunk</div><div class="time">11:00</div><div class="date">december 16.</div></div>
<div class="thanks">Köszönjük megértésüket!</div>
</div>
<div class="ct">{phone}<span>06 20 339 5099</span><span class="sep"></span>{globe}<span>vadviragetterem.com</span></div>
</body></html>'''


async def render():
    from playwright.async_api import async_playwright
    open(OUT + '.html', 'w', encoding='utf-8').write(html)
    async with async_playwright() as p:
        br = await p.chromium.launch()
        pg = await br.new_page(viewport={'width': 2160, 'height': 2700})
        await pg.goto('file://' + OUT + '.html')
        await pg.evaluate('document.fonts.ready')
        await pg.wait_for_timeout(300)
        print('lato', await pg.evaluate("[...document.fonts].filter(f=>f.family=='Lato'&&f.status=='loaded').length"),
              'top', await pg.evaluate("document.querySelector('.logo').getBoundingClientRect().top"), 'bottom', await pg.evaluate("document.querySelector('.thanks').getBoundingClientRect().bottom"))
        await pg.screenshot(path=OUT + '.png')
        await br.close()

asyncio.run(render())
from PIL import Image
Image.open(OUT + '.png').convert('RGB').save(OUT + '.jpg', quality=92, optimize=True, progressive=True)
print('kész')
