#!/bin/sh
# Letölti a plakátok betűit a Google Fonts GitHub-tárából a fonts/ mappába (nincsenek a gitben).
cd "$(dirname "$0")" && mkdir -p fonts && cd fonts || exit 1
B=https://raw.githubusercontent.com/google/fonts/main/ofl
get() { [ -s "$2" ] || curl -sfL -o "$2" "$B/$1" || echo "nem sikerült: $1"; }
get "montserrat/Montserrat%5Bwght%5D.ttf" "Montserrat[wght].ttf"
get "barlowcondensed/BarlowCondensed-SemiBold.ttf" BarlowCondensed-SemiBold.ttf
get "greatvibes/GreatVibes-Regular.ttf" GreatVibes-Regular.ttf
get "playball/Playball-Regular.ttf" Playball-Regular.ttf
get "anton/Anton-Regular.ttf" Anton-Regular.ttf
get "oswald/Oswald%5Bwght%5D.ttf" "Oswald[wght].ttf"
cp -f ../../../../src/weboldal/site/fonts/lora.woff2 . && echo "betűk: kész"
