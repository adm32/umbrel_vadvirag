package main

import "time"

// priceText: az ételek és a dobozok ára a mai árakkal (csak a tesztekhez).
func priceText(items string) (food, pack int, exact, found bool) {
	r := priceItems(items, time.Time{})
	return r.Food, r.Pack, r.Exact, r.Found
}
