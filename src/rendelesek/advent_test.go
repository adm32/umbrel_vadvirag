package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func adventApp(t *testing.T, at string) *App {
	a := guardApp(t)
	setAdventNow(t, at)
	return a
}

func setAdventNow(t *testing.T, at string) {
	old := adventNow
	tm := bpTime(at)
	adventNow = func() time.Time { return tm }
	t.Cleanup(func() { adventNow = old })
}

func call(a *App, h func(w http.ResponseWriter, r *http.Request), path, ip string, body any) (*httptest.ResponseRecorder, map[string]any) {
	b, _ := json.Marshal(body)
	r := httptest.NewRequest("POST", path, strings.NewReader(string(b)))
	r.RemoteAddr = "172.18.0.5:5555"
	r.Header.Set("X-Vadvirag-Client", ip)
	w := httptest.NewRecorder()
	h(w, r)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	return w, out
}

func openDoor(a *App, phone, device string) (*httptest.ResponseRecorder, map[string]any) {
	return call(a, a.handlePublicAdventOpen, "/api/public/advent/open", "84.1.2.3",
		map[string]string{"name": "Kiss Mária", "phone": phone, "email": "m" + phoneKey(phone) + "@example.com", "device": device})
}

func cart(a *App, phone string, items ...publicLine) (*httptest.ResponseRecorder, *Order) {
	w, out := call(a, a.handlePublicOrder, "/api/public/order", "84.9.9."+phone[len(phone)-1:],
		map[string]any{"items": items, "name": "Kiss Mária", "phone": phone, "mode": "pickup", "payment": "Készpénz"})
	if w.Code != 200 {
		return w, nil
	}
	id := int(out["id"].(float64))
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	return w, a.find(id)
}

// Egy telefonszám naponta egy kódot kap; ugyanarról a böngészőből újra megnézheti, máshonnan nem látja.
func TestAdventOpenOncePerPhone(t *testing.T) {
	a := adventApp(t, "2026-12-16 10:00")
	w, out := openDoor(a, "06 30 123 4567", "dev1")
	if w.Code != 200 || out["code"] == nil {
		t.Fatalf("nyitás: %d %s", w.Code, w.Body)
	}
	code := out["code"].(string)
	if out["until"] != "2026-12-18" {
		t.Errorf("3 napig érvényes (dec. 18. végéig), nem: %v", out["until"])
	}
	_, again := openDoor(a, "+36 30 123 4567", "dev1") // ugyanaz a szám más írásmóddal
	if again["code"] != code {
		t.Errorf("ugyanaz a kód kell: %v", again["code"])
	}
	_, other := openDoor(a, "06301234567", "dev2")
	if other["code"] != nil || other["already"] != true {
		t.Errorf("másik eszközről nem mutatjuk a kódot: %v", other)
	}
	if n := len(a.adventLoad().Codes); n != 1 {
		t.Errorf("%d kód jött létre, 1 kell", n)
	}
	// rossz adatok
	for _, b := range []map[string]string{{"name": "M", "phone": "06301234567", "email": "a@b.hu"}, {"name": "Mari", "phone": "1234", "email": "a@b.hu"}, {"name": "Mari", "phone": "06301234567", "email": "nem-email"}} {
		if w, _ := call(a, a.handlePublicAdventOpen, "/x", "84.1.2.4", b); w.Code != 400 {
			t.Errorf("hibás adat elfogadva: %v → %d", b, w.Code)
		}
	}
}

// Csak a mai ajtó nyitható; a naptár előtt és után semmi.
func TestAdventOnlyToday(t *testing.T) {
	a := adventApp(t, "2026-12-12 10:00") // látszik, de még nincs ajtó
	if w, _ := openDoor(a, "06 30 123 4567", "d"); w.Code != 400 {
		t.Errorf("dec. 12-én nem nyitható ajtó: %d", w.Code)
	}
	setAdventNow(t, "2026-12-22 10:00")
	if w, _ := openDoor(a, "06 30 123 4567", "d"); w.Code != 400 {
		t.Errorf("dec. 22-én már nem: %d", w.Code)
	}
	setAdventNow(t, "2026-12-20 18:01") // vasárnap a sorsolás lezárása után
	if w, _ := openDoor(a, "06 30 123 4567", "d"); w.Code != 400 {
		t.Errorf("a sorsolás lezárása után: %d", w.Code)
	}
}

// Online: magától bekerül, ha teljesül a feltétel; egyszer használható; elutasított rendelés után újra él.
func TestAdventOnlineGift(t *testing.T) {
	a := adventApp(t, "2026-12-16 10:00") // szerda: forró csoki 3000 Ft-tól
	openDoor(a, "06 30 123 4567", "d")
	// 2300 Ft – kevés: nincs ajándék
	_, o := cart(a, "06 30 123 4567", publicLine{ID: "pizzak-pizza-margherita", Variant: "32 cm", Qty: 1})
	if o == nil || strings.Contains(o.Items, "Adventi") {
		t.Fatalf("3000 Ft alatt nem jár: %v", o)
	}
	// másik telefonszámmal nem jár
	_, o = cart(a, "06 70 555 6666", publicLine{ID: "pizzak-pizza-margherita", Variant: "50 cm", Qty: 1})
	if strings.Contains(o.Items, "Adventi") {
		t.Fatal("más telefonszámra nem jár")
	}
	// 4500 Ft + szállítás nélkül: jár, 0 Ft
	_, o = cart(a, "+36301234567", publicLine{ID: "pizzak-pizza-margherita", Variant: "50 cm", Qty: 1})
	if !strings.Contains(o.Items, "Adventi ajándék") || !strings.Contains(o.Items, "Forró csokoládé tejszínhabbal – 0 Ft") || o.Food != 4500 {
		t.Fatalf("jár az ajándék: %q food=%d", o.Items, o.Food)
	}
	if o.Extra["Adventi ajándék"] == "" {
		t.Error("a rendelés adatai között látszódjon a kód")
	}
	first := o.ID
	// ugyanaz a kód másodszor nem
	_, o2 := cart(a, "06 30 123 4567", publicLine{ID: "pizzak-pizza-prosciutto", Variant: "50 cm", Qty: 1})
	if strings.Contains(o2.Items, "Adventi") {
		t.Fatal("egy kód csak egyszer")
	}
	// a konyha elutasítja az első rendelést → a kód újra él
	lim = &limiter{hits: map[string][]time.Time{}}
	a.st.mu.Lock()
	a.find(first).Status = StRejected
	a.find(o2.ID).Status = StDone
	a.st.mu.Unlock()
	_, o3 := cart(a, "06 30 123 4567", publicLine{ID: "pizzak-pizza-salami", Variant: "50 cm", Qty: 1})
	if o3 == nil || !strings.Contains(o3.Items, "Adventi") {
		t.Fatal("elutasított rendelés után újra felhasználható")
	}
}

// Kedd: 10% a burger boxokra (a „Csak burger” nem számít), helyesen levonva.
func TestAdventDiscount(t *testing.T) {
	a := adventApp(t, "2026-12-15 12:00")
	openDoor(a, "06 30 123 4567", "d")
	_, o := cart(a, "06 30 123 4567",
		publicLine{ID: "burger-smash-burger", Variant: "Marha · Box", Qty: 2},         // 7180
		publicLine{ID: "burger-smash-burger", Variant: "Marha · Csak burger", Qty: 1}) // 2890, nem box
	if o == nil {
		t.Fatal("nincs rendelés")
	}
	if !strings.Contains(o.Items, "−718 Ft") || o.Food != 7180+2890-718 {
		t.Fatalf("kedvezmény: %q food=%d", o.Items, o.Food)
	}
}

// Hétfő: mártogatós választható, csak pizzához.
func TestAdventChoice(t *testing.T) {
	a := adventApp(t, "2026-12-14 12:00")
	openDoor(a, "06 30 123 4567", "d")
	_, o := cart(a, "06 30 123 4567", publicLine{ID: "levese-csontleves-zoldseggel-finommetelttel", Qty: 3})
	if strings.Contains(o.Items, "Adventi") {
		t.Fatal("pizza nélkül nem jár")
	}
	w, out := call(a, a.handlePublicOrder, "/api/public/order", "84.9.9.8", map[string]any{
		"items": []publicLine{{ID: "pizzak-pizza-margherita", Variant: "32 cm", Qty: 1}}, "advent": "szoszo-mezes-chili-szosz",
		"name": "Kiss Mária", "phone": "06 30 123 4567", "mode": "pickup", "payment": "Készpénz"})
	if w.Code != 200 {
		t.Fatal(w.Body)
	}
	a.st.mu.Lock()
	o = a.find(int(out["id"].(float64)))
	a.st.mu.Unlock()
	if !strings.Contains(o.Items, "Mézes chili szósz – 0 Ft") {
		t.Fatalf("a választott mártogatós: %q", o.Items)
	}
}

// Szövegesen leadott napi ajánlat: az összeghatáros ajándék jár, ha pontos az ár.
func TestAdventQuick(t *testing.T) {
	setAdventNow(t, "2026-12-16 10:00")
	codes := []AdventCode{{Code: "ADV-AAAAA", Day: "2026-12-16", Tel: "301234567", Until: bpTime("2026-12-19")}}
	o := &Order{Food: 3100}
	if g := adventQuick(codes, o, nil, adventNow()); len(g) != 1 || !strings.Contains(g[0].Line, "Forró csokoládé") {
		t.Fatalf("napi menü 3100 Ft: %v", g)
	}
	o = &Order{Food: 3100, TotalEst: true}
	if g := adventQuick(codes, o, nil, adventNow()); len(g) != 0 {
		t.Fatal("becsült árnál nem jár")
	}
	codes[0].Day = "2026-12-15" // kedd: kedvezmény – szöveges rendelésnél nem
	if g := adventQuick(codes, &Order{Food: 9000}, nil, adventNow()); len(g) != 0 {
		t.Fatal("a burger-kedvezmény csak a kosárban")
	}
	codes[0].Day = "2026-12-18" // péntek: a napi ajánlat is főételnek számít
	if g := adventQuick(codes, &Order{Food: 2400}, nil, adventNow()); len(g) != 1 {
		t.Fatal("pénteken a napi menühöz is jár a gesztenyepüré")
	}
}

// Helyben: beolvasás, jóváhagyás, másodszor már nem; 3 nap után lejár.
func TestAdventRedeem(t *testing.T) {
	a := adventApp(t, "2026-12-16 10:00")
	_, out := openDoor(a, "06 30 123 4567", "d")
	code := out["code"].(string)
	short := strings.ToLower(strings.TrimPrefix(code, "ADV-"))
	r := httptest.NewRequest("GET", "/api/advent/code?c="+short, nil)
	w := httptest.NewRecorder()
	a.handleAdventCode(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"state":"valid"`) {
		t.Fatalf("kisbetűvel, ADV- nélkül is meg kell találni: %d %s", w.Code, w.Body)
	}
	if w, _ := call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": "https://vadviragetterem.com/advent?kod=" + code}); w.Code != 200 {
		t.Fatalf("beváltás: %d %s", w.Code, w.Body)
	}
	if w, out := call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": code}); w.Code != 409 || out["state"] != "used" {
		t.Fatalf("másodszor: %d %v", w.Code, out)
	}
	// online sem jár már
	_, o := cart(a, "06 30 123 4567", publicLine{ID: "pizzak-pizza-margherita", Variant: "50 cm", Qty: 1})
	if strings.Contains(o.Items, "Adventi") {
		t.Fatal("helyben beváltott kód online nem jár")
	}
	// lejárat
	_, out = openDoor(a, "06 70 111 2222", "e")
	setAdventNow(t, "2026-12-19 00:00")
	if w, out := call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": out["code"].(string)}); w.Code != 409 || out["state"] != "expired" {
		t.Fatalf("lejárt: %d %v", w.Code, out)
	}
	if w, _ := call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": "ADV-ZZZZZ"}); w.Code != 404 {
		t.Fatal("kitalált kód")
	}
}

// Sorsolás: 3 nap kell, a lezárás előtt nem indítható, a nyeremény kódja egy hónapig él.
func TestAdventDraw(t *testing.T) {
	a := adventApp(t, "2026-12-14 10:00")
	for i, day := range []string{"2026-12-14 10:00", "2026-12-16 10:00", "2026-12-20 17:59"} {
		setAdventNow(t, day)
		openDoor(a, "06 30 123 4567", "d1") // 3 nap
		if i < 2 {
			openDoor(a, "06 70 111 2222", "d2") // csak 2 nap
		}
	}
	setAdventNow(t, "2026-12-20 18:30")
	openDoor(a, "06 20 999 0000", "d3") // lezárás után: nem számít
	es := adventEntries(a.adventLoad())
	if len(es) != 1 || es[0].Tel != "301234567" {
		t.Fatalf("résztvevők: %+v", es)
	}
	setAdventNow(t, "2026-12-20 17:00")
	if w, _ := call(a, a.handleAdventDraw, "/x", "", nil); w.Code != 400 {
		t.Fatal("18:00 előtt nem sorsolható")
	}
	setAdventNow(t, "2026-12-20 18:05")
	w, out := call(a, a.handleAdventDraw, "/x", "", nil)
	if w.Code != 200 || out["phone"] != "06 30 123 4567" {
		t.Fatalf("sorsolás: %d %s", w.Code, w.Body)
	}
	var prize AdventCode
	for _, c := range a.adventLoad().Codes {
		if c.Prize {
			prize = c
		}
	}
	if !prize.Until.Equal(bpTime("2027-01-21")) {
		t.Errorf("a nyeremény jan. 20. végéig: %v", prize.Until)
	}
	// pótnyertes: nincs több résztvevő
	if w, _ := call(a, a.handleAdventDraw, "/x", "", nil); w.Code != 400 {
		t.Fatal("ugyanaz nem nyerhet kétszer")
	}
	// a nyeremény online rendeléshez nem kerül be automatikusan (helyben, egyeztetve)
	_, o := cart(a, "06 30 123 4567", publicLine{ID: "pizzak-pizza-margherita", Variant: "50 cm", Qty: 1})
	if strings.Contains(o.Items, "Adventi") {
		t.Fatal("a nyeremény nem automatikus")
	}
}

func TestAdventNormCode(t *testing.T) {
	for in, want := range map[string]string{"adv-7k3qm": "ADV-7K3QM", " 7K3QM ": "ADV-7K3QM", "ADV 7K3 QM": "ADV-7K3QM",
		"https://vadviragetterem.com/advent?kod=ADV-7K3QM": "ADV-7K3QM", "": "", "ADV-ABCDEF": "ADV-ABCDEF"} {
		if got := normCode(in); got != want {
			t.Errorf("%q → %q, nem %q", in, got, want)
		}
	}
}

// A kosár előre megmutatja, mi hiányzik az ajándékhoz.
func TestAdventCheckHint(t *testing.T) {
	a := adventApp(t, "2026-12-19 12:00") // szombat: palacsinta 4000 Ft-tól
	openDoor(a, "06 30 123 4567", "d")
	_, out := call(a, a.handlePublicAdventCheck, "/x", "", map[string]any{"phone": "06301234567",
		"items": []publicLine{{ID: "pizzak-pizza-margherita", Variant: "50 cm", Qty: 0}, {ID: "levese-csontleves-zoldseggel-finommetelttel", Qty: 2}}})
	hs, _ := out["hints"].([]any)
	if len(hs) != 1 || !strings.Contains(hs[0].(map[string]any)["text"].(string), "Még 900 Ft") {
		t.Fatalf("hiányzó összeg: %v", out)
	}
}

// Támadások: más számával nyitás új eszközről, a kódok végigpróbálgatása, idegen állapot lekérése,
// egyszerre küldött rendelések, dupla küldés más vendégtől.
func TestAdventAttacks(t *testing.T) {
	a := adventApp(t, "2026-12-14 10:00")
	if _, out := openDoor(a, "06 30 555 1111", "own"); out["code"] == nil {
		t.Fatal("az első nyitás mutassa a kódot")
	}
	setAdventNow(t, "2026-12-15 10:00")
	// támadó: ismeri a számot, saját e-mail-címmel, saját eszközről nyitja ki a keddi ajtót
	_, out := call(a, a.handlePublicAdventOpen, "/x", "84.5.5.5", map[string]string{"name": "Támadó", "phone": "06305551111", "email": "evil@example.com", "device": "evil"})
	if out["code"] != nil {
		t.Errorf("idegen eszköz nem kaphatja meg a kódot: %v", out)
	}
	for _, c := range a.adventLoad().Codes {
		if c.Day == "2026-12-15" && (c.Email != "m305551111@example.com" || c.Device != "") {
			t.Errorf("a kód a régi címre menjen, eszköz nélkül: %+v", c)
		}
	}
	// a /me idegen eszközről semmit sem mutat, a sajátról igen
	if _, me := call(a, a.handlePublicAdventMe, "/x", "84.5.5.5", map[string]string{"phone": "06305551111", "device": "nincs"}); len(me["opened"].([]any)) != 0 || me["email"] != nil {
		t.Errorf("idegen eszköz: %v", me)
	}
	if _, me := call(a, a.handlePublicAdventMe, "/x", "84.5.5.5", map[string]string{"phone": "06305551111", "device": "own"}); len(me["opened"].([]any)) == 0 {
		t.Errorf("saját eszköz: %v", me)
	}
	// QR: a létezést nem árulja el, a szemetet elutasítja
	qr := func(c string) int {
		r := httptest.NewRequest("GET", "/api/public/advent/qr/"+c, nil)
		r.SetPathValue("code", c)
		w := httptest.NewRecorder()
		a.handlePublicAdventQR(w, r)
		return w.Code
	}
	if qr("ADV-ZZZZZ") != 200 || qr("<script>") != 404 {
		t.Errorf("QR: %d %d", qr("ADV-ZZZZZ"), qr("<script>"))
	}
	// három egyszerre küldött rendelés: az ajándék (hétfői mártogatós) csak egyszer jár
	pizza := func(q int) publicLine { return publicLine{ID: "pizzak-pizza-margherita", Variant: "32 cm", Qty: q} }
	done, gifts := make(chan *Order, 3), 0
	for i := 1; i <= 3; i++ {
		go func(q int) {
			w, out := call(a, a.handlePublicOrder, "/api/public/order", "84.9.8."+string(rune('0'+q)),
				map[string]any{"items": []publicLine{pizza(q)}, "name": "Kiss Mária", "phone": "06305551111", "mode": "pickup", "payment": "Készpénz"})
			if w.Code != 200 {
				done <- nil
				return
			}
			a.st.mu.Lock()
			o := *a.find(int(out["id"].(float64)))
			a.st.mu.Unlock()
			done <- &o
		}(i)
	}
	for i := 0; i < 3; i++ {
		if o := <-done; o != nil && strings.Contains(o.Items, "Adventi ajándék") {
			gifts++
		}
	}
	if gifts != 1 {
		t.Errorf("%d rendelés kapta meg ugyanazt az ajándékot", gifts)
	}
	// dupla küldés: ugyanaz a vendég visszakapja a rendelését, más nem kapja meg a tokenjét
	lim = &limiter{hits: map[string][]time.Time{}}
	body := map[string]any{"items": []publicLine{pizza(9)}, "name": "Kiss Mária", "phone": "06 30 777 1234", "mode": "pickup", "payment": "Készpénz"}
	_, first := call(a, a.handlePublicOrder, "/x", "84.7.7.7", body)
	_, again := call(a, a.handlePublicOrder, "/x", "84.7.7.7", body)
	if first["token"] == nil || again["token"] != first["token"] {
		t.Errorf("dupla küldés ugyanattól: %v / %v", first, again)
	}
	if w, other := call(a, a.handlePublicOrder, "/x", "84.6.6.6", body); other["token"] != nil || w.Code != 429 {
		t.Errorf("más vendég megkapta a tokent: %d %v", w.Code, other)
	}
}

// Gyakorló kód és összesítés (személyzet, Irányítópult).
func TestAdventPracticeAndSummary(t *testing.T) {
	a := adventApp(t, "2026-12-14 10:00")
	get := func(c string) adventCodeView {
		r := httptest.NewRequest("GET", "/api/advent/code?c="+c, nil)
		w := httptest.NewRecorder()
		a.handleAdventCode(w, r)
		var v adventCodeView
		json.Unmarshal(w.Body.Bytes(), &v)
		return v
	}
	if v := get("proba"); !v.Practice || v.State != "valid" || v.Gift == "" {
		t.Fatalf("gyakorló kód: %+v", v)
	}
	w, out := call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": "PROBA"})
	if w.Code != 200 || out["practice"] != true || out["state"] != "used" {
		t.Errorf("gyakorló jóváhagyás: %d %v", w.Code, out)
	}
	if v := get("proba"); v.State != "valid" {
		t.Error("a gyakorló kód nem kopik el")
	}
	// két nyitás, egy online beváltás, egy helyben
	_, o1 := openDoor(a, "06 30 444 0001", "d1")
	openDoor(a, "06 30 444 0002", "d2")
	call(a, a.handleAdventRedeem, "/x", "", map[string]string{"code": o1["code"].(string)})
	if _, o := cart(a, "06 30 444 0002", publicLine{ID: "pizzak-pizza-margherita", Variant: "32 cm", Qty: 1}); o == nil || !strings.Contains(o.Items, "Adventi ajándék") {
		t.Fatal("online ajándék")
	}
	adventMu.Lock()
	d := a.adventLoad()
	adventMu.Unlock()
	s := a.adventSum(d, adventNow())
	if s.State != "live" || s.DayNo != 1 || s.Phones != 2 || s.Online != 1 || s.Helyben != 1 || s.Orders != 1 || s.Revenue == 0 || s.Cost == 0 {
		t.Errorf("összesítés: %+v", s)
	}
	setAdventNow(t, "2026-12-07 10:00")
	if s := a.adventSum(d, adventNow()); s.State != "soon" || !adventStaffOn(adventNow()) {
		t.Errorf("indulás előtt: %s", s.State)
	}
	// az Irányítópult nem kap telefonszámot vagy nevet
	b, _ := json.Marshal(a.adventDash())
	if strings.Contains(string(b), "444 000") || strings.Contains(string(b), "Kiss") {
		t.Errorf("személyes adat az Irányítópultnak: %s", b)
	}
}

// Előnézet: csak érvényes kulccsal látszik a jövő, és semmi nem mentődik.
func TestAdventPreview(t *testing.T) {
	a := adventApp(t, "2026-12-07 10:00")
	get := func(q string) map[string]any {
		r := httptest.NewRequest("GET", "/api/public/advent"+q, nil)
		w := httptest.NewRecorder()
		a.handlePublicAdvent(w, r)
		var out map[string]any
		json.Unmarshal(w.Body.Bytes(), &out)
		return out
	}
	if out := get("?elonezet=NEMJOKULCS12345&nap=2026-12-18"); out["active"] != false {
		t.Fatalf("rossz kulccsal: %v", out)
	}
	tok := newPreviewToken()
	out := get("?elonezet=" + tok + "&nap=2026-12-16")
	if out["active"] != true || out["today"] != "2026-12-16" || out["preview"] == nil {
		t.Fatalf("előnézet: %v", out)
	}
	for _, d := range out["days"].([]any) {
		m := d.(map[string]any)
		if (m["date"].(string) <= "2026-12-16") != (m["gift"] != nil) {
			t.Errorf("a %s ajándéka: %v", m["date"], m["gift"])
		}
		if (m["date"].(string) <= "2026-12-16") != (m["art"] != nil) { // a rajz is elárulná az ajándékot
			t.Errorf("a %s rajza: %v", m["date"], m["art"])
		}
	}
	r := httptest.NewRequest("POST", "/api/public/advent/open?elonezet="+tok+"&nap=2026-12-16", strings.NewReader(`{"name":"Teszt","phone":"06301234567","email":"t@example.com"}`))
	w := httptest.NewRecorder()
	a.handlePublicAdventOpen(w, r)
	var op map[string]any
	json.Unmarshal(w.Body.Bytes(), &op)
	if w.Code != 200 || op["code"] == nil || len(op["opened"].([]any)) != 3 || !codeShapeRe.MatchString(op["code"].(string)) {
		t.Errorf("előnézeti nyitás: %d %v", w.Code, op)
	}
	if _, err := os.Stat(a.adventPath()); err == nil {
		t.Error("az előnézet nem menthet")
	}
}

// Minden ajtó rajza (advent.json "art") megvan a weboldalon, különben a kinyitott ajtó üres maradna.
func TestAdventArtFiles(t *testing.T) {
	dir := "../weboldal/site/img/advent/"
	if _, err := os.Stat(dir); err != nil {
		t.Skip("nincs mellette a weboldal")
	}
	for _, d := range advent.Days {
		if d.Art == "" {
			t.Errorf("%s: nincs rajz", d.Date)
		} else if _, err := os.Stat(dir + d.Art + ".webp"); err != nil {
			t.Errorf("%s: hiányzik a rajz: %v", d.Date, err)
		}
	}
}
