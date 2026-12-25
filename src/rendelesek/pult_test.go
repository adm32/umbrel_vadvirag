package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"
)

func pultReq(h http.HandlerFunc, body string) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h(w, httptest.NewRequest("POST", "/", strings.NewReader(body)))
	return w
}

func TestPult(t *testing.T) {
	a := secApp(t)
	a.dataDir = t.TempDir()
	if w := req(a, "GET", "/pult", ""); w.Code != http.StatusSeeOther {
		t.Errorf("belépés nélkül /pult: %d", w.Code)
	}
	for _, p := range []string{"/api/pult/blokk", "/api/pult/italok"} {
		if w := req(a, "POST", p, "{}"); w.Code != 401 {
			t.Errorf("%s belépés nélkül: %d", p, w.Code)
		}
	}
	now := time.Now().UnixMilli()
	sale := func(id string, v int) string {
		return fmt.Sprintf(`{"id":%q,"no":"K-001","b":"Kinti pult","t":%d,"l":[{"n":"Sör","p":890,"q":2},{"n":"Bor","p":400,"q":3,"u":"dl"}],"s":1,"p":"kp","g":5000,"v":%d}`, id, now, v)
	}
	list := func() (out struct {
		Blokkok []pultSale
		Italok  map[string]pultItem
	}) {
		w := httptest.NewRecorder()
		a.handlePult(w, httptest.NewRequest("GET", "/", nil))
		json.Unmarshal(w.Body.Bytes(), &out)
		return
	}
	// a net akadozásakor kétszer elküldött blokk egyszer számít, az összeget a szerver számolja
	for i := 0; i < 2; i++ {
		if w := pultReq(a.handlePultSale, sale("abcdefgh01", 0)); w.Code != 200 {
			t.Fatal(w.Code, w.Body)
		}
	}
	if l := list().Blokkok; len(l) != 1 || l[0].Sum != 2980 || l[0].Got != 5000 {
		t.Fatalf("%+v", l)
	}
	// a sztornót egy későn érkező régi példány nem vonja vissza
	pultReq(a.handlePultSale, sale("abcdefgh01", 1))
	pultReq(a.handlePultSale, sale("abcdefgh01", 0))
	if l := list().Blokkok; l[0].V != 1 {
		t.Error("a sztornó elveszett")
	}
	// törlés, majd visszaállítás: a frissebb változat nyer, a régi példány nem ír felül
	ver := func(v, r int) {
		pultReq(a.handlePultSale, strings.Replace(sale("abcdefgh01", v), `"v":`, fmt.Sprintf(`"r":%d,"v":`, r), 1))
	}
	for _, c := range [][3]int{{2, 1, 2}, {0, 2, 0}, {2, 1, 0}, {2, 3, 2}} {
		ver(c[0], c[1])
		if l := list().Blokkok; len(l) != 1 || l[0].V != c[2] {
			t.Errorf("%v: %+v", c, l)
		}
	}
	for _, bad := range []string{`{`, `{"id":"x"}`, `{"id":"abcdefgh02","l":[]}`, `{"id":"abcdefgh02","l":[{"n":"","p":1,"q":1}]}`, `{"id":"abcdefgh02","l":[{"n":"a","p":-5,"q":1}]}`, `{"id":"../../etc/x","l":[{"n":"a","p":5,"q":1}]}`} {
		if w := pultReq(a.handlePultSale, bad); w.Code != 400 {
			t.Errorf("%s: %d", bad, w.Code)
		}
	}
	// két gép egyszerre ment
	var wg sync.WaitGroup
	for i := 0; i < 60; i++ {
		wg.Add(1)
		go func() { defer wg.Done(); pultReq(a.handlePultSale, sale(fmt.Sprintf("egyszerre%03d", i), 0)) }()
	}
	wg.Wait()
	if n := len(list().Blokkok); n != 61 {
		t.Errorf("%d blokk, várt 61", n)
	}
	// az italok összefésülődnek
	pultReq(a.handlePultItems, `{"Unicum":{"n":"Unicum","p":1200,"c":"Rövid, koktél"}}`)
	pultReq(a.handlePultItems, `{"Vodka":{"n":"Vodka","p":1000,"c":"Rövid, koktél"}}`)
	if it := list().Italok; len(it) != 2 || it["Unicum"].P != 1200 {
		t.Errorf("%+v", it)
	}
	// új gyári listánál a régi italok törlődnek, az eladások maradnak
	n := len(list().Blokkok)
	b, _ := os.ReadFile(a.pultPath())
	os.WriteFile(a.pultPath(), []byte(strings.Replace(string(b), fmt.Sprintf(`"lista":%d`, pultLista), `"lista":1`, 1)), 0o600)
	if l := list(); len(l.Italok) != 0 || len(l.Blokkok) != n {
		t.Errorf("%d ital, %d blokk (várt 0 és %d)", len(l.Italok), len(l.Blokkok), n)
	}
	// sérült adatfájlt nem írunk felül
	os.WriteFile(a.pultPath(), []byte(`{"blokkok":{"a`), 0o600)
	if w := pultReq(a.handlePultSale, sale("abcdefgh09", 0)); w.Code != 500 {
		t.Errorf("sérült fájl: %d", w.Code)
	}
	if b, _ := os.ReadFile(a.pultPath()); string(b) != `{"blokkok":{"a` {
		t.Error("a sérült fájl felülíródott")
	}
}
