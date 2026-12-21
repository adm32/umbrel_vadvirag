#!/usr/bin/env python3
"""Heti menü egy lépésben.

  python3 tools/heti.py het.txt          a hét felvétele az ajanlatok.json-ba (a lezajlott hetek az archívumba mennek)
  python3 tools/heti.py --kepek [from]   Facebook-képek (HU, DE) + kész posztszöveg → tools/grafika/heti-menu/kesz/

A het.txt (csak magyarul; a már szerepelt ételek fordítása az archívumból jön):

  2027-01-04
  H
  leves: Húsleves finommetélttel | Lebbencsleves
  A: Vadas sertésszelet házi knédlivel
  B: Brassói aprópecsenye pirított burgonyával
  D: Aranygaluska, vaníliasodó
  K
  …
  # nem kötelező sorok:
  ár: 2400 3100
  megjelenik: 2027-01-01 15:00
  díszkép: heti-karacsony
  alcím: Január 4–8. | 4.–8. Januar
  kártya: Cím | Alcím | Szöveg | Jókívánság            (a zöld kártya a képen, magyarul)
  kártya de: Titel | Untertitel | Text | Gruß
  = Lebbencsleves | Lebbencs soup | Lebbencs-Suppe | rövid német (nem kötelező)      ← új étel fordítása

Ha valamelyik étel fordítása hiányzik, kiírja a „=” sorokat, amiket ki kell tölteni, és semmit nem ment.
"""
import datetime as dt, json, re, subprocess, sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[1]
LIVE, ARCH = ROOT / 'src/weboldal/ajanlatok.json', ROOT / 'tools/heti-archiv.json'
DAYS = {'H': 0, 'K': 1, 'SZE': 2, 'CS': 3, 'P': 4}
load = lambda p: json.loads(p.read_text(encoding='utf-8'))
save = lambda p, d: p.write_text(json.dumps(d, ensure_ascii=False, indent=1) + '\n', encoding='utf-8')
key = lambda s: re.sub(r'\s+', ' ', s).strip().lower()


def dishes(week):
    for d in week['days']:
        yield from d['soups'] + d['mains'] + ([d['dessert']] if d.get('dessert') else [])


def add(path):
    live, arch = load(LIVE), load(ARCH)
    known = {key(x['hu']): x for w in arch['weeks'] + live['weeks'] for x in dishes(w)}
    lines = [l.strip() for l in Path(path).read_text(encoding='utf-8').splitlines()]
    lines = [l for l in lines if l and not l.startswith('#')]
    for l in lines:
        if l.startswith('='):
            p = [x.strip() for x in l[1:].split('|')]
            if len(p) >= 3 and all(p[:3]):
                known[key(p[0])] = dict(hu=p[0], en=p[1], de=p[2], **({'de_s': p[3]} if len(p) > 3 and p[3] else {}))
    mon = dt.date.fromisoformat(lines[0])
    if mon.weekday(): sys.exit(f'{mon} nem hétfő. Az első sor a hét hétfője legyen (akkor is, ha a menü később kezdődik).')
    week = dict(show_from=f'{mon - dt.timedelta(3)} 15:00', to='', two=2400, three=3100, days=[])
    day, missing, fb = None, [], {}

    def tr(hu):
        hu = re.sub(r'\s+', ' ', hu).strip()
        x = known.get(key(hu))
        if not x and hu not in missing: missing.append(hu)
        return dict(x, hu=hu) if x else dict(hu=hu)

    for l in lines[1:]:
        if l.startswith('='): continue
        if l.upper().rstrip(':') in DAYS:
            day = dict(date=str(mon + dt.timedelta(DAYS[l.upper().rstrip(':')])), soups=[], mains=[])
            week['days'].append(day); continue
        k, sep, v = l.partition(':')
        k, v = k.strip().lower(), v.strip()
        if not sep: sys.exit(f'Nem értem ezt a sort: {l}')
        parts = [x.strip() for x in v.split('|')]
        if k == 'ár': week['two'], week['three'] = map(int, v.split())
        elif k == 'megjelenik': week['show_from'] = v
        elif k == 'díszkép': week['img'] = v
        elif k == 'alcím':
            fb.setdefault('hu', {})['sub'] = parts[0]
            if len(parts) > 1: fb.setdefault('de', {})['sub'] = parts[1]
        elif k in ('kártya', 'kártya de'):
            if len(parts) != 4: sys.exit(f'A kártyának négy része van, | jellel elválasztva: {l}')
            fb.setdefault('de' if k.endswith('de') else 'hu', {})['note'] = parts
        elif day is None: sys.exit(f'Előbb a nap (H, K, SZE, CS, P) kell: {l}')
        elif k == 'leves': day['soups'] = [tr(x) for x in parts]
        elif k in ('a', 'b', 'c'): day['mains'].append(tr(v))
        elif k in ('d', 'desszert'): day['dessert'] = tr(v)
        else: sys.exit(f'Ismeretlen sor: {l}')
    if not week['days']: sys.exit('Egy nap sincs megadva.')
    for d in week['days']:
        if not d['soups'] or not d['mains']: sys.exit(f"{d['date']}: hiányzik a leves vagy a főétel.")
    if missing:
        print('Ezeknek még nincs fordítása. Töltsd ki, tedd a fájl végére, és futtasd újra:\n')
        for m in missing: print(f'= {m} | EN | DE | rövid DE a képre')
        sys.exit(2)
    first, last = week['days'][0]['date'], week['days'][-1]['date']
    out = {'show_from': week['show_from'], 'from': first, 'to': last, 'two': week['two'], 'three': week['three']}
    if week.get('img'): out['img'] = week['img']
    if fb: out['fb'] = fb
    out['days'] = week['days']
    today = str(dt.date.today())
    arch['weeks'] = sorted({w['from']: w for w in arch['weeks'] + [w for w in live['weeks'] if w['to'] < today]}.values(), key=lambda w: w['from'])
    live['weeks'] = sorted([w for w in live['weeks'] if w['to'] >= today and w['from'] != first] + [out], key=lambda w: w['from'])
    if live.get('weekend') and live['weekend']['to'] < today:
        arch['weekends'].append(live['weekend']); live['weekend'] = None
    save(LIVE, live); save(ARCH, arch)
    print(f"Kész: {first} – {last}, {len(out['days'])} nap, megjelenik: {out['show_from']}. Élő hetek: {', '.join(w['from'] for w in live['weeks'])}")
    print(f'Tovább: python3 tools/heti.py --kepek {first}   majd   ./release.sh weboldal + "Heti menü …"')


if __name__ == '__main__':
    if len(sys.argv) < 2: sys.exit(__doc__)
    if sys.argv[1] == '--kepek':
        sys.exit(subprocess.run([sys.executable, str(ROOT / 'tools/grafika/heti-menu/make.py'), *sys.argv[2:]]).returncode)
    add(sys.argv[1])
