"""Az elonezet.sh hívja: végigkattintja a három programot, képeket ment, és kiírja a böngésző hibáit.
Próbarendelést is ad le, ezért csak helyi (127.0.0.1) címen fut."""
import asyncio, json, os, shutil, sys
from playwright.async_api import async_playwright
OUT = sys.argv[1]
W, R, I = 'http://127.0.0.1:8099', 'http://127.0.0.1:8091', 'http://127.0.0.1:8097'
NAP, PERC, PW = os.environ.get('NAP'), os.environ.get('PERC'), 'proba-jelszo-1'
errs = []


async def main():
    async with async_playwright() as p:
        b = await p.chromium.launch(executable_path=shutil.which('google-chrome') or shutil.which('chromium'))

        async def page(w, h, scale=2):
            c = await b.new_context(viewport={'width': w, 'height': h}, device_scale_factor=scale, locale='hu-HU', timezone_id='Europe/Budapest')
            await c.add_cookies([{'name': 'vv_consent', 'value': '0', 'url': W}])
            g = await c.new_page()
            g.on('console', lambda m: errs.append(f'{g.url}: {m.text[:200]}') if m.type == 'error' else None)
            g.on('pageerror', lambda e: errs.append(f'{g.url}: {str(e)[:200]}'))
            if NAP or PERC:
                async def ajanlat(route):
                    r = await route.fetch(); d = await r.json()
                    if NAP: d['today'] = NAP
                    if PERC: d['now_min'] = int(PERC)
                    await route.fulfill(response=r, body=json.dumps(d))
                await g.route('**/api/ajanlat', ajanlat)
            return g
        shot = lambda g, n, **k: g.screenshot(path=f'{OUT}/{n}.png', **k)

        async def reveal(g):  # a görgetésre megjelenő részek is látszódjanak a teljes képen
            await g.evaluate("async()=>{for(let y=0;y<document.body.scrollHeight;y+=500){scrollTo(0,y);await new Promise(r=>setTimeout(r,60))}scrollTo(0,0)}")
            await g.wait_for_timeout(500)
        for name, w, h in (('telefon', 390, 844), ('gep', 1280, 800)):
            g = await page(w, h, 2 if w < 800 else 1)
            for u in ('/', '/de', '/karacsony', '/szilveszter', '/disco', '/rendeles'):
                await g.goto(W + u, wait_until='networkidle'); await reveal(g)
                await shot(g, f'{name}{u.replace("/", "-").rstrip("-")}', full_page=True)
            await g.goto(W + '/', wait_until='networkidle')
            if await g.is_visible('#offWeekly'):
                await g.locator('#offWeekly').scroll_into_view_if_needed(); await g.wait_for_timeout(700)
                await g.locator('#offWeekly').screenshot(path=f'{OUT}/{name}-napi.png')
        k = await page(1100, 800, 1)
        await k.goto(R + '/')
        for f in await k.query_selector_all('input[type=password]'): await f.fill(PW)
        await k.click('#go'); await k.wait_for_timeout(3000)
        g = await page(390, 844)
        await g.goto(W + '/rendeles', wait_until='networkidle')
        r = await g.evaluate("""async()=>{const m=await(await fetch('/api/public/menu')).json(),i=m.sections[0].items[0],v=(i.variants||[])[0];
          return (await fetch('/api/public/order',{method:'POST',headers:{'Content-Type':'application/json'},body:JSON.stringify({items:[{id:i.id,variant:v?v.label:'',qty:2}],
          mode:'delivery',city:'Zalaszentgrót',street:'Minta u. 1.',name:'<b>Minta</b> Mari',phone:'06 30 111 2222'})})).json()}""")
        await g.goto(f"{W}/rendeles#r={r['token']}"); await g.reload(); await g.wait_for_timeout(1200); await shot(g, 'telefon-rendeles-allapot')
        await k.goto(R + '/'); await k.wait_for_timeout(1200); await shot(k, 'konyha')
        d = await page(1200, 850, 1)
        await d.goto(I + '/')
        for n in ('jelszo', 'jelszo2'): await d.fill(f'input[name={n}]', PW)
        await d.keyboard.press('Enter'); await d.wait_for_timeout(2500); await shot(d, 'iranyitopult')
        await b.close()
    print('Böngészőhiba:', *errs, sep='\n  ') if errs else print('Nincs böngészőhiba.')
    sys.exit(bool(errs))
asyncio.run(main())
