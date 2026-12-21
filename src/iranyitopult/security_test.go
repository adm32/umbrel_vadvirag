package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLockedWithoutLogin(t *testing.T) {
	dataDir = t.TempDir()
	auth = authData{}
	h := secHeaders(requireLogin(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("TITOK")) })))
	do := func(method, path, body string, hdr ...string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for i := 0; i+1 < len(hdr); i += 2 {
			r.Header.Set(hdr[i], hdr[i+1])
		}
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w
	}
	if w := do("POST", "/setup", "jelszo=hosszujelszo&jelszo2=hosszujelszo", "CF-Connecting-IP", "1.2.3.4"); w.Code != 403 || hasPassword() {
		t.Fatalf("az internetről is beállítható az első jelszó: %d", w.Code)
	}
	if do("POST", "/setup", "jelszo=rovid12&jelszo2=rovid12"); hasPassword() {
		t.Fatal("7 karakteres jelszót is elfogadott")
	}
	do("POST", "/setup", "jelszo=hosszujelszo&jelszo2=hosszujelszo")
	if !hasPassword() {
		t.Fatal("a jelszó beállítása nem sikerült")
	}
	for _, p := range []string{"/", "/index.html", "/api/overview", "/api/sessions", "/api/advent-preview", "/barmi"} {
		w := do("GET", p, "")
		if strings.Contains(w.Body.String(), "TITOK") {
			t.Errorf("%s: belépés nélkül is látszik", p)
		}
		if c := w.Header().Get("Content-Security-Policy"); !strings.Contains(c, "'sha256-") || strings.Contains(c, "script-src 'self' 'unsafe-inline'") {
			t.Errorf("%s: CSP %q", p, c)
		}
	}
	if n := strings.Count(pagePolicy, "'sha256-"); n != 3 {
		t.Errorf("%d szkript ujjlenyomata van a szabályban, 3 kell (index, login, setup)", n)
	}
}

func TestAlertItems(t *testing.T) {
	for in, want := range map[string]string{
		"2× Pizza Maffia – 6 200 Ft":                                                                "2× Pizza Maffia – 6 200 Ft",
		"Szabadon leírt rendelés:\nKiss Anna, 06 30 123 4567":                                       "Szabadon leírt rendelés",
		"Szabadon leírt rendelés:\nNapi ajánlat – kedd (dec. 22.), kétfogásos (2 400 Ft)\nLeves: x": "Napi ajánlat – kedd (dec. 22.), kétfogásos (2 400 Ft)",
	} {
		if got := alertItems(in); got != want {
			t.Errorf("%q → %q, várt %q", in, got, want)
		}
	}
}
