package main

// Védelem a rosszakarók ellen (tömeges kamu rendelés / üzenet).
//
//   - Vendégenként számolunk: eszköz (IP), telefonszám, e-mail és a weboldal sütije szerint.
//     Egy telefonszámról / e-mail címről / böngészőből 10 percen belül legfeljebb 3, egy nap alatt
//     8 rendelés jöhet (egy IP-címről 5 / 15, mert mobilneten többen osztoznak rajta), és egy
//     telefonszámhoz egyszerre legfeljebb 3 elfogadásra váró rendelés tartozhat. Így egy ember
//     nem tudja elárasztani a konyhát, a többi vendég pedig közben nyugodtan rendelhet.
//   - A személyzet egy gombbal letilthatja a kéretlen rendelőt: az összes várakozó rendelése eltűnik
//     (a statisztikából is), és 30 napig nem tud online rendelni vagy üzenni.
//   - Ha valaki eléri a korlátot, egyszer szólunk ntfy-on (fél óránként legfeljebb egyszer).
//
// Az IP-címet nem tároljuk, csak a hash-ét (Client).

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// clientKey: a vendég eszközének (IP-címének) hash-e. A weboldal a valódi címet az
// X-Vadvirag-Client fejlécben adja tovább; ezt csak a belső hálózatról fogadjuk el.
func clientKey(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	ip := host
	internal := false
	if p := net.ParseIP(host); p != nil {
		internal = p.IsLoopback() || p.IsPrivate()
	}
	switch {
	case internal && r.Header.Get("CF-Connecting-IP") != "": // ezt a Cloudflare írja felül, a többit bárki küldhetné
		ip = r.Header.Get("CF-Connecting-IP")
	case r.Header.Get("Tailscale-Funnel-Request") != "" && r.Header.Get("X-Forwarded-For") != "":
		ip = strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0])
	case internal && r.Header.Get("X-Vadvirag-Client") != "":
		ip = r.Header.Get("X-Vadvirag-Client")
	}
	ip = strings.TrimSpace(ip)
	// belső cím (proxy, helyi hálózat): ez nem a vendég – nem korlátozunk vele, nehogy mindenki egy kalap alá kerüljön
	if p := net.ParseIP(ip); ip == "" || p == nil || p.IsLoopback() || p.IsPrivate() {
		return ""
	}
	h := sha256.Sum256([]byte("vadvirag-client|" + ip))
	return hex.EncodeToString(h[:8])
}

// guestPhone: a telefonszám utolsó 9 számjegye (phoneKey); túl rövidnél üres.
func guestPhone(p string) string {
	if k := phoneKey(p); len(k) >= 6 {
		return k
	}
	return ""
}

// ---------------------------------------------------------------- korlátok

type window struct {
	d time.Duration
	n int
}

var (
	orderLimits = []window{{10 * time.Minute, 3}, {24 * time.Hour, 8}}
	msgLimits   = []window{{10 * time.Minute, 3}, {24 * time.Hour, 10}}
	// egy IP-címen mobilnetnél több ember is osztozhat, ezért ott lazábban
	ipLimits = []window{{10 * time.Minute, 5}, {24 * time.Hour, 15}}
)

const maxOpenPerPhone = 3 // ennyi elfogadásra váró rendelés lehet egy telefonszámon

type limiter struct {
	mu   sync.Mutex
	hits map[string][]time.Time
	last time.Time // utolsó takarítás
}

var lim = &limiter{hits: map[string][]time.Time{}}

// over: a kulcsok közül valamelyik elérte-e a korlátot (nem számol). A kulcsokat a hívó
// jelöli; az üres kulcsot kihagyjuk.
func (l *limiter) over(kind string, keys []string, ws []window, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		if k == "" {
			continue
		}
		ts := l.hits[kind+"|"+k]
		kws := ws
		if strings.HasPrefix(k, "client:") {
			kws = ipLimits
		}
		for _, w := range kws {
			n := 0
			for _, t := range ts {
				if now.Sub(t) < w.d {
					n++
				}
			}
			if n >= w.n {
				return true
			}
		}
	}
	return false
}

// add: egy beküldés számolása minden kulcshoz.
func (l *limiter) add(kind string, keys []string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	for _, k := range keys {
		if k != "" {
			l.hits[kind+"|"+k] = append(l.hits[kind+"|"+k], now)
		}
	}
	if now.Sub(l.last) > 10*time.Minute {
		l.last = now
		for k, ts := range l.hits {
			keep := ts[:0]
			for _, t := range ts {
				if now.Sub(t) < 24*time.Hour {
					keep = append(keep, t)
				}
			}
			if len(keep) == 0 {
				delete(l.hits, k)
			} else {
				l.hits[k] = keep
			}
		}
	}
}

// ---------------------------------------------------------------- letiltás

type Block struct {
	Kind  string    `json:"kind"`  // tel | mail | client | visitor
	Value string    `json:"value"` // telefonszám / e-mail (látszik a kezelőben); client/visitor: hash
	Label string    `json:"label"` // kinek a rendelése miatt (név, #szám)
	At    time.Time `json:"at"`
	Until time.Time `json:"until"`
}

var blockMu sync.Mutex

func (a *App) blockPath() string { return filepath.Join(a.dataDir, "tiltott.json") }

func (a *App) loadBlocks() []Block {
	var bs []Block
	if a.dataDir == "" {
		return nil
	}
	if b, err := os.ReadFile(a.blockPath()); err == nil {
		json.Unmarshal(b, &bs)
	}
	now := time.Now()
	keep := bs[:0]
	for _, b := range bs {
		if now.Before(b.Until) {
			keep = append(keep, b)
		}
	}
	return keep
}

func (a *App) saveBlocks(bs []Block) error {
	if a.dataDir == "" {
		return nil
	}
	b, _ := json.MarshalIndent(bs, "", " ")
	tmp := a.blockPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, a.blockPath())
}

// guestKeys: a vendég azonosítói a letiltáshoz és a korlátokhoz.
type guestKeys struct{ tel, mail, client, visitor string }

func (g guestKeys) list() []string {
	return []string{"tel:" + g.tel, "mail:" + g.mail, "client:" + g.client, "visitor:" + g.visitor}
}

func (g guestKeys) limitKeys() []string {
	var out []string
	for _, k := range g.list() {
		if !strings.HasSuffix(k, ":") {
			out = append(out, k)
		}
	}
	return out
}

func keysOf(phone, email, client, visitor string) guestKeys {
	return guestKeys{guestPhone(phone), strings.ToLower(strings.TrimSpace(email)), client, visitor}
}

func (a *App) blocked(g guestKeys) bool {
	blockMu.Lock()
	defer blockMu.Unlock()
	for _, b := range a.loadBlocks() {
		switch {
		case b.Kind == "tel" && g.tel != "" && b.Value == g.tel,
			b.Kind == "mail" && g.mail != "" && b.Value == g.mail,
			b.Kind == "client" && g.client != "" && b.Value == g.client,
			b.Kind == "visitor" && g.visitor != "" && b.Value == g.visitor:
			return true
		}
	}
	return false
}

const blockedMsg = "Online most nem tudjuk fogadni – kérjük, hívj minket telefonon: "

// admit: beengedjük-e ezt a beküldést. Ha nem, megírja a választ és false-t ad.
// kind: "order" (rendelés, gyors rendelés, előrendelés) vagy "msg" (üzenet, foglalás).
func (a *App) admit(w http.ResponseWriter, kind string, g guestKeys) bool {
	tel := a.conf().EtteremTelefon
	if a.blocked(g) {
		publicErr(w, 403, blockedMsg+tel)
		return false
	}
	ws := orderLimits
	if kind == "msg" {
		ws = msgLimits
	}
	now := time.Now()
	if lim.over(kind, g.limitKeys(), ws, now) {
		a.floodAlert(kind)
		if kind == "advent" {
			publicErr(w, 429, "Most túl sokszor próbáltad – kérjük, várj pár percet, és próbáld újra.")
			return false
		}
		if kind == "msg" {
			publicErr(w, 429, "Most több üzenetet már nem tudunk fogadni tőled – kérjük, hívj minket: "+tel)
		} else {
			publicErr(w, 429, "Rövid időn belül már több rendelésed is beérkezett. Ha módosítanál vagy még kérnél valamit, hívj minket: "+tel)
		}
		return false
	}
	if kind == "order" && g.tel != "" && a.openOrders(g.tel) >= maxOpenPerPhone {
		a.floodAlert(kind)
		publicErr(w, 429, "Már van elfogadásra váró rendelésed. Ha még kérnél valamit, hívj minket: "+tel)
		return false
	}
	lim.add(kind, g.limitKeys(), now)
	return true
}

func (a *App) openOrders(tel string) int {
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	n := 0
	for i := len(a.st.Orders) - 1; i >= 0 && i >= len(a.st.Orders)-200; i-- {
		o := a.st.Orders[i]
		if o.Status == StNew && guestPhone(o.Phone) == tel {
			n++
		}
	}
	return n
}

var (
	floodMu   sync.Mutex
	floodLast time.Time
)

// floodAlert: valaki elérte a korlátot – egyszer szólunk (fél óránként legfeljebb egyszer).
func (a *App) floodAlert(kind string) {
	floodMu.Lock()
	if time.Since(floodLast) < 30*time.Minute {
		floodMu.Unlock()
		return
	}
	floodLast = time.Now()
	floodMu.Unlock()
	what := "rendelés"
	if kind == "msg" {
		what = "üzenet"
	}
	if kind == "advent" {
		what = "adventi ajtónyitás"
	}
	log.Printf("Figyelem: túl sok %s egy forrásból – korlátozva.", what)
	go a.ntfyNotify("alert", "Gyanúsan sok "+what+" érkezik", "Valaki rövid idő alatt sok "+what+"t küldene. A rendszer korlátozza; ha kéretlen rendeléseket látsz, a rendelésnél az „Eltávolítás” → „Kéretlen – letiltás” gombbal egy mozdulattal eltüntetheted és letilthatod.", 4, "warning")
}

// ---------------------------------------------------------------- a személyzet felülete

// POST /api/orders/{id}/block – kéretlen rendelés: a vendég minden várakozó rendelése lezárul
// (e-mail nélkül, a statisztikából kimarad), és 30 napig nem tud online rendelni.
func (a *App) handleBlockOrder(w http.ResponseWriter, r *http.Request) {
	id, ok := a.orderID(r)
	a.st.mu.Lock()
	o := a.find(id)
	if !ok || o == nil {
		a.st.mu.Unlock()
		writeJSON(w, 404, map[string]string{"error": "nincs ilyen rendelés"})
		return
	}
	g := keysOf(o.Phone, o.Email, o.Client, o.Visitor)
	label := fmt.Sprintf("%s (#%d)", clip(o.Name, 40), o.ID)
	n := 0
	for _, x := range a.st.Orders {
		xg := keysOf(x.Phone, x.Email, x.Client, x.Visitor)
		same := (g.tel != "" && xg.tel == g.tel) || (g.mail != "" && xg.mail == g.mail) ||
			(g.client != "" && xg.client == g.client) || (g.visitor != "" && xg.visitor == g.visitor)
		if x == o || (same && x.Status == StNew) {
			x.Status, x.StatusAt, x.Reason = StRejected, time.Now(), "kéretlen rendelés (letiltva)"
			x.EmailState, x.EmailErr = "none", "kéretlen rendelés – nem küldtünk e-mailt"
			x.Test, x.TestChecked = true, true
			n++
		}
	}
	a.st.saveLocked()
	a.st.mu.Unlock()
	a.addBlocks(g, label)
	log.Printf("Letiltva: %s – %d rendelés lezárva", label, n)
	writeJSON(w, 200, map[string]any{"ok": true, "closed": n})
}

// POST /api/messages/{id}/block – kéretlen üzenet: a vendég üzenetei kikerülnek, és letiltjuk.
func (a *App) handleBlockMessage(w http.ResponseWriter, r *http.Request) {
	var id int
	fmt.Sscan(r.PathValue("id"), &id)
	msgMu.Lock()
	ms := a.loadMessages()
	var g guestKeys
	label := ""
	for _, m := range ms {
		if m.ID == id {
			g, label = keysOf(m.Phone, m.Email, m.Client, ""), fmt.Sprintf("%s (üzenet)", clip(m.Name, 40))
		}
	}
	if label == "" {
		msgMu.Unlock()
		writeJSON(w, 404, map[string]string{"error": "nincs ilyen üzenet"})
		return
	}
	keep := ms[:0]
	n := 0
	for _, m := range ms {
		mg := keysOf(m.Phone, m.Email, m.Client, "")
		same := m.ID == id || (!m.Done && ((g.tel != "" && mg.tel == g.tel) || (g.mail != "" && mg.mail == g.mail) || (g.client != "" && mg.client == g.client)))
		if same {
			n++
			continue
		}
		keep = append(keep, m)
	}
	a.saveMessages(keep)
	msgMu.Unlock()
	a.addBlocks(g, label)
	writeJSON(w, 200, map[string]any{"ok": true, "removed": n})
}

func (a *App) addBlocks(g guestKeys, label string) {
	blockMu.Lock()
	defer blockMu.Unlock()
	bs := a.loadBlocks()
	now := time.Now()
	for kind, v := range map[string]string{"tel": g.tel, "mail": g.mail, "client": g.client, "visitor": g.visitor} {
		if v == "" {
			continue
		}
		bs = append(bs, Block{Kind: kind, Value: v, Label: label, At: now, Until: now.Add(30 * 24 * time.Hour)})
	}
	if len(bs) > 1000 {
		bs = bs[len(bs)-1000:]
	}
	a.saveBlocks(bs)
}

// GET /api/blocks – a letiltott vendégek (vendégenként egy sor).
func (a *App) handleBlocks(w http.ResponseWriter, r *http.Request) {
	blockMu.Lock()
	bs := a.loadBlocks()
	blockMu.Unlock()
	type row struct {
		Label string    `json:"label"`
		Tel   string    `json:"tel,omitempty"`
		Mail  string    `json:"mail,omitempty"`
		Until time.Time `json:"until"`
	}
	byLabel := map[string]*row{}
	var order []string
	for _, b := range bs {
		x := byLabel[b.Label]
		if x == nil {
			x = &row{Label: b.Label, Until: b.Until}
			byLabel[b.Label] = x
			order = append(order, b.Label)
		}
		switch b.Kind {
		case "tel":
			x.Tel = b.Value
		case "mail":
			x.Mail = b.Value
		}
	}
	out := make([]row, 0, len(order))
	for i := len(order) - 1; i >= 0; i-- {
		out = append(out, *byLabel[order[i]])
	}
	writeJSON(w, 200, out)
}

// POST /api/blocks/remove {"label": "..."} – letiltás feloldása.
func (a *App) handleUnblock(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Label string `json:"label"`
	}
	readJSON(r, &in, 1<<10)
	blockMu.Lock()
	defer blockMu.Unlock()
	bs := a.loadBlocks()
	keep := bs[:0]
	for _, b := range bs {
		if b.Label != in.Label {
			keep = append(keep, b)
		}
	}
	a.saveBlocks(keep)
	writeJSON(w, 200, map[string]bool{"ok": true})
}
