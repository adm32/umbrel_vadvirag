package main

// Adventi naptár (advent.json). A weboldalon minden nap egy ajtó nyitható ki; mögötte egy ajándék,
// ami csak rendeléssel jár, telefonszámonként naponta egyszer.
//
//   - Kinyitás: a vendég egyszer megadja a nevét, telefonszámát és e-mail-címét. A naphoz és a
//     telefonszámhoz kap egy kódot (ADV-XXXXX), e-mailben QR-kóddal együtt is. A kód 3 napig él.
//   - Online rendelés: nem kell kódot beírni. Ha ugyanazzal a telefonszámmal rendel, és a rendelés
//     teljesíti a feltételt, az ajándék magától bekerül a rendelésbe (0 Ft-os sor vagy kedvezmény).
//   - Helyben: a vendég megmutatja a kódot / QR-kódot, a személyzet a Rendelések appban beolvassa
//     és jóváhagyja. Minden kód egyszer használható; ha a rendelést elutasítjuk, a kód újra él.
//   - Sorsolás: aki legalább 3 napon kinyitotta az ajtót, benne van. A nyertes egy hónapig
//     érvényes kódot kap a nyereményre.
//
// Adatok: adventi.json a DATA_DIR-ben (a játék után törölhető).

import (
	"crypto/rand"
	_ "embed"
	"encoding/json"
	"fmt"
	"html"
	"log"
	"math/big"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"

	"vadvirag/kozos"
)

//go:embed advent.json
var adventJSON []byte

type AdventRule struct {
	Need          []string `json:"need,omitempty"`
	NeedVariant   string   `json:"need_variant,omitempty"`
	Min           int      `json:"min,omitempty"`
	Free          string   `json:"free,omitempty"`
	ChoiceSection string   `json:"choice_section,omitempty"`
	DiscountPct   int      `json:"discount_pct,omitempty"`
	DailyOK       bool     `json:"daily_ok,omitempty"` // a napi/hétvégi ajánlat (szövegesen leadott rendelés) is teljesíti a „need” feltételt
	Value         int      `json:"value,omitempty"`    // az ajándék itallapi ára, ha nincs az online étlapon (csak a kimutatáshoz)
}

type AdventDay struct {
	Date string            `json:"date"`
	Draw bool              `json:"draw,omitempty"`
	Art  string            `json:"art,omitempty"` // a weboldalon az ajtó mögötti kép: /img/advent/<art>.webp
	Gift map[string]string `json:"gift"`
	Cond map[string]string `json:"cond"`
	Rule AdventRule        `json:"rule"`
}

type AdventConf struct {
	ID         string            `json:"id"`
	ShowFrom   string            `json:"show_from"`
	ShowUntil  string            `json:"show_until"`
	DrawClose  string            `json:"draw_close"`
	DrawMin    int               `json:"draw_min"`
	ValidDays  int               `json:"valid_days"`
	PrizeUntil string            `json:"prize_until"`
	Prize      map[string]string `json:"prize"`
	Days       []AdventDay       `json:"days"`
}

var advent *AdventConf

func init() {
	var c AdventConf
	if err := json.Unmarshal(adventJSON, &c); err != nil {
		log.Printf("advent.json hibás: %v", err)
		return
	}
	if c.ID != "" && len(c.Days) > 0 {
		if c.ValidDays < 1 {
			c.ValidDays = 3
		}
		if c.DrawMin < 1 {
			c.DrawMin = 3
		}
		advent = &c
	}
}

// adventNow: a pontos idő (tesztben átírható; helyi kipróbáláshoz az ADVENT_NOW környezeti változó).
var adventNow = func() time.Time {
	if s := os.Getenv("ADVENT_NOW"); s != "" {
		if t := bpTime(s); !t.IsZero() {
			return t
		}
	}
	return time.Now()
}

func bpLoc() *time.Location {
	if loc, err := time.LoadLocation("Europe/Budapest"); err == nil {
		return loc
	}
	return time.FixedZone("CET", 3600)
}

func bpDay(t time.Time) string { return t.In(bpLoc()).Format("2006-01-02") }

// dayEnd: a nap utolsó pillanata (a következő nap 0:00) budapesti idő szerint.
func dayEnd(day string) time.Time { return bpTime(day).AddDate(0, 0, 1) }

func (c *AdventConf) day(d string) *AdventDay {
	for i := range c.Days {
		if c.Days[i].Date == d {
			return &c.Days[i]
		}
	}
	return nil
}

// adventLive: a személyzetnek az első ajtótól a nyeremény lejártáig kell a kódellenőrzés.
func adventLive(now time.Time) bool {
	c := advent
	return c != nil && !now.Before(bpTime(c.Days[0].Date)) && now.Before(dayEnd(c.PrizeUntil))
}

func (c *AdventConf) shown(now time.Time) bool {
	return c != nil && !now.Before(bpTime(c.ShowFrom)) && now.Before(bpTime(c.ShowUntil))
}

// ---------------------------------------------------------------- tárolás

type AdventCode struct {
	Code    string    `json:"code"`
	Day     string    `json:"day"`
	Prize   bool      `json:"prize,omitempty"`
	Name    string    `json:"name"`
	Phone   string    `json:"phone"`
	Tel     string    `json:"tel"` // phoneKey
	Email   string    `json:"email"`
	Lang    string    `json:"lang,omitempty"`
	Device  string    `json:"device,omitempty"`
	Client  string    `json:"client,omitempty"`
	Created time.Time `json:"created"`
	Until   time.Time `json:"until"`
	UsedAt  time.Time `json:"used_at,omitempty"`
	UsedHow string    `json:"used_how,omitempty"` // "online #12" | "helyben"
	OrderID int       `json:"order_id,omitempty"`
	Mail    string    `json:"mail,omitempty"` // sent | failed | none | limit
}

type AdventOpen struct {
	Tel    string    `json:"tel"`
	Day    string    `json:"day"`
	Device string    `json:"device,omitempty"`
	Client string    `json:"client,omitempty"`
	At     time.Time `json:"at"`
}

type AdventWinner struct {
	Tel   string    `json:"tel"`
	Name  string    `json:"name"`
	Phone string    `json:"phone"`
	Email string    `json:"email"`
	Code  string    `json:"code"`
	At    time.Time `json:"at"`
	Mail  string    `json:"mail,omitempty"`
}

type adventData struct {
	Codes   []AdventCode   `json:"codes"`
	Opens   []AdventOpen   `json:"opens"`
	Winners []AdventWinner `json:"winners,omitempty"`
}

var adventMu sync.Mutex

// adventPath: minden év naptára külön fájlba kerül (2026: adventi.json, utána pl. adventi-2027.json),
// így a régi nyertes és a régi kódok nem keverednek az újjal.
func (a *App) adventPath() string {
	if advent != nil && advent.ID != "advent-2026" {
		return filepath.Join(a.dataDir, "adventi-"+strings.TrimPrefix(filepath.Base(advent.ID), "advent-")+".json")
	}
	return filepath.Join(a.dataDir, "adventi.json")
}

func (a *App) adventLoad() *adventData {
	d := &adventData{}
	if b, err := os.ReadFile(a.adventPath()); err == nil {
		json.Unmarshal(b, d)
	}
	return d
}

func (a *App) adventSave(d *adventData) {
	b, _ := json.MarshalIndent(d, "", " ")
	tmp := a.adventPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err == nil {
		os.Rename(tmp, a.adventPath())
	} else {
		log.Printf("adventi.json mentése: %v", err)
	}
}

const codeChars = "23456789ABCDEFGHJKMNPQRSTUVWXYZ"

func newAdventCode(d *adventData, n int) string {
	for {
		c := "ADV-" + randStr(n, codeChars)
		dup := false
		for _, x := range d.Codes {
			if x.Code == c {
				dup = true
			}
		}
		if !dup {
			return c
		}
	}
}

// normCode: a beírt vagy beolvasott kód egységes alakja (kis betű, szóköz, hiányzó „ADV-”, teljes link is jó).
var codeInURL = regexp.MustCompile(`(?i)kod=([A-Z0-9-]+)`)

func normCode(s string) string {
	s = strings.TrimSpace(s)
	if m := codeInURL.FindStringSubmatch(s); m != nil {
		s = m[1]
	}
	s = strings.ToUpper(strings.NewReplacer(" ", "", "-", "", "–", "").Replace(s))
	if len(s) > 5 {
		s = strings.TrimPrefix(s, "ADV")
	}
	if s == "" || len(s) > 8 {
		return ""
	}
	return "ADV-" + s
}

// rejectedOrders: az elutasított rendelések (a hozzájuk tartozó kód újra felhasználható).
func (a *App) rejectedOrders() map[int]bool {
	out := map[int]bool{}
	if a.st == nil {
		return out
	}
	a.st.mu.Lock()
	defer a.st.mu.Unlock()
	for _, o := range a.st.Orders {
		if o.Status == StRejected {
			out[o.ID] = true
		}
	}
	return out
}

func (c *AdventCode) used(rej map[int]bool) bool {
	if c.UsedAt.IsZero() {
		return false
	}
	return !(c.OrderID > 0 && rej[c.OrderID])
}

// ---------------------------------------------------------------- ajándék a rendelésben

type adventGift struct {
	Code   string `json:"code"`
	Line   string `json:"line"`             // ami a rendelésbe kerül
	Text   string `json:"text"`             // amit a vendég lát
	Amount int    `json:"amount,omitempty"` // kedvezmény Ft-ban
}

type adventHint struct {
	Code string `json:"code"`
	Text string `json:"text"`
}

// adventMatch: a vendég érvényes kódjai közül melyik ajándék jár erre a kosárra, és mi hiányzik a többihez.
// choice: a választható ajándék (mártogatós) azonosítója.
func adventMatch(codes []AdventCode, items []publicLine, choice string, rej map[int]bool, now time.Time, lang string) ([]adventGift, []adventHint) {
	c := advent
	if c == nil {
		return nil, nil
	}
	if lang == "" {
		lang = "hu"
	}
	sub := 0
	type line struct {
		sec, variant string
		total        int
	}
	var ls []line
	for _, l := range items {
		it := menuIdx[l.ID]
		if it == nil || l.Qty < 1 {
			continue
		}
		price := it.Price
		for _, v := range it.Variants {
			if v.Label == l.Variant {
				price = v.Price
			}
		}
		sec := ""
		for _, s := range menuSections {
			for _, x := range s.Items {
				if x.ID == l.ID {
					sec = s.ID
				}
			}
		}
		ls = append(ls, line{sec, l.Variant, price * l.Qty})
		sub += price * l.Qty
	}
	var gifts []adventGift
	var hints []adventHint
	for _, k := range codes {
		if k.Prize || k.used(rej) || !now.Before(k.Until) {
			continue
		}
		d := c.day(k.Day)
		if d == nil || d.Draw {
			continue
		}
		r := d.Rule
		needOK, needSum := len(r.Need) == 0, 0
		for _, l := range ls {
			for _, s := range r.Need {
				if l.sec == s && (r.NeedVariant == "" || strings.Contains(l.variant, r.NeedVariant)) {
					needOK = true
					needSum += l.total
				}
			}
		}
		gift := d.Gift[lang]
		switch {
		case !needOK:
			hints = append(hints, adventHint{k.Code, map[string]string{
				"hu": "Adventi ajándékod vár: " + d.Gift["hu"] + ". " + d.Cond["hu"],
				"en": "Your advent gift is waiting: " + d.Gift["en"] + ". " + d.Cond["en"],
				"de": "Ihr Adventsgeschenk wartet: " + d.Gift["de"] + ". " + d.Cond["de"]}[lang]})
			continue
		case r.Min > 0 && sub < r.Min:
			miss := formatHUF(r.Min-sub) + " Ft"
			hints = append(hints, adventHint{k.Code, map[string]string{
				"hu": "Még " + miss + ", és jár az adventi ajándékod: " + d.Gift["hu"] + ".",
				"en": "Add " + miss + " more and you get your advent gift: " + d.Gift["en"] + ".",
				"de": "Noch " + miss + ", dann bekommen Sie Ihr Adventsgeschenk: " + d.Gift["de"] + "."}[lang]})
			continue
		}
		g := adventGift{Code: k.Code, Text: gift}
		switch {
		case r.DiscountPct > 0:
			g.Amount = needSum * r.DiscountPct / 100
			g.Line = fmt.Sprintf("Adventi kedvezmény (%s): −%d%% a burger boxokra – −%s Ft", k.Code, r.DiscountPct, formatHUF(g.Amount))
			g.Text = fmt.Sprintf("%s: −%s Ft", gift, formatHUF(g.Amount))
		case r.ChoiceSection != "":
			pick := adventChoices(r.ChoiceSection)
			if len(pick) == 0 {
				continue
			}
			name := pick[0].Name
			for _, p := range pick {
				if p.ID == choice {
					name = p.Name
				}
			}
			g.Line = fmt.Sprintf("1× Adventi ajándék (%s): %s – 0 Ft", k.Code, name)
		default:
			g.Line = fmt.Sprintf("1× Adventi ajándék (%s): %s – 0 Ft", k.Code, r.Free)
		}
		gifts = append(gifts, g)
	}
	return gifts, hints
}

type adventChoice struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

func adventChoices(section string) []adventChoice {
	var out []adventChoice
	for _, s := range publicMenu {
		if s.ID != section {
			continue
		}
		for _, it := range s.Items {
			out = append(out, adventChoice{it.ID, it.Name})
		}
	}
	return out
}

// adventQuick: szövegesen leadott (pl. napi ajánlat) rendelésnél csak a pontosan beárazott rendelés
// kaphat ajándékot: az összeghatáros ajándékot, illetve ahol a napi ajánlat is számít (daily_ok).
func adventQuick(codes []AdventCode, o *Order, rej map[int]bool, now time.Time) []adventGift {
	c := advent
	if c == nil || o.TotalEst || o.Food <= 0 {
		return nil
	}
	var out []adventGift
	for _, k := range codes {
		if k.Prize || k.used(rej) || !now.Before(k.Until) {
			continue
		}
		d := c.day(k.Day)
		if d == nil || d.Draw || d.Rule.Free == "" || d.Rule.DiscountPct > 0 || d.Rule.ChoiceSection != "" {
			continue
		}
		if len(d.Rule.Need) > 0 && !d.Rule.DailyOK {
			continue
		}
		if o.Food < d.Rule.Min {
			continue
		}
		out = append(out, adventGift{Code: k.Code, Text: d.Gift["hu"], Line: fmt.Sprintf("1× Adventi ajándék (%s): %s – 0 Ft", k.Code, d.Rule.Free)})
	}
	return out
}

// adventFor: a telefonszámhoz tartozó napi kódok (a nyeremény nélkül).
func (a *App) adventFor(phone string) []AdventCode {
	tel := guestPhone(phone)
	if tel == "" || advent == nil {
		return nil
	}
	adventMu.Lock()
	defer adventMu.Unlock()
	var out []AdventCode
	for _, c := range a.adventLoad().Codes {
		if c.Tel == tel && !c.Prize {
			out = append(out, c)
		}
	}
	return out
}

// adventClaim: a vendég érvényes kódjai közül azok lefoglalása, amelyeket a pick kiválaszt – egy lépésben,
// hogy két egyszerre küldött rendelés ne kapja meg ugyanazt az ajándékot. A rendelés száma utána kerül rá.
func (a *App) adventClaim(phone string, pick func(codes []AdventCode, rej map[int]bool, now time.Time) []adventGift) []adventGift {
	tel := guestPhone(phone)
	if tel == "" || advent == nil {
		return nil
	}
	rej, now := a.rejectedOrders(), adventNow()
	adventMu.Lock()
	defer adventMu.Unlock()
	d := a.adventLoad()
	var mine []AdventCode
	for _, c := range d.Codes {
		if c.Tel == tel && !c.Prize {
			mine = append(mine, c)
		}
	}
	gifts := pick(mine, rej, now)
	if len(gifts) == 0 {
		return nil
	}
	for i := range d.Codes {
		for _, g := range gifts {
			if d.Codes[i].Code == g.Code {
				d.Codes[i].UsedAt, d.Codes[i].UsedHow, d.Codes[i].OrderID = now, "online", 0
			}
		}
	}
	a.adventSave(d)
	return gifts
}

// adventMarkUsed: a rendeléshez felhasznált kódok megjelölése.
func (a *App) adventMarkUsed(codes []string, orderID int) {
	if len(codes) == 0 {
		return
	}
	adventMu.Lock()
	defer adventMu.Unlock()
	d := a.adventLoad()
	for i := range d.Codes {
		for _, c := range codes {
			if d.Codes[i].Code == c {
				d.Codes[i].UsedAt = adventNow()
				d.Codes[i].UsedHow = fmt.Sprintf("online #%d", orderID)
				d.Codes[i].OrderID = orderID
			}
		}
	}
	a.adventSave(d)
}

// ---------------------------------------------------------------- nyilvános végpontok

// GET /api/public/advent – a naptár: a napok (a jövőbeli ajándékok nélkül), a mai nap, a sorsolás.
func (a *App) handlePublicAdvent(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-cache")
	c, now := advent, adventNow()
	pv, isPv := previewDay(r)
	if isPv {
		now = bpTime(pv).Add(12 * time.Hour)
	} else if !c.shown(now) {
		writeJSON(w, 200, map[string]any{"active": false})
		return
	}
	today := bpDay(now)
	type pubDay struct {
		Date string            `json:"date"`
		Draw bool              `json:"draw,omitempty"`
		Art  string            `json:"art,omitempty"`
		Gift map[string]string `json:"gift,omitempty"`
		Cond map[string]string `json:"cond,omitempty"`
	}
	var days []pubDay
	for _, d := range c.Days {
		p := pubDay{Date: d.Date, Draw: d.Draw}
		if d.Date <= today { // a jövőbeli ajtók tartalma titok
			p.Gift, p.Cond, p.Art = d.Gift, d.Cond, d.Art
		}
		days = append(days, p)
	}
	out := map[string]any{"active": true, "id": c.ID, "today": today, "days": days, "draw_min": c.DrawMin,
		"draw_close": c.DrawClose, "draw_closed": !now.Before(bpTime(c.DrawClose)), "valid_days": c.ValidDays, "prize": c.Prize,
		"prize_until": c.PrizeUntil, "choices": adventChoices("szoszok-es-martogatosok")}
	if isPv {
		out["preview"] = map[string]string{"from": c.ShowFrom, "to": bpDay(bpTime(c.Days[len(c.Days)-1].Date).AddDate(0, 0, 1))}
	}
	writeJSON(w, 200, out)
}

// ---------------------------------------------------------------- előnézet a tulajdonosnak
//
// Az Irányítópult a belső porton kér egy rövid életű kulcsot (GET /dash/advent/preview), és azzal nyitja meg
// a weboldalt: /?elonezet=KULCS&nap=2026-12-15. A nyilvános végpontok ekkor úgy válaszolnak, mintha az a nap
// lenne, de semmit nem mentenek és nem küldenek el. Kulcs nélkül a jövőbeli ajándékok továbbra is titkok.

var (
	pvMu     sync.Mutex
	pvTokens = map[string]time.Time{}
)

func newPreviewToken() string {
	pvMu.Lock()
	defer pvMu.Unlock()
	now := time.Now()
	for k, t := range pvTokens {
		if now.After(t) {
			delete(pvTokens, k)
		}
	}
	t := randStr(24, codeChars)
	pvTokens[t] = now.Add(3 * time.Hour)
	return t
}

// previewDay: érvényes előnézeti kulcs esetén a megnézett nap (a megjelenéstől a naptár utáni napig).
func previewDay(r *http.Request) (string, bool) {
	q := r.URL.Query()
	t := q.Get("elonezet")
	if t == "" || advent == nil {
		return "", false
	}
	pvMu.Lock()
	exp, ok := pvTokens[t]
	pvMu.Unlock()
	if !ok || time.Now().After(exp) {
		return "", false
	}
	c := advent
	day, last := q.Get("nap"), bpDay(bpTime(c.Days[len(c.Days)-1].Date).AddDate(0, 0, 1))
	if _, err := time.Parse("2006-01-02", day); err != nil || day < c.ShowFrom || day > last {
		day = c.Days[0].Date
	}
	return day, true
}

// previewCode: napról napra ugyanaz a mintakód (érvényes alakú, így a QR-kép is elkészül).
func previewCode(day string) string {
	h := uint32(2166136261)
	for _, b := range []byte(day) {
		h = (h ^ uint32(b)) * 16777619
	}
	out := []byte("ADV-")
	for i := 0; i < 5; i++ {
		out = append(out, codeChars[h%uint32(len(codeChars))])
		h /= uint32(len(codeChars))
		h ^= h << 7
	}
	return string(out)
}

// previewState: mintha a vendég eddig minden nap kinyitotta volna az ajtót (a mait csak withToday esetén).
func previewState(day string, withToday bool, email string) map[string]any {
	c := advent
	now := bpTime(day).Add(12 * time.Hour)
	opened := []string{}
	codes := []map[string]any{}
	for _, d := range c.Days {
		if d.Date > day || (d.Date == day && !withToday) {
			continue
		}
		opened = append(opened, d.Date)
		if d.Draw {
			continue
		}
		until := dayEnd(d.Date).AddDate(0, 0, c.ValidDays-1)
		st := "valid"
		if !now.Before(until) {
			st = "expired"
		}
		codes = append(codes, map[string]any{"day": d.Date, "code": previewCode(d.Date), "until": bpDay(until.Add(-time.Second)), "state": st, "mine": true})
	}
	if email == "" {
		email = "pelda@example.com"
	}
	return map[string]any{"opened": opened, "codes": codes, "email": maskEmail(email), "in_draw": len(opened) >= c.DrawMin, "preview": true}
}

// handlePreview: az előnézeti kérésekre adott válasz (nyitás, állapot, újraküldés, kosár) – mentés nélkül.
func (a *App) handlePreview(w http.ResponseWriter, r *http.Request, kind string) bool {
	day, ok := previewDay(r)
	if !ok {
		return false
	}
	var in adventReq
	readJSON(r, &in, 8<<10)
	switch kind {
	case "open":
		d := advent.day(day)
		if d == nil {
			writeJSON(w, 400, map[string]string{"error": "Ezen a napon nincs ajtó."})
			return true
		}
		out := previewState(day, true, in.Email)
		out["ok"], out["day"], out["draw"], out["gift"], out["cond"] = true, day, d.Draw, d.Gift, d.Cond
		if !d.Draw {
			out["code"] = previewCode(day)
			out["until"] = bpDay(dayEnd(day).AddDate(0, 0, advent.ValidDays-1).Add(-time.Second))
		}
		writeJSON(w, 200, out)
	case "me":
		writeJSON(w, 200, previewState(day, false, in.Email))
	case "resend":
		writeJSON(w, 200, map[string]any{"ok": true, "email": maskEmail("pelda@example.com")})
	default:
		writeJSON(w, 200, map[string]any{"gifts": []any{}, "hints": []any{}})
	}
	return true
}

type adventReq struct {
	Name    string `json:"name"`
	Phone   string `json:"phone"`
	Email   string `json:"email"`
	Device  string `json:"device"`
	Lang    string `json:"lang"`
	Website string `json:"website"`
}

// adventState: amit a vendég a saját telefonszámáról lát (kinyitott napok, kódjai).
func (a *App) adventState(d *adventData, tel, device string, now time.Time) map[string]any {
	rej := a.rejectedOrders()
	opened := []string{}
	seen := map[string]bool{}
	for _, o := range d.Opens {
		if o.Tel == tel && !seen[o.Day] && o.At.Before(bpTime(advent.DrawClose)) {
			seen[o.Day] = true
			opened = append(opened, o.Day)
		}
	}
	sort.Strings(opened)
	type pubCode struct {
		Code  string `json:"code,omitempty"`
		Day   string `json:"day"`
		Until string `json:"until"`
		State string `json:"state"` // valid | used | expired
		Mine  bool   `json:"mine"`  // ezen az eszközön nyitották ki (csak ekkor mutatjuk a kódot)
		Prize bool   `json:"prize,omitempty"`
	}
	codes := []pubCode{}
	email, known := "", false
	for _, o := range d.Opens {
		if o.Tel == tel && device != "" && o.Device == device {
			known = true
		}
	}
	for _, c := range d.Codes {
		if c.Tel != tel {
			continue
		}
		if !c.Prize {
			email = c.Email
		}
		// a nyeremény kódját csak e-mailben adjuk ki (a telefonszám nem titok)
		p := pubCode{Day: c.Day, Until: bpDay(c.Until.Add(-time.Second)), State: "valid", Mine: !c.Prize && device != "" && c.Device == device, Prize: c.Prize}
		if c.used(rej) {
			p.State = "used"
		} else if !now.Before(c.Until) {
			p.State = "expired"
		}
		if p.Mine {
			p.Code = c.Code
		}
		codes = append(codes, p)
	}
	if !known {
		email = "" // idegen eszköz: a (takart) e-mail-címet sem mutatjuk
	}
	return map[string]any{"opened": opened, "codes": codes, "email": maskEmail(email), "in_draw": len(opened) >= advent.DrawMin}
}

func maskEmail(e string) string {
	at := strings.Index(e, "@")
	if at < 1 {
		return ""
	}
	u := []rune(e[:at])
	if len(u) <= 2 {
		return string(u[0]) + "…" + e[at:]
	}
	return string(u[:2]) + "…" + e[at:]
}

// POST /api/public/advent/open – a mai ajtó kinyitása.
func (a *App) handlePublicAdventOpen(w http.ResponseWriter, r *http.Request) {
	if a.handlePreview(w, r, "open") {
		return
	}
	var in adventReq
	if err := readJSON(r, &in, 8<<10); err != nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	c, now := advent, adventNow()
	if c == nil || !c.shown(now) {
		publicErr(w, 400, "Az adventi naptár most nem elérhető.")
		return
	}
	today := bpDay(now)
	d := c.day(today)
	if d == nil {
		publicErr(w, 400, "Ma nincs kinyitható ajtó.")
		return
	}
	if d.Draw && !now.Before(bpTime(c.DrawClose)) {
		publicErr(w, 400, "A sorsolás már lezárult. Köszönjük, hogy játszottál!")
		return
	}
	if in.Website != "" {
		writeJSON(w, 200, map[string]any{"ok": true})
		return
	}
	in.Name, in.Email = strings.TrimSpace(in.Name), strings.TrimSpace(in.Email)
	tel := guestPhone(in.Phone)
	switch {
	case len([]rune(in.Name)) < 2:
		publicErr(w, 400, "Kérjük, írd be a neved.")
		return
	case tel == "" || len(phoneKey(in.Phone)) < 9:
		publicErr(w, 400, "Kérjük, ellenőrizd a telefonszámot (pl. 06 30 123 4567).")
		return
	case !emailRe.MatchString(in.Email):
		publicErr(w, 400, "Kérjük, ellenőrizd az e-mail-címet – ide küldjük a kódot.")
		return
	}
	g := keysOf(in.Phone, in.Email, clientKey(r), "")
	if !a.admit(w, "advent", g) {
		return
	}
	lang := in.Lang
	if lang != "en" && lang != "de" {
		lang = "hu"
	}
	device := clip(strings.TrimSpace(in.Device), 40)

	adventMu.Lock()
	data := a.adventLoad()
	have := false
	for _, o := range data.Opens {
		if o.Tel == tel && o.Day == today {
			have = true
		}
	}
	if !have {
		data.Opens = append(data.Opens, AdventOpen{Tel: tel, Day: today, Device: device, Client: g.client, At: now})
	}
	// ha a számot már más eszközön használták, ezen az eszközön nem mutatjuk a kódot, és az e-mailt
	// is az először megadott címre küldjük – így aki más számát írja be, nem jut a kódjához
	devs, firstEmail := map[string]bool{}, ""
	for _, o := range data.Opens {
		if o.Tel == tel && o.Day != today && o.Device != "" {
			devs[o.Device] = true
		}
	}
	for _, c := range data.Codes {
		if c.Tel == tel && !c.Prize && firstEmail == "" {
			firstEmail = c.Email
		}
	}
	newDev := len(devs) > 0 && !devs[device]
	var code *AdventCode
	fresh := false
	if !d.Draw {
		for i := range data.Codes {
			if data.Codes[i].Tel == tel && data.Codes[i].Day == today && !data.Codes[i].Prize {
				code = &data.Codes[i]
			}
		}
		if code == nil {
			email, dev := clip(in.Email, 120), device
			if newDev {
				dev = ""
				if firstEmail != "" {
					email = firstEmail
				}
			}
			data.Codes = append(data.Codes, AdventCode{Code: newAdventCode(data, 5), Day: today, Name: clip(in.Name, 60), Phone: clip(in.Phone, 30),
				Tel: tel, Email: email, Lang: lang, Device: dev, Client: g.client, Created: now,
				Until: dayEnd(today).AddDate(0, 0, c.ValidDays-1)})
			code = &data.Codes[len(data.Codes)-1]
			fresh = true
		}
	}
	var mailCode AdventCode
	if fresh {
		mailCode = *code
	}
	resp := map[string]any{"ok": true, "day": today, "draw": d.Draw, "gift": d.Gift, "cond": d.Cond}
	if code != nil {
		resp["until"] = bpDay(code.Until.Add(-time.Second))
		if code.Device != "" && code.Device == device {
			resp["code"] = code.Code
		} else {
			resp["already"] = true // máshonnan nyitották ki: a kódot nem mutatjuk, e-mailben megvan
		}
	}
	for k, v := range a.adventState(data, tel, device, now) {
		resp[k] = v
	}
	a.adventSave(data)
	adventMu.Unlock()
	if fresh && a.smtpEnabled() {
		go a.adventMail(mailCode)
	}
	writeJSON(w, 200, resp)
}

// POST /api/public/advent/me – a vendég állapota (a böngésző megjegyzi a telefonszámát).
func (a *App) handlePublicAdventMe(w http.ResponseWriter, r *http.Request) {
	if a.handlePreview(w, r, "me") {
		return
	}
	var in adventReq
	if err := readJSON(r, &in, 8<<10); err != nil || advent == nil {
		writeJSON(w, 200, map[string]any{"opened": []string{}})
		return
	}
	tel := guestPhone(in.Phone)
	if tel == "" {
		writeJSON(w, 200, map[string]any{"opened": []string{}})
		return
	}
	device := clip(strings.TrimSpace(in.Device), 40)
	adventMu.Lock()
	d := a.adventLoad()
	known := false
	for _, o := range d.Opens {
		if o.Tel == tel && device != "" && o.Device == device {
			known = true
		}
	}
	var st map[string]any
	if known { // a telefonszám nem titok: más eszközről nem mutatjuk, ki mit nyitott ki
		st = a.adventState(d, tel, device, adventNow())
	}
	adventMu.Unlock()
	if st == nil {
		st = map[string]any{"opened": []string{}, "codes": []any{}}
	}
	writeJSON(w, 200, st)
}

// POST /api/public/advent/resend – a vendég érvényes kódjainak újraküldése e-mailben (naponta kétszer).
func (a *App) handlePublicAdventResend(w http.ResponseWriter, r *http.Request) {
	if a.handlePreview(w, r, "resend") {
		return
	}
	var in adventReq
	if err := readJSON(r, &in, 8<<10); err != nil || advent == nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	tel := guestPhone(in.Phone)
	now := adventNow()
	rej := a.rejectedOrders()
	adventMu.Lock()
	var send []AdventCode
	for _, c := range a.adventLoad().Codes {
		if c.Tel == tel && !c.used(rej) && now.Before(c.Until) {
			send = append(send, c)
		}
	}
	adventMu.Unlock()
	if len(send) == 0 {
		publicErr(w, 404, "Ehhez a telefonszámhoz most nincs érvényes kód.")
		return
	}
	if !ackAllowed("advent:"+send[0].Email, now) {
		publicErr(w, 429, "Ma már elküldtük e-mailben – nézd meg a levelek között (a Promóciók mappában is).")
		return
	}
	for _, c := range send {
		go a.adventMail(c)
	}
	writeJSON(w, 200, map[string]any{"ok": true, "email": maskEmail(send[0].Email)})
}

// GET /api/public/advent/qr/{code} – a kód QR-képe (a beolvasott link a naptárat nyitja meg a kóddal).
func (a *App) handlePublicAdventQR(w http.ResponseWriter, r *http.Request) {
	// csak a formát nézzük: ha a létezést is, a kódok végigpróbálgathatók lennének
	code := normCode(r.PathValue("code"))
	if !codeShapeRe.MatchString(code) {
		http.NotFound(w, r)
		return
	}
	b, err := kozos.QRPNG(adventQRText(code), 10)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	w.Write(b)
}

var codeShapeRe = regexp.MustCompile(`^ADV-[2-9A-HJKMNP-Z]{5,6}$`)

func adventQRText(code string) string { return "https://vadviragetterem.com/advent?kod=" + code }

// POST /api/public/advent/check {phone, items, choice, lang} – a kosárnak: milyen ajándék jár, mi hiányzik.
func (a *App) handlePublicAdventCheck(w http.ResponseWriter, r *http.Request) {
	if a.handlePreview(w, r, "check") {
		return
	}
	var in struct {
		Phone  string       `json:"phone"`
		Items  []publicLine `json:"items"`
		Choice string       `json:"choice"`
		Lang   string       `json:"lang"`
	}
	if err := readJSON(r, &in, 64<<10); err != nil || advent == nil || len(in.Items) > 60 {
		writeJSON(w, 200, map[string]any{"gifts": []any{}})
		return
	}
	codes := a.adventFor(in.Phone)
	gifts, hints := adventMatch(codes, in.Items, in.Choice, a.rejectedOrders(), adventNow(), in.Lang)
	out := map[string]any{"gifts": gifts, "hints": hints}
	for _, g := range gifts {
		if strings.Contains(g.Line, "Adventi ajándék") {
			for _, c := range codes {
				if c.Code == g.Code {
					if d := advent.day(c.Day); d != nil && d.Rule.ChoiceSection != "" {
						out["choices"] = adventChoices(d.Rule.ChoiceSection)
						out["choice_code"] = g.Code
					}
				}
			}
		}
	}
	writeJSON(w, 200, out)
}

// ---------------------------------------------------------------- e-mail

func adventDateText(day, lang string) string {
	t := bpTime(day)
	if t.IsZero() {
		return day
	}
	huM := []string{"", "január", "február", "március", "április", "május", "június", "július", "augusztus", "szeptember", "október", "november", "december"}
	enM := []string{"", "January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"}
	deM := []string{"", "Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
	switch lang {
	case "en":
		return fmt.Sprintf("%d %s", t.Day(), enM[t.Month()])
	case "de":
		return fmt.Sprintf("%d. %s", t.Day(), deM[t.Month()])
	}
	return fmt.Sprintf("%s %d.", huM[t.Month()], t.Day())
}

var adventMailCount struct {
	sync.Mutex
	day string
	n   int
}

// adventMail: a kód e-mailben, QR-kóddal. Naponta legfeljebb 400 levél (a Gmail korlátja alatt).
func (a *App) adventMail(c AdventCode) {
	state := ""
	switch {
	case c.Email == "":
		state = "none"
	case !a.smtpEnabled():
		state = "none"
	}
	adventMailCount.Lock()
	if today := bpDay(time.Now()); adventMailCount.day != today {
		adventMailCount.day, adventMailCount.n = today, 0
	}
	if state == "" && adventMailCount.n >= 400 {
		state = "limit"
	}
	adventMailCount.n++
	adventMailCount.Unlock()
	if state == "" {
		subj, text, htm := a.adventMailBody(c)
		img, _ := kozos.QRPNG(adventQRText(c.Code), 8)
		if err := sendMailHTML(a.conf().SMTP, c.Email, subj, text, htm, img); err != nil {
			log.Printf("Adventi e-mail hiba (%s): %v", c.Code, err)
			state = "failed"
		} else {
			state = "sent"
		}
	}
	adventMu.Lock()
	d := a.adventLoad()
	for i := range d.Codes {
		if d.Codes[i].Code == c.Code {
			d.Codes[i].Mail = state
		}
	}
	for i := range d.Winners {
		if d.Winners[i].Code == c.Code {
			d.Winners[i].Mail = state
		}
	}
	a.adventSave(d)
	adventMu.Unlock()
}

func (a *App) adventMailBody(c AdventCode) (subject, text, htm string) {
	lang := c.Lang
	if lang == "" {
		lang = "hu"
	}
	tel := a.conf().EtteremTelefon
	if tel == "" {
		tel = "06 20 339 5099"
	}
	var gift, cond string
	if c.Prize {
		gift = map[string]string{"hu": "Nyertél: ", "en": "You won ", "de": "Sie haben gewonnen: "}[lang] + advent.Prize[lang] + "!"
		cond = map[string]string{
			"hu": "Gratulálunk! Hívj minket a " + tel + " számon, és megbeszéljük, mikor kéred – helyben, elvitelre vagy kiszállítással.",
			"en": "Congratulations! Call us on " + tel + " and we'll arrange when you'd like it – dine in, takeaway or delivery.",
			"de": "Herzlichen Glückwunsch! Rufen Sie uns an unter " + tel + ", dann vereinbaren wir, wann Sie sie möchten – im Restaurant, zum Mitnehmen oder mit Lieferung."}[lang]
	} else if d := advent.day(c.Day); d != nil {
		gift, cond = d.Gift[lang], d.Cond[lang]
	}
	until := adventDateText(bpDay(c.Until.Add(-time.Second)), lang)
	name := c.Name
	if name == "" {
		name = map[string]string{"hu": "Vendégünk", "en": "there", "de": "liebe Gäste"}[lang]
	}
	L := map[string][]string{
		"hu": {"Adventi ajándékod: ", "Kedves ", "!", "Így kapod meg:",
			"Online: rendelj a vadviragetterem.com oldalon ezzel a telefonszámmal: " + c.Phone + ". Az ajándékot automatikusan hozzáadjuk, nem kell semmit beírnod.",
			"Nálunk az étteremben: mutasd meg ezt a kódot (vagy a QR-kódot) a pincérnek.",
			"A kódod:", "Érvényes: " + until + " végéig. Egyszer használható fel.", "Kellemes ünnepeket kíván a Vadvirág Étterem!"},
		"en": {"Your advent gift: ", "Hi ", ",", "How to get it:",
			"Online: order on vadviragetterem.com with this phone number: " + c.Phone + ". We add the gift automatically – nothing to type.",
			"In the restaurant: show this code (or the QR code) to the waiter.",
			"Your code:", "Valid until the end of " + until + ". Can be used once.", "Happy holidays from Vadvirág Restaurant!"},
		"de": {"Ihr Adventsgeschenk: ", "Hallo ", ",", "So bekommen Sie es:",
			"Online: Bestellen Sie auf vadviragetterem.com mit dieser Telefonnummer: " + c.Phone + ". Das Geschenk wird automatisch hinzugefügt – Sie müssen nichts eingeben.",
			"Im Restaurant: Zeigen Sie diesen Code (oder den QR-Code) dem Kellner.",
			"Ihr Code:", "Gültig bis Ende " + until + ". Einmal einlösbar.", "Frohe Feiertage wünscht das Restaurant Vadvirág!"},
	}[lang]
	if c.Prize {
		L[0] = map[string]string{"hu": "Nyertél! ", "en": "You won! ", "de": "Gewonnen! "}[lang]
		L[4] = cond
		cond = ""
	}
	subject = L[0] + strings.TrimSuffix(strings.TrimPrefix(gift, L[0]), "!") + " – Vadvirág"
	text = L[1] + name + L[2] + "\n\n" + gift + "\n" + cond + "\n\n" + L[3] + "\n1. " + L[4] + "\n2. " + L[5] + "\n\n" + L[6] + " " + c.Code + "\n" + L[7] + "\n\n" + L[8] + "\n" + tel + " · vadviragetterem.com\n"
	e := html.EscapeString
	htm = `<!doctype html><html><body style="margin:0;background:#f4efe4;font-family:Arial,Helvetica,sans-serif;color:#2a2420">` +
		`<div style="max-width:520px;margin:0 auto;padding:24px 16px">` +
		`<div style="background:#fffaf2;border:1px solid #e4d6bc;border-radius:18px;padding:28px 24px;text-align:center">` +
		`<p style="margin:0 0 6px;font-size:17px">` + e(L[1]+name+L[2]) + `</p>` +
		`<p style="margin:0 0 4px;font-size:15px;color:#6e655c">🎁</p>` +
		`<h1 style="margin:0 0 10px;font-size:26px;line-height:1.25;color:#b3121c">` + e(gift) + `</h1>` +
		`<p style="margin:0 0 22px;font-size:17px;line-height:1.45">` + e(cond) + `</p>` +
		`<p style="margin:0 0 6px;font-size:15px;color:#6e655c">` + e(L[6]) + `</p>` +
		`<p style="margin:0 0 12px;font-size:34px;font-weight:bold;letter-spacing:3px;font-family:'Courier New',monospace">` + e(c.Code) + `</p>` +
		`<img src="cid:kep" width="220" height="220" alt="QR" style="display:block;margin:0 auto 8px;width:220px;height:220px">` +
		`<p style="margin:0 0 22px;font-size:15px;color:#6e655c">` + e(L[7]) + `</p>` +
		`<div style="text-align:left;background:#f6efe2;border-radius:12px;padding:16px 18px;font-size:16px;line-height:1.5">` +
		`<b>` + e(L[3]) + `</b><br>1. ` + e(L[4]) + `<br>2. ` + e(L[5]) + `</div>` +
		`<p style="margin:22px 0 0;font-size:15px">` + e(L[8]) + `<br><a href="tel:` + e(strings.ReplaceAll(tel, " ", "")) + `" style="color:#b3121c">` + e(tel) + `</a> · <a href="https://vadviragetterem.com" style="color:#b3121c">vadviragetterem.com</a></p>` +
		`</div></div></body></html>`
	return
}

// ---------------------------------------------------------------- személyzet

type adventCodeView struct {
	Code     string `json:"code"`
	Day      string `json:"day"`
	DayText  string `json:"day_text"`
	Prize    bool   `json:"prize,omitempty"`
	Gift     string `json:"gift"`
	Cond     string `json:"cond"`
	Name     string `json:"name"`
	Phone    string `json:"phone"`
	Until    string `json:"until"`
	State    string `json:"state"` // valid | used | expired
	UsedAt   string `json:"used_at,omitempty"`
	UsedHow  string `json:"used_how,omitempty"`
	Practice bool   `json:"practice,omitempty"`
}

func adventView(c AdventCode, rej map[int]bool, now time.Time) adventCodeView {
	v := adventCodeView{Code: c.Code, Day: c.Day, DayText: adventDateText(c.Day, "hu"), Prize: c.Prize, Name: c.Name, Phone: c.Phone,
		Until: adventDateText(bpDay(c.Until.Add(-time.Second)), "hu"), State: "valid"}
	if c.Prize {
		v.Gift, v.Cond = "Nyeremény: "+advent.Prize["hu"], "A sorsolás nyertese – a nyeremény jár, nincs feltétel."
	} else if d := advent.day(c.Day); d != nil {
		v.Gift, v.Cond = d.Gift["hu"], "Csak rendeléssel: "+d.Cond["hu"]
	}
	if c.used(rej) {
		v.State = "used"
		v.UsedAt = c.UsedAt.In(bpLoc()).Format("01.02. 15:04")
		v.UsedHow = c.UsedHow
	} else if !now.Before(c.Until) {
		v.State = "expired"
	}
	return v
}

// practiceCode: gyakorló kód a személyzetnek (pl. „proba”) – úgy viselkedik, mint egy igazi, de nem ment semmit.
const practiceCode = "ADV-PROBA"

func practiceView(redeemed bool) adventCodeView {
	now := adventNow()
	day := advent.Days[0]
	if d := advent.day(bpDay(now)); d != nil && !d.Draw {
		day = *d
	}
	v := adventCodeView{Code: practiceCode, Day: day.Date, DayText: adventDateText(day.Date, "hu"), Gift: day.Gift["hu"],
		Cond: "Csak rendeléssel: " + day.Cond["hu"], Name: "Gyakorló Vendég", Phone: "06 30 000 0000",
		Until: adventDateText(bpDay(now.AddDate(0, 0, 2)), "hu"), State: "valid", Practice: true}
	if redeemed {
		v.State, v.UsedAt, v.UsedHow = "used", now.In(bpLoc()).Format("01.02. 15:04"), "helyben (gyakorlás)"
	}
	return v
}

// GET /api/advent/code?c=ADV-XXXXX – a beolvasott / beírt kód ellenőrzése.
func (a *App) handleAdventCode(w http.ResponseWriter, r *http.Request) {
	code := normCode(r.URL.Query().Get("c"))
	if code == practiceCode {
		writeJSON(w, 200, practiceView(false))
		return
	}
	rej := a.rejectedOrders()
	adventMu.Lock()
	defer adventMu.Unlock()
	for _, c := range a.adventLoad().Codes {
		if c.Code == code {
			writeJSON(w, 200, adventView(c, rej, adventNow()))
			return
		}
	}
	writeJSON(w, 404, map[string]string{"error": "Nincs ilyen kód: " + code + ". Nézd meg még egyszer a vendég telefonján."})
}

// POST /api/advent/redeem {"code"} – helyben beváltva.
func (a *App) handleAdventRedeem(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Code string `json:"code"`
	}
	if err := readJSON(r, &in, 4<<10); err != nil {
		writeJSON(w, 400, map[string]string{"error": "hibás kérés"})
		return
	}
	code := normCode(in.Code)
	if code == practiceCode {
		writeJSON(w, 200, practiceView(true))
		return
	}
	rej := a.rejectedOrders()
	now := adventNow()
	adventMu.Lock()
	defer adventMu.Unlock()
	d := a.adventLoad()
	for i := range d.Codes {
		c := &d.Codes[i]
		if c.Code != code {
			continue
		}
		v := adventView(*c, rej, now)
		if v.State != "valid" {
			writeJSON(w, 409, v)
			return
		}
		c.UsedAt, c.UsedHow, c.OrderID = now, "helyben", 0
		a.adventSave(d)
		writeJSON(w, 200, adventView(*c, rej, now))
		return
	}
	writeJSON(w, 404, map[string]string{"error": "Nincs ilyen kód."})
}

type adventEntry struct {
	Name    string   `json:"name"`
	Phone   string   `json:"phone"`
	Tel     string   `json:"tel"`
	Days    []string `json:"days"`
	Warning string   `json:"warning,omitempty"`
}

// adventEntries: a sorsolás résztvevői (legalább draw_min nap a lezárásig), telefonszámonként egyszer.
func adventEntries(d *adventData) []adventEntry {
	c := advent
	close := bpTime(c.DrawClose)
	days := map[string]map[string]bool{}
	devTels, cliTels := map[string]map[string]bool{}, map[string]map[string]bool{}
	for _, o := range d.Opens {
		if !o.At.Before(close) {
			continue
		}
		if days[o.Tel] == nil {
			days[o.Tel] = map[string]bool{}
		}
		days[o.Tel][o.Day] = true
		for m, k := range map[*map[string]map[string]bool]string{&devTels: o.Device, &cliTels: o.Client} {
			if k == "" {
				continue
			}
			if (*m)[k] == nil {
				(*m)[k] = map[string]bool{}
			}
			(*m)[k][o.Tel] = true
		}
	}
	who := map[string]AdventCode{}
	for _, x := range d.Codes {
		if _, ok := who[x.Tel]; !ok && !x.Prize {
			who[x.Tel] = x
		}
	}
	var out []adventEntry
	for tel, ds := range days {
		if len(ds) < c.DrawMin {
			continue
		}
		e := adventEntry{Tel: tel, Name: who[tel].Name, Phone: who[tel].Phone}
		for day := range ds {
			e.Days = append(e.Days, day)
		}
		sort.Strings(e.Days)
		// gyanús: ugyanarról a böngészőből vagy internetkapcsolatról sok különböző telefonszám
		for _, o := range d.Opens {
			if o.Tel != tel {
				continue
			}
			if n := len(devTels[o.Device]); o.Device != "" && n > 2 {
				e.Warning = fmt.Sprintf("ugyanarról a böngészőből %d telefonszám", n)
			} else if n := len(cliTels[o.Client]); o.Client != "" && n > 4 && e.Warning == "" {
				e.Warning = fmt.Sprintf("ugyanarról az internetkapcsolatról %d telefonszám", n)
			}
		}
		out = append(out, e)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// ---------------------------------------------------------------- összesítés (személyzet + Irányítópult)

type adventDayStat struct {
	Date    string `json:"date"`
	Text    string `json:"text"`
	Gift    string `json:"gift"`
	Cond    string `json:"cond"`
	Draw    bool   `json:"draw,omitempty"`
	Opened  int    `json:"opened"`  // ennyi telefonszám nyitotta ki
	Online  int    `json:"online"`  // online rendeléssel beváltva
	Helyben int    `json:"helyben"` // az étteremben beváltva
	Valid   int    `json:"valid"`   // még beváltható
	Expired int    `json:"expired"` // lejárt, nem váltották be
	Orders  int    `json:"orders"`  // ajándékkal leadott (nem elutasított) rendelések
	Revenue int    `json:"revenue"` // ezek végösszege
	Cost    int    `json:"cost"`    // a kiadott ajándékok étlapára / a kedvezmény (becslés)
}

type adventSummary struct {
	State     string          `json:"state"` // soon | live | over
	Today     string          `json:"today"`
	TodayText string          `json:"today_text"`
	DayNo     int             `json:"day_no,omitempty"` // hányadik ajtó ma (1–7)
	TodayGift string          `json:"today_gift,omitempty"`
	TodayCond string          `json:"today_cond,omitempty"`
	ShowFrom  string          `json:"show_from"`
	First     string          `json:"first"`
	Last      string          `json:"last"`
	Days      []adventDayStat `json:"days"`
	Phones    int             `json:"phones"` // különböző telefonszám, aki legalább egyszer kinyitotta
	Opens     int             `json:"opens"`
	Online    int             `json:"online"`
	Helyben   int             `json:"helyben"`
	Valid     int             `json:"valid"`
	Expired   int             `json:"expired"`
	Orders    int             `json:"orders"`
	Revenue   int             `json:"revenue"`
	Cost      int             `json:"cost"`
	Entries   int             `json:"entries"` // a sorsolásban
	Flagged   int             `json:"flagged"` // ebből gyanús
	DrawClose string          `json:"draw_close"`
	DrawMin   int             `json:"draw_min"`
	CanDraw   bool            `json:"can_draw"`
	Drawn     bool            `json:"drawn"`
	Prize     string          `json:"prize"`
}

var advCodeInLine = regexp.MustCompile(`\((ADV-[0-9A-Z]+)\)`)

// menuPriceByName: étlapár név szerint (a változatos ételnél a legolcsóbb), 0 ha nincs.
func menuPriceByName(name string) int {
	for _, s := range menuSections {
		for _, it := range s.Items {
			if !strings.EqualFold(it.Name, name) {
				continue
			}
			p := it.Price
			for _, v := range it.Variants {
				if p == 0 || (v.Price > 0 && v.Price < p) {
					p = v.Price
				}
			}
			return p
		}
	}
	return 0
}

func giftValue(r AdventRule, name string) int {
	if p := menuPriceByName(name); p > 0 {
		return p
	}
	return r.Value
}

func sectionMinPrice(id string) int {
	p := 0
	for _, s := range menuSections {
		if s.ID != id {
			continue
		}
		for _, it := range s.Items {
			if !it.Off && it.Price > 0 && (p == 0 || it.Price < p) {
				p = it.Price
			}
		}
	}
	return p
}

// adventSum: napi és összesített számok. Az ajándékok „költsége” becslés: az ingyen adott étel étlapára,
// illetve a rendelésben levont kedvezmény (helyben adott kedvezménynél nem ismert, ott 0).
func (a *App) adventSum(d *adventData, now time.Time) adventSummary {
	c := advent
	rej := a.rejectedOrders()
	type ordInfo struct {
		total, disc int
		free        string
	}
	byCode := map[string]*ordInfo{}
	orderTotal := map[int]int{}
	a.st.mu.Lock()
	for _, o := range a.st.Orders {
		if !strings.Contains(o.Items, "ADV-") || rej[o.ID] {
			continue
		}
		orderTotal[o.ID] = o.Total
		for _, ln := range strings.Split(o.Items, "\n") {
			m := advCodeInLine.FindStringSubmatch(ln)
			if m == nil {
				continue
			}
			oi := &ordInfo{total: o.Total}
			if dm := discountRe.FindStringSubmatch(ln); dm != nil && strings.HasPrefix(ln, "Adventi kedvezmény") {
				oi.disc = atoiLoose(dm[1])
			} else if _, rest, ok := strings.Cut(ln, "): "); ok {
				oi.free, _, _ = strings.Cut(rest, " – ")
			}
			byCode[m[1]] = oi
		}
	}
	a.st.mu.Unlock()

	today := bpDay(now)
	s := adventSummary{Today: today, TodayText: adventDateText(today, "hu"), ShowFrom: c.ShowFrom, First: c.Days[0].Date,
		Last: c.Days[len(c.Days)-1].Date, DrawClose: c.DrawClose, DrawMin: c.DrawMin, CanDraw: !now.Before(bpTime(c.DrawClose)),
		Drawn: len(d.Winners) > 0, Prize: c.Prize["hu"]}
	switch {
	case today < s.First:
		s.State = "soon"
	case today > s.Last:
		s.State = "over"
	default:
		s.State = "live"
	}
	phones := map[string]bool{}
	counted := map[int]bool{}
	for i, day := range c.Days {
		ds := adventDayStat{Date: day.Date, Text: adventDateText(day.Date, "hu"), Gift: day.Gift["hu"], Cond: day.Cond["hu"], Draw: day.Draw}
		if day.Date == today {
			s.DayNo, s.TodayGift, s.TodayCond = i+1, day.Gift["hu"], day.Cond["hu"]
		}
		seen := map[string]bool{}
		for _, o := range d.Opens {
			if o.Day == day.Date && !seen[o.Tel] {
				seen[o.Tel] = true
				phones[o.Tel] = true
				ds.Opened++
				s.Opens++
			}
		}
		for _, x := range d.Codes {
			if x.Day != day.Date || x.Prize {
				continue
			}
			switch {
			case x.used(rej) && x.UsedHow == "helyben":
				ds.Helyben++
				switch {
				case day.Rule.Free != "":
					ds.Cost += giftValue(day.Rule, day.Rule.Free)
				case day.Rule.ChoiceSection != "":
					ds.Cost += sectionMinPrice(day.Rule.ChoiceSection)
				}
			case x.used(rej):
				ds.Online++
				if oi := byCode[x.Code]; oi != nil {
					if oi.disc > 0 {
						ds.Cost += oi.disc
					} else {
						ds.Cost += giftValue(day.Rule, oi.free)
					}
				}
				if t, ok := orderTotal[x.OrderID]; ok && !counted[x.OrderID] {
					counted[x.OrderID] = true
					ds.Orders++
					ds.Revenue += t
				}
			case now.Before(x.Until):
				ds.Valid++
			default:
				ds.Expired++
			}
		}
		s.Online += ds.Online
		s.Helyben += ds.Helyben
		s.Valid += ds.Valid
		s.Expired += ds.Expired
		s.Orders += ds.Orders
		s.Revenue += ds.Revenue
		s.Cost += ds.Cost
		s.Days = append(s.Days, ds)
	}
	s.Phones = len(phones)
	for _, e := range adventEntries(d) {
		s.Entries++
		if e.Warning != "" {
			s.Flagged++
		}
	}
	return s
}

func atoiLoose(s string) int {
	n := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			n = n*10 + int(r-'0')
		}
	}
	return n
}

// adventStaffOn: a személyzet „Advent” gombja már az indulás előtt látszik (gyakorlás, a hét ajándékai),
// és a nyeremény lejártáig marad.
func adventStaffOn(now time.Time) bool {
	return advent != nil && now.Before(dayEnd(advent.PrizeUntil))
}

// GET /api/advent – a személyzetnek: a mai ajándék, napi számok, a sorsolás résztvevői és nyertesei.
func (a *App) handleAdvent(w http.ResponseWriter, r *http.Request) {
	if advent == nil {
		writeJSON(w, 200, map[string]any{"active": false})
		return
	}
	now := adventNow()
	rej := a.rejectedOrders()
	adventMu.Lock()
	d := a.adventLoad()
	adventMu.Unlock()
	sum := a.adventSum(d, now)
	var winners []map[string]any
	for _, wn := range d.Winners {
		var v adventCodeView
		for _, x := range d.Codes {
			if x.Code == wn.Code {
				v = adventView(x, rej, now)
			}
		}
		winners = append(winners, map[string]any{"name": wn.Name, "phone": wn.Phone, "email": wn.Email, "code": wn.Code,
			"at": wn.At.In(bpLoc()).Format("01.02. 15:04"), "mail": wn.Mail, "state": v.State, "until": v.Until})
	}
	es := adventEntries(d)
	if es == nil {
		es = []adventEntry{}
	}
	writeJSON(w, 200, map[string]any{"active": true, "live": adventLive(now), "sum": sum,
		"days": sum.Days, "entries": es, "winners": winners, "can_draw": sum.CanDraw,
		"draw_close": advent.DrawClose, "draw_min": advent.DrawMin, "prize": advent.Prize["hu"]})
}

// adventDash: az Irányítópultnak – csak számok, a nyertes keresztneve és takart telefonszáma.
func (a *App) adventDash() map[string]any {
	if advent == nil {
		return map[string]any{"active": false}
	}
	now := adventNow()
	adventMu.Lock()
	d := a.adventLoad()
	adventMu.Unlock()
	var winners []map[string]string
	for _, wn := range d.Winners {
		first, _, _ := strings.Cut(strings.TrimSpace(wn.Name), " ")
		tel := guestPhone(wn.Phone)
		if len(tel) > 4 {
			tel = "…" + tel[len(tel)-4:]
		}
		winners = append(winners, map[string]string{"name": first, "phone": tel, "at": wn.At.In(bpLoc()).Format("01.02. 15:04")})
	}
	return map[string]any{"active": true, "on": adventStaffOn(now), "sum": a.adventSum(d, now), "winners": winners}
}

// POST /api/advent/draw – nyertes (vagy pótnyertes) húzása a résztvevők közül, kriptográfiai véletlennel.
func (a *App) handleAdventDraw(w http.ResponseWriter, r *http.Request) {
	c := advent
	now := adventNow()
	if c == nil || now.Before(bpTime(c.DrawClose)) {
		writeJSON(w, 400, map[string]string{"error": "A sorsolás csak " + c.DrawClose + " után indítható."})
		return
	}
	adventMu.Lock()
	d := a.adventLoad()
	drawn := map[string]bool{}
	for _, wn := range d.Winners {
		drawn[wn.Tel] = true
	}
	var pool []adventEntry
	for _, e := range adventEntries(d) {
		if !drawn[e.Tel] {
			pool = append(pool, e)
		}
	}
	if len(pool) == 0 {
		adventMu.Unlock()
		writeJSON(w, 400, map[string]string{"error": "Nincs (több) résztvevő a sorsoláshoz."})
		return
	}
	n, _ := rand.Int(rand.Reader, big.NewInt(int64(len(pool))))
	e := pool[n.Int64()]
	var src AdventCode
	for _, x := range d.Codes {
		if x.Tel == e.Tel && !x.Prize {
			src = x
		}
	}
	pc := AdventCode{Code: newAdventCode(d, 6), Day: c.Days[len(c.Days)-1].Date, Prize: true, Name: e.Name, Phone: e.Phone, Tel: e.Tel,
		Email: src.Email, Lang: src.Lang, Created: now, Until: dayEnd(c.PrizeUntil)}
	d.Codes = append(d.Codes, pc)
	d.Winners = append(d.Winners, AdventWinner{Tel: e.Tel, Name: e.Name, Phone: e.Phone, Email: src.Email, Code: pc.Code, At: now})
	a.adventSave(d)
	adventMu.Unlock()
	log.Printf("Adventi sorsolás kész (%d résztvevő)", len(pool))
	if a.smtpEnabled() {
		go a.adventMail(pc)
	}
	writeJSON(w, 200, map[string]any{"name": e.Name, "phone": e.Phone, "email": src.Email, "code": pc.Code, "pool": len(pool),
		"until": adventDateText(c.PrizeUntil, "hu")})
}
