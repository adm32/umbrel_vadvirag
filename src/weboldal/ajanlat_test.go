package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
	"time"
)

// offers2026: a megjelenítés szabályait a 2026-os ajánlatok változatlan másolatán ellenőrizzük, így az élő
// ajanlatok.json hetente szabadon változhat. (Az élő adatokat az ajanlat_elo_test.go nézi át.)
func offers2026(t *testing.T) {
	t.Helper()
	b, err := os.ReadFile("testdata/ajanlatok-2026.json")
	if err != nil {
		t.Fatal(err)
	}
	var f offersFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	old := offers
	offers = f
	t.Cleanup(func() { offers = old })
}

func TestOffersVisibility(t *testing.T) {
	offers2026(t)
	at := func(s string) map[string]any {
		tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ)
		return activeOffers(tm)
	}
	cases := []struct {
		when            string
		weekend, weekly bool
		upcoming        bool
	}{
		{"2026-10-22 12:00", false, false, false},
		{"2026-10-23 08:00", false, true, true},
		{"2026-10-24 18:00", false, true, true},
		{"2026-10-25 23:59", false, true, true},
		{"2026-10-26 00:01", false, true, false}, // hétfőtől nincs hétvégi ajánlat
		{"2026-10-30 14:59", false, true, false},
		{"2026-10-30 15:00", false, true, true}, // péntek 15:00-tól a jövő heti menü
		{"2026-10-31 09:00", false, true, true},
		{"2026-11-02 10:00", false, true, false},
		{"2026-11-06 14:59", false, true, false},
		{"2026-11-06 15:00", false, true, true}, // péntek 15:00-tól a nov. 9–13. heti menü
		{"2026-11-06 23:59", false, true, true},
		{"2026-11-07 09:00", true, true, true}, // hétvégi ajánlat nov. 7–8.
		{"2026-11-08 20:00", true, true, true},
		{"2026-11-09 00:01", false, true, false},
		{"2026-11-10 10:00", false, true, false},
		{"2026-11-13 14:59", false, true, false},
		{"2026-11-13 15:00", false, true, true}, // péntek 15:00-tól a nov. 16–20. heti menü
		{"2026-11-17 10:00", false, true, false},
		{"2026-11-20 14:59", false, true, false},
		{"2026-11-20 15:00", false, true, true}, // péntek 15:00-tól a nov. 23–27. heti menü
		{"2026-11-21 09:00", false, true, true},
		{"2026-11-25 12:00", false, true, false},
		{"2026-11-27 14:59", false, true, false},
		{"2026-11-27 15:00", false, true, true}, // péntek 15:00-tól a nov. 30 – dec. 4. heti menü
		{"2026-11-29 19:00", false, true, true},
		{"2026-12-02 12:00", false, true, false},
		{"2026-12-04 14:59", false, true, false},
		{"2026-12-04 15:00", false, true, true}, // péntek 15:00-tól a dec. 7–11. heti menü
		{"2026-12-05 09:00", false, true, true},
		{"2026-12-09 12:00", false, true, false},
		{"2026-12-11 14:59", false, true, false},
		{"2026-12-11 15:00", false, true, true}, // péntek 15:00-tól a dec. 14–18. heti menü
		{"2026-12-12 09:00", false, true, true},
		{"2026-12-16 12:00", false, true, false},
		{"2026-12-18 14:59", false, true, false},
		{"2026-12-18 15:00", false, true, true}, // péntek 15:00-tól a dec. 21–23. heti menü
		{"2026-12-19 09:00", false, true, true},
		{"2026-12-23 12:00", false, true, false},
		{"2026-12-24 09:00", false, false, false}, // karácsony: nincs napi menü
	}
	for _, c := range cases {
		o := at(c.when)
		_, we := o["weekend"]
		wk, wl := o["weekly"]
		if we != c.weekend || wl != c.weekly {
			t.Errorf("%s: weekend=%v weekly=%v", c.when, we, wl)
		}
		if wl && wk.(weeklyMenu).Upcoming != c.upcoming {
			t.Errorf("%s: upcoming wrong", c.when)
		}
	}
	if o := at("2026-11-07 18:00"); o["weekend"].(weekendOffer).DaysLeft != 1 {
		t.Error("days left on Saturday should be 1")
	}
	if len(offers.Weeks) < 2 || len(offers.Weeks[1].Days) != 5 || offers.Weekend.Price != 4500 {
		t.Error("data not loaded")
	}
	if w := at("2026-10-30 15:00")["weekly"].(weeklyMenu); w.From != "2026-11-02" || w.Days[0].Dessert["hu"] == "" {
		t.Errorf("wrong week after the switch: %s", w.From)
	}
	if w := at("2026-10-30 14:00")["weekly"].(weeklyMenu); w.From != "2026-10-26" {
		t.Errorf("wrong week before the switch: %s", w.From)
	}
	for _, w := range offers.Weeks {
		for _, d := range w.Days {
			for _, x := range append(append(d.Soups, d.Mains...), d.Dessert) {
				if x == nil && d.Dessert == nil {
					continue
				}
				if x["hu"] == "" || x["en"] == "" || x["de"] == "" {
					t.Errorf("%s: missing translation %v", d.Date, x)
				}
			}
		}
	}
}

func TestSeasonsAndSwitches(t *testing.T) {
	offers2026(t)
	at := func(s string) time.Time { tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ); return tm }
	for when, want := range map[string]string{
		"2026-08-31 23:59": "base", "2026-09-01 00:00": "autumn", "2026-11-30 22:00": "autumn", "2026-12-01 00:01": "winter",
		"2026-12-15 23:00": "winter", "2026-12-16 08:00": "christmas", "2026-12-23 00:00": "christmas2", "2026-12-25 23:59": "christmas2",
		"2026-12-26 10:00": "christmas", "2026-12-30 23:00": "christmas", "2026-12-31 00:00": "newyear", "2027-01-02 23:59": "newyear",
		"2027-01-03 00:00": "winter", "2027-02-28 12:00": "winter", "2027-03-01 00:00": "base",
	} {
		if got := autoSeason(at(when)); got != want {
			t.Errorf("%s: %s, want %s", when, got, want)
		}
	}
	ch := seasonChanges(at("2026-11-29 12:00"), 6)
	if len(ch) != 6 || ch[0].At != "2026-12-01" || ch[1].Key != "christmas" || ch[2].At != "2026-12-23" || ch[4].Key != "newyear" || ch[5].At != "2027-01-03" {
		t.Errorf("changes: %+v", ch)
	}
	// kézi téma: csak az adott automatikus szakaszban érvényes
	sw = Switches{Season: "winter", SeasonFor: "autumn"}
	if s, _, m := currentSeason(at("2026-11-02 12:00")); s != "winter" || !m {
		t.Error("manual season not applied")
	}
	if s, _, m := currentSeason(at("2026-12-02 12:00")); s != "winter" || m {
		t.Error("manual season should expire at the next change")
	}
	// jövő heti menü előrehozása, hétvégi ajánlat elrejtése
	sw = Switches{WeekNow: "2026-11-02"}
	if w := activeOffers(at("2026-10-27 10:00"))["weekly"].(weeklyMenu); w.From != "2026-11-02" || !w.Upcoming {
		t.Errorf("week_now: %s", w.From)
	}
	sw = Switches{WeeklyHidden: "2026-10-26"}
	if _, ok := activeOffers(at("2026-10-27 10:00"))["weekly"]; ok {
		t.Error("hidden week still shown")
	}
	sw = Switches{WeekendHidden: offers.Weekend.From}
	if _, ok := activeOffers(at("2026-10-24 10:00"))["weekend"]; ok {
		t.Error("hidden weekend still shown")
	}
	sw = Switches{}
}

func TestEvents(t *testing.T) {
	offers2026(t)
	// a lezajlott bál és Mikulás adatai mintának a testdata-ban maradtak (az élő ajanlatok.json-ból kikerültek)
	b, err := os.ReadFile("testdata/esemenyek-pelda.json")
	if err != nil {
		t.Fatal(err)
	}
	var sample []event
	if err := json.Unmarshal(b, &sample); err != nil {
		t.Fatal(err)
	}
	old := offers.Events
	offers.Events = sample
	defer func() { offers.Events = old }()
	at := func(s string) []event {
		tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ)
		e, _ := activeOffers(tm)["events"].([]event)
		return e
	}
	for s, want := range map[string]int{"2026-11-12 23:59": 0, "2026-11-13 00:00": 1, "2026-11-21 23:00": 1, "2026-11-22 00:00": 0,
		"2026-11-25 23:59": 0, "2026-11-26 00:00": 1, "2026-12-05 23:00": 1, "2026-12-06 00:00": 0} {
		if got := len(at(s)); got != want {
			t.Errorf("%s: %d events", s, got)
		}
	}
	e := at("2026-11-15 12:00")[0]
	if e.DaysLeft != 6 || e.Title["hu"] != "Erzsébet – Katalin napi Bál" || len(e.Entry) != 3 || e.Entry[0].Price != 29500 || e.Entry[2].Price != 3000 || e.Platter == nil || len(e.Platter.Groups) != 5 || e.Platter.Groups[1].Items[2]["hu"] != "Tanyasi töltött csirkecomb" {
		t.Errorf("wrong event: %+v", e)
	}
	if at("2026-11-21 10:00")[0].DaysLeft != 0 {
		t.Error("days left on the day should be 0")
	}
	m := at("2026-11-26 15:00")[0]
	if m.ID != "mikulas-2026" || m.DaysLeft != 9 || m.Time != "18:00" || len(m.Facts) != 6 || len(m.Entry) != 1 || m.Entry[0].Price != 0 ||
		m.Book["hu"] != "Jelentkezem" || !m.NoWheel || m.ArtW != 480 || m.Msg["hu"] == "" || m.HeroSub["en"] == "" {
		t.Errorf("wrong Mikulás event: %+v", m)
	}
}

func TestWeekFixes(t *testing.T) {
	offers2026(t)
	tm, _ := time.ParseInLocation("2006-01-02 15:04", "2026-11-17 10:00", budapestTZ)
	w := activeOffers(tm)["weekly"].(weeklyMenu)
	if w.Days[1].Mains[0]["hu"] != "Rántott csirkemáj és gomba, kukoricás rizs" || w.Days[4].Dessert["hu"] != "Krumplis nudli édes morzsával, sárgabaracklekvár" {
		t.Errorf("menu fix missing: %q / %q", w.Days[1].Mains[0]["hu"], w.Days[4].Dessert["hu"])
	}
}

func TestHoliday(t *testing.T) {
	offers2026(t)
	at := func(s string) map[string]any {
		tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ)
		return activeOffers(tm)
	}
	if _, ok := at("2026-11-25 20:00")["holiday"]; ok {
		t.Error("a karácsonyi ajánlat nov. 26. előtt nem látszik")
	}
	o, ok := at("2026-12-10 12:00")["holiday"]
	if !ok {
		t.Fatal("a karácsonyi ajánlatnak decemberben látszania kell")
	}
	h := o.(*holidayOffer)
	if len(h.Platters) != 4 || h.Platters[1].P4 != 23800 || len(h.Classics) != 2 || len(h.Preorder) != 5 || h.Special == nil || h.Special.Price != 5950 {
		t.Errorf("hiányos adat: %+v", h)
	}
	for _, p := range h.Preorder {
		if p.Name["en"] == "" || p.Name["de"] == "" || p.Price == 0 {
			t.Errorf("fordítás vagy ár hiányzik: %v", p.Name)
		}
	}
	if _, ok := at("2026-12-26 09:00")["holiday"]; ok {
		t.Error("karácsony után el kell tűnnie")
	}
}

func TestDisco(t *testing.T) {
	offers2026(t)
	at := func(s string) (discoOffer, bool) {
		tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ)
		d, ok := activeOffers(tm)["disco"].(discoOffer)
		return d, ok
	}
	if _, ok := at("2026-11-25 23:00"); ok {
		t.Error("disco shown too early")
	}
	d, ok := at("2026-11-27 12:00")
	if !ok || len(d.Parties) != 2 || d.Parties[0].Star != "Rony" || d.Parties[1].Date != "2026-12-31" || d.Parties[0].DaysLeft != 28 {
		t.Errorf("wrong disco: %+v", d)
	}
	for _, p := range d.Parties {
		if !strings.HasPrefix(p.Event, "https://www.facebook.com/events/") {
			t.Errorf("%s: hiányzik vagy hibás a Facebook-esemény címe: %q", p.Star, p.Event)
		}
	}
	if d, ok := at("2026-12-26 10:00"); !ok || len(d.Parties) != 1 || d.Parties[0].Star != "Mr. Rick" {
		t.Errorf("after Christmas only Mr. Rick should stay: %+v", d)
	}
	if d, ok := at("2027-01-01 00:10"); !ok || len(d.Parties) != 1 || d.Parties[0].DaysLeft != 0 {
		t.Errorf("szilveszter éjjel még tart a buli: %+v", d)
	}
	if _, ok := at("2027-01-01 03:01"); ok {
		t.Error("disco shown after the New Year's party")
	}
}

func TestPartyNow(t *testing.T) {
	offers2026(t)
	at := func(s string) *partyNow {
		tm, _ := time.ParseInLocation("2006-01-02 15:04", s, budapestTZ)
		return partyAt(tm)
	}
	for s, want := range map[string][2]int{"2026-12-25 12:00": {480, 900}, "2026-12-25 20:50": {-50, 370}, "2026-12-26 02:59": {-419, 1}} {
		if p := at(s); p == nil || p.StartsIn != want[0] || p.EndsIn != want[1] || p.To != "03:00" {
			t.Errorf("%s: %+v, várt %v", s, p, want)
		}
	}
	for _, s := range []string{"2026-12-24 23:59", "2026-12-26 03:00", "2026-12-26 20:30", "2027-01-01 12:00"} {
		if p := at(s); p != nil {
			t.Errorf("%s: nincs buli, mégis: %+v", s, p)
		}
	}
	if _, end, ok := partyWindow("2026-11-21", "18:00", "23:30"); !ok || end.Day() != 21 {
		t.Errorf("éjfél előtti vége: %v", end)
	}
	if _, _, ok := partyWindow("2026-11-21", "este", ""); ok {
		t.Error("a hibás időpont átcsúszott")
	}
}

// A most élő fájl szilveszteri ajánlata: dec. 30–31-én látszik, minden ár és fordítás megvan.
func TestNewYearOffer(t *testing.T) {
	b, err := os.ReadFile("ajanlatok.json")
	if err != nil {
		t.Fatal(err)
	}
	var f offersFile
	if err := json.Unmarshal(b, &f); err != nil {
		t.Fatal(err)
	}
	h := f.Holiday
	if h == nil || h.Kind != "newyear" {
		t.Skip("most nincs szilveszteri ajánlat")
	}
	if len(h.Platters) != 2 || h.Platters[0].P1 != 11900 || h.Platters[1].P1 != 13500 {
		t.Errorf("rossz ár: %+v", h.Platters)
	}
	all := []L10n{h.Title, h.When, h.Tag, h.Sum, h.OrderNote, h.Platters[1].Extra}
	for _, p := range h.Platters {
		all = append(append(append(all, p.Name, p.Serves, p.SideLabel), p.Items...), p.Sides...)
	}
	for _, x := range all {
		if x["hu"] == "" || x["en"] == "" || x["de"] == "" {
			t.Errorf("hiányzó fordítás: %v", x)
		}
	}
}
