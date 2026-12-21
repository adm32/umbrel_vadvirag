#!/bin/sh
# Új kiadás egy lépésben: verzió két helyen, kiadási megjegyzés, fordítás, ellenőrzés, commit, push.
#
#   ./release.sh weboldal 3.19.0 "Heti menü jan. 4–8."
#   ./release.sh rendelesek + "Új leves" weboldal + "Új leves az étlapon"     (több app egyszerre; + = következő kis verzió)
#   PUSH=0 ./release.sh …                                                     (csak helyben, push nélkül)
#
# Ha bármelyik lépés hibázik, megáll, és semmi nem kerül fel.
set -e
cd "$(dirname "$0")"
[ $# -ge 3 ] && [ $(($# % 3)) = 0 ] || { sed -n '2,8p' "$0"; exit 1; }

if [ "${PUSH:-1}" = 1 ]; then git pull --rebase --autostash -q; fi

args="$(mktemp)"; trap 'rm -f "$args"' EXIT
printf '%s\0' "$@" > "$args"
python3 - "$args" <<'PY'
import re, sys
APPS = {'weboldal': ('src/weboldal/main.go', 'version', 'Weboldal'),
        'rendelesek': ('src/rendelesek/settings.go', 'appVersion', 'Rendelések'),
        'iranyitopult': ('src/iranyitopult/main.go', 'version', 'Irányítópult')}
a = open(sys.argv[1], encoding='utf-8').read().split('\0')[:-1]
jobs = [tuple(a[i:i + 3]) for i in range(0, len(a), 3)]
names = [j[0] for j in jobs]
if len(set(names)) != len(names): sys.exit('Egy app csak egyszer szerepelhet.')
if 'rendelesek' in names and 'weboldal' not in names:
    import subprocess
    if subprocess.run(['git', 'diff', '--quiet', 'HEAD', '--', 'src/rendelesek/menu.json', 'src/rendelesek/fees.go']).returncode:
        sys.exit('A menu.json vagy a fees.go változott: a weboldalt is ki kell adni (a tartalék étlap ebből készül).')
out, msg = {}, []
for app, ver, note in jobs:
    if app not in APPS: sys.exit(f'Ismeretlen app: {app} (weboldal, rendelesek, iranyitopult)')
    go, const, title = APPS[app]
    yml = f'vadvirag-{app}/umbrel-app.yml'
    s, y = out.get(go) or open(go, encoding='utf-8').read(), open(yml, encoding='utf-8').read()
    old = re.search(rf'^const {const} = "([\d.]+)"', s, re.M).group(1)
    if ver == '+':
        p = old.split('.'); ver = '.'.join(p[:-1] + [str(int(p[-1]) + 1)])
    t = lambda v: tuple(map(int, v.split('.')))
    if not re.fullmatch(r'\d+\.\d+\.\d+', ver) or t(ver) <= t(old): sys.exit(f'{app}: a {ver} nem nagyobb a mostaninál ({old}).')
    note = ' '.join(note.split())
    if len(note) < 5: sys.exit(f'{app}: hiányzik a kiadási megjegyzés.')
    s = s.replace(f'const {const} = "{old}"', f'const {const} = "{ver}"', 1)
    y, n1 = re.subn(rf'^version: "{re.escape(old)}"$', f'version: "{ver}"', y, count=1, flags=re.M)
    y, n2 = re.subn(r'^releaseNotes: >-\n', lambda m: m.group(0) + f'  {ver} – {note}\n', y, count=1, flags=re.M)
    if n1 != 1 or n2 != 1: sys.exit(f'{yml}: nem találom a verziót ({old}) vagy a releaseNotes-t.')
    out[go], out[yml] = s, y
    msg.append(f'{title} {ver}: {note}')
for f, s in out.items(): open(f, 'w', encoding='utf-8').write(s)
open(sys.argv[1], 'w', encoding='utf-8').write(', '.join(m.split(':')[0] for m in msg) + '\n\n' + '\n'.join(msg) + '\n')
print('\n'.join(msg))
PY

while [ $# -gt 0 ]; do sh "src/$1/build.sh"; shift 3; done
./check.sh

git add -A
# a repó nyilvános: személyes adat, jelszó, átadó jegyzet nem kerülhet fel
bad="$(git diff --cached --name-only --diff-filter=AM | grep -iE '(^|/)data/|beallitasok|jelszo\.json|rendelesek\.json|uzenetek\.json|adventi\.json|elorendelesek\.json|sorsolasok\.json|statisztika\.json|mentes.*\.json|HANDOVER|\.env$|\.pem$|\.key$' | grep -vE '^src/[a-z]+/certs/roots\.pem$|^src/weboldal/site/data/' || true)"
[ -z "$bad" ] || { echo "MEGÁLLTAM – ezek nem kerülhetnek a nyilvános repóba:"; echo "$bad"; git reset -q; exit 1; }
git -c user.name=Claude -c user.email=noreply@anthropic.com commit -q -F "$args"
if [ "${PUSH:-1}" = 1 ]; then git push -q origin HEAD:main && echo "Feltöltve. Nyomj Update-et mindkét Umbrelen."; else echo "Kész helyben (nincs feltöltve)."; fi
