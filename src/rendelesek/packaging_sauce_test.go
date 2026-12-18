package main

import (
	"testing"
	"time"
)

// Szószos doboz (100 Ft) és a 250 Ft-os pizzadoboz – a régi rendeléseknél a régi árak maradnak.
func TestSauceBox(t *testing.T) {
	sec := map[string]string{}
	for _, s := range menuSections {
		for _, it := range s.Items {
			sec[it.ID] = s.ID
		}
	}
	at := func(id, v string) int { return packFor(sec[id], menuIdx[id], v) }
	cases := []struct {
		id, v string
		want  int
	}{
		{"pizzak-pizza-hawaii", "32 cm", 250},
		{"pizzak-pizza-hawaii", "50 cm", 450},
		{"szarny-rantott-csirkemaj-tartarmartassal", "", 300},         // tálca + tartár külön
		{"szarny-gyrostal-hasabburgonyaval-joghurtos-ontet", "", 200}, // rá van öntve
		{"pizzak-pizza-koszoru-sonkas", "", 550},                      // nagy doboz + mártogatós
		{"szoszo-tartarmartas", "", 100},
		{"szoszo-ketchup", "", 100},
		{"burger-extra-szosz-ketchup-majonez-bbq-mezes-chi", "kis tasakos ketchup", 0}, // régi rendelés
		{"burger-extra-szosz-ketchup-majonez-bbq-mezes-chi", "kis tasakos majonéz", 0},
		{"burger-extra-szosz-ketchup-majonez-bbq-mezes-chi", "kis tubusos ketchup", 0}, // 4.9.1 címke
		{"burger-extra-szosz-ketchup-majonez-bbq-mezes-chi", "BBQ (szószos dobozban)", 100},
		{"burger-extra-szosz-ketchup-majonez-bbq-mezes-chi", "házi burgerszósz (szószos dobozban)", 100},
		{"burger-extra-cheddar-sajt", "", 0},
	}
	for _, c := range cases {
		if menuIdx[c.id] == nil {
			t.Fatalf("nincs ilyen étel: %s", c.id)
		}
		if got := at(c.id, c.v); got != c.want {
			t.Errorf("%s %s: %d Ft, várt %d", c.id, c.v, got, c.want)
		}
	}
	old := time.Date(2026, 12, 10, 12, 0, 0, 0, budapest())
	if got := packForAt("pizzak", menuIdx["pizzak-pizza-hawaii"], "32 cm", old); got != 200 {
		t.Errorf("régi pizzadoboz: %d", got)
	}
	if got := packForAt(sec["szarny-rantott-csirkemaj-tartarmartassal"], menuIdx["szarny-rantott-csirkemaj-tartarmartassal"], "", old); got != 200 {
		t.Errorf("régi rendelésnél nincs szószos doboz: %d", got)
	}
}
