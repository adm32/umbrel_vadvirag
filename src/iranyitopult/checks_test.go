package main

import "testing"

// A Kívánság pizza választott feltétei nem bontják szét az ételstatisztikát.
func TestDishName(t *testing.T) {
	for in, want := range map[string]string{
		"Kívánság pizza 32 cm [Tejfölös alap; sonka, gomba]": "Kívánság pizza 32 cm",
		"Extra szósz (ketchup, majonéz, BBQ)":                "Extra szósz (ketchup, majonéz, BBQ)",
		"Pizza Margherita 50 cm":                             "Pizza Margherita 50 cm",
	} {
		if got := dishName(in); got != want {
			t.Errorf("dishName(%q) = %q, várt: %q", in, got, want)
		}
	}
}
