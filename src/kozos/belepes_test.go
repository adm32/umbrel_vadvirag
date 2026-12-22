package kozos

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestTOTPVectors(t *testing.T) { // RFC 6238, B melléklet (SHA-1), az utolsó hat számjegy
	secret := b32.EncodeToString([]byte("12345678901234567890"))
	for at, want := range map[int64]string{59: "287082", 1111111109: "081804", 1111111111: "050471", 1234567890: "005924", 2000000000: "279037"} {
		if got := totpCode(secret, at/totpStep); got != want {
			t.Errorf("%d: %s, várt %s", at, got, want)
		}
	}
}

type world struct {
	g      *Gate
	fa     TwoFA
	secret string
	alerts []string
	srv    http.Handler
}

func newWorld() *world {
	failPause = 0
	w := &world{secret: "kulcs-1"}
	w.g = &Gate{App: "Vadvirág Próba", Cookie: "sid",
		Secret: func() string { return w.secret }, CheckPassword: func(p string) bool { return p == "jojelszo" },
		Load: func() TwoFA { return w.fa }, Save: func(t TwoFA) error { w.fa = t; return nil },
		Legacy: func() string { return "regi-" + w.secret }, Rotate: func() error { w.secret += "x"; return nil },
		Alert: func(title, _ string) { w.alerts = append(w.alerts, title) }}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /login", w.g.Login)
	mux.HandleFunc("GET /logout", w.g.Logout)
	mux.HandleFunc("/api/", func(rw http.ResponseWriter, r *http.Request) {
		if !w.g.Authed(r) {
			http.Error(rw, "", 401)
			return
		}
		w.g.API(rw, r)
	})
	w.srv = OwnPagesOnly(mux, nil)
	return w
}

// browser: egy eszköz a sütijeivel; ip üres = helyi hálózat.
type browser struct {
	w   *world
	ip  string
	jar map[string]string
}

func (w *world) device(ip string) *browser { return &browser{w, ip, map[string]string{}} }

func (b *browser) do(method, path, ctype, body string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Header.Set("Content-Type", ctype)
	if b.ip != "" {
		r.Header.Set("CF-Connecting-IP", b.ip)
	}
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	for k, v := range b.jar {
		r.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	rec := httptest.NewRecorder()
	b.w.srv.ServeHTTP(rec, r)
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.jar, c.Name)
		} else {
			b.jar[c.Name] = c.Value
		}
	}
	return rec
}

func (b *browser) form(kv ...string) string {
	v := url.Values{}
	for i := 0; i < len(kv); i += 2 {
		v.Set(kv[i], kv[i+1])
	}
	return b.do("POST", "/login", "application/x-www-form-urlencoded", v.Encode()).Header().Get("Location")
}

func (b *browser) in() bool { return b.do("GET", "/api/2fa", "", "").Code == 200 }

func (b *browser) api(t *testing.T, path, body string) map[string]any {
	t.Helper()
	w := b.do("POST", "/api/2fa"+path, "application/json", body)
	var out map[string]any
	json.Unmarshal(w.Body.Bytes(), &out)
	if out == nil {
		out = map[string]any{}
	}
	out["_"] = w.Code
	return out
}

// enable: bekapcsolja a kétlépcsős belépést, visszaadja a kulcsot és a tartalék kódokat.
func (b *browser) enable(t *testing.T) (string, []any) {
	t.Helper()
	if d := b.api(t, "/start", `{"password":"rossz"}`); d["_"] != 403 {
		t.Fatalf("rossz jelszóval is indul: %v", d)
	}
	d := b.api(t, "/start", `{"password":"jojelszo"}`)
	secret, _ := d["secret"].(string)
	if !strings.HasPrefix(d["qr"].(string), "data:image/png;base64,") || !strings.Contains(d["uri"].(string), secret) || b.w.fa.On() {
		t.Fatalf("indítás: %v", d)
	}
	if d := b.api(t, "/on", `{"code":"000000x"}`); d["_"] != 403 || b.w.fa.On() {
		t.Fatalf("rossz kóddal is bekapcsolt: %v", d)
	}
	d = b.api(t, "/on", `{"code":"`+totpCode(secret, time.Now().Unix()/totpStep)+`"}`)
	codes, _ := d["codes"].([]any)
	if d["_"] != 200 || len(codes) != backupCodes || !b.w.fa.On() {
		t.Fatalf("bekapcsolás: %v", d)
	}
	return secret, codes
}

func TestTwoStep(t *testing.T) {
	w := newWorld()
	home := w.device("")
	if home.form("jelszo", "jojelszo") != "/" || !home.in() {
		t.Fatal("sima belépés")
	}
	kitchen := w.device("198.51.100.1")
	kitchen.form("jelszo", "jojelszo")
	secret, codes := home.enable(t)
	if !kitchen.in() {
		t.Error("a bekapcsolás kiléptette a konyhát")
	}

	// új eszköz az internetről: a jelszó magában kevés
	b := w.device("203.0.113.5")
	if b.form("kod", codes[0].(string)); b.in() {
		t.Fatal("jelszó nélkül, csak kóddal is beenged")
	}
	b.form("jelszo", "jojelszo")
	if b.in() || !w.g.NeedsCode(reqWith(b)) {
		t.Fatal("a jelszó után kódot kell kérnie")
	}
	if b.form("kod", "123") != "/?hiba=3" || b.in() {
		t.Fatal("rossz kód")
	}
	next := totpCode(secret, w.g.lastStep+1) // a bekapcsoláskor használt kód már nem jó
	if used := totpCode(secret, w.g.lastStep); used != next && b.form("kod", used) == "/" {
		t.Error("egy kód kétszer is jó")
	}
	if b.form("kod", next[:3]+" "+next[3:], "megjegyez", "1") != "/" || !b.in() {
		t.Fatal("jó kóddal nem enged be")
	}
	// megjegyzett eszköz: kilépés után elég a jelszó
	b.do("GET", "/logout", "", "")
	if b.in() {
		t.Error("kilépés")
	}
	if b.form("jelszo", "jojelszo"); !b.in() {
		t.Error("megjegyzett eszközön is kéri a kódot")
	}

	// tartalék kód: egyszer jó; „ne jegyezd meg” után legközelebb megint kell kód
	c := w.device("203.0.113.6")
	c.form("jelszo", "jojelszo")
	if c.form("kod", codes[1].(string)); !c.in() || len(w.fa.Codes) != backupCodes-1 {
		t.Error("tartalék kód")
	}
	c.do("GET", "/logout", "", "")
	c.form("jelszo", "jojelszo")
	if c.in() {
		t.Error("nem megjegyzett eszközön nem kért kódot")
	}
	if c.form("kod", codes[1].(string)); c.in() {
		t.Error("a tartalék kód kétszer is jó")
	}

	// otthonról elég a jelszó
	if h := w.device(""); h.form("jelszo", "jojelszo") != "/" || !h.in() {
		t.Error("a helyi hálózatról is kódot kér")
	}
	// mások kiléptetése
	b.api(t, "/logout-others", "{}")
	if !b.in() || home.in() || kitchen.in() {
		t.Error("kiléptetés: ez maradjon bent, a többi ne")
	}
	if home.form("jelszo", "jojelszo"); !home.in() {
		t.Error("újra belépés")
	}
	// kikapcsolás az internetről csak kóddal
	if d := b.api(t, "/off", `{"password":"jojelszo"}`); d["_"] != 403 || !w.fa.On() {
		t.Errorf("kód nélkül is kikapcsolt: %v", d)
	}
	if d := home.api(t, "/off", `{"password":"jojelszo"}`); d["_"] != 200 || w.fa.On() {
		t.Errorf("otthonról nem kapcsolható ki: %v", d)
	}
	if len(w.alerts) != 3 { // konyha, b, c: az internetről, először; a helyi hálózatról nem szól
		t.Errorf("értesítések: %q", w.alerts)
	}
}

func reqWith(b *browser) *http.Request {
	r := httptest.NewRequest("GET", "/", nil)
	for k, v := range b.jar {
		r.AddCookie(&http.Cookie{Name: k, Value: v})
	}
	return r
}

// Egy támadó nem zárhatja ki a konyhát, és sok címről sem próbálkozhat korlátlanul.
func TestTryLimits(t *testing.T) {
	w := newWorld()
	kitchen := w.device("198.51.100.1")
	kitchen.form("jelszo", "jojelszo")
	kitchen.do("GET", "/logout", "", "")
	n := 0
	for i := 0; i < 20; i++ {
		if w.device("203.0.113.7").form("jelszo", "talalgatas") == "/?hiba=1" {
			n++
		}
	}
	if n != perAddr {
		t.Errorf("egy címről %d próba, várt %d", n, perAddr)
	}
	if w.device("203.0.113.7").form("jelszo", "jojelszo") != "/?hiba=2" {
		t.Error("a letiltott cím jó jelszóval sem léphet be")
	}
	if d := w.device("203.0.113.8"); d.form("jelszo", "jojelszo") != "/" {
		t.Error("más cím nem lehet letiltva")
	}
	for i := 0; i < 200; i++ {
		if w.device("2001:db8:"+string("abcdef"[i%6])+string("0123456789"[i%10])+string("0123456789"[i/10%10])+"::1").form("jelszo", "talalgatas") == "/?hiba=1" {
			n++
		}
	}
	if n != allUnknown {
		t.Errorf("sok címről összesen %d próba, várt %d", n, allUnknown)
	}
	if kitchen.form("jelszo", "jojelszo") != "/" || !kitchen.in() {
		t.Error("a támadás kizárta az ismert eszközt")
	}
	if h := w.device(""); h.form("jelszo", "jojelszo") != "/" {
		t.Error("a támadás kizárta a helyi hálózatot")
	}
}

func TestCodeAlert(t *testing.T) {
	w := newWorld()
	home := w.device("")
	home.form("jelszo", "jojelszo")
	home.enable(t)
	for i := 0; i < 7; i++ {
		b := w.device("203.0.113.9")
		b.form("jelszo", "jojelszo")
		b.form("kod", "12345")
	}
	if len(w.alerts) != 1 || !strings.Contains(w.alerts[0], "tudja a jelszót") {
		t.Errorf("értesítések: %q", w.alerts)
	}
}

func TestForgedAndOldCookies(t *testing.T) {
	w := newWorld()
	b := w.device("203.0.113.5")
	b.jar["sid"] = "regi-kulcs-1" // a frissítés előtti süti jó, és újra cserélődik
	if !b.in() {
		t.Fatal("a régi belépés elveszett")
	}
	r, rec := reqWith(b), httptest.NewRecorder()
	w.g.Renew(rec, r)
	if len(rec.Result().Cookies()) != 2 {
		t.Error("a régi süti nem cserélődött le")
	}
	far := time.Now().Add(time.Hour)
	for name, tok := range map[string]string{
		"más kulcs":        sign("masik", kindSession, "x", far),
		"lejárt":           sign(w.secret, kindSession, "x", time.Now().Add(-time.Second)),
		"eszköz süti":      sign(w.secret, kindTrusted, "x", far),
		"lépés süti":       sign(w.secret, kindStep, "x", far),
		"átírt lejárat":    strings.Replace(sign(w.secret, kindSession, "x", far), "be.1", "be.9", 1),
		"üres":             "",
		"aláírás nélkül":   "be.9999999999.x.",
		"üres kulcs, régi": "regi-",
	} {
		b.jar["sid"] = tok
		if b.in() {
			t.Errorf("%s: beengedte", name)
		}
	}
	old := legacyUntil
	legacyUntil = time.Now().Add(-time.Hour)
	b.jar["sid"] = "regi-kulcs-1"
	if b.in() {
		t.Error("a régi süti a határidő után is jó")
	}
	legacyUntil = old
}

func TestOwnPagesOnly(t *testing.T) {
	w := newWorld()
	b := w.device("203.0.113.5")
	b.form("jelszo", "jojelszo")
	for site, want := range map[string]int{"same-site": 403, "cross-site": 403, "same-origin": 200, "none": 200, "": 200} {
		if c := b.do("POST", "/api/2fa/logout-others", "text/plain", "{}", "Sec-Fetch-Site", site).Code; c != want {
			t.Errorf("%q: %d, várt %d", site, c, want)
		}
	}
}

func TestPageStep(t *testing.T) {
	w := newWorld()
	w.fa = TwoFA{Secret: newTOTPSecret()}
	html := []byte(`<body data-lepes="jelszo">`)
	b := w.device("203.0.113.5")
	if string(w.g.Page(reqWith(b), html)) != string(html) {
		t.Error("jelszó nélkül a kódot kéri")
	}
	b.form("jelszo", "jojelszo")
	if !strings.Contains(string(w.g.Page(reqWith(b), html)), `"kod"`) {
		t.Error("nem a kódot kéri")
	}
}
