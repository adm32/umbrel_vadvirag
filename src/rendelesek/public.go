package main

// Nyilvános rendelőoldal (/rendeles): a vendég kattintással állítja össze a rendelést,
// a szerver a saját étlapja alapján számolja az árat, majd a vendég élőben látja az állapotát.

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"regexp"
	"slices"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed menu.json
var menuJSON []byte

type MenuVariant struct {
	Label string `json:"label"`
	Price int    `json:"price"`
	Pack  int    `json:"pack"` // csomagolás díja darabonként (a szerver tölti ki)
}

type MenuItem struct {
	ID       string        `json:"id"`
	Name     string        `json:"name"`
	Desc     string        `json:"desc,omitempty"`
	Alg      string        `json:"alg,omitempty"`
	Price    int           `json:"price,omitempty"`
	Variants []MenuVariant `json:"variants,omitempty"`
	Pack     int           `json:"pack"`                // csomagolás díja darabonként (a szerver tölti ki)
	Role     string        `json:"role,omitempty"`      // "main": köretre szoruló főétel, "side": köret (közös doboz)
	Badge    string        `json:"badge,omitempty"`     // "new" = új étel, "recipe" = új recept (a weboldal címkét tesz mellé)
	Off      bool          `json:"off,omitempty"`       // levett étel: nem látszik és nem rendelhető, de az ára megmarad a régi rendelésekhez
	Img      string        `json:"img,omitempty"`       // ételfotó a weboldalon: /img/etel/<img>.webp és <img>-s.webp (illusztráció)
	Pick     *ItemPick     `json:"pick,omitempty"`      // választható alap és feltétek (Kívánság pizza)
	SauceBox bool          `json:"sauce_box,omitempty"` // a szósz külön kis dobozban megy (+ szószos doboz díja)
	Kitchen  string        `json:"-"`                   // a konyhának szóló kiegészítés a rendelés sorában
}

// ItemPick: a vendég rendeléskor választ egy alapot és 1–Max feltétet a csoportokból.
type ItemPick struct {
	Bases  []string    `json:"bases"`
	Max    int         `json:"max"`
	Groups []PickGroup `json:"groups"`
}

type PickGroup struct {
	Name string   `json:"name"`
	Tops []string `json:"tops"`
}

// choice ellenőrzi a választást, és visszaadja a konyhának szóló szöveget („Tejfölös alap; sonka, gomba”).
func (p *ItemPick) choice(base string, tops []string) (string, bool) {
	if !slices.Contains(p.Bases, base) || len(tops) < 1 || len(tops) > p.Max {
		return "", false
	}
	seen := map[string]bool{}
	for _, t := range tops {
		ok := false
		for _, g := range p.Groups {
			ok = ok || slices.Contains(g.Tops, t)
		}
		if !ok || seen[t] {
			return "", false
		}
		seen[t] = true
	}
	return base + "; " + strings.Join(tops, ", "), true
}

type MenuSection struct {
	ID    string     `json:"id"`
	Name  string     `json:"name"`
	Short string     `json:"short"`
	Off   bool       `json:"off,omitempty"` // elfogyott / nincs szezonja: nem látszik és nem rendelhető, de az ára megmarad a régi rendelésekhez
	Items []MenuItem `json:"items"`
}

var (
	menuSections []MenuSection // a teljes étlap (az árbecslés ezt használja)
	publicMenu   []MenuSection // amit a vendég lát: a kikapcsolt részek és levett ételek nélkül
	menuIdx      = map[string]*MenuItem{}
	menuOff      = map[string]bool{} // a kikapcsolt részek ételei
)

func init() {
	var m struct {
		Sections []MenuSection `json:"sections"`
	}
	if err := json.Unmarshal(menuJSON, &m); err != nil {
		panic("hibás menu.json: " + err.Error())
	}
	menuSections = m.Sections
	for si := range menuSections {
		for ii := range menuSections[si].Items {
			it := &menuSections[si].Items[ii]
			it.Pack = packFor(menuSections[si].ID, it, "")
			it.Role = roleFor(menuSections[si].ID, it)
			if menuSections[si].ID == "szoszok-es-martogatosok" {
				it.Kitchen = "nagy adag, szószos dobozban" // ne adjanak helyette kis tasakot
			}
			for vi := range it.Variants {
				it.Variants[vi].Pack = packFor(menuSections[si].ID, it, it.Variants[vi].Label)
			}
			menuIdx[it.ID] = it
			if menuSections[si].Off || it.Off {
				menuOff[it.ID] = true
			}
		}
		if menuSections[si].Off {
			continue
		}
		s := menuSections[si]
		s.Items = nil
		for _, it := range menuSections[si].Items {
			if !it.Off {
				s.Items = append(s.Items, it)
			}
		}
		if len(s.Items) > 0 {
			publicMenu = append(publicMenu, s)
		}
	}
}

func (a *App) servePublicPage(w http.ResponseWriter, r *http.Request) {
	data, _ := webFS.ReadFile("web/rendeles.html")
	sendStatic(w, r, "web/rendeles.html", data, "text/html; charset=utf-8", "no-cache")
}

type feeView struct {
	Name string `json:"name"`
	Fee  int    `json:"fee"`
}

// GET /api/public/menu
func (a *App) handlePublicMenu(w http.ResponseWriter, r *http.Request) {
	c := a.conf()
	fees := make([]feeView, 0, len(c.Dijak))
	for n, f := range c.Dijak {
		fees = append(fees, feeView{n, f})
	}
	sort.Slice(fees, func(i, j int) bool {
		return strings.Compare(norm(fees[i].Name), norm(fees[j].Name)) < 0
	})
	writeJSON(w, 200, map[string]any{
		"restaurant":   c.EtteremNeve,
		"phone":        c.EtteremTelefon,
		"open":         !c.OnlineSzunetel && !a.closedToday(),
		"closed_today": a.closedToday(),
		"notice":       c.OnlineUzenet,
		"sections":     publicMenu,
		"fees":         fees,
		"giveaway":     publicGiveaway(time.Now()),
		"promo":        publicPromo(time.Now()),
	})
}

// ---------------------------------------------------------------- rendelés leadása

type publicLine struct {
	ID      string   `json:"id"`
	Variant string   `json:"variant"`
	Qty     int      `json:"qty"`
	Base    string   `json:"base,omitempty"` // választott alap és feltétek (Kívánság pizza)
	Tops    []string `json:"tops,omitempty"`
}

type publicOrderReq struct {
	Items   []publicLine `json:"items"`
	Text    string       `json:"text"` // szabadon leírt rendelés (gyors rendelés)
	Mode    string       `json:"mode"` // pickup | delivery
	City    string       `json:"city"`
	Street  string       `json:"street"`
	Name    string       `json:"name"`
	Phone   string       `json:"phone"`
	Email   string       `json:"email"`
	Note    string       `json:"note"`
	Payment string       `json:"payment"`
	Website string       `json:"website"` // csapda a robotoknak, embernek üres marad
	Gifts   []string     `json:"gifts"`   // heti akció: a választott ajándék üdítők, jogosult tételenként sorban
	Advent  string       `json:"advent"`  // adventi naptár: a választott ajándék mártogatós azonosítója
}

var (
	emailRe  = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)
	rlMu     sync.Mutex
	rlTimes  []time.Time
	rlRecent = map[string]time.Time{} // telefon+tételek → mikor (dupla küldés ellen)
	rlOrders = map[string]int{}       // ugyanez → a rendelés száma (a dupla küldésre ezt adjuk vissza)
)

func clip(s string, n int) string {
	s = strings.TrimSpace(s)
	if r := []rune(s); len(r) > n {
		return string(r[:n])
	}
	return s
}

func publicErr(w http.ResponseWriter, code int, msg string) {
	writeJSON(w, code, map[string]string{"error": msg})
}

// quickPrefix: a szabadon leírt rendelések első sora (így a felületek felismerik).
const quickPrefix = "Szabadon leírt rendelés:"

// POST /api/public/quick – „írd le, mit kérsz”: a régi Wix-űrlaphoz hasonló, egyszerű rendelés.
// Az árat a személyzet számolja ki, és visszaigazoláskor vagy átvételkor közli.
func (a *App) handlePublicQuick(w http.ResponseWriter, r *http.Request) {
	var in publicOrderReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	if msg := a.orderingBlocked(); msg != "" {
		publicErr(w, 503, msg)
		return
	}
	if in.Website != "" {
		writeJSON(w, 200, map[string]any{"ok": true, "id": 0, "token": "x"})
		return
	}
	in.Text = clip(in.Text, 1500)
	if len([]rune(in.Text)) < 3 {
		publicErr(w, 400, "Írd le, mit szeretnél rendelni.")
		return
	}
	if msg := dailyOfferCheck(in.Text, time.Now()); msg != "" {
		publicErr(w, 400, msg)
		return
	}
	mode, payment, ok := a.checkContact(w, &in)
	if !ok {
		return
	}
	itemsText := quickPrefix + "\n" + in.Text
	g := keysOf(in.Phone, in.Email, clientKey(r), visitorKey(r))
	key := norm(in.Phone) + "|" + itemsText
	if a.rateGate(w, r, key, g) {
		return
	}
	o := &Order{
		Source: "web", Visitor: g.visitor, Client: g.client, Name: in.Name, Phone: in.Phone, Email: in.Email, Mode: mode,
		Items: itemsText, Note: in.Note, Payment: payment,
		Token: randStr(22, "abcdefghjkmnpqrstuvwxyz23456789"),
		Extra: map[string]string{"Fizetés módja": payment, "Végösszeg": "az árat egyeztetni kell (szabadon leírt rendelés)"},
	}
	if a.dailyFreeDelivery(in.Text, mode, in.City, time.Now()) {
		o.FreeDelivery = true
		o.Extra["Szállítás"] = "ingyenes – napi ajánlat előrendelése " + hhmm(dailyFreeTil) + " előtt"
	}
	if mode == modeDelivery {
		o.City, o.Street = in.City, in.Street
	}
	o.ExtID = "web:" + o.Token
	a.ingest(o)
	rememberOrder(key, o.ID)
	// adventi ajándék a pontosan beárazott (pl. napi ajánlat) rendeléshez
	var snap Order
	a.st.mu.Lock()
	if x := a.find(o.ID); x != nil {
		snap = *x
	}
	a.st.mu.Unlock()
	gifts := a.adventClaim(in.Phone, func(codes []AdventCode, rej map[int]bool, now time.Time) []adventGift {
		return adventQuick(codes, &snap, rej, now)
	})
	var advCodes []string
	a.st.mu.Lock()
	if x := a.find(o.ID); x != nil {
		for _, ag := range gifts {
			x.Items += "\n" + ag.Line
			advCodes = append(advCodes, ag.Code)
		}
		if len(advCodes) > 0 {
			x.Extra["Adventi ajándék"] = strings.Join(advCodes, ", ")
			applyPrice(x)
		}
		if x.Total > 0 {
			x.Extra["Végösszeg"] = totalText(x)
		}
		a.st.saveLocked()
	}
	a.st.mu.Unlock()
	a.adventMarkUsed(advCodes, o.ID)
	log.Printf("Weboldali gyors rendelés #%d", o.ID)
	writeJSON(w, 200, map[string]any{"ok": true, "id": o.ID, "token": o.Token})
}

// POST /api/public/quote {text, mode, city} – a napi ajánlat pontos végösszege még a küldés előtt. Csak akkor ad
// árat, ha a szövegből pontosan kiszámolható (exact); nem ment semmit.
func (a *App) handlePublicQuote(w http.ResponseWriter, r *http.Request) {
	var in struct{ Text, Mode, City string }
	if err := readJSON(r, &in, 8<<10); err != nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	now := time.Now()
	var p Priced
	if isDailyOffer(in.Text) || strings.HasPrefix(strings.TrimSpace(in.Text), "Hétvégi ajánlat") { // más szövegnek úgysem lehet pontos ára
		p = priceItems(quickPrefix+"\n"+clip(in.Text, 1500), now)
	}
	if !p.Exact {
		writeJSON(w, 200, map[string]any{"exact": false})
		return
	}
	mode, fee := modePickup, 0
	if in.Mode == "delivery" {
		mode = modeDelivery
		if fee = a.fee(mode, clip(in.City, 80)); fee > 0 && a.dailyFreeDelivery(in.Text, mode, in.City, now) {
			fee = 0
		}
	}
	writeJSON(w, 200, map[string]any{"exact": true, "food": p.Food, "pack": p.Pack, "fee": fee, "total": p.Food + p.Pack + max(fee, 0)})
}

// checkContact: név, telefon, e-mail, cím és fizetés ellenőrzése (mindkét rendeléstípushoz).
func (a *App) checkContact(w http.ResponseWriter, in *publicOrderReq) (mode, payment string, ok bool) {
	in.Name, in.Phone, in.Email = clip(in.Name, 80), clip(in.Phone, 30), clip(in.Email, 120)
	in.City, in.Street, in.Note = clip(in.City, 80), clip(in.Street, 160), clip(in.Note, 600)
	if in.Name == "" {
		publicErr(w, 400, "Kérjük, add meg a neved.")
		return
	}
	if len(digitsRe.FindAllString(in.Phone, -1)) < 8 {
		publicErr(w, 400, "Kérjük, adj meg egy telefonszámot, amin elérünk.")
		return
	}
	if in.Email != "" && !emailRe.MatchString(in.Email) {
		publicErr(w, 400, "Az e-mail cím nem tűnik helyesnek.")
		return
	}
	mode = modePickup
	if in.Mode == "delivery" {
		mode = modeDelivery
		if in.City == "" || in.Street == "" {
			publicErr(w, 400, "Kiszállításhoz add meg a települést és a címet.")
			return
		}
		if a.fee(modeDelivery, in.City) < 0 {
			publicErr(w, 400, "Erre a településre sajnos nem szállítunk ki. Válaszd az elvitelt, vagy hívj minket: "+a.conf().EtteremTelefon)
			return
		}
	}
	payment = "Készpénz"
	if strings.HasPrefix(norm(in.Payment), "kart") {
		payment = "Kártya"
	}
	return mode, payment, true
}

// POST /api/public/order
func (a *App) handlePublicOrder(w http.ResponseWriter, r *http.Request) {
	var in publicOrderReq
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&in); err != nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	if msg := a.orderingBlocked(); msg != "" {
		publicErr(w, 503, msg)
		return
	}
	if in.Website != "" { // robot
		writeJSON(w, 200, map[string]any{"ok": true, "id": 0, "token": "x"})
		return
	}
	mode, payment, ok := a.checkContact(w, &in)
	if !ok {
		return
	}
	if len(in.Items) == 0 || len(in.Items) > 60 {
		publicErr(w, 400, "A kosár üres.")
		return
	}

	// árak a szerver saját étlapjából
	var lines []string
	sub := 0
	var packs []packLine
	for _, l := range in.Items {
		it := menuIdx[l.ID]
		if it == nil || l.Qty < 1 || l.Qty > 50 {
			publicErr(w, 400, "Az étlap közben változott – frissítsd az oldalt, és próbáld újra.")
			return
		}
		if menuOff[l.ID] {
			publicErr(w, 400, "Elfogyott: "+it.Name+". Vedd ki a kosárból, vagy frissítsd az oldalt.")
			return
		}
		price, label, pk := it.Price, it.Name, it.Pack
		if len(it.Variants) > 0 {
			price = -1
			for _, v := range it.Variants {
				if v.Label == l.Variant {
					price, label, pk = v.Price, it.Name+" "+v.Label, v.Pack
				}
			}
			if price < 0 {
				publicErr(w, 400, "Válassz méretet: "+it.Name)
				return
			}
		}
		if it.Kitchen != "" {
			label += " (" + it.Kitchen + ")"
		}
		if it.Pick != nil {
			c, ok := it.Pick.choice(l.Base, l.Tops)
			if !ok {
				publicErr(w, 400, "Válaszd ki az alapot és a feltéteket: "+it.Name+". Vedd ki a kosárból, és tedd bele újra.")
				return
			}
			label += " [" + c + "]" // a szögletes zárójelet az irányítópult levágja az ételstatisztikában
		}
		sub += price * l.Qty
		packs = append(packs, packLine{it.Role, pk, l.Qty})
		lines = append(lines, fmt.Sprintf("%d× %s – %s Ft", l.Qty, label, formatHUF(price*l.Qty)))
	}
	if len(in.Gifts) > 50 {
		in.Gifts = in.Gifts[:50]
	}
	lines = append(lines, promoLines(in.Items, in.Gifts, time.Now())...)
	pack := packTotal(packs)
	packLn := ""
	if pack > 0 {
		packLn = fmt.Sprintf("Csomagolás (elviteles dobozok) – %s Ft", formatHUF(pack))
	}
	key := norm(in.Phone) + "|" + strings.Join(append(lines, packLn), "\n")

	// védelem: dupla küldés, túl sok rendelés ugyanattól a vendégtől, letiltott vendég
	g := keysOf(in.Phone, in.Email, clientKey(r), visitorKey(r))
	if a.rateGate(w, r, key, g) {
		return
	}
	// adventi naptár: a telefonszámhoz tartozó érvényes ajándék magától bekerül, ha a kosár teljesíti a feltételt
	// (egy lépésben lefoglalva, hogy két egyszerre küldött rendelés ne kapja meg kétszer)
	var advCodes []string
	for _, ag := range a.adventClaim(in.Phone, func(codes []AdventCode, rej map[int]bool, now time.Time) []adventGift {
		gs, _ := adventMatch(codes, in.Items, in.Advent, rej, now, "hu")
		return gs
	}) {
		lines = append(lines, ag.Line)
		sub -= ag.Amount
		advCodes = append(advCodes, ag.Code)
	}
	if packLn != "" {
		lines = append(lines, packLn)
	}
	itemsText := strings.Join(lines, "\n")

	o := &Order{
		Source: "web", Visitor: g.visitor, Client: g.client, Name: in.Name, Phone: in.Phone, Email: in.Email, Mode: mode,
		Items: itemsText, Note: in.Note, Payment: payment,
		Token: randStr(22, "abcdefghjkmnpqrstuvwxyz23456789"),
		Extra: map[string]string{"Fizetés módja": payment},
	}
	if mode == modeDelivery {
		o.City, o.Street = in.City, in.Street
	}
	o.ExtID = "web:" + o.Token
	if len(advCodes) > 0 {
		o.Extra["Adventi ajándék"] = strings.Join(advCodes, ", ")
	}
	a.ingest(o) // kiszámolja a szállítási díjat is
	a.adventMarkUsed(advCodes, o.ID)
	rememberOrder(key, o.ID)
	total := sub + pack
	parts := "étel " + formatHUF(sub)
	if pack > 0 {
		parts += " + csomagolás " + formatHUF(pack)
	}
	totalTxt := formatHUF(total) + " Ft"
	if pack > 0 {
		totalTxt += " (" + parts + ")"
	}
	if o.DeliveryFee > 0 {
		total += o.DeliveryFee
		totalTxt = fmt.Sprintf("%s Ft (%s + szállítás %s)", formatHUF(total), parts, formatHUF(o.DeliveryFee))
	} else if o.DeliveryFee < 0 {
		totalTxt = formatHUF(total) + " Ft + szállítás (egyeztetni)"
	}
	a.st.mu.Lock()
	if x := a.find(o.ID); x != nil {
		x.Total = total
		x.Extra["Végösszeg"] = totalTxt
		a.st.saveLocked()
	}
	a.st.mu.Unlock()
	log.Printf("Weboldali rendelés #%d: %s Ft", o.ID, formatHUF(total))
	writeJSON(w, 200, map[string]any{"ok": true, "id": o.ID, "token": o.Token})
}

// rateGate: dupla küldés és túl sok rendelés elleni védelem. true = a választ már megírta, ne folytasd.
// Előbb a dupla küldést nézzük (az nem számít új rendelésnek), aztán a vendég korlátait (guard.go),
// végül a végső biztosítékot: 10 percen belül összesen 40 rendelés.
func (a *App) rateGate(w http.ResponseWriter, r *http.Request, key string, g guestKeys) bool {
	rlMu.Lock()
	now := time.Now()
	if t, ok := rlRecent[key]; ok && now.Sub(t) < 3*time.Minute {
		rlMu.Unlock()
		a.dupReply(w, key, g)
		return true
	}
	rlMu.Unlock()
	if !a.admit(w, "order", g) {
		return true
	}
	rlMu.Lock()
	keep := rlTimes[:0]
	for _, t := range rlTimes {
		if now.Sub(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	rlTimes = keep
	if t, ok := rlRecent[key]; ok && now.Sub(t) < 3*time.Minute {
		rlMu.Unlock()
		a.dupReply(w, key, g)
		return true
	}
	if len(rlTimes) >= 40 {
		rlMu.Unlock()
		publicErr(w, 429, "Most nagyon sok rendelés érkezik – kérjük, hívj minket telefonon!")
		return true
	}
	rlTimes = append(rlTimes, now)
	rlRecent[key] = now
	for k, t := range rlRecent {
		if now.Sub(t) > 10*time.Minute {
			delete(rlRecent, k)
			delete(rlOrders, k)
		}
	}
	rlMu.Unlock()
	return false
}

// rememberOrder: a dupla küldés felismeréséhez (a kulcs az ajándéksorok nélküli kosár, mert
// a második küldésnél az adventi kód már foglalt, a sorok tehát eltérnének).
func rememberOrder(key string, id int) {
	rlMu.Lock()
	rlOrders[key] = id
	rlMu.Unlock()
}

// dupReply: dupla küldés. Ha ugyanaz a vendég (ugyanaz a böngésző vagy cím), visszakapja a már
// beérkezett rendelését; másnak nem adjuk ki (a token a rendelés állapotát mutatja).
func (a *App) dupReply(w http.ResponseWriter, key string, g guestKeys) {
	if o := a.findByKey(key); o != nil && ((g.visitor != "" && o.Visitor == g.visitor) || o.Client == g.client) {
		writeJSON(w, 200, map[string]any{"ok": true, "id": o.ID, "token": o.Token})
		return
	}
	publicErr(w, 429, "Ezt a rendelést már megkaptuk.")
}

func (a *App) findByKey(key string) *Order {
	rlMu.Lock()
	id := rlOrders[key]
	rlMu.Unlock()
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	for i := len(a.st.Orders) - 1; i >= 0 && i >= len(a.st.Orders)-50; i-- {
		o := a.st.Orders[i]
		if o.Token != "" && ((id > 0 && o.ID == id) || norm(o.Phone)+"|"+o.Items == key) {
			cp := *o
			return &cp
		}
	}
	return nil
}

// GET /api/public/order/{token} – a vendég ezzel látja élőben, hol tart a rendelése.
func (a *App) handlePublicStatus(w http.ResponseWriter, r *http.Request) {
	tok := r.PathValue("token")
	if len(tok) < 16 {
		publicErr(w, 404, "nincs ilyen rendelés")
		return
	}
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	for i := len(a.st.Orders) - 1; i >= 0; i-- {
		o := a.st.Orders[i]
		if o.Token == tok {
			// A vendég csak azt látja, hogy várakozik, elfogadtuk vagy elutasítottuk.
			// A „Kész / átadva” állapot belső ügy, kifelé „elfogadva” marad.
			st, at, eta := o.Status, o.StatusAt, o.ETA
			if st == StDone {
				st = StPreparing
				if o.AcceptedAt.IsZero() { // régi rendelés: nem tudjuk, mikor fogadtuk el
					eta = 0
				} else {
					at = o.AcceptedAt
				}
			}
			writeJSON(w, 200, map[string]any{
				"id": o.ID, "status": st, "eta": eta, "reason": o.Reason,
				"status_at": at, "created": o.Created, "mode": o.Mode,
				"total": o.Total, "delivery_fee": o.DeliveryFee, "items": o.Items, "payment": o.Payment,
				"quick": strings.HasPrefix(o.Items, quickPrefix),
				"exact": o.Total > 0 && !o.TotalEst, // pl. a napi ajánlat fix ára: a vendég is láthatja
			})
			return
		}
	}
	publicErr(w, 404, "nincs ilyen rendelés")
}

// ---------------------------------------------------------------- szüneteltetés

// POST /api/settings/online – online rendelés fogadásának be/kikapcsolása.
func (a *App) handleSettingsOnline(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Paused bool   `json:"paused"`
		Note   string `json:"note"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&in); err != nil {
		publicErr(w, 400, "hibás kérés")
		return
	}
	in.Note = clip(in.Note, 200)
	if err := a.updateConf(func(c *Config) { c.OnlineSzunetel, c.OnlineUzenet = in.Paused, in.Note }); err != nil {
		publicErr(w, 500, "nem sikerült menteni")
		return
	}
	log.Printf("Online rendelés: szünetel=%v", in.Paused)
	writeJSON(w, 200, map[string]any{"ok": true, "paused": in.Paused})
}

// closedToday: ma korábban bezártunk (a személyzet jelezte; éjfélkor magától lejár).
func (a *App) closedToday() bool {
	z := a.conf().KorabbanZarva
	return z != "" && z == todayBudapest(time.Now())
}

// orderingBlocked: üres, ha most lehet online rendelni; különben a vendégnek szóló üzenet.
func (a *App) orderingBlocked() string {
	c := a.conf()
	if a.closedToday() {
		return "Ma már bezártunk. Holnap 11:00-tól újra várjuk a rendelésed! Előrendelést későbbi napra most is leadhatsz."
	}
	if c.OnlineSzunetel {
		msg := "Az online rendelés most szünetel."
		if c.OnlineUzenet != "" {
			msg += " " + c.OnlineUzenet
		}
		return msg + " Telefonon szívesen felvesszük: " + c.EtteremTelefon
	}
	return ""
}

// POST /api/settings/closed {"closed":true} – ma korábban bezártunk / mégis nyitva.
func (a *App) handleSettingsClosed(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Closed bool `json:"closed"`
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 1<<10)).Decode(&in); err != nil {
		publicErr(w, 400, "hibás kérés")
		return
	}
	day := ""
	if in.Closed {
		day = todayBudapest(time.Now())
	}
	if err := a.updateConf(func(c *Config) { c.KorabbanZarva = day }); err != nil {
		publicErr(w, 500, "nem sikerült menteni")
		return
	}
	log.Printf("Korábbi zárás ma: %v", in.Closed)
	writeJSON(w, 200, map[string]any{"ok": true, "closed": in.Closed})
}

// ---------------------------------------------------------------- biztonság

// Az internet felől (Funnel) érkező belépési próbálkozások korlátozása:
// 15 percen belül 8 hibás jelszó után 15 percre lezár. Otthonról (helyi hálózat,
// Tailscale) a belépés ettől függetlenül működik.
var (
	lockMu    sync.Mutex
	lockFails []time.Time
	lockUntil time.Time
)

var loginTries = map[string][]time.Time{}

// loginTry: a próbálkozást a jelszó ellenőrzése előtt számoljuk, így a párhuzamos próbák is beleszámítanak.
// Sikeres belépés után sem töröljük: 10 próba / 15 perc a személyzetnek bőven elég.
func loginTry(addr string, now time.Time) bool {
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		host = addr
	}
	lockMu.Lock()
	defer lockMu.Unlock()
	keep := loginTries[host][:0]
	for _, t := range loginTries[host] {
		if now.Sub(t) < 15*time.Minute {
			keep = append(keep, t)
		}
	}
	if len(keep) >= 10 {
		loginTries[host] = keep
		return false
	}
	loginTries[host] = append(keep, now)
	if len(loginTries) > 5000 {
		loginTries = map[string][]time.Time{host: loginTries[host]}
	}
	return true
}

func loginLocked() bool {
	lockMu.Lock()
	defer lockMu.Unlock()
	return time.Now().Before(lockUntil)
}

func loginFailed() {
	lockMu.Lock()
	defer lockMu.Unlock()
	now := time.Now()
	keep := lockFails[:0]
	for _, t := range lockFails {
		if now.Sub(t) < 15*time.Minute {
			keep = append(keep, t)
		}
	}
	lockFails = append(keep, now)
	if len(lockFails) >= 8 {
		lockUntil = now.Add(15 * time.Minute)
		lockFails = nil
		log.Printf("Figyelem: túl sok hibás belépés az internet felől – a távoli belépés 15 percre zárolva.")
	}
}

// pagePolicy: a lapok csak a saját szerverrel beszélhetnek, idegen címre nem küldhetnek és onnan nem tölthetnek
// be semmit. (A lapok a saját szkriptjüket magukban hordják, ezért kell az 'unsafe-inline'.)
const pagePolicy = "default-src 'self'; script-src 'self' 'unsafe-inline'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
	"object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors "

// Alap biztonsági fejlécek. A rendelőoldal csak a saját oldalunkba ágyazható, a kezelőfelület sehova.
func secHeaders(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hd := w.Header()
		hd.Set("X-Content-Type-Options", "nosniff")
		hd.Set("Referrer-Policy", "same-origin")
		p := r.URL.Path
		if p == "/rendeles" {
			hd.Set("X-Frame-Options", "SAMEORIGIN")
			hd.Set("Content-Security-Policy", pagePolicy+"'self'")
		} else if !strings.HasPrefix(p, "/api/public/") && p != "/logo.png" {
			hd.Set("X-Frame-Options", "DENY")
			hd.Set("Content-Security-Policy", pagePolicy+"'none'")
		}
		h.ServeHTTP(w, r)
	})
}

// visitorKey: a weboldal "vv_id" sütijének hash-e – ugyanúgy képezve, mint a weboldal statisztikájában.
// Csak akkor van, ha a vendég elfogadta a sütit; magát a kódot nem tároljuk.
func visitorKey(r *http.Request) string {
	c, err := r.Cookie("vv_id")
	if err != nil || len(c.Value) != 32 {
		return ""
	}
	for _, ch := range c.Value {
		if !(ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f') {
			return ""
		}
	}
	h := sha256.Sum256([]byte("vadvirag-visitor|" + c.Value))
	return hex.EncodeToString(h[:10])
}

var huDays = []string{"vasárnap", "hétfő", "kedd", "szerda", "csütörtök", "péntek", "szombat"}

// Napi ajánlat (a heti menü napjai): hétköznap 9:00 és 14:00 között rendelhető, mindig az aznapi.
// 9:00 és 11:00 között előrendelés: Zalaszentgrótra, Zalaudvarnokra és Zalaszentlászlóra ilyenkor
// nincs szállítási díj. A weboldal gombja „Napi ajánlat – <nap> (…)” kezdetű szöveget küld
// (a régebbi oldal „Heti menü – …”-t); ebből ismerjük fel.
const (
	dailyFrom    = 9 * 60  // 9:00
	dailyFreeTil = 11 * 60 // 11:00-ig ingyenes a kiszállítás a lenti településekre
	dailyTo      = 14 * 60 // 14:00
)

var dailyFreeTowns = []string{"Zalaszentgrót", "Zalaudvarnok", "Zalaszentlászló"}

// dailyHeadRe: a weboldal gombjának első sora („Napi ajánlat – kedd (dec. 22.), kétfogásos (2 400 Ft)”).
var dailyHeadRe = regexp.MustCompile(`^(?:Napi ajánlat|Heti menü) – \pL+ \([^)]{3,12}\), (?:két|három)fogásos(?: \([\d \x{00a0}]+ Ft\))?`)

func isDailyOffer(text string) bool {
	t := strings.TrimSpace(text)
	return strings.HasPrefix(t, "Napi ajánlat") || strings.HasPrefix(t, "Heti menü")
}

func budapestNow(now time.Time) time.Time {
	if loc, err := time.LoadLocation("Europe/Budapest"); err == nil {
		return now.In(loc)
	}
	return now
}

func hhmm(m int) string { return fmt.Sprintf("%d:%02d", m/60, m%60) }

// dailyOfferCheck: üres, ha rendelhető; különben a vendégnek szóló magyarázat.
func dailyOfferCheck(text string, now time.Time) string {
	if !isDailyOffer(text) {
		return ""
	}
	now = budapestNow(now)
	today := huDays[now.Weekday()]
	if now.Weekday() == time.Saturday || now.Weekday() == time.Sunday {
		return "A napi ajánlatot csak hétköznap lehet rendelni. Az étlapról vagy a hétvégi ajánlatból most is rendelhetsz!"
	}
	if m := now.Hour()*60 + now.Minute(); m < dailyFrom || m >= dailyTo {
		return "A napi ajánlat " + hhmm(dailyFrom) + " és " + hhmm(dailyTo) + " között rendelhető. Az étlapról most is rendelhetsz!"
	}
	first := strings.SplitN(strings.TrimSpace(text), "\n", 2)[0]
	for _, d := range huDays {
		if strings.Contains(first, "– "+d) && d != today {
			return "Mindig csak az aznapi napi ajánlat rendelhető (ma: " + today + ")."
		}
	}
	return ""
}

// dailyFreeDelivery: napi ajánlat előrendelése 11:00 előtt a kedvezményes településekre.
func (a *App) dailyFreeDelivery(text, mode, city string, now time.Time) bool {
	if !isDailyOffer(text) || mode != modeDelivery {
		return false
	}
	now = budapestNow(now)
	if m := now.Hour()*60 + now.Minute(); m < dailyFrom || m >= dailyFreeTil {
		return false
	}
	e := a.match(city)
	if e == nil {
		return false
	}
	for _, t := range dailyFreeTowns {
		if norm(t) == e.norm {
			return true
		}
	}
	return false
}
