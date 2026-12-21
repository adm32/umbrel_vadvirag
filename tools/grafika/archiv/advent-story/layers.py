#!/usr/bin/env python3
"""TikTok-story feliratrétegek a weboldal betűivel (Lora, Inter), átlátszó PNG-kként."""
import asyncio, base64, json

F = '/home/claude/umbrel_vadvirag/src/weboldal/site/fonts/'


def ff(fam, file, style='normal', weight='400'):
    b = base64.b64encode(open(F + file, 'rb').read()).decode()
    return f"@font-face{{font-family:{fam};font-style:{style};font-weight:{weight};src:url(data:font/woff2;base64,{b})}}"


css = '\n'.join([ff('Inter', 'inter-400.woff2'), ff('Inter', 'inter-600.woff2', weight='600'), ff('Inter', 'inter-700.woff2', weight='700'),
                 ff('Lora', 'lora.woff2', weight='400 700'), ff('Lora', 'lora-italic.woff2', 'italic', '400 700')])

GIFT = '<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="8" width="18" height="13" rx="2"/><path d="M3 12h18M12 8v13"/><path d="M12 8c-1.5-3.5-6-4-6-1.2C6 8 9 8 12 8c3 0 6 0 6-1.2C18 4 13.5 4.5 12 8Z"/></svg>'

html = f'''<!DOCTYPE html><html><head><meta charset="utf-8"><style>{css}
*{{margin:0;padding:0;box-sizing:border-box}}
html,body{{width:1080px;height:1920px;background:transparent}}
.l{{position:absolute;left:0;width:1080px;display:flex;justify-content:center}}
.pill{{top:178px}}
.pill span{{font:700 34px/1 Inter;color:#3b1a08;background:linear-gradient(180deg,#f6dc9c,#e2b965);padding:18px 30px 16px;border-radius:999px;box-shadow:0 8px 22px #0006;letter-spacing:.01em}}
.h1{{top:246px;flex-direction:column;align-items:center;text-align:center}}
.h1 b{{display:block;font:italic 700 124px/1.02 Lora;color:#fff6e8;text-shadow:0 4px 0 #6d0f16,0 10px 34px #000c,0 0 2px #0008;letter-spacing:-1px}}
.sub{{top:560px}}
.sub span{{font:600 44px/1.25 Inter;color:#fff3de;text-shadow:0 3px 14px #000d,0 0 2px #000a;text-align:center}}
.card{{top:546px}}
.card div{{width:900px;padding:28px 40px 32px;border-radius:40px;background:linear-gradient(160deg,#8e1a20ee,#5c0c14f2);border:3px solid #e2b965;box-shadow:0 18px 50px #000b, inset 0 1px 0 #ffffff22;text-align:center;color:#fff6e8}}
.card h2{{font:italic 700 56px/1.08 Lora;color:#fff6e8}}
.card h2 em{{font-style:italic;color:#f6d58e}}
.card p{{margin-top:12px;font:400 33px/1.32 Inter;color:#f6e3d6}}
.card p strong{{font-weight:700;color:#fff}}
.cta{{top:1548px}}
.url{{top:1672px}}
.url span{{font:700 40px/1 Inter;color:#fff6e8;text-shadow:0 2px 10px #000,0 0 3px #000c;letter-spacing:.01em}}
.cta span{{display:inline-flex;align-items:center;gap:18px;font:700 46px/1 Inter;color:#9c1520;background:#fff8ee;padding:26px 52px 26px 44px;border-radius:999px;box-shadow:0 14px 34px #000b,0 0 0 4px #e2b965}}
.cta svg{{width:50px;height:50px}}
</style></head><body>
<div class="l pill" id="pill"><span>Adventi naptár · december 14–20.</span></div>
<div class="l h1" id="h1a"><b>Minden nap</b></div>
<div class="l h1" id="h1b" style="top:372px"><b>egy kis ajándék</b></div>
<div class="l card" id="card"><div><h2>Nyiss ki legalább <em>3 ajtót</em>,</h2><p>és sorsoláson nyerhetsz egy <strong>Vadvirág tálat 2 főre!</strong><br>Sorsolás: december 20.</p></div></div>
<div class="l cta" id="cta"><span>{GIFT}Nyisd ki a mai ajtót!</span></div>
<div class="l url" id="url"><span>vadviragetterem.com</span></div>
</body></html>'''


async def main():
    from playwright.async_api import async_playwright
    open('/tmp/story/layers.html', 'w', encoding='utf-8').write(html)
    out = {}
    async with async_playwright() as p:
        b = await p.chromium.launch()
        pg = await b.new_page(viewport={'width': 1080, 'height': 1920})
        await pg.goto('file:///tmp/story/layers.html')
        await pg.evaluate('document.fonts.ready')
        await pg.wait_for_timeout(200)
        for id_ in ['pill', 'h1a', 'h1b', 'card', 'cta', 'url']:
            # a tényleges tartalom doboza (a gyerek elem), árnyékkal együtt kicsit bővebben
            box = await pg.evaluate(f"(()=>{{const e=document.querySelector('#{id_}').firstElementChild.getBoundingClientRect();return [e.x,e.y,e.width,e.height]}})()")
            x, y, w, h = box
            pad = 44
            clip = {'x': max(0, x - pad), 'y': max(0, y - pad), 'width': min(1080, w + 2 * pad), 'height': h + 2 * pad}
            # csak ez az elem látsszon, különben a szomszédos szöveg is rákerül a rétegre
            await pg.evaluate(f"document.querySelectorAll('.l').forEach(e=>e.style.visibility=e.id==='{id_}'?'visible':'hidden')")
            await pg.screenshot(path=f'/tmp/story/{id_}.png', clip=clip, omit_background=True)
            await pg.evaluate("document.querySelectorAll('.l').forEach(e=>e.style.visibility='visible')")
            out[id_] = [clip['x'], clip['y'], clip['width'], clip['height']]
        await pg.screenshot(path='/tmp/story/all_layers.png', omit_background=True)
        await b.close()
    json.dump(out, open('/tmp/story/boxes.json', 'w'))
    print(out)

asyncio.run(main())
