package main

import (
	"encoding/json"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"
)

// Az élő ajanlatok.json átnézése: hiányzó fordítás, rossz dátum, elírt ár vagy hiányzó kép ne kerülhessen ki.
func TestLiveOffers(t *testing.T) {
	var f offersFile
	if err := json.Unmarshal(offersJSON, &f); err != nil {
		t.Fatalf("ajanlatok.json hibás: %v", err)
	}
	full := func(where string, x L10n) {
		for _, l := range []string{"hu", "en", "de"} {
			if strings.TrimSpace(x[l]) == "" {
				t.Errorf("%s: hiányzik a(z) %q szöveg: %v", where, l, x)
			}
		}
	}
	prev := ""
	for _, w := range f.Weeks {
		from, ok1 := day(w.From)
		to, ok2 := day(w.To)
		if !ok1 || !ok2 || to.Before(from) || to.Sub(from) > 5*24*time.Hour {
			t.Errorf("hét %s–%s: rossz dátum", w.From, w.To)
			continue
		}
		if w.From <= prev {
			t.Errorf("hét %s: a hetek legyenek időrendben, átfedés nélkül", w.From)
		}
		prev = w.To
		if show := showTime(w, from); !show.Before(from) || from.Sub(show) > 14*24*time.Hour {
			t.Errorf("hét %s: a megjelenés ideje (%s) nem a hét elé esik", w.From, w.ShowFrom)
		}
		if w.Two < 1000 || w.Three <= w.Two || w.Three > 10000 {
			t.Errorf("hét %s: gyanús árak: %d / %d", w.From, w.Two, w.Three)
		}
		last := ""
		for _, d := range w.Days {
			dt, ok := day(d.Date)
			if !ok || d.Date <= last || d.Date < w.From || d.Date > w.To || dt.Weekday() == time.Saturday || dt.Weekday() == time.Sunday {
				t.Errorf("hét %s: rossz nap: %q", w.From, d.Date)
			}
			last = d.Date
			if len(d.Soups) < 1 || len(d.Mains) < 1 || len(d.Mains) > 4 {
				t.Errorf("%s: %d leves, %d főétel", d.Date, len(d.Soups), len(d.Mains))
			}
			for _, x := range append(append([]L10n{}, d.Soups...), d.Mains...) {
				full(d.Date, x)
			}
			if d.Dessert != nil {
				full(d.Date+" desszert", d.Dessert)
			}
		}
	}
	for _, e := range f.Events {
		if _, ok := day(e.Date); !ok {
			t.Errorf("%s: rossz dátum: %q", e.ID, e.Date)
		}
		full(e.ID, e.Title)
	}
	if f.Disco != nil {
		for _, p := range f.Disco.Parties {
			if _, ok := day(p.Date); !ok || p.Date > f.Disco.Until {
				t.Errorf("disco %s: rossz dátum (%q), vagy a Disco vége (%s) előbb van", p.ID, p.Date, f.Disco.Until)
			}
			full("disco "+p.ID, p.Title)
			if _, _, ok := partyWindow(p.Date, p.OpenFrom, p.OpenTo); !ok {
				t.Errorf("disco %s: hibás kezdés vagy vége (%q–%q), így kell: 20:00", p.ID, p.OpenFrom, p.OpenTo)
			}
			if p.Event != "" && !strings.HasPrefix(p.Event, "https://www.facebook.com/events/") {
				t.Errorf("disco %s: hibás Facebook-esemény: %q", p.ID, p.Event)
			}
		}
	}
}

// Minden kép, amire az ajánlatok, az oldal vagy a stílus hivatkozik, tényleg megvan.
func TestReferencedImages(t *testing.T) {
	re := regexp.MustCompile(`/(?:img|fonts)/[A-Za-z0-9_./-]+\.(?:webp|png|jpg|svg|mp4|woff2)`)
	check := func(src string, b []byte) {
		for _, p := range re.FindAllString(string(b), -1) {
			if _, err := os.Stat("site" + p); err != nil {
				t.Errorf("%s: hiányzik: %s", src, p)
			}
		}
	}
	check("ajanlatok.json", offersJSON)
	for _, f := range []string{"site/index.html", "site/app.js", "site/style.css", "site/404.html", "site/offline.html", "site/site.webmanifest", "../rendelesek/web/rendeles.html"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		check(f, b)
	}
	var f offersFile
	json.Unmarshal(offersJSON, &f)
	for _, w := range f.Weeks {
		if w.Img != "" {
			for _, n := range []string{w.Img + ".webp", w.Img + "-m.webp"} {
				if _, err := os.Stat("site/img/" + n); err != nil {
					t.Errorf("hét %s: hiányzik a díszkép: img/%s", w.From, n)
				}
			}
		}
	}
}

// Minden kattintás, amit az oldalak jelentenek, engedélyezett a statisztikában, és van magyar felirata az Irányítópulton.
func TestTrackedEvents(t *testing.T) {
	read := func(f string) string {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	dash := read("../iranyitopult/web/index.html")
	labels := dash[strings.Index(dash, "const EVENTS = {"):]
	labels = labels[:strings.Index(labels, "};")]
	re := regexp.MustCompile(`rack\('ev', ?\{ ?n: ?'(\w+)'`)
	n := 0
	for _, f := range []string{"site/app.js", "../rendelesek/web/rendeles.html"} {
		for _, m := range re.FindAllStringSubmatch(read(f), -1) {
			n++
			if !allowedEvents[m[1]] {
				t.Errorf("%s: a(z) %q kattintás nincs az allowedEvents listában (stats.go), ezért elveszik", f, m[1])
			}
		}
	}
	if n < 20 {
		t.Errorf("csak %d kattintást találtam – a keresés nem jó", n)
	}
	for e := range allowedEvents {
		if !regexp.MustCompile(`\b` + e + `: '`).MatchString(labels) {
			t.Errorf("a(z) %q kattintásnak nincs felirata az Irányítópult EVENTS listájában", e)
		}
	}
}
