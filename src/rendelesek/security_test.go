package main

import (
	"encoding/json"
	"fmt"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"vadvirag/kozos"
)

func secApp(t *testing.T) *App {
	t.Helper()
	dir := t.TempDir()
	a := newApp(Config{JelszoLenyomat: testHash, Titok: "so", WebhookKulcs: "kulcs", Dijak: defaultFees(), Menetidok: defaultDriveTimes()}, &Store{NextID: 1})
	a.dataDir, a.cfgPath = dir, filepath.Join(dir, "beallitasok.json")
	lim = &limiter{hits: map[string][]time.Time{}}
	rlMu.Lock()
	rlTimes, rlRecent, rlOrders = nil, map[string]time.Time{}, map[string]int{}
	rlMu.Unlock()
	return a
}

func req(a *App, method, path, body string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	a.routes().ServeHTTP(w, r)
	return w
}

// Belépés nélkül egyetlen kezelő-végpont sem adhat adatot, a nyilvános ágon keresztül sem.
func TestStaffRoutesNeedLogin(t *testing.T) {
	a := secApp(t)
	for _, p := range []string{"/api/orders", "/api/messages", "/api/preorders", "/api/blocks", "/api/settings", "/api/backup", "/api/raffle",
		"/api/giveaway", "/api/advent", "/api/advent/code", "/api/push/key", "/api/raffle/preset", "/api/pult"} {
		if w := req(a, "GET", p, ""); w.Code != 401 {
			t.Errorf("GET %s: %d, várt 401", p, w.Code)
		}
	}
	for _, p := range []string{"/api/orders", "/api/orders/1/accept", "/api/orders/1/remove", "/api/orders/1/total", "/api/settings/password", "/api/settings/email",
		"/api/import", "/api/2fa/start", "/api/2fa/on", "/api/2fa/off", "/api/2fa/logout-others", "/api/advent/redeem", "/api/advent/draw", "/api/raffle", "/api/blocks/remove"} {
		if w := req(a, "POST", p, "{}"); w.Code != 401 {
			t.Errorf("POST %s: %d, várt 401", p, w.Code)
		}
	}
	for _, p := range []string{"/api/public/..%2Forders", "/api/public/%2e%2e/orders", "/api/public/../orders", "/dash/info", "/dash/orders"} {
		if w := req(a, "GET", p, ""); w.Code == 200 {
			t.Errorf("GET %s: 200 – nem szabad elérhetőnek lennie", p)
		}
	}
	if w := req(a, "POST", "/webhook/rossz", "{}"); w.Code != 403 {
		t.Errorf("webhook rossz kulccsal: %d", w.Code)
	}
	if w := req(a, "POST", "/api/setup", `{"password":"uj-jelszo-123"}`); w.Code != 409 {
		t.Errorf("setup beállított programon: %d", w.Code)
	}
}

func TestSessionCookie(t *testing.T) {
	a := secApp(t)
	login := func(hdr ...string) string {
		w := req(a, "POST", "/login", "jelszo=titkos-jelszo", append([]string{"Content-Type", "application/x-www-form-urlencoded"}, hdr...)...)
		return w.Header().Get("Set-Cookie")
	}
	c := login()
	if !strings.Contains(c, "HttpOnly") || !strings.Contains(c, "SameSite=Lax") || strings.Contains(c, "Secure") {
		t.Errorf("süti (http): %q", c)
	}
	if c := login("X-Forwarded-Proto", "https"); !strings.Contains(c, "Secure") {
		t.Errorf("süti (https) nem Secure: %q", c)
	}
	sid, _, _ := strings.Cut(strings.TrimPrefix(c, "sid="), ";")
	if w := req(a, "GET", "/api/orders", "", "Cookie", "sid="+sid); w.Code != 200 {
		t.Errorf("belépve: %d", w.Code)
	}
	// a frissítés előtt belépett konyhai eszköz bent marad, és új sütit kap
	if w := req(a, "GET", "/api/orders", "", "Cookie", "sid="+sessionToken("so")); w.Code != 200 || len(w.Result().Cookies()) != 2 {
		t.Errorf("régi süti: %d, %d új süti", w.Code, len(w.Result().Cookies()))
	}
}

// Kétlépcsős belépés: az internet felől a jelszó magában nem elég, a helyi hálózatról igen.
func TestTwoStepLogin(t *testing.T) {
	a := secApp(t)
	a.cfg.Ketlepcsos = kozos.TwoFA{Secret: "GEZDGNBVGY3TQOJQGEZDGNBVGY3TQOJQ"}
	form := []string{"Content-Type", "application/x-www-form-urlencoded"}
	w := req(a, "POST", "/login", "jelszo=titkos-jelszo", append(form, "CF-Connecting-IP", "203.0.113.5")...)
	c := w.Header().Get("Set-Cookie")
	if len(w.Result().Cookies()) != 1 || !strings.HasPrefix(c, "sid_lepes=") {
		t.Fatalf("internetről: %q", w.Result().Cookies())
	}
	step, _, _ := strings.Cut(c, ";")
	if p := req(a, "GET", "/", "", "Cookie", step).Body.String(); !strings.Contains(p, `data-lepes="kod"`) || strings.Contains(p, "openSettings") {
		t.Error("nem a kódot kérő lap jön")
	}
	if w := req(a, "GET", "/api/orders", "", "Cookie", step+"; "+strings.Replace(step, "sid_lepes", "sid", 1)); w.Code != 401 {
		t.Errorf("a kód előtt is lát adatot: %d", w.Code)
	}
	if w := req(a, "POST", "/login", "jelszo=titkos-jelszo", form...); !strings.HasPrefix(w.Header().Get("Set-Cookie"), "sid=") {
		t.Errorf("helyi hálózatról: %q", w.Header().Get("Set-Cookie"))
	}
}

// A mentésfájllal nem lehet belépni, és a visszaállítás nem kapcsolja ki a kétlépcsős belépést.
func TestBackupHasNoLogin(t *testing.T) {
	a := secApp(t)
	a.cfg.Ketlepcsos = kozos.TwoFA{Secret: "KETLEPCSOSTITOK", Codes: []string{"TARTALEK"}}
	a.cfg.Titok = "ALAIROKULCS"
	b := req(a, "GET", "/api/backup", "", "Cookie", "sid="+sessionToken("ALAIROKULCS")).Body.String()
	if !strings.Contains(b, "szallitasi_dijak") {
		t.Fatalf("nem mentés: %.200s", b)
	}
	for _, s := range []string{"titkos-jelszo", "ALAIROKULCS", "KETLEPCSOSTITOK", "TARTALEK"} {
		if strings.Contains(b, s) {
			t.Errorf("a mentésben benne van: %s", s)
		}
	}
	if cfg, _, err := parseImport([]importFile{{"m.json", b}}); err != nil || cfg == nil {
		t.Errorf("a mentés nem olvasható vissza: %v", err)
	}
}

// A rendeléskezelő saját címén küldött hamis fejléccel sem lehet más vendégnek látszani.
func TestForgedClientHeader(t *testing.T) {
	key := func(hdr ...string) string {
		r := httptest.NewRequest("POST", "/api/public/order", nil)
		r.RemoteAddr = "172.18.0.2:4000"
		for i := 0; i+1 < len(hdr); i += 2 {
			r.Header.Set(hdr[i], hdr[i+1])
		}
		return clientKey(r)
	}
	real := key("CF-Connecting-IP", "203.0.113.5")
	if real == "" || key("CF-Connecting-IP", "203.0.113.5", "X-Vadvirag-Client", "1.2.3.4") != real ||
		key("CF-Connecting-IP", "203.0.113.5", "Tailscale-Funnel-Request", "?1", "X-Forwarded-For", "1.2.3.4, 203.0.113.5") != real {
		t.Error("a hamis fejléc új vendégnek látszik")
	}
	if key("X-Vadvirag-Client", "203.0.113.5") != real {
		t.Error("a weboldal által továbbadott cím nem számít")
	}
}

// Más aldomainről (pl. a weboldalról) nem lehet a kezelő nevében kérést küldeni, a vendégek rendelését viszont ez nem érinti.
func TestOtherSiteRequests(t *testing.T) {
	a := secApp(t)
	sid := []string{"Cookie", "sid=" + sessionToken("so"), "Sec-Fetch-Site", "same-site"}
	if w := req(a, "POST", "/api/settings/online", `{"paused":true}`, sid...); w.Code != 403 || a.conf().OnlineSzunetel {
		t.Errorf("más oldalról átállítható: %d", w.Code)
	}
	if w := req(a, "POST", "/api/public/quote", `{}`, "Sec-Fetch-Site", "same-site"); w.Code == 403 {
		t.Error("a vendég kérését is elutasítja")
	}
	h := req(a, "GET", "/", "", "Cf-Visitor", `{"scheme":"https"}`).Header()
	if h.Get("X-Robots-Tag") == "" || h.Get("Strict-Transport-Security") == "" {
		t.Error("hiányzó fejléc a kezelő lapján")
	}
	if req(a, "GET", "/rendeles", "").Header().Get("X-Robots-Tag") != "" {
		t.Error("a rendelőoldalt nem szabad elrejteni a kereső elől")
	}
}

func TestPagePolicy(t *testing.T) {
	a := secApp(t)
	for p, anc := range map[string]string{"/": "'none'", "/rendeles": "'self'"} {
		csp := req(a, "GET", p, "").Header().Get("Content-Security-Policy")
		if !strings.Contains(csp, "frame-ancestors "+anc) || !strings.Contains(csp, "default-src 'self'") {
			t.Errorf("%s: CSP %q", p, csp)
		}
	}
}

// Az árat mindig a szerver számolja: egy átírt kosár nem lehet olcsóbb.
func TestCraftedCart(t *testing.T) {
	const who = `"mode":"pickup","name":"Minta Mari","phone":"06 30 111 22%02d"`
	var plain, sized *MenuItem
	for _, s := range publicMenu {
		for i := range s.Items {
			it := &s.Items[i]
			if it.Pick == nil && len(it.Variants) == 0 && plain == nil {
				plain = it
			}
			if it.Pick == nil && len(it.Variants) > 1 && sized == nil {
				sized = it
			}
		}
	}
	bad := []string{
		`{"id":"nincs-ilyen","qty":1}`,
		fmt.Sprintf(`{"id":%q,"qty":0}`, plain.ID),
		fmt.Sprintf(`{"id":%q,"qty":-3}`, plain.ID),
		fmt.Sprintf(`{"id":%q,"qty":51}`, plain.ID),
		fmt.Sprintf(`{"id":%q,"qty":1}`, sized.ID),
		fmt.Sprintf(`{"id":%q,"variant":"ingyen","qty":1}`, sized.ID),
	}
	for i, l := range bad {
		a := secApp(t)
		w := req(a, "POST", "/api/public/order", fmt.Sprintf(`{"items":[%s],`+who+`}`, l, i))
		if w.Code != 400 || len(a.st.Orders) != 0 {
			t.Errorf("%s: %d, %d rendelés", l, w.Code, len(a.st.Orders))
		}
	}
	a := secApp(t)
	w := req(a, "POST", "/api/public/order", fmt.Sprintf(`{"items":[{"id":%q,"qty":2,"price":1}],"total":1,"gifts":["100 pizza","<b>x</b>"],"advent":"hamis",`+who+`}`, plain.ID, 77))
	if w.Code != 200 {
		t.Fatalf("rendes rendelés: %d %s", w.Code, w.Body)
	}
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	if o := a.st.Orders[0]; o.Total != 2*(plain.Price+plain.Pack) || strings.Contains(o.Items, "100 pizza") || strings.Contains(o.Items, "<b>") {
		t.Errorf("végösszeg %d, várt %d\n%s", o.Total, 2*(plain.Price+plain.Pack), o.Items)
	}
}

// A szabadon írt rendelésben a vendég bármit írhat: a szövegbe írt ár nem számíthat.
func TestCraftedTextPrice(t *testing.T) {
	at := bpTime("2026-12-22 10:00")
	menu := "\nLeves: Húsleves\nFőétel: A) Rántott szelet"
	maffia := priceItems("1× Pizza Maffia 32 cm", at).Food
	for _, c := range []struct {
		text  string
		food  int
		exact bool
	}{
		{"Napi ajánlat – kedd (dec. 22.), kétfogásos (2 400 Ft)" + menu, 2400, true},
		{"Napi ajánlat – kedd (dec. 22.), háromfogásos (3 100 Ft)" + menu, 3100, true},
		{"Napi ajánlat – kedd (dec. 22.), kétfogásos (1 Ft)" + menu, 2400, false},
		{"Napi ajánlat – kedd (dec. 22.), háromfogásos (2 400 Ft)" + menu, 3100, false},
		{"Napi ajánlat – kedd (dec. 22.), kétfogásos" + menu + "\n(100 Ft)", 2400, false},
		{"Hétvégi ajánlat: x (10 Ft)", 4500, false},
		{"1× Pizza Maffia 32 cm – 100 Ft", maffia, false},
		{"1× Pizza Maffia 32 cm – 100 Ft\nCsomagolás (elviteles dobozok) – 0 Ft", maffia, false},
	} {
		r := priceItems(quickPrefix+"\n"+c.text, at)
		if r.Food != c.food || r.Exact != c.exact || r.Pack <= 0 {
			t.Errorf("%q: étel %d (pontos %v, doboz %d), várt %d (%v)\n%q", c.text, r.Food, r.Exact, r.Pack, c.food, c.exact, r.Lines)
		}
	}
	r := priceItems(quickPrefix+"\n1× Pizza Maffia 32 cm\nAdventi kedvezmény (ADV-22222): −10% a burger boxokra – −5 000 Ft", at)
	if r.Food < maffia || r.Exact {
		t.Errorf("beírt kedvezmény: %d, legalább %d kellene", r.Food, maffia)
	}
}

// A hétvégi ajánlat ára a weboldal ajanlatok.json fájljában van; itt is szerepelnie kell (weekendPrices),
// különben a vendég „kb.” árat lát a pontos helyett.
func TestWeekendPriceKnown(t *testing.T) {
	b, err := os.ReadFile("../weboldal/ajanlatok.json")
	if err != nil {
		t.Skip(err)
	}
	var f struct {
		Weekend *struct {
			From, To string
			Price    int
		}
	}
	if err := json.Unmarshal(b, &f); err != nil || f.Weekend == nil {
		return
	}
	if p, _ := weekendAt(bpTime(f.Weekend.From + " 12:00")); p != f.Weekend.Price {
		t.Errorf("a %s-i hétvégi ajánlat ára %d, a pricing.go weekendPrices szerint %d – vedd fel a táblába", f.Weekend.From, f.Weekend.Price, p)
	}
}

// Az értesítés (ntfy) külső szerveren megy át: nem lehet benne név, telefonszám, cím, szabad szöveg.
func TestAlertItems(t *testing.T) {
	day := "Napi ajánlat – kedd (dec. 22.), kétfogásos (2 400 Ft)"
	for in, want := range map[string]string{
		"2× Pizza Maffia – 6 200 Ft":                                   "2× Pizza Maffia – 6 200 Ft",
		quickPrefix + "\nKiss Anna vagyok, 06 30 123 4567, Fő utca 3.": "Szabadon leírt rendelés",
		quickPrefix + "\n" + day + " Kiss Anna\nLeves: Húsleves":       day,
		quickPrefix + "\nNapi ajánlat Kiss Anna részére, Fő utca 3.":   "Szabadon leírt rendelés",
	} {
		if got := alertItems(in); got != want {
			t.Errorf("%q → %q, várt %q", in, got, want)
		}
	}
}

func TestForgetOld(t *testing.T) {
	a := secApp(t)
	now := time.Now()
	mk := func(id int, age time.Duration, src, items string) *Order {
		return &Order{ID: id, Source: src, Created: now.Add(-age), Name: "Kiss Anna", Phone: "06301234567", Email: "a@b.hu", City: "Zalaszentgrót", Street: "Fő u. 3.",
			Items: items, Note: "csengő", Token: "t", Total: 5000, Food: 4700, Pack: 300, Status: StDone, Extra: map[string]string{"Végösszeg": "5 000 Ft", "Adventi ajándék": "ADV-X"}}
	}
	fresh, old, free := mk(1, 399*24*time.Hour, "web", "1× Pizza – 5 000 Ft"), mk(2, 401*24*time.Hour, "web", "1× Pizza – 5 000 Ft"), mk(3, 500*24*time.Hour, "manual", "Kiss Annának 1 pizza")
	a.st.Orders = []*Order{fresh, old, free}
	a.saveMessages([]Message{{ID: 1, At: now.Add(-500 * 24 * time.Hour), Name: "Régi"}, {ID: 2, At: now, Name: "Új"}})
	a.forgetOld(now)
	if fresh.Name == "" || fresh.Phone == "" {
		t.Error("friss rendelés adatai eltűntek")
	}
	b, _ := json.Marshal([]*Order{old, free})
	for _, s := range []string{"Kiss", "0630", "a@b.hu", "Fő u", "csengő", "ADV-X"} {
		if strings.Contains(string(b), s) {
			t.Errorf("maradt személyes adat: %q\n%s", s, b)
		}
	}
	applyPrice(old)
	applyPrice(free)
	if old.Total != 5000 || free.Total != 5000 || old.City == "" || old.Items == oldText || free.Items != oldText {
		t.Errorf("a statisztika sérült: %+v %+v", old, free)
	}
	if ms := a.loadMessages(); len(ms) != 1 || ms[0].Name != "Új" {
		t.Errorf("üzenetek: %+v", ms)
	}
	if forgetOrder(old) || forgetOrder(free) {
		t.Error("másodszorra is változtatott")
	}
}

func TestAdventFilePerYear(t *testing.T) {
	a := secApp(t)
	old := *advent
	defer func() { *advent = old }()
	if filepath.Base(a.adventPath()) != "adventi.json" {
		t.Errorf("2026: %s", a.adventPath())
	}
	advent.ID = "advent-2027"
	if filepath.Base(a.adventPath()) != "adventi-2027.json" {
		t.Errorf("2027: %s", a.adventPath())
	}
}

func TestForgetAdvent(t *testing.T) {
	a := secApp(t)
	d := &adventData{Opens: []AdventOpen{{Tel: "301234567", Day: advent.Days[0].Date, Device: "d"}, {Tel: "301234567", Day: advent.Days[1].Date}},
		Codes:   []AdventCode{{Code: "ADV-22222", Day: advent.Days[0].Date, Tel: "301234567", Name: "Kiss Anna", Phone: "06301234567", Email: "a@b.hu"}},
		Winners: []AdventWinner{{Tel: "301234567", Name: "Kiss Anna", Phone: "06301234567", Email: "a@b.hu", Code: "ADV-22222"}}}
	a.adventSave(d)
	before := a.adventSum(d, bpTime("2027-03-01"))
	a.forgetOld(dayEnd(advent.PrizeUntil).Add(keepAdvent - time.Hour))
	if a.adventLoad().Codes[0].Name == "" {
		t.Fatal("túl korán törölte")
	}
	a.forgetOld(dayEnd(advent.PrizeUntil).Add(keepAdvent + time.Hour))
	raw, _ := os.ReadFile(a.adventPath())
	for _, s := range []string{"301234567", "Kiss", "a@b.hu"} {
		if strings.Contains(string(raw), s) {
			t.Errorf("maradt személyes adat: %q", s)
		}
	}
	if after := a.adventSum(a.adventLoad(), bpTime("2027-03-01")); after.Phones != before.Phones || after.Opens != before.Opens || after.Phones != 1 {
		t.Errorf("a számok változtak: %+v → %+v", before, after)
	}
}

// Az előre mutatott ár ugyanannyi, mint amennyit a rendelés után számolunk, és becsült árat nem mutatunk.
func TestQuoteMatchesOrder(t *testing.T) {
	a := secApp(t)
	text := "Napi ajánlat – " + huDays[time.Now().Weekday()] + " (ma), kétfogásos (2 400 Ft)\nLeves: Húsleves\nFőétel: A) Rántott szelet"
	quote := func(text, mode, city string) (q struct {
		Exact                  bool
		Food, Pack, Fee, Total int
	}) {
		b, _ := json.Marshal(map[string]string{"text": text, "mode": mode, "city": city})
		if err := json.Unmarshal(req(a, "POST", "/api/public/quote", string(b)).Body.Bytes(), &q); err != nil {
			t.Fatal(err)
		}
		return
	}
	for _, c := range []struct{ mode, city string }{{"pickup", ""}, {"delivery", "Kehidakustány"}} {
		q := quote(text, c.mode, c.city)
		o := &Order{Mode: normMode(map[string]string{"pickup": modePickup, "delivery": modeDelivery}[c.mode]), City: c.city, Items: quickPrefix + "\n" + text}
		a.ingest(o)
		if !q.Exact || q.Total != o.Total || q.Food != 2400 || q.Total == 0 {
			t.Errorf("%s: előre %+v, rendelésben %d", c.mode, q, o.Total)
		}
	}
	if q := quote("2 gulyás meg valami finom", "pickup", ""); q.Exact || q.Total != 0 {
		t.Errorf("becsült árat is mutat: %+v", q)
	}
	if len(a.st.Orders) != 2 {
		t.Errorf("az árlekérés rendelést mentett: %d", len(a.st.Orders))
	}
}

func BenchmarkQuote(b *testing.B) {
	text := quickPrefix + "\n" + strings.Repeat("2 adag rántott csirkemell rizzsel és 1 pizza maffia, ", 28)
	for i := 0; i < b.N; i++ {
		priceItems(text, time.Now())
	}
}

var testHash = func() string { c := Config{}; c.setPassword("titkos-jelszo"); return c.JelszoLenyomat }()

// A régi, olvasható jelszóból indításkor lenyomat lesz, a jelszó ugyanaz marad, és újraindításkor sem változik.
func TestPasswordIsHashed(t *testing.T) {
	p := filepath.Join(t.TempDir(), "beallitasok.json")
	if err := os.WriteFile(p, []byte(`{"port":8080,"jelszo":"konyha-jelszo 7","belso_titok":"abc","szallitasi_dijak_verzio":999,"szallitasi_dijak":{"Sénye":1}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	var first string
	for i := 0; i < 3; i++ { // három indítás
		c, err := loadConfig(p)
		if err != nil {
			t.Fatal(err)
		}
		if c.hidePassword() != (i == 0) {
			t.Fatalf("%d. indítás: a lenyomatot csak egyszer kell elkészíteni", i+1)
		}
		if err := saveConfig(p, c); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			first = c.JelszoLenyomat
		}
		if c.JelszoLenyomat != first || c.Titok != "abc" || !c.goodPassword("konyha-jelszo 7") || c.goodPassword("konyha-jelszo 8") || c.goodPassword("") {
			t.Fatalf("%d. indítás: %+v", i+1, c.JelszoLenyomat)
		}
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), "konyha-jelszo") {
			t.Fatal("a jelszó olvasható a fájlban")
		}
		fi, _ := os.Stat(p)
		if fi.Mode().Perm()&0o077 != 0 {
			t.Fatalf("más is olvashatja a beállításokat: %v", fi.Mode())
		}
	}
	if (Config{}).goodPassword("") || (Config{JelszoLenyomat: "1$$"}).goodPassword("x") {
		t.Fatal("üres vagy hibás lenyomat nem engedhet be")
	}
}
