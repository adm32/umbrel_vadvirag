#!/bin/sh
# Vadvirág weboldal (vadviragetterem.com) fordítása (Go 1.22+ és python3 kell hozzá).
# Kimenet: ../../vadvirag-weboldal/bin/weboldal-linux-amd64 és -arm64. A site/ mappa bele van fordítva.
# A tartalék étlap (ha a rendeléskezelő épp nem elérhető) a ../rendelesek/menu.json-ból készül.
set -e
cd "$(dirname "$0")"
python3 - <<'PY'
import json, re
menu = json.load(open('../rendelesek/menu.json'))
src = open('../rendelesek/fees.go', encoding='utf-8').read()
block = src[src.index('func defaultFees() map[string]int {'):]
block = block[:block.index('\n}\n')]
# a kikapcsolt részek és a levett ("off") ételek nem kerülnek bele
sections = [dict(s, items=[i for i in s["items"] if not i.get("off")]) for s in menu["sections"] if not s.get("off")]
sections = [s for s in sections if s["items"]]
fees = sorted(({"name": n, "fee": int(f)} for n, f in re.findall(r'"([^"]+)":\s*(\d+)', block)), key=lambda x: x["name"])
json.dump({"live": False, "restaurant": "Vadvirág Étterem", "phone": "06 20 339 5099", "open": True, "notice": "",
           "sections": sections, "fees": fees}, open('menu-fallback.json', 'w'), ensure_ascii=False)
print("tartalék étlap:", sum(len(s["items"]) for s in sections), "étel,", len(fees), "település")
PY
go vet ./...
go test ./... >/dev/null
for a in amd64 arm64; do
  CGO_ENABLED=0 GOOS=linux GOARCH=$a go build -trimpath -ldflags "-s -w" -o ../../vadvirag-weboldal/bin/weboldal-linux-$a .
done
echo "Kész. Ne felejtsd el növelni a verziót a vadvirag-weboldal/umbrel-app.yml fájlban."
