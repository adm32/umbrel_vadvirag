#!/bin/sh
# Helyi előnézet egy paranccsal: a három program igaziból fut (üres próbaadatokkal), és képernyőképek készülnek.
#   sh tools/dev/elonezet.sh                 képek a /tmp/vadvirag-elonezet/kepek mappába, majd leállás
#   NAP=2026-12-22 PERC=600 sh …             mintha az a nap, 10:00 lenne (a napi ajánlat gombjai)
#   MARAD=1 sh …                             a végén futva hagyja (weboldal :8099, Rendelések :8091, Irányítópult :8097)
set -e
cd "$(dirname "$0")/../.."
D=/tmp/vadvirag-elonezet; rm -rf "$D"; mkdir -p "$D/r" "$D/w" "$D/i" "$D/kepek"
for a in rendelesek weboldal iranyitopult; do (cd src/$a && go build -o "$D/$a" .); done
export TZ=Europe/Budapest
DATA_DIR=$D/r PORT=8091 DASH_ADDR=127.0.0.1:8092 "$D/rendelesek" -nobrowser >"$D/r.log" 2>&1 & P1=$!
DATA_DIR=$D/w PORT=8099 STATS_ADDR=127.0.0.1:8093 ORDER_URL=http://127.0.0.1:8091 SITE_URL=http://127.0.0.1:8099 "$D/weboldal" >"$D/w.log" 2>&1 & P2=$!
DATA_DIR=$D/i PORT=8097 SITE_STATS=http://127.0.0.1:8093 ORDERS_DASH=http://127.0.0.1:8092 ORDERS_PUBLIC=http://127.0.0.1:8091 SITE_URL=http://127.0.0.1:8099 "$D/iranyitopult" >"$D/i.log" 2>&1 & P3=$!
[ -n "$MARAD" ] || trap 'kill $P1 $P2 $P3 2>/dev/null' EXIT
sleep 2
for p in $P1 $P2 $P3; do kill -0 $p 2>/dev/null || { echo "Egy program nem indult el (foglalt port egy korábbi előnézettől?). Napló: $D/*.log"; exit 1; }; done
python3 tools/dev/elonezet.py "$D/kepek"
echo "Képek: $D/kepek"
