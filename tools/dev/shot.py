"""Képernyőkép a helyi weboldalról: python3 shot.py URL kimenet.png szélesség magasság [CSS-szelektor]"""
import asyncio, sys
from playwright.async_api import async_playwright
async def main():
    url, out, w, h = sys.argv[1], sys.argv[2], int(sys.argv[3]), int(sys.argv[4])
    sel = sys.argv[5] if len(sys.argv) > 5 else ''
    async with async_playwright() as p:
        b = await p.chromium.launch()
        pg = await b.new_page(viewport={'width': w, 'height': h}, device_scale_factor=2 if w < 800 else 1)
        await pg.add_init_script("try{localStorage.setItem('vvCookie','0')}catch(e){}")
        await pg.goto(url, wait_until='networkidle')
        await pg.wait_for_timeout(1200)
        await pg.evaluate("document.querySelectorAll('#consent').forEach(e=>e.remove())")
        if sel:
            el = await pg.query_selector(sel)
            await el.scroll_into_view_if_needed(); await pg.wait_for_timeout(1500)
            await pg.screenshot(path=out, clip=await pg.evaluate(f"(()=>{{const r=document.querySelector('{sel}').getBoundingClientRect();return {{x:0,y:Math.max(0,r.top-90),width:innerWidth,height:Math.min(innerHeight,r.height+180)}}}})()"))
        else:
            await pg.screenshot(path=out)
        await b.close()
asyncio.run(main())
