package kozos

// Gate: a személyzeti belépés. Első lépés a jelszó, a második (ha be van kapcsolva) egy kód a telefonról.
//
//   - Kódot csak az internet felől kérünk, és egy megjegyzett eszközön csak egyszer. Otthonról (helyi hálózat,
//     Tailscale) elég a jelszó, így egy elveszett telefon miatt nem lehet kizáródni.
//   - A belépés aláírt sütiben marad meg, 90 napig; aki használja, annak magától meghosszabbodik.
//   - A hibás próbákat címenként számoljuk. Az ismert eszközöknek saját keretük van, így egy támadó
//     nem tudja a konyhát kizárni azzal, hogy sokszor próbálkozik.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Gate struct {
	App           string            // a név a hitelesítő appban
	Cookie        string            // a belépés sütije
	Secret        func() string     // aláíró kulcs; ha változik, minden eszköz kilép. Üres: még nincs jelszó.
	CheckPassword func(string) bool // a jelszó ellenőrzése
	Load          func() TwoFA      // a kétlépcsős belépés állapota
	Save          func(TwoFA) error //
	Legacy        func() string     // a 2026 decembere előtti süti értéke (frissítéskor senki ne essen ki)
	Rotate        func() error      // új aláíró kulcs
	Alert         func(title, msg string)

	mu        sync.Mutex
	tries     map[string][]time.Time
	lastStep  int64
	pending   string // a beállítás közben lévő kulcs
	pendingAt time.Time
	alertAt   time.Time
}

const (
	sessionFor = 90 * 24 * time.Hour
	deviceFor  = 365 * 24 * time.Hour
	stepFor    = 10 * time.Minute
	renewAfter = 24 * time.Hour

	tryWindow  = 15 * time.Minute
	perAddr    = 8  // hibás próba egy címről / egy ismert eszközről
	allUnknown = 60 // hibás próba az internet felől összesen, ismeretlen eszközökről

	kindSession = "be"
	kindStep    = "kod"
	kindKnown   = "ismert"     // egyszer már belépett
	kindTrusted = "megbizhato" // kódot is adott
)

// legacyUntil: a régi, lejárat nélküli süti eddig jó (aki közben megnyitja az appot, már újat kap).
var legacyUntil = time.Date(2027, 4, 1, 0, 0, 0, 0, time.UTC)

// failPause: hibás próba után ennyit várunk a válasszal (a tesztek kikapcsolják).
var failPause = 1500 * time.Millisecond

// ---------------------------------------------------------------- aláírt sütik

func sign(secret, kind, id string, until time.Time) string {
	body := kind + "." + strconv.FormatInt(until.Unix(), 10) + "." + id
	return body + "." + mac(secret, body)
}

func mac(secret, body string) string {
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("vadvirag-belepes|" + body))
	return hex.EncodeToString(m.Sum(nil))
}

// verify: a süti azonosítója és lejárata, ha az aláírás jó, és még nem járt le.
func verify(secret, tok string, now time.Time) (kind, id string, until time.Time, ok bool) {
	p := strings.Split(tok, ".")
	if secret == "" || len(p) != 4 || subtle.ConstantTimeCompare([]byte(mac(secret, strings.Join(p[:3], "."))), []byte(p[3])) != 1 {
		return
	}
	n, err := strconv.ParseInt(p[1], 10, 64)
	if err != nil || now.Unix() >= n {
		return
	}
	return p[0], p[2], time.Unix(n, 0), true
}

func newID() string {
	b := make([]byte, 9)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func (g *Gate) set(w http.ResponseWriter, r *http.Request, name, val string, d time.Duration) {
	c := &http.Cookie{Name: name, Value: val, Path: "/", HttpOnly: true, Secure: HTTPS(r), SameSite: http.SameSiteLaxMode, MaxAge: int(d / time.Second)}
	if val == "" {
		c.MaxAge = -1
	}
	http.SetCookie(w, c)
}

func (g *Gate) read(r *http.Request, name string, now time.Time, kinds ...string) (kind, id string, until time.Time, ok bool) {
	c, err := r.Cookie(name)
	if err != nil {
		return
	}
	if kind, id, until, ok = verify(g.Secret(), c.Value, now); !ok {
		return
	}
	for _, k := range kinds {
		if k == kind {
			return
		}
	}
	return "", "", until, false
}

func (g *Gate) device(r *http.Request, now time.Time) (id string, trusted bool) {
	kind, id, _, ok := g.read(r, g.Cookie+"_eszkoz", now, kindKnown, kindTrusted)
	if !ok {
		return "", false
	}
	return id, kind == kindTrusted
}

func (g *Gate) legacy(r *http.Request) bool {
	if g.Legacy == nil || time.Now().After(legacyUntil) {
		return false
	}
	c, err := r.Cookie(g.Cookie)
	want := g.Legacy()
	return err == nil && want != "" && subtle.ConstantTimeCompare([]byte(c.Value), []byte(want)) == 1
}

// Authed: be van-e lépve.
func (g *Gate) Authed(r *http.Request) bool {
	if g.Secret() == "" {
		return false
	}
	_, _, _, ok := g.read(r, g.Cookie, time.Now(), kindSession)
	return ok || g.legacy(r)
}

// Renew: belépett eszköznél a süti meghosszabbítása (naponta legfeljebb egyszer) és a régi süti cseréje.
func (g *Gate) Renew(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	_, _, until, ok := g.read(r, g.Cookie, now, kindSession)
	if ok && until.Sub(now) > sessionFor-renewAfter {
		return
	}
	if ok || g.legacy(r) {
		_, trusted := g.device(r, now)
		g.issue(w, r, trusted)
	}
}

func (g *Gate) issue(w http.ResponseWriter, r *http.Request, trusted bool) {
	id, _ := g.device(r, time.Now())
	if id == "" {
		id = newID()
	}
	kind := kindKnown
	if trusted {
		kind = kindTrusted
	}
	g.setLogin(w, r, g.Secret(), kind, id)
}

func (g *Gate) setLogin(w http.ResponseWriter, r *http.Request, secret, kind, id string) {
	now := time.Now()
	g.set(w, r, g.Cookie, sign(secret, kindSession, newID(), now.Add(sessionFor)), sessionFor)
	g.set(w, r, g.Cookie+"_eszkoz", sign(secret, kind, id, now.Add(deviceFor)), deviceFor)
}

// Enter: belépés közvetlenül az első beállítás után, a most létrejött kulccsal.
func (g *Gate) Enter(w http.ResponseWriter, r *http.Request, secret string) {
	g.setLogin(w, r, secret, kindKnown, newID())
}

// Rekey: új kulcs (minden más eszköz kilép), ez az eszköz bent marad.
func (g *Gate) Rekey(w http.ResponseWriter, r *http.Request, change func() error) error {
	_, trusted := g.device(r, time.Now())
	if err := change(); err != nil {
		return err
	}
	g.issue(w, r, trusted)
	return nil
}

// ---------------------------------------------------------------- próbálkozások

// try: helyet foglal egy próbának (az ellenőrzés előtt, így a párhuzamos próbák is beleszámítanak).
// A kapott függvénnyel a jó próbát vissza kell adni.
func (g *Gate) try(key string, unknown bool, now time.Time) (release func(), ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.tries == nil || len(g.tries) > 5000 {
		all := g.tries["*"]
		g.tries = map[string][]time.Time{"*": all}
	}
	recent := func(k string) []time.Time {
		keep := g.tries[k][:0]
		for _, t := range g.tries[k] {
			if now.Sub(t) < tryWindow {
				keep = append(keep, t)
			}
		}
		g.tries[k] = keep
		return keep
	}
	if len(recent(key)) >= perAddr || unknown && len(recent("*")) >= allUnknown {
		return nil, false
	}
	keys := []string{key}
	if unknown {
		keys = append(keys, "*")
	}
	for _, k := range keys {
		g.tries[k] = append(g.tries[k], now)
	}
	return func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		for _, k := range keys {
			if n := len(g.tries[k]); n > 0 {
				g.tries[k] = g.tries[k][:n-1]
			}
		}
	}, true
}

func (g *Gate) attempt(r *http.Request) (release func(), ok bool) {
	now := time.Now()
	dev, _ := g.device(r, now)
	if dev != "" {
		return g.try("eszkoz:"+dev, false, now)
	}
	return g.try(addrKey(RemoteIP(r)), ViaInternet(r), now)
}

// useCode: hatjegyű kód vagy egy tartalék kód (az utóbbi egyszer jó).
func (g *Gate) useCode(code string, now time.Time) bool {
	code = digits(code)
	g.mu.Lock()
	defer g.mu.Unlock()
	t := g.Load()
	if !t.On() {
		return false
	}
	if s, ok := checkTOTP(t.Secret, code, g.lastStep, now); ok {
		g.lastStep = s
		return true
	}
	if len(code) != backupLen {
		return false
	}
	h := backupHash(t.Secret, code)
	for i, c := range t.Codes {
		if subtle.ConstantTimeCompare([]byte(c), []byte(h)) == 1 {
			t.Codes = append(append([]string{}, t.Codes[:i]...), t.Codes[i+1:]...)
			if err := g.Save(t); err != nil { // ha nem tudjuk elhasználtnak jelölni, nem fogadjuk el
				log.Printf("tartalék kód mentése nem sikerült: %v", err)
				return false
			}
			return true
		}
	}
	return false
}

// ---------------------------------------------------------------- belépés, kilépés

// NeedsCode: a jelszó már rendben volt, most a kódot kérjük.
func (g *Gate) NeedsCode(r *http.Request) bool {
	_, _, _, ok := g.read(r, g.Cookie+"_lepes", time.Now(), kindStep)
	return ok && g.Load().On()
}

// Login: POST /login – mezők: jelszo, vagy a második lépésben kod (és megjegyez).
func (g *Gate) Login(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 4<<10)
	r.ParseForm()
	back := func(q string) { http.Redirect(w, r, "/"+q, http.StatusSeeOther) }
	release, ok := g.attempt(r)
	if !ok {
		time.Sleep(failPause)
		back("?hiba=2")
		return
	}
	if _, isCode := r.PostForm["kod"]; isCode {
		if !g.NeedsCode(r) {
			release()
			back("?hiba=4")
			return
		}
		if !g.useCode(r.PostForm.Get("kod"), time.Now()) {
			g.codeAlert()
			time.Sleep(failPause)
			back("?hiba=3")
			return
		}
		release()
		g.enter(w, r, r.PostForm.Get("megjegyez") != "")
		return
	}
	if g.Secret() == "" || !g.CheckPassword(r.PostForm.Get("jelszo")) {
		time.Sleep(failPause)
		back("?hiba=1")
		return
	}
	release()
	_, trusted := g.device(r, time.Now())
	if g.Load().On() && ViaInternet(r) && !trusted {
		g.set(w, r, g.Cookie+"_lepes", sign(g.Secret(), kindStep, newID(), time.Now().Add(stepFor)), stepFor)
		back("")
		return
	}
	g.enter(w, r, trusted)
}

func (g *Gate) enter(w http.ResponseWriter, r *http.Request, trusted bool) {
	dev, _ := g.device(r, time.Now())
	g.issue(w, r, trusted)
	g.set(w, r, g.Cookie+"_lepes", "", 0)
	if dev == "" && ViaInternet(r) && g.Alert != nil {
		where := ""
		if c := r.Header.Get("CF-IPCountry"); countryRe.MatchString(c) {
			where = " Ország: " + c + "."
		}
		g.Alert("Új eszköz lépett be: "+g.App, "Az internet felől, "+time.Now().Format("15:04")+"-kor."+where+
			"\nHa nem ti voltatok: Beállítások → „Minden más eszköz kiléptetése”, utána új jelszó.")
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

var countryRe = regexp.MustCompile(`^[A-Z]{2}$`)

// codeAlert: aki a kódig eljutott, az tudja a jelszót. Több rossz kód után szólunk (óránként legfeljebb egyszer).
func (g *Gate) codeAlert() {
	g.mu.Lock()
	now := time.Now()
	n := g.tries["kod"][:0]
	for _, t := range g.tries["kod"] {
		if now.Sub(t) < tryWindow {
			n = append(n, t)
		}
	}
	g.tries["kod"] = append(n, now)
	send := len(g.tries["kod"]) >= 5 && now.Sub(g.alertAt) > time.Hour
	if send {
		g.alertAt = now
	}
	g.mu.Unlock()
	if send && g.Alert != nil {
		g.Alert("Valaki tudja a jelszót: "+g.App, "A jelszó jó volt, de a kód ötször rossz. Ha nem ti próbálkoztok, cseréljetek jelszót.")
	}
}

// Confirm: a jelszó újbóli ellenőrzése belépve (jelszócseréhez), ugyanazzal a korláttal.
func (g *Gate) Confirm(r *http.Request, pw string) bool {
	release, ok := g.attempt(r)
	if ok && g.CheckPassword(pw) {
		release()
		return true
	}
	time.Sleep(failPause)
	return false
}

// Logout: kilépés ezen az eszközön (az eszköz ismert marad, legközelebb elég a jelszó).
func (g *Gate) Logout(w http.ResponseWriter, r *http.Request) {
	g.set(w, r, g.Cookie, "", 0)
	g.set(w, r, g.Cookie+"_lepes", "", 0)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// Page: a belépő oldal; a kód lépésénél a kódot kérő űrlap látszik.
func (g *Gate) Page(r *http.Request, html []byte) []byte {
	if !g.NeedsCode(r) {
		return html
	}
	return []byte(strings.Replace(string(html), `data-lepes="jelszo"`, `data-lepes="kod"`, 1))
}

// ---------------------------------------------------------------- beállítás (csak belépve hívható)

// API: GET /api/2fa, POST /api/2fa/start {password}, /on {code}, /off {password, code}, /logout-others
func (g *Gate) API(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Password string `json:"password"`
		Code     string `json:"code"`
	}
	fail := func(code int, msg string) { writeJSON(w, code, map[string]string{"error": msg}) }
	what := strings.TrimPrefix(r.URL.Path, "/api/2fa")
	if r.Method == http.MethodGet {
		if what != "" {
			http.NotFound(w, r)
			return
		}
		t := g.Load()
		writeJSON(w, 200, map[string]any{"on": t.On(), "codes_left": len(t.Codes), "remote": ViaInternet(r)})
		return
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
		fail(400, "hibás kérés")
		return
	}
	// a jelszót és a kódot itt is korlátozva lehet próbálgatni
	release := func() {}
	if what != "/logout-others" {
		var ok bool
		if release, ok = g.attempt(r); !ok {
			time.Sleep(failPause)
			fail(429, "Túl sok hibás próbálkozás. Próbáld újra 15 perc múlva.")
			return
		}
	}
	password := func() bool {
		if g.CheckPassword(in.Password) {
			return true
		}
		time.Sleep(failPause)
		fail(403, "A jelszó nem jó.")
		return false
	}
	switch what {
	case "/start":
		if g.Load().On() {
			release()
			fail(409, "A kétlépcsős belépés már be van kapcsolva.")
			return
		}
		if !password() {
			return
		}
		release()
		secret := newTOTPSecret()
		g.mu.Lock()
		g.pending, g.pendingAt = secret, time.Now()
		g.mu.Unlock()
		uri := totpURI(g.App, secret)
		png, err := QRPNG(uri, 6)
		if err != nil {
			fail(500, err.Error())
			return
		}
		writeJSON(w, 200, map[string]string{"secret": secret, "uri": uri, "qr": "data:image/png;base64," + base64.StdEncoding.EncodeToString(png)})
	case "/on":
		g.mu.Lock()
		secret := g.pending
		if time.Since(g.pendingAt) > 30*time.Minute {
			secret = ""
		}
		g.mu.Unlock()
		if secret == "" {
			release()
			fail(409, "Kezdd elölről a beállítást.")
			return
		}
		step, ok := checkTOTP(secret, digits(in.Code), 0, time.Now())
		if !ok {
			time.Sleep(failPause)
			fail(403, "Ez a kód nem jó. Írd be azt, amit most mutat az app.")
			return
		}
		release()
		plain, hashed := newBackupCodes(secret)
		if err := g.Save(TwoFA{Secret: secret, Codes: hashed}); err != nil {
			fail(500, "Nem sikerült menteni: "+err.Error())
			return
		}
		g.mu.Lock()
		g.pending, g.lastStep = "", step
		g.mu.Unlock()
		log.Printf("Kétlépcsős belépés bekapcsolva")
		g.issue(w, r, true) // ezen az eszközön most adott jó kódot
		writeJSON(w, 200, map[string]any{"codes": plain})
	case "/off":
		if !password() {
			return
		}
		if ViaInternet(r) && !g.useCode(in.Code, time.Now()) {
			time.Sleep(failPause)
			fail(403, "Ez a kód nem jó.")
			return
		}
		release()
		if err := g.Save(TwoFA{}); err != nil {
			fail(500, "Nem sikerült menteni: "+err.Error())
			return
		}
		log.Printf("Kétlépcsős belépés kikapcsolva")
		writeJSON(w, 200, map[string]bool{"ok": true})
	case "/logout-others":
		if err := g.Rekey(w, r, g.Rotate); err != nil {
			fail(500, "Nem sikerült menteni: "+err.Error())
			return
		}
		log.Printf("Minden más eszköz kiléptetve")
		writeJSON(w, 200, map[string]bool{"ok": true})
	default:
		release()
		http.NotFound(w, r)
	}
}

func writeJSON(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
