package main

import (
	"fmt"
	"strings"
	"testing"
)

// Kívánság pizza: alap + 1–4 feltét az étlap listájából; a konyha a sorban látja a választást.
func TestKivansagPick(t *testing.T) {
	it := menuIdx["pizzak-kivansag-pizza"]
	if it == nil || it.Pick == nil || it.Pick.Max != 4 || len(it.Pick.Bases) != 2 {
		t.Fatalf("a Kívánság pizzán nincs rendes választó: %+v", it)
	}
	a := adventApp(t, "2026-12-15 12:00")
	id, v := "pizzak-kivansag-pizza", "32 cm"

	bad := []publicLine{
		{ID: id, Variant: v, Qty: 1}, // semmi nincs kiválasztva
		{ID: id, Variant: v, Qty: 1, Base: "Fokhagymás alap", Tops: []string{"sonka"}},
		{ID: id, Variant: v, Qty: 1, Base: "Tejfölös alap"},
		{ID: id, Variant: v, Qty: 1, Base: "Tejfölös alap", Tops: []string{"sonka", "gomba", "bacon", "feta", "kukorica"}},
		{ID: id, Variant: v, Qty: 1, Base: "Tejfölös alap", Tops: []string{"sonka", "sonka"}},
		{ID: id, Variant: v, Qty: 1, Base: "Tejfölös alap", Tops: []string{"homár"}},
	}
	for i, l := range bad {
		if w, _ := cart(a, fmt.Sprintf("06 30 111 22%02d", i), l); w.Code != 400 || !strings.Contains(w.Body.String(), "feltét") {
			t.Errorf("%d. rossz választás átment: %d %s", i, w.Code, w.Body.String())
		}
	}

	w, o := cart(a, "06 30 123 4567", publicLine{ID: id, Variant: v, Qty: 2, Base: "Tejfölös alap", Tops: []string{"sonka", "gomba", "feta", "kukorica"}})
	if w.Code != 200 || o == nil {
		t.Fatalf("jó választás nem ment át: %d %s", w.Code, w.Body.String())
	}
	want := "2× Kívánság pizza 32 cm [Tejfölös alap; sonka, gomba, feta, kukorica] – 6 700 Ft"
	if !strings.Contains(o.Items, want) {
		t.Errorf("a konyha nem látja a választást:\n%s\nvárt sor: %s", o.Items, want)
	}
	// a szövegből számolt ár ugyanaz marad
	if r := priceItems(o.Items, o.Created); !r.Exact || r.Food != 6700 {
		t.Errorf("a sor ára nem jön ki pontosan: %+v", r)
	}
}
