#!/usr/bin/env python3
"""Heti menü Facebook-kép (2160x2700) letisztult, rajzolt stílusban: Gemini háttér + éles szöveg."""
import json, asyncio, html as H
from PIL import Image

import os, shutil, sys
from pathlib import Path
HERE = Path(__file__).resolve().parent
REPO = str(HERE.parents[2])
OUT = HERE / 'kesz'; OUT.mkdir(exist_ok=True)
FONTS = f'{REPO}/src/weboldal/site/fonts'
CHROME = shutil.which('google-chrome') or shutil.which('chromium')  # ha nincs, a playwright sajátja
d = json.load(open(f'{REPO}/src/weboldal/ajanlatok.json', encoding='utf-8'))
# melyik hét: python3 make.py 2026-12-21 (alapból a legutolsó a fájlban)
FROM = sys.argv[1] if len(sys.argv) > 1 else d['weeks'][-1]['from']
old = json.load(open(f'{REPO}/tools/heti-archiv.json', encoding='utf-8'))['weeks']
week = next(w for w in d['weeks'] + old if w['from'] == FROM)

import datetime as dt
HU_M = 'január február március április május június július augusztus szeptember október november december'.split()
DE_M = 'Januar Februar März April Mai Juni Juli August September Oktober November Dezember'.split()
HU_D, DE_D = 'Hétfő Kedd Szerda Csütörtök Péntek'.split(), 'Montag Dienstag Mittwoch Donnerstag Freitag'.split()
dates = [dt.date.fromisoformat(x['date']) for x in week['days']]
DAY0, DAY1 = dates[0], dates[-1]


# Adventben a koszorús, máskor a semleges háttér; négy-öt napnál egy sorba kerül az ár és a zöld kártya, hogy nagyobb legyen a betű.
ADVENT = dt.date(DAY0.year, 11, 26) <= DAY0 <= dt.date(DAY0.year, 12, 25)
SLIM = len(dates) >= 4
IMG = Path(REPO) / 'src/weboldal/site/img'


def span(lang):
    """január 4–8. | december 28. – január 1."""
    a, b, m = DAY0, DAY1, HU_M if lang == 'hu' else DE_M
    if lang == 'hu':
        return f'{m[a.month-1]} {a.day}–{b.day}.' if a.month == b.month else f'{m[a.month-1]} {a.day}. – {m[b.month-1]} {b.day}.'
    return f'{a.day}.–{b.day}. {m[a.month-1]}' if a.month == b.month else f'{a.day}. {m[a.month-1]} – {b.day}. {m[b.month-1]}'


# A hét saját szövegei (alcím, zöld kártya) az ajanlatok.json "fb" mezőjéből jönnek; ha nincs, ezek az alapok.
T = {
    'hu': dict(title='Heti menü', sub=span('hu'), daily='Minden nap választható:', days=[HU_D[x.weekday()] for x in dates],
               two='Kétfogásos', three='Háromfogásos', prices='Menüáraink',
               note=['Így rendelj', 'Hétköznap 9:00–14:00', 'A weboldalunkon vagy telefonon, mindig az aznapit.', '9 és 11 óra között ingyen visszük!'],
               free='<b>Ingyenes kiszállítás</b> Zalaszentgrótra, Zalaudvarnokra és Zalaszentlászlóra',
               cond='a 9:00 és 11:00 között leadott menürendeléseknél', file=f'vadvirag-heti-menu-{DAY0}'),
    'de': dict(title='Wochenmenü', sub=span('de'), daily='Täglich wählbar:', days=[DE_D[x.weekday()] for x in dates],
               two='Zwei Gänge', three='Drei Gänge', prices='Menüpreise',
               note=['So bestellen Sie', 'Werktags 9:00–14:00 Uhr', 'Auf unserer Website oder telefonisch, immer das Menü des Tages.', 'Von 9 bis 11 Uhr liefern wir gratis!'],
               free='<b>Kostenlose Lieferung</b> nach Zalaszentgrót, Zalaudvarnok und Zalaszentlászló',
               cond='bei Menübestellungen zwischen 9:00 und 11:00 Uhr', file=f'vadvirag-wochenmenue-{DAY0}'),
}
for lang in T:
    T[lang].update(week.get('fb', {}).get(lang, {}))


def post(lang):
    """A kép mellé való posztszöveg. A /heti link méri, hányan jönnek a Facebookról (Irányítópult → Kampányok)."""
    t, two, three = T[lang], f"{week['two']:,}".replace(',', ' '), f"{week['three']:,}".replace(',', ' ')
    ls = []
    for i, dd in enumerate(week['days']):
        ls.append(f"{t['days'][i]}: " + ' · '.join(f"{'ABCD'[k]}) {m[lang]}" for k, m in enumerate(dd['mains'])))
    if lang == 'hu':
        return (f"Mit főzünk a héten? Itt a heti menü, {span('hu')}\n\n" + '\n'.join(ls) + f"\n\nLevessel {two} Ft, desszerttel is {three} Ft (elvitelnél plusz a doboz ára).\n"
                "Ha 9 és 11 óra között rendelsz, ingyen visszük Zalaszentgrótra, Zalaudvarnokra és Zalaszentlászlóra.\n\n"
                "Rendelés: vadviragetterem.com/heti\nTelefonon: 06 20 339 5099\n\nMelyik nap lesz a kedvenced?\n\n#vadviragetterem #zalaszentgrot #hetimenu\n")
    return (f"Unser Wochenmenü, {span('de')}\n\n" + '\n'.join(ls) + f"\n\nMit Suppe {two} Ft, mit Suppe und Dessert {three} Ft (bei Abholung und Lieferung zzgl. Verpackung).\n"
            "Bei Bestellung zwischen 9 und 11 Uhr liefern wir kostenlos nach Zalaszentgrót, Zalaudvarnok und Zalaszentlászló.\n\n"
            "Bestellen: vadviragetterem.com/heti\nTelefon: +36 20 339 5099\n")


def page(lang):
    t = T[lang]
    tx = (lambda o: o.get('de_s', o['de']).replace('-', '\u2011')) if lang == 'de' else (lambda o: o[lang])
    # ha egy leves minden nap választható, egyszer, fent írjuk ki
    com = set.intersection(*({y['hu'] for y in x['soups']} for x in week['days'])) if not SLIM and all(len(x['soups']) > 1 for x in week['days']) else set()
    same = next((y for y in week['days'][0]['soups'] if y['hu'] in com), None)
    cards = ''
    for i, dd in enumerate(week['days']):
        n = int(dd['date'][-2:])
        rows = ''.join(f'<li class="{c}"><i>{l}</i><span>{H.escape(tx(o))}</span></li>'
                       for l, o, c in [('AB'[k], m, '') for k, m in enumerate(dd['mains'][:2])] + ([('C', dd['dessert'], 'c')] if dd.get('dessert') else []))
        cards += f"""<section class="card day"><div class="door"><b>{n}</b><span>{t['days'][i]}</span></div>
<div class="body"><div class="soup">{H.escape(' / '.join(tx(x) for x in dd['soups'] if not same or x['hu'] != same['hu']))}</div><ul>{rows}</ul></div></section>"""
    n0, n1, n2, n3 = map(H.escape, t['note'])
    fmt = lambda v: f'{v//1000}&#8239;{v%1000:03d}'
    if SLIM:
        cards += f"""<section class="slim"><span>{t['two']} <b>{fmt(week['two'])} Ft</b></span><span>{t['three']} <b>{fmt(week['three'])} Ft</b></span><em>{n3}</em></section>"""
    else:
        cards += f"""<section class="card price"><h3>{t['prices']}</h3>
<div class="pr"><span>{t['two']}</span><b>{fmt(week['two'])} Ft</b></div><div class="pr"><span>{t['three']}</span><b>{fmt(week['three'])} Ft</b></div></section>
<section class="card xmas"><h3>{n0}</h3><div class="xd">{n1}</div><p>{n2}</p><em>{n3}</em></section>"""
    wash = """<svg class="wash" viewBox="0 0 2160 2700"><defs><filter id="wc" x="-20%" y="-20%" width="140%" height="140%">
<feTurbulence type="fractalNoise" baseFrequency=".008" numOctaves="3" seed="8"/><feDisplacementMap in="SourceGraphic" scale="140"/><feGaussianBlur stdDeviation="6"/></filter>
<radialGradient id="g1"><stop offset="0" stop-color="#5f8f6c" stop-opacity=".62"/><stop offset=".55" stop-color="#7fa688" stop-opacity=".26"/><stop offset="1" stop-color="#6f9a7a" stop-opacity="0"/></radialGradient>
<radialGradient id="g2"><stop offset="0" stop-color="#c4454c" stop-opacity=".42"/><stop offset=".55" stop-color="#d98a6a" stop-opacity=".16"/><stop offset="1" stop-color="#d98a6a" stop-opacity="0"/></radialGradient>
<radialGradient id="g3"><stop offset="0" stop-color="#e2b766" stop-opacity=".45"/><stop offset="1" stop-color="#e2b766" stop-opacity="0"/></radialGradient></defs>
<g filter="url(#wc)"><ellipse cx="2160" cy="0" rx="760" ry="600" fill="url(#g1)"/><ellipse cx="1880" cy="-30" rx="460" ry="340" fill="url(#g2)"/><ellipse cx="2140" cy="330" rx="300" ry="260" fill="url(#g3)"/>
<ellipse cx="0" cy="0" rx="700" ry="560" fill="url(#g1)"/><ellipse cx="260" cy="-20" rx="420" ry="300" fill="url(#g3)"/><ellipse cx="20" cy="320" rx="280" ry="240" fill="url(#g2)"/>
<ellipse cx="2160" cy="2700" rx="520" ry="380" fill="url(#g3)"/><ellipse cx="0" cy="2700" rx="480" ry="360" fill="url(#g2)"/></g></svg>"""
    return f"""<!DOCTYPE html><html lang="{lang}"><head><meta charset="utf-8"><style>
@font-face{{font-family:Lora;src:url(file://{FONTS}/lora.woff2);font-weight:400 700}}
@font-face{{font-family:Lora;font-style:italic;src:url(file://{FONTS}/lora-italic.woff2);font-weight:400 700}}
@font-face{{font-family:Inter;font-weight:400;src:url(file://{FONTS}/inter-400.woff2)}}
@font-face{{font-family:Inter;font-weight:600;src:url(file://{FONTS}/inter-600.woff2)}}
@font-face{{font-family:Inter;font-weight:700;src:url(file://{FONTS}/inter-700.woff2)}}
*{{box-sizing:border-box;margin:0;padding:0}}
html,body{{width:2160px;height:2700px;overflow:hidden}}
body{{--k:1;position:relative;background:url({(HERE / ('hatter.webp' if ADVENT else 'hatter-alap.webp')).as_uri()}) 0 0/2160px 2700px;font-family:Inter,sans-serif;color:#33261d}}
.wash{{position:absolute;inset:0;width:2160px;height:2700px;mix-blend-mode:multiply}}
.head{{position:absolute;left:0;right:0;top:398px;text-align:center}}
h1{{font:italic 600 132px/1 Lora,serif;color:#a3121c;letter-spacing:-1px}}
.sub{{font:600 38px/1 Inter;letter-spacing:.2em;text-transform:uppercase;color:#2f5a3f;margin-top:22px}}
.daily{{margin-top:22px;font:italic 400 46px/1.2 Lora,serif;color:#6d6155}}
.daily b{{font-style:normal;font-weight:600;color:#2f5a3f}}
.grid{{position:absolute;left:110px;right:110px;top:690px;height:1640px;display:grid;grid-template-columns:1fr 1fr;grid-template-rows:auto auto auto auto;gap:24px}}
.card{{position:relative;border-radius:22px;background:#fffdf8e6;border:2px solid #e2cfa6;box-shadow:0 10px 28px #6b4a1f1f,0 2px 4px #6b4a1f14}}
.day{{grid-column:1 / span 2;display:flex;align-items:stretch}}
.door{{flex:none;width:250px;margin:14px 0 14px 14px;border-radius:14px;background:linear-gradient(160deg,#b8202b,#8f0f19);color:#fff;display:flex;flex-direction:column;align-items:center;justify-content:center;box-shadow:inset 0 0 0 3px #ffffff22}}
.door b{{font:600 calc(124px*var(--k))/1 Lora,serif;letter-spacing:-3px}}
.door span{{margin-top:calc(8px*var(--k));font:700 calc(30px*var(--k))/1 Inter;letter-spacing:.16em;text-transform:uppercase;color:#ffe8c9}}
.body{{flex:1;padding:calc(24px*var(--k)) 40px calc(24px*var(--k)) 40px;display:flex;flex-direction:column;justify-content:center}}
.soup{{font:italic 600 calc(54px*var(--k))/1.15 Lora,serif;color:#2f5a3f;padding-bottom:calc(10px*var(--k));border-bottom:2px dashed #e2cfa6;margin-bottom:calc(4px*var(--k))}}
ul{{list-style:none}}
li{{display:flex;gap:20px;font:400 calc(52px*var(--k))/1.2 Inter;margin-top:calc(10px*var(--k))}}
li i{{flex:none;width:calc(48px*var(--k));height:calc(48px*var(--k));margin-top:calc(7px*var(--k));border-radius:50%;background:#2f5a3f;color:#fff;font:700 calc(27px*var(--k))/calc(48px*var(--k)) Inter;text-align:center;font-style:normal}}
li.c{{color:#7a6d60}}li.c i{{background:#d9b46b;color:#3a2a14}}
.price,.xmas{{padding:calc(24px*var(--k)) 44px}}
.price h3,.xmas h3{{font:italic 600 calc(70px*var(--k))/1 Lora,serif;color:#a3121c;margin-bottom:calc(12px*var(--k))}}
.pr{{display:flex;justify-content:space-between;align-items:baseline;border-top:2px dashed #e2cfa6;padding:calc(12px*var(--k)) 0}}
.pr span{{font:600 calc(44px*var(--k))/1.1 Inter;color:#5a4a3c}}
.pr b{{font:600 calc(76px*var(--k))/1 Lora,serif;color:#33261d}}
.xmas{{background:linear-gradient(160deg,#2f6a4a,#1e4a33);border-color:#1e4a33;color:#f6eedd}}
.xmas h3{{color:#f2d28c}}
.xd{{font:700 calc(42px*var(--k))/1 Inter;letter-spacing:.06em;color:#fff}}
.xmas p{{margin-top:calc(12px*var(--k));font:400 calc(42px*var(--k))/1.22 Inter}}
.xmas em{{display:block;margin-top:calc(10px*var(--k));font:italic 600 calc(44px*var(--k))/1.15 Lora,serif;color:#f2d28c}}
.foot{{position:absolute;left:340px;right:340px;top:2362px;text-align:center}}
.fr{{font:400 38px/1.3 Inter;color:#33261d}}.fr b{{font-weight:700;color:#2f5a3f}}
.cd{{font:400 36px/1.3 Inter;color:#7a6d60}}
.ct{{margin-top:24px;font:700 70px/1 Inter;color:#33261d}}
.ct span{{color:#c9a96a;margin:0 26px;font-weight:400}}
.slim{{grid-column:1 / span 2;display:flex;align-items:center;justify-content:space-between;border-radius:22px;background:linear-gradient(160deg,#2f6a4a,#1e4a33);color:#f6eedd;padding:26px 48px;font:600 42px/1.1 Inter;box-shadow:0 10px 28px #6b4a1f1f}}
.slim b{{font:600 62px/1 Lora,serif;color:#fff;margin-left:14px}}.slim em{{font:italic 600 46px/1.1 Lora,serif;color:#f2d28c}}
body.alap .head{{top:52px}}body.alap .head img{{height:176px;display:block;margin:0 auto 20px}}
body.alap .grid{{top:{620 if same else 560}px;height:{1722 if same else 1782}px}}
.fl{{position:absolute;bottom:26px;height:330px;opacity:.75}}.fl.l{{left:70px}}.fl.r{{right:70px;transform:scaleX(-1)}}
</style></head><body class="{'advent' if ADVENT else 'alap'}">{wash}
{'' if ADVENT else f'<img class="fl l" src="{(IMG / "flora/csokor-1.svg").as_uri()}"><img class="fl r" src="{(IMG / "flora/csokor-4.svg").as_uri()}">'}
<div class="head">{'' if ADVENT else f'<img src="{(IMG / "logo.webp").as_uri()}">'}<h1>{t['title']}</h1><div class="sub">{t['sub']}</div>{f'<div class="daily">{t["daily"]} <b>{H.escape(same[lang])}</b></div>' if same else ''}</div>
<div class="grid">{cards}</div>
<div class="foot"><div class="fr">{t['free']}</div><div class="cd">{t['cond']}</div>
<div class="ct">06 20 339 5099<span>·</span>vadviragetterem.com</div></div>
</body></html>"""


async def render():
    from playwright.async_api import async_playwright
    async with async_playwright() as p:
        br = await p.chromium.launch(args=['--allow-file-access-from-files'], executable_path=CHROME)
        for lang in T:
            f = str(OUT / f'{T[lang]["file"]}.html')
            open(f, 'w', encoding='utf-8').write(page(lang))
            pg = await br.new_page(viewport={'width': 2160, 'height': 2700})
            await pg.goto('file://' + f)
            await pg.evaluate('document.fonts.ready')
            k = await pg.evaluate('''() => { const g = document.querySelector('.grid'); let k = 1.3;
              const fits = () => { g.style.alignContent = 'start'; const ok = g.scrollHeight <= g.clientHeight + 2; g.style.alignContent = ''; return ok };
              const set = v => document.body.style.setProperty('--k', v);
              set(k); while (!fits() && k > .6) { k = +(k - .01).toFixed(2); set(k) } return k }''')
            info = await pg.evaluate('''() => ({fonts: [...document.fonts].filter(f => f.status == 'loaded').map(f => f.family + f.weight + f.style),
              foot: document.querySelector('.foot').getBoundingClientRect().bottom, rows: [...document.querySelectorAll('.card')].map(c => Math.round(c.getBoundingClientRect().height)),
              ctw: document.querySelector('.ct').scrollWidth, frw: document.querySelector('.fr').getBoundingClientRect().width})''')
            await pg.wait_for_timeout(200)
            png = str(OUT / f'{T[lang]["file"]}.png')
            await pg.screenshot(path=png)
            print(lang, 'k', k, 'dish px', round(52 * k), info['rows'], info['foot'])
            await pg.close()
        await br.close()

asyncio.run(render())
for lang in T:
    b = str(OUT / T[lang]['file'])
    Image.open(b + '.png').convert('RGB').save(b + '.jpg', quality=93, optimize=True, progressive=True)
    Path(b + '.txt').write_text(post(lang), encoding='utf-8')
print('kész:', OUT)
