import asyncio, sys
import os
from pathlib import Path
HERE = Path(__file__).resolve().parent
REPO = HERE.parents[2]
os.chdir(HERE)
from playwright.async_api import async_playwright
from deco import fireworks, streamer, confetti, sparkle
F = (HERE / 'fonts').as_uri()   # sh fetch_fonts.sh tölti le
CAL = '<svg viewBox="0 0 48 48" aria-hidden="true"><rect x="5" y="9" width="38" height="34" rx="6" fill="#fff8e6" stroke="#3a1a08" stroke-width="3.2"/><path d="M5 18h38" stroke="#3a1a08" stroke-width="3.2"/><rect x="5" y="9" width="38" height="9" rx="4" fill="#c4141c"/><path d="M15 5v9M33 5v9" stroke="#3a1a08" stroke-width="3.6" stroke-linecap="round"/><g fill="#3a1a08"><circle cx="14" cy="25" r="2.4"/><circle cx="24" cy="25" r="2.4"/><circle cx="34" cy="25" r="2.4"/><circle cx="14" cy="33" r="2.4"/><circle cx="24" cy="33" r="2.4"/><circle cx="34" cy="33" r="2.4"/></g></svg>'
PIN = '<svg viewBox="0 0 48 48" aria-hidden="true"><path d="M24 45s-14-13-14-24a14 14 0 0 1 28 0c0 11-14 24-14 24Z" fill="#c4141c" stroke="#5a0608" stroke-width="2"/><circle cx="24" cy="21" r="5.5" fill="#fff2d6"/></svg>'
PHONE = '<svg viewBox="0 0 24 24" aria-hidden="true"><path d="M6.6 3h3l1.5 4.5-2 1.4a12 12 0 0 0 6 6l1.4-2 4.5 1.5v3a2 2 0 0 1-2.2 2A17 17 0 0 1 4.4 5.2 2 2 0 0 1 6.6 3Z" fill="url(#ig)"/></svg>'
GLOBE = '<svg viewBox="0 0 24 24" aria-hidden="true"><g fill="none" stroke="url(#ig)" stroke-width="1.7"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c-3 3-3 15 0 18M12 3c3 3 3 15 0 18M5 7.5h14M5 16.5h14"/></g></svg>'
IGRAD = '<svg width="0" height="0" style="position:absolute"><defs><linearGradient id="ig" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff1c2"/><stop offset=".5" stop-color="#f0c060"/><stop offset="1" stop-color="#c98a2a"/></linearGradient></defs></svg>'

def html(v):
    W, H = v['W'], v['H']; cx = v['cx']
    person = v['person']
    deco_back = deco_front = ''
    if v.get('nye'):
        cc = v.get('ccols')
        deco_back = fireworks(v.get('bursts', []), seed=v['seed']) + confetti(v['cb'][0], v['cb'][1], v['seed'] + 1, blur=True, cols=cc)
        deco_front = (''.join(f'<path d="{d}" fill="none" stroke="#1d3d17" stroke-width="7" stroke-linecap="round"/><path d="{d}" fill="none" stroke="#3f7a32" stroke-width="4" stroke-linecap="round"/>' for d in v.get('stems', []))
            + ''.join(streamer(*s) for s in v['streamers']) + confetti(v['cf'][0], v['cf'][1], v['seed'] + 2, cols=cc, avoid=v.get('avoid', ()))
            + ''.join(sparkle(*p) for p in v.get('sparkles', [])))
    pops = ''.join(f'<img class="dec" src="{f}" style="left:{x}px;top:{y}px;width:{w}px;transform:rotate({r}deg);filter:drop-shadow(0 8px 14px #0009)">' for f, x, y, w, r in v.get('poppies', []))
    tree = ''
    if v.get('tree'):
        tw, tt = v['tree']
        th = round(1008 * tw / 345)
        tree = f'<img class="dec" src="assets/tree.webp" style="left:0;top:{tt}px;width:{tw}px">'
    trR = f'<div class="trR" style="width:{v["trR"]}px;height:{round(1008*v["trR"]/345*.3)}px"><img src="assets/tree.webp" style="width:{v["trR"]}px"></div>' if v.get('trR') else ''
    fade = f'<div class="fade" style="top:{v["fade"]}px"></div>' if v.get('fade') else ''
    halo = f'<div class="halo" style="left:{cx-560}px;top:{v["halo"][0]}px;height:{v["halo"][1]}px"></div>' if v.get('halo') else ''
    t = v['t']
    return f"""<!DOCTYPE html><html><head><meta charset="utf-8"><style>
@font-face{{font-family:M;src:url('{F}/Montserrat[wght].ttf');font-weight:100 900}}
@font-face{{font-family:BC;src:url('{F}/BarlowCondensed-SemiBold.ttf');font-weight:600}}
@font-face{{font-family:GV;src:url('{F}/GreatVibes-Regular.ttf')}}
@font-face{{font-family:PB;src:url('{F}/Playball-Regular.ttf')}}
@font-face{{font-family:AN;src:url('{F}/Anton-Regular.ttf')}}
@font-face{{font-family:OS;src:url('{F}/Oswald[wght].ttf');font-weight:200 700}}
@font-face{{font-family:LO;src:url('{F}/lora.woff2');font-weight:400 700}}
*{{margin:0;padding:0;box-sizing:border-box}}
html,body{{width:{W}px;height:{H}px;overflow:hidden;background:#200204}}
body{{position:relative}}
.abs,.dec,.bg,.person,svg.l{{position:absolute}}
.bg{{left:0;top:0;width:{W}px;height:{H}px}}
svg.l{{left:0;top:0;width:{W}px;height:{H}px;overflow:visible}}
.trR{{position:absolute;right:0;bottom:0;overflow:hidden;transform:scaleX(-1);-webkit-mask-image:linear-gradient(180deg,#0000 0%,#000 45%);mask-image:linear-gradient(180deg,#0000 0%,#000 30%)}}
.trR img{{position:absolute;left:0;bottom:0}}
.person{{filter:drop-shadow(0 0 40px {v.get('pglow', '#ff5a3a33')})}}
.fade{{position:absolute;left:0;right:0;bottom:0;background:linear-gradient(180deg,{v.get('fadec', '#200205')}00 0%,{v.get('fadec', '#200205')}99 38%,{v.get('fadec', '#170103')}e6 100%)}}
.halo{{position:absolute;width:1120px;border-radius:50%;background:radial-gradient(closest-side,{v.get('haloc', '#1a0103')}a8,{v.get('haloc', '#1a0103')}00)}}
.logo{{position:absolute;left:{cx}px;top:{t['logo'][0]}px;width:{t['logo'][1]}px;transform:translateX(-50%);filter:drop-shadow(0 10px 18px #000b) drop-shadow(0 0 24px #ffb35a33)}}
.star{{position:absolute;left:{cx}px;top:{t['star'][0]}px;transform:translateX(-50%);display:flex;align-items:center;gap:{round(t['star'][1]*.6)}px;white-space:nowrap;filter:drop-shadow(0 3px 6px #000c)}}
.star b{{font:{v.get('starw', 700)} {t['star'][1]}px/1 {v.get('starf', 'M')};letter-spacing:.3em;margin-right:-.3em;background:linear-gradient(180deg,#fff4c8,#f2c96e 55%,#c98a2a);-webkit-background-clip:text;background-clip:text;color:transparent}}
.star i{{display:block;width:{round(t['star'][1]*4)}px;height:3px;border-radius:2px;background:linear-gradient(90deg,#f2c96e00,#f6d58a)}}
.star i+b+i{{background:linear-gradient(270deg,#f2c96e00,#f6d58a)}}
.pill{{transform-origin:50% 50%;position:absolute;left:{cx}px;top:{t['pill'][0]}px;height:{t['pill'][1]}px;transform:translateX(-50%);display:flex;align-items:center;gap:{round(t['pill'][1]*.22)}px;padding:0 {round(t['pill'][1]*.5)}px;white-space:nowrap;color:#2a1306;border-radius:999px;
  background:linear-gradient(180deg,#fff7dc 0%,#f7dfa4 38%,#e7bd6c 62%,#f6dda2 100%);box-shadow:inset 0 2px 0 #fffbe9,inset 0 -3px 6px #b07a2a55,0 0 0 2px #b8812c,0 16px 30px -12px #000d,0 0 46px #ffcf6a40}}
.pill .ic{{width:{round(t['pill'][1]*.56)}px;height:{round(t['pill'][1]*.56)}px;flex:none}}.pill .ic svg{{width:100%;height:100%;display:block}}
.pill .date{{font:800 {round(t['pill'][1]*.52)}px/1 M;letter-spacing:.01em}}
.pill .wd{{font:800 {round(t['pill'][1]*.4)}px/1 M;letter-spacing:.04em;margin-left:{round(t['pill'][1]*-.05)}px}}
.pill .sep{{width:3px;height:{round(t['pill'][1]*.58)}px;background:#3a1a08;border-radius:2px;opacity:.85}}
.pill .loc{{display:flex;flex-direction:column;line-height:1}}
.pill .loc b{{font:800 {round(t['pill'][1]*.33)}px/1 M;letter-spacing:.02em}}
.pill .loc small{{font:600 {round(t['pill'][1]*.26)}px/1 M;letter-spacing:.2em;margin-top:{round(t['pill'][1]*.05)}px}}
.contact{{position:absolute;left:{cx}px;top:{t['contact'][0]}px;transform:translateX(-50%);display:flex;align-items:center;gap:{round(t['contact'][1]*.32)}px;white-space:nowrap;
  font:600 {t['contact'][1]}px/1 BC;letter-spacing:.05em;color:#fde9bf;text-shadow:0 2px 0 #3a0306,0 4px 14px #000}}
.contact svg{{width:{round(t['contact'][1]*.82)}px;height:{round(t['contact'][1]*.82)}px;filter:drop-shadow(0 2px 3px #000a)}}
.contact .sep{{width:3px;height:{round(t['contact'][1]*1.05)}px;background:linear-gradient(#f2c96e00,#f2c96e,#f2c96e00)}}
</style></head><body>{IGRAD}
<img class="bg" src="{v['bg']}">
<svg class="l" viewBox="0 0 {W} {H}"><defs><filter id="fwGlow" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur stdDeviation="2.4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter><filter id="soft"><feGaussianBlur stdDeviation="10"/></filter><filter id="cblur"><feGaussianBlur stdDeviation="1.8"/></filter><linearGradient id="goldS" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff0b8"/><stop offset=".35" stop-color="#e9b24c"/><stop offset=".6" stop-color="#fff3c8"/><stop offset="1" stop-color="#b9761c"/></linearGradient></defs>{deco_back}</svg>
<img class="dec" src="assets/ball.webp" style="left:0;top:0;width:{v['ball']}px;filter:{v.get('ballf', 'none')}">
{tree}
<img class="person" src="{person[0]}" style="left:{person[1]}px;top:{person[2]}px;width:{person[3]}px">
{trR}{pops}
<svg class="l" viewBox="0 0 {W} {H}">
<defs>
<linearGradient id="goldS" x1="0" y1="0" x2="1" y2="1"><stop offset="0" stop-color="#fff0b8"/><stop offset=".35" stop-color="#e9b24c"/><stop offset=".6" stop-color="#fff3c8"/><stop offset="1" stop-color="#b9761c"/></linearGradient>
<filter id="fwGlow" x="-20%" y="-20%" width="140%" height="140%"><feGaussianBlur stdDeviation="2.4" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge></filter>
<filter id="stSh" x="-10%" y="-10%" width="120%" height="120%"><feDropShadow dx="2" dy="5" stdDeviation="4" flood-color="#1a0002" flood-opacity=".55"/></filter><filter id="spk" x="-50%" y="-50%" width="200%" height="200%"><feGaussianBlur stdDeviation="1.2" result="b"/><feMerge><feMergeNode in="b"/><feMergeNode in="SourceGraphic"/></feMerge><feDropShadow dx="0" dy="0" stdDeviation="5" flood-color="#ffd27a" flood-opacity=".9"/></filter>
</defs>{deco_front}</svg>
{fade}{halo}<img class="logo" src="../../../src/weboldal/site/img/disco/logo.webp">
<div class="star"><i></i><b>SZTÁRVENDÉG</b><i></i></div>
<svg class="l" id="T" viewBox="0 0 {W} {H}">
<defs>
<linearGradient id="chrome" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffffff"/><stop offset=".28" stop-color="#f3f3f6"/><stop offset=".46" stop-color="#c4c4cc"/><stop offset=".5" stop-color="#868692"/><stop offset=".54" stop-color="#d6d6dc"/><stop offset=".76" stop-color="#ffffff"/><stop offset="1" stop-color="#b4b4be"/></linearGradient>
<linearGradient id="chromeR" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#ffffff"/><stop offset=".47" stop-color="#f6f4fa"/><stop offset=".5" stop-color="#bdb5cf"/><stop offset=".56" stop-color="#cfc8de"/><stop offset="1" stop-color="#f2eff8"/></linearGradient>
<linearGradient id="gold" x1="0" y1="0" x2="0" y2="1"><stop offset="0" stop-color="#fff4c6"/><stop offset=".34" stop-color="#f6d27a"/><stop offset=".56" stop-color="#d4952c"/><stop offset=".78" stop-color="#fbe09a"/><stop offset="1" stop-color="#b8771c"/></linearGradient>
<linearGradient id="goldH" x1="0" y1="0" x2="1" y2="0"><stop offset="0" stop-color="#c98a2a" stop-opacity="0"/><stop offset=".25" stop-color="#f6d27a"/><stop offset=".6" stop-color="#fff3c8"/><stop offset="1" stop-color="#d4952c" stop-opacity="0"/></linearGradient>
<filter id="sh" x="-10%" y="-20%" width="120%" height="150%"><feDropShadow dx="0" dy="7" stdDeviation="8" flood-color="#120002" flood-opacity=".85"/></filter>
<filter id="shg" x="-10%" y="-30%" width="120%" height="160%"><feDropShadow dx="0" dy="4" stdDeviation="5" flood-color="#1a0202" flood-opacity=".9"/><feDropShadow dx="0" dy="0" stdDeviation="10" flood-color="#ffb84a" flood-opacity=".35"/></filter>
</defs>
<g class="fit" data-maxw="{t['name'][2]}" data-cx="{cx}" data-by="{t['name'][0]}" filter="url(#sh)">
 <text x="{cx}" y="{t['name'][0]}" text-anchor="middle" style="font:{v.get('tfw', 900)} {t['name'][1]}px {v.get('tf', 'M')};letter-spacing:-.01em" fill="#2a0308" stroke="#2a0308" stroke-width="{t['name'][1]*.075:.1f}" stroke-linejoin="round">{v['name']}</text>
 <text x="{cx}" y="{t['name'][0]}" text-anchor="middle" style="font:{v.get('tfw', 900)} {t['name'][1]}px {v.get('tf', 'M')};letter-spacing:-.01em" fill="url(#{v.get('chrome', 'chrome')})">{v['name']}</text>
</g>
<g class="fit" data-maxw="{t['l2'][2]}" data-cx="{cx}" data-by="{t['l2'][0]}" filter="url(#sh)">
 <text x="{cx}" y="{t['l2'][0]}" text-anchor="middle" style="font:{v.get('tfw', 900)} {t['l2'][1]}px {v.get('tf', 'M')};letter-spacing:.01em" fill="#2a0308" stroke="#2a0308" stroke-width="{t['l2'][1]*.09:.1f}" stroke-linejoin="round">{v['l2']}</text>
 <text x="{cx}" y="{t['l2'][0]}" text-anchor="middle" style="font:{v.get('tfw', 900)} {t['l2'][1]}px {v.get('tf', 'M')};letter-spacing:.01em" fill="url(#{v.get('chrome', 'chrome')})">{v['l2']}</text>
</g>
<g class="fit scr" data-maxw="{t['scr'][2]}" data-cx="{cx}" data-by="{t['scr'][0]}" filter="url(#shg)">
 {'<path class="swash" fill="url(#goldH)"/>' if v.get('swash', True) else ''}
 <text x="{cx}" y="{t['scr'][0]}" text-anchor="middle" style="font:{v.get('scrw', 400)} {t['scr'][1]}px {v.get('scrf', 'GV')};letter-spacing:{v.get('scr_ls', 0)}px" fill="#3a1802" stroke="#3a1802" stroke-width="7" stroke-linejoin="round">{v['scr']}</text>
 <text x="{cx}" y="{t['scr'][0]}" text-anchor="middle" style="font:{v.get('scrw', 400)} {t['scr'][1]}px {v.get('scrf', 'GV')};letter-spacing:{v.get('scr_ls', 0)}px" fill="url(#gold)" stroke="url(#gold)" stroke-width="{v.get('scr_sw', 2.6)}" stroke-linejoin="round">{v['scr']}</text>
</g>
</svg>
<div class="pill"><span class="ic">{CAL}</span><b class="date">{v['date']}</b><b class="wd">{v['wd']}</b><i class="sep"></i><span class="ic">{PIN}</span><span class="loc"><b>VADVIRÁG ÉTTEREM</b><small>ZALAUDVARNOK</small></span></div>
<div class="contact">{PHONE}<span>06 20 339 5099</span><i class="sep"></i>{GLOBE}<span>VADVIRAGETTEREM.COM</span></div>
<script>
const W_MAX = {v.get('wmax', 9999)};
window.layout = () => {{
  for (const g of document.querySelectorAll('g.fit')) {{
    const bb = g.getBBox(), max = +g.dataset.maxw, cx = +g.dataset.cx, by = +g.dataset.by;
    const k = Math.min(1, max / bb.width);
    g.setAttribute('transform', `translate(${{cx}} ${{by}}) scale(${{k}}) translate(${{-cx}} ${{-by}})`);
    if (g.classList.contains('scr') && g.querySelector('.swash')) {{
      const t = g.querySelector('text').getBBox(), w = t.width, x0 = cx - w * .46, x1 = cx + w * .5, y = by + t.height * .12, th = Math.max(5, t.height * .055);
      g.querySelector('.swash').setAttribute('d', `M${{x0}},${{y + th * .2}} Q${{cx}},${{y + th * 2.2}} ${{x1}},${{y - th * 2.6}} Q${{cx}},${{y + th * .4}} ${{x0}},${{y + th * .2}}Z`);
    }}
  }}
  for (const [sel, max] of [['.pill', W_MAX], ['.contact', W_MAX]]) {{
    const el = document.querySelector(sel), w = el.getBoundingClientRect().width;
    if (w > max) el.style.transform = `translateX(-50%) scale(${{max / w}})`;
  }}
  return [...document.querySelectorAll('g.fit')].map(g => Math.round(g.getBoundingClientRect().width)).concat([document.querySelector('.pill').getBoundingClientRect().width|0, document.querySelector('.contact').getBoundingClientRect().width|0]);
}};
</script></body></html>"""

V = {}
V['rony-allo'] = dict(wmax=980, W=1080, H=1350, cx=540, bg='bg-p.png', ball=300, tree=(240, 650), person=('assets/rony.webp', 92, 391, 988), fade=840, seed=1,
    name='RONY', l2='KARÁCSONYI', scr='Disco-Party', date='2026.12.25.', wd='PÉNTEK',
    t=dict(logo=(24, 420), star=(228, 32), name=(458, 232, 900), l2=(990, 98, 880), scr=(1094, 150, 760), pill=(1134, 82), contact=(1252, 50)))
V['rony-fekvo'] = dict(W=1920, H=1005, cx=700, bg='bg-l.png', ball=330, tree=(250, 280), person=('assets/rony.webp', 885, 0, 1035), halo=(100, 860), seed=2, trR=230,
    name='RONY', l2='KARÁCSONYI', scr='Disco-Party', date='2026.12.25.', wd='PÉNTEK',
    t=dict(logo=(16, 400), star=(212, 34), name=(448, 226, 860), l2=(560, 100, 860), scr=(676, 152, 780), pill=(724, 96), contact=(862, 52)))
RICK = dict(nye=True, tf='AN', tfw=400, chrome='chromeR', starf='OS', starw=600, scrf='LO', scrw=700, scr_sw=1.2, scr_ls=2, swash=False,
    pglow='#c2368a55', fadec='#0d040b', ballf='hue-rotate(-32deg) saturate(.8) brightness(.95)', haloc='#0b0309', ccols=['url(#goldS)', 'url(#goldS)', '#d8d4dc', '#9c96a4', '#ffd06a'],
    name='MR. RICK', l2='SZILVESZTER', scr='BÚÉK 2027', date='2026.12.31.', wd='CSÜTÖRTÖK')
V['mr-rick-allo'] = dict(RICK, wmax=980, W=1080, H=1350, cx=540, bg='bgr-p.png', ball=280, person=('assets/mr-rick.webp', 92, 268, 896), fade=860, seed=3,
    poppies=[('assets/pipacs-bal.webp', -6, 530, 190, -6), ('assets/pipacs-jobb.webp', 896, 552, 186, 4)],
    stems=['M120,800 C150,880 110,980 30,1070', 'M985,760 C1000,840 1060,900 1080,990'],
    cb=(22, (0, 0, 1080, 1350)), cf=(26, (0, 500, 1080, 1350)), avoid=((260, 400, 820, 1350),),
    streamers=[(300, -30, 340, 200, 2.6, 26, 10, 1), (-30, 300, 70, 520, 3, 30, 11, 2), (-40, 1150, 90, 1380, 3.4, 34, 13, 3), (1120, 1150, 1000, 1380, 3.2, 32, 12, 4), (1100, 380, 1000, 560, 2.4, 26, 10, 5)],
    sparkles=[(990, 255, 20), (118, 312, 16), (60, 720, 13), (1040, 700, 12), (840, 132, 14)],
    t=dict(logo=(24, 420), star=(228, 32), name=(490, 222, 1000), l2=(1012, 130, 900), scr=(1100, 98, 760), pill=(1134, 82), contact=(1252, 50)))
V['mr-rick-fekvo'] = dict(RICK, W=1920, H=1005, cx=700, bg='bgr-l.png', ball=300, person=('assets/mr-rick.webp', 1130, 60, 788), halo=(100, 860), seed=4,
    poppies=[('assets/pipacs-bal.webp', -12, 452, 176, -8), ('assets/pipacs-jobb.webp', 1742, 150, 170, 8)],
    stems=['M104,716 C130,800 90,880 30,960', 'M1835,345 C1860,400 1895,430 1925,470'],
    cb=(30, (0, 0, 1920, 1005)), cf=(30, (980, 0, 1920, 1005)), avoid=((1350, 120, 1760, 560), (0, 0, 980, 1005)),
    streamers=[(-30, 300, 80, 540, 3, 32, 12, 1), (1950, 820, 1760, 1040, 3, 34, 13, 2), (1180, -30, 1300, 200, 2.4, 26, 10, 3), (60, 880, 200, 1040, 2.4, 26, 10, 4)],
    sparkles=[(1190, 250, 20), (1660, 120, 16), (330, 470, 14), (1100, 520, 12), (1880, 300, 14)],
    t=dict(logo=(16, 400), star=(212, 34), name=(464, 208, 900), l2=(590, 116, 860), scr=(692, 100, 760), pill=(724, 96), contact=(862, 52)))

async def main(names):
    async with async_playwright() as p:
        b = await p.chromium.launch()
        for n in names:
            v = V[n]; open(f'{n}.html', 'w').write(html(v))
            pg = await b.new_page(viewport={'width': v['W'], 'height': v['H']})
            await pg.goto((HERE / f'{n}.html').as_uri()); await pg.evaluate('document.fonts.ready'); await pg.wait_for_timeout(400)
            w = await pg.evaluate('layout()'); await pg.wait_for_timeout(200)
            await pg.screenshot(path=f'out-{n}.png'); print(n, w); await pg.close()
        await b.close()
asyncio.run(main(sys.argv[1:] or list(V)))
