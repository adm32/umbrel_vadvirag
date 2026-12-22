package main

// Jelszavas zár az Irányítópulthoz (ugyanúgy, mint a Rendelések appnál).
//
// Első megnyitáskor jelszót kell beállítani, utána belépés nélkül semmi nem látszik.
// A jelszót nem tároljuk, csak sózott, sokszor ismételt HMAC-SHA256 lenyomatát (jelszo.json).
// A sütiket, a kétlépcsős belépést és a próbálkozások korlátját a közös kozos.Gate adja;
// jelszócserénél minden eszköz kijelentkezik.

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"embed"
	"encoding/hex"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"

	"vadvirag/kozos"
)

//go:embed authweb
var authWeb embed.FS

const (
	authFileName = "jelszo.json"
	cookieName   = "vv_dash"
	pwRounds     = 60000
	minPassword  = 8 // új jelszónál; a régi, rövidebb jelszó is működik tovább
)

type authData struct {
	Salt   string `json:"salt"`
	Hash   string `json:"hash"`
	Secret string `json:"secret"`
	// kétlépcsős belépés (kód a telefonról)
	TwoFA kozos.TwoFA `json:"ketlepcsos"`
}

var (
	authMu sync.Mutex
	auth   authData
)

func getAuth() authData {
	authMu.Lock()
	defer authMu.Unlock()
	return auth
}

func changeAuth(fn func(a *authData)) error {
	authMu.Lock()
	defer authMu.Unlock()
	n := auth
	fn(&n)
	if err := saveJSON(authFileName, n); err != nil {
		return err
	}
	auth = n
	return nil
}

var gate = &kozos.Gate{App: "Vadvirág Irányítópult", Cookie: cookieName,
	Secret:        func() string { return getAuth().Secret },
	CheckPassword: checkPassword,
	Load:          func() kozos.TwoFA { return getAuth().TwoFA },
	Save:          func(t kozos.TwoFA) error { return changeAuth(func(a *authData) { a.TwoFA = t }) },
	Legacy:        sessionValue,
	Rotate:        func() error { return changeAuth(func(a *authData) { a.Secret = randHex(32) }) },
	Alert: func(title, msg string) {
		go notify(Alert{Key: "login", Title: title, Msg: msg, Level: "info", Priority: 4})
	},
}

func loadAuth() {
	authMu.Lock()
	defer authMu.Unlock()
	loadJSON(authFileName, &auth)
}

func randHex(n int) string {
	b := make([]byte, n)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func pwHash(salt, pw string) string {
	k := []byte(salt)
	h := hmac.New(sha256.New, k)
	h.Write([]byte(pw))
	sum := h.Sum(nil)
	for i := 0; i < pwRounds; i++ {
		h = hmac.New(sha256.New, k)
		h.Write(sum)
		sum = h.Sum(nil)
	}
	return hex.EncodeToString(sum)
}

func hasPassword() bool { return getAuth().Hash != "" }

// sessionValue: a 2026 decembere előtti belépő süti (a frissítés után még egy ideig jó).
func sessionValue() string {
	secret := getAuth().Secret
	if secret == "" {
		return ""
	}
	m := hmac.New(sha256.New, []byte(secret))
	m.Write([]byte("vadvirag-iranyitopult-session"))
	return hex.EncodeToString(m.Sum(nil))
}

// setPassword: új jelszó és új titok (így a régi belépések érvénytelenek lesznek).
func setPassword(pw string) error {
	salt := randHex(16)
	hash := pwHash(salt, pw)
	return changeAuth(func(a *authData) { a.Salt, a.Hash, a.Secret = salt, hash, randHex(32) })
}

func checkPassword(pw string) bool {
	a := getAuth()
	return a.Hash != "" && subtle.ConstantTimeCompare([]byte(pwHash(a.Salt, pw)), []byte(a.Hash)) == 1
}

func servePage(w http.ResponseWriter, r *http.Request, name string) {
	b, _ := authWeb.ReadFile("authweb/" + name)
	b = gate.Page(r, b)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "SAMEORIGIN")
	w.Write(b)
}

func validNewPassword(pw, pw2 string) string {
	if len([]rune(strings.TrimSpace(pw))) < minPassword {
		return "rovid"
	}
	if pw != pw2 {
		return "nemegyezik"
	}
	return ""
}

// requireLogin: minden kérést megfog, amíg nincs belépés. Szabad: a belépő oldal, az ikon és a /healthz.
func requireLogin(next http.Handler) http.Handler {
	public := map[string]bool{"/healthz": true, "/icon.png": true, "/logo.svg": true}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		p := r.URL.Path
		switch {
		case public[p]:
			next.ServeHTTP(w, r)
		case p == "/setup" && r.Method == http.MethodPost:
			handleSetup(w, r)
		case p == "/login" && r.Method == http.MethodPost:
			gate.Login(w, r)
		case p == "/logout":
			gate.Logout(w, r)
		case p == "/api/password" && r.Method == http.MethodPost:
			if !gate.Authed(r) {
				writeJSON(w, 401, map[string]string{"error": "Lejárt a belépés, töltsd újra az oldalt."})
				return
			}
			handlePasswordChange(w, r)
		case gate.Authed(r) && (p == "/api/2fa" || strings.HasPrefix(p, "/api/2fa/")):
			gate.API(w, r)
		case gate.Authed(r):
			gate.Renew(w, r)
			next.ServeHTTP(w, r)
		case strings.HasPrefix(p, "/api/"):
			writeJSON(w, 401, map[string]string{"error": "Lejárt a belépés, töltsd újra az oldalt."})
		case !hasPassword():
			servePage(w, r, "setup.html")
		default:
			servePage(w, r, "login.html")
		}
	})
}

func handleSetup(w http.ResponseWriter, r *http.Request) {
	if hasPassword() {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	if kozos.ViaInternet(r) { // az első jelszót ne az internetről adja meg valaki
		http.Error(w, "Az első beállítást a helyi hálózatról végezd el.", http.StatusForbidden)
		return
	}
	r.ParseForm()
	if bad := validNewPassword(r.FormValue("jelszo"), r.FormValue("jelszo2")); bad != "" {
		http.Redirect(w, r, "/?hiba="+bad, http.StatusSeeOther)
		return
	}
	if err := setPassword(r.FormValue("jelszo")); err != nil {
		log.Printf("jelszó mentése nem sikerült: %v", err)
		http.Redirect(w, r, "/?hiba=mentes", http.StatusSeeOther)
		return
	}
	log.Printf("Jelszó beállítva")
	gate.Enter(w, r, getAuth().Secret)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

// POST /api/password {current, new, new2} – jelszócsere; minden más eszköz kijelentkezik.
func handlePasswordChange(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Current string `json:"current"`
		New     string `json:"new"`
		New2    string `json:"new2"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in); err != nil {
		writeJSON(w, 400, map[string]string{"error": "hibás kérés"})
		return
	}
	if !gate.Confirm(r, in.Current) {
		writeJSON(w, 403, map[string]string{"error": "A jelenlegi jelszó nem jó."})
		return
	}
	switch validNewPassword(in.New, in.New2) {
	case "rovid":
		writeJSON(w, 400, map[string]string{"error": "Az új jelszó legalább 8 karakter legyen."})
		return
	case "nemegyezik":
		writeJSON(w, 400, map[string]string{"error": "A két új jelszó nem egyezik."})
		return
	}
	if err := gate.Rekey(w, r, func() error { return setPassword(in.New) }); err != nil {
		writeJSON(w, 500, map[string]string{"error": "Nem sikerült menteni: " + err.Error()})
		return
	}
	writeJSON(w, 200, map[string]bool{"ok": true})
}
