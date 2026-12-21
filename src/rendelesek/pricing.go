package main

// Rendelések ára.
//
// A weboldal kosarából érkező rendelésnél a szerver pontosan tudja az árat. A régi Wix-űrlapos,
// a kézzel felvett és a „szabadon leírt” rendeléseknél viszont csak szöveg van – ezeknél a
// szövegből számolunk:
//
//   - Napi ajánlat / heti menü / hétvégi ajánlat: a megadott (vagy a napra érvényes) fix ár ×
//     ahány menüt kértek; két- vagy háromfogásos. A Leves/Főétel/Desszert sorok csak részletek.
//   - Étlapról leírt ételek: az étlap ára a rendelés napján (méret, hús, kiszerelés felismerve);
//     ami „nélkül” vagy „helyett” szerepel, vagy amit nem kérnek, az nem számít bele.
//   - Ami nincs az étlapon, azt nem találgatjuk: Unknown-ba kerül, és a személyzet látja.
//
// A számolás sorai (Calc) a kezelőben látszanak. A személyzet a pontos összeget bármikor
// megadhatja (TotalManual = true), azt már nem írjuk felül.
//
// Minden rendelésnél külön tároljuk: Food (ételek), Pack (dobozok), DeliveryFee (szállítás),
// és Total = Food + Pack + szállítás. Így az irányítópult minden számot ugyanabból számol.

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const priceVersion = 2 // ha a becslés javul, emeld: induláskor minden régi rendelés újraszámolódik

var (
	explicitPriceRe = regexp.MustCompile(`(\d{1,3}(?:[ .\x{00a0}\x{202f}]?\d{3})*)\s*Ft`)
	discountRe      = regexp.MustCompile(`–\s*−\s*([\d\s\x{00a0}\x{202f}]+)\s*Ft\s*$`)
	tailPriceRe     = regexp.MustCompile(`\s*[–:]?\s*[–−-]?\s*[\d\s\x{00a0}\x{202f}]+Ft\s*$`)
	adventGiftRe    = regexp.MustCompile(`^1× Adventi ajándék \(ADV-[0-9A-Z]{5}\): .+ – 0 Ft$`) // ezt a szerver írja a rendeléshez
	cartLineRe      = regexp.MustCompile(`^\s*\d+\s*×\s.+–\s*[\d\s\x{00a0}\x{202f}]+Ft\s*$`)
	leadQtyRe       = regexp.MustCompile(`^\s*(\d{1,2})\s*(?:x|×|db|darab|adag|porcio|porció|-?szor)?\.?\s+`)
	tailQtyRe       = regexp.MustCompile(`(?:\s|^)(?:x\s*(\d{1,2})|(\d{1,2})\s*(?:x|×|db|darab|adag))\s*$`)
	numWords        = map[string]int{"egy": 1, "ket": 2, "ketto": 2, "harom": 3, "negy": 4, "ot": 5, "hat": 6, "het": 7, "nyolc": 8}
	stopWords       = map[string]bool{"a": true, "az": true, "es": true, "is": true, "meg": true, "db": true, "darab": true, "adag": true,
		"kerek": true, "kerem": true, "kernek": true, "szeretnek": true, "plusz": true, "sok": true, "nagy": true, "kis": true,
		"kicsi": true, "cm": true, "x": true, "ft": true, "val": true, "vel": true, "vagy": true, "egy": true}
	personsRe = regexp.MustCompile(`^\s*\d{1,2}\s*(?:fo|fő|fos|fős|fore|főre|szem)`)
)

// noise: udvariasság, kérés, időpont – nem étel, és nem is „ismeretlen étel”.
var noise = map[string]bool{}

func init() {
	for _, w := range strings.Fields(`jo jonapot napot szia sziasztok szervusz szervusztok hello hali udv udvozlettel koszonom koszonjuk koszi
		kosz szepen nagyon kerni kerek kerem kerjuk kerlek kernek kernem kernenk szeretnek szeretnem szeretnenk szeretne rendelni rendelnek
		rendelnem megrendelni rendelest rendeles illetve plusszban pluszban plusz akkor azt ezt is van ha ra hozza hozzad adagot adag adagban
		darabot korul korulbelul szallitsa szallitani szallitast kiszallitast kiszallitva ki ora orakor orara perc percre legyen legyszi
		legyszives valamint meg melle mellet facebookon hirdetett szeretnem megrendelni koret koretnek koretkent kerunk kerjuk nekem nekunk
		mindennel normal normalis rendes sima szokasos ahogy szokott kesz kerdes thanks danke bitte please mit und with`) {
		noise[w] = true
	}
}

// generic: önmagában semmilyen ételt nem azonosít (a „rántott karfiol” nem a rántott gombafej).
var generic = map[string]bool{"rantott": true, "sult": true, "grillezett": true, "kemences": true, "hazi": true, "parolt": true,
	"piritott": true, "toltott": true, "fuszeres": true, "pizza": true, "burger": true, "leves": true, "salata": true, "tal": true,
	"friss": true, "kevert": true, "zalai": true, "csirke": true, "csirkes": true}

func budapest() *time.Location {
	if loc, err := time.LoadLocation("Europe/Budapest"); err == nil {
		return loc
	}
	return time.Local
}

type menuRef struct {
	sec, id, name string
	it            *MenuItem
	toks          []string
}

var (
	menuRefs     []menuRef
	menuRefsOnce sync.Once
)

// refs: az étlap kereshető változata (az étlap betöltése után, első használatkor épül fel).
func refs() []menuRef {
	menuRefsOnce.Do(func() {
		for si := range menuSections {
			for ii := range menuSections[si].Items {
				it := &menuSections[si].Items[ii]
				menuRefs = append(menuRefs, menuRef{menuSections[si].ID, it.ID, it.Name, it, sigTokens(it.Name)})
			}
		}
	})
	return menuRefs
}

// gyakori köznyelvi alakok → az étlapon szereplő szó
var synonyms = map[string]string{"rizzsel": "rizs", "rizzsal": "rizs", "rizses": "rizs", "krumpli": "hasabburgonya",
	"krumplival": "hasabburgonya", "sultkrumpli": "hasabburgonya", "kola": "cola", "kolat": "cola", "kolaval": "cola", "coca": "coca",
	"husleves": "csontleves", "huslevest": "csontleves", "huslevessel": "csontleves", "gulash": "gulyasleves", "gulasch": "gulyasleves",
	"goulash": "gulyasleves", "gulyast": "gulyasleves", "gulyas": "gulyasleves", "suppe": "leves", "soup": "leves"}

// A „pizza koszorú” különírva is a pizzakoszorút jelenti (az étlapon egybeírva szerepel).
var koszoruRe = regexp.MustCompile(`pizza[\s-]+koszoru`)

func tokens(s string) []string {
	s = koszoruRe.ReplaceAllString(norm(s), "pizzakoszoru")
	t := strings.FieldsFunc(s, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
	for i, x := range t {
		if y, ok := synonyms[x]; ok {
			t[i] = y
		}
	}
	return t
}

func sigTokens(s string) []string {
	var out []string
	for _, t := range tokens(s) {
		if len(t) >= 3 && !stopWords[t] {
			out = append(out, t)
		}
	}
	return out
}

// tokMatch: a szövegben lévő szó (seg) megfelel-e az étel nevében lévő szónak (item).
// Ragok és összetett szavak miatt elég a közös 5 betűs eleje, vagy ha az egyik tartalmazza a másikat.
func tokMatch(seg, item string) bool {
	if seg == item {
		return true
	}
	if len(seg) >= 5 && len(item) >= 5 && seg[:5] == item[:5] {
		return true
	}
	if len(seg) >= 5 && strings.Contains(item, seg) {
		return true
	}
	if len(item) >= 5 && strings.Contains(seg, item) {
		return true
	}
	return false
}

func commonPrefix(a, b string) int {
	n := 0
	for n < len(a) && n < len(b) && a[n] == b[n] {
		n++
	}
	return n
}

// sectionHint: a szövegben szereplő szó alapján melyik étlaprészről van szó („… burgert” → burgerek).
func sectionHint(toks []string) string {
	for _, t := range toks {
		switch {
		case strings.HasPrefix(t, "pizza"):
			return "pizzak"
		case strings.Contains(t, "burger"):
			return "burger-boxok"
		case t == "tal" || t == "talat" || t == "tala" || t == "talak":
			return "talak"
		}
	}
	return ""
}

// bestMatch: a legjobban illő étel a szövegrészhez. used: a felhasznált szavak (minden szó, ami
// az étel nevének bármelyik szavára illik – így a „fokhagyma krémleves” nem lesz két leves).
func bestMatch(seg []string, raw, hint string, noSide bool) (*menuRef, []bool) {
	var best *menuRef
	var bestUsed []bool
	bestScore := 0.0
	rs := refs()
	for i := range rs {
		m := &rs[i]
		if len(m.toks) == 0 || (hint != "" && m.sec != hint) || (noSide && roleFor(m.sec, m.it) == roleSide) {
			continue
		}
		used := make([]bool, len(seg))
		hit, head, specific, pref, pos := 0, false, false, 0, len(seg)
		for k, it := range m.toks {
			for j, st := range seg {
				if tokMatch(st, it) {
					used[j] = true
					hit++
					head = head || (k == 0 && len(it) >= 6)
					if !generic[it] && !generic[st] {
						specific = true
						pos = min(pos, j)
					}
					pref += commonPrefix(st, it)
					break
				}
			}
		}
		for j, st := range seg { // a név többi szavára illő szöveg-szavak is ehhez az ételhez tartoznak
			if !used[j] {
				for _, it := range m.toks {
					if tokMatch(st, it) || (len(st) >= 6 && strings.Contains(it, st[:6])) {
						used[j] = true
						break
					}
				}
			}
		}
		if hit == 0 || !specific {
			continue
		}
		frac := float64(hit) / float64(len(m.toks))
		if frac < 0.5 && hit < 2 && !head { // a fő szó (pl. „gyrostál”) egyezése is elég
			continue
		}
		// több egyező szó, majd nagyobb arány, előbb említett, pontosabb egyezés
		score := float64(hit) + frac - float64(pos)/10 + float64(pref)/100
		for _, d := range []string{"2", "4"} { // „4 fős tál” ↔ „Udvarnok tál (4 fős)”
			if strings.Contains(m.name, d+" f") && strings.Contains(raw, d) {
				score += 0.5
			}
		}
		if score > bestScore {
			best, bestScore, bestUsed = m, score, used
		}
	}
	return best, bestUsed
}

func pickVariant(it *MenuItem, segText string) (string, int) {
	if len(it.Variants) == 0 {
		return "", it.Price
	}
	n := norm(segText)
	if strings.Contains(it.Variants[0].Label, " · ") {
		return pickBurgerVariant(it, n)
	}
	big := strings.Contains(n, "50") || strings.Contains(n, "nagy") || strings.Contains(n, "csaladi") || strings.Contains(n, "0,75") || strings.Contains(n, "0.75")
	for _, v := range it.Variants {
		vl := norm(v.Label)
		if big && (strings.Contains(vl, "50") || strings.Contains(vl, "nagy")) {
			return v.Label, v.Price
		}
	}
	return it.Variants[0].Label, it.Variants[0].Price
}

// Burgereknél a változat két részből áll: hús („Sertés”, „Marha”, „Csirke”, „Vega”) · kiszerelés
// („Box” = hasábbal és szósszal, vagy „Csak burger”). A leírt rendelésből kiolvassuk mindkettőt;
// ha nincs megadva, a régi alapeset (marhás box) számít.
var (
	burgerMeatWords = map[string]string{"sertes": "sertes", "sertessel": "sertes", "sertes-": "sertes", "diszno": "sertes", "disznohus": "sertes",
		"marha": "marha", "marhas": "marha", "marhaval": "marha", "marhahus": "marha", "csirke": "csirke", "csirkes": "csirke", "vega": "vega", "vegetarianus": "vega"}
	burgerOnlyRe = regexp.MustCompile(`\bcsak\b|magaban|hasab nelkul|krumpli nelkul|hasabburgonya nelkul|kulon|box nelkul`)
)

func pickBurgerVariant(it *MenuItem, n string) (string, int) {
	meat := ""
	for _, t := range strings.FieldsFunc(n, func(r rune) bool { return !unicode.IsLetter(r) }) {
		if m, ok := burgerMeatWords[t]; ok {
			meat = m
		}
	}
	only := burgerOnlyRe.MatchString(n)
	best, bestScore := 0, -1
	for i, v := range it.Variants {
		vl := norm(v.Label)
		s := 0
		if meat != "" && strings.HasPrefix(vl, meat) {
			s += 2
		} else if meat == "" && strings.HasPrefix(vl, "marha") {
			s++
		}
		if only == strings.Contains(vl, "csak") {
			s += 2
		}
		if s > bestScore {
			best, bestScore = i, s
		}
	}
	return it.Variants[best].Label, it.Variants[best].Price
}

// burgerWord: a burger változatát leíró szó – ne keressünk hozzá külön ételt (pl. „sertés” → sertéspörkölt).
func burgerWord(t string) bool {
	_, ok := burgerMeatWords[t]
	return ok || t == "box" || t == "burger" || t == "csak" || t == "magaban" || t == "nelkul" || t == "hasabburgonya" || t == "hasab"
}

func parseQty(seg string) (int, string) {
	if !personsRe.MatchString(seg) { // „4 fős tál”: ez nem mennyiség
		if m := leadQtyRe.FindStringSubmatch(seg); m != nil {
			q, _ := strconv.Atoi(m[1])
			return max(q, 1), seg[len(m[0]):]
		}
	}
	if m := tailQtyRe.FindStringSubmatchIndex(seg); m != nil {
		var g string
		if m[2] >= 0 {
			g = seg[m[2]:m[3]]
		} else {
			g = seg[m[4]:m[5]]
		}
		q, _ := strconv.Atoi(g)
		return max(q, 1), seg[:m[0]]
	}
	if t := strings.Fields(strings.TrimSpace(seg)); len(t) > 1 {
		if q, ok := numWords[norm(t[0])]; ok {
			return q, strings.Join(t[1:], " ")
		}
	}
	return 1, seg
}

// splitSegments: egy sor több ételre bontása. Vesszőnél / „és”-nél / „+”-nál csak akkor
// vágunk, ha utána mennyiség jön – így a „Rántott csirkemáj, tartármártással” egyben marad.
// az „és” csak önálló szóként választ el (a Go \b-je nem ismeri az ékezetes betűket, így a
// „sertés” vagy a „sertésszelet” belsejében is elválasztott volna)
var splitRe = regexp.MustCompile(`\s*(?:,|;|\+|\s(?:és|es)\s)\s*`)

func splitSegments(line string) []string {
	parts := splitRe.Split(line, -1)
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		q, _ := parseQty(p)
		_, isNum := numWords[firstTok(p)]
		if len(out) > 0 && (personsRe.MatchString(p) || q == 1 && !leadQtyRe.MatchString(p) && !isNum) {
			// nincs mennyiség: ugyanannak az ételnek a leírása (vagy egy második étel – azt a
			// bestMatch ismétlése úgyis megtalálja)
			out[len(out)-1] += ", " + p
			continue
		}
		out = append(out, p)
	}
	return out
}

func firstTok(s string) string {
	t := tokens(s)
	if len(t) == 0 {
		return ""
	}
	return t[0]
}

func parsePrice(s string) int {
	d := strings.Map(func(r rune) rune {
		if r >= '0' && r <= '9' {
			return r
		}
		return -1
	}, s)
	n, _ := strconv.Atoi(d)
	return n
}

// ---------------------------------------------------------------- árak időben

// Az étlap árai a rendelés napján. Ami változott, annak a régi ára itt van (a menu.json mindig a mait tartja).
// 2026. nov. 17. előtt a burgereknek egyetlen ára volt (box, hasábbal).
var oldPrices = []struct {
	id    string
	until string // ettől a naptól az étlap mai ára érvényes
	price int
}{
	{"burger-smash-burger", "2026-11-17", 3590},
	{"burger-inyenc-marhaburger", "2026-11-17", 3890},
	{"burger-camemburger", "2026-11-17", 3890},
	{"burger-vadvirag-burger", "2026-11-17", 3690},
	{"burger-konyhafonok-kedvence-burger", "2026-11-17", 4590},
}

func priceAt(it *MenuItem, label string, price int, at time.Time) (string, int) {
	if at.IsZero() {
		return label, price
	}
	d := at.In(budapest()).Format("2006-01-02")
	for _, p := range oldPrices {
		if p.id == it.ID && d < p.until {
			return "", p.price
		}
	}
	return label, price
}

// Napi ajánlat (heti menü): mindig ennyi volt; a weboldal szövegében az ár is benne van, az az irányadó.
const dailyTwo, dailyThree = 2400, 3100

// Hétvégi ajánlatok (src/weboldal/ajanlatok.json): ár és a hozzá kérhető desszert ára.
var weekendPrices = []struct {
	from, to       string
	price, dessert int
}{
	{"2026-10-23", "2026-10-25", 3990, 1290},
	{"2026-11-07", "2026-11-08", 4500, 1590},
}

func weekendAt(at time.Time) (int, int) {
	w := weekendPrices[len(weekendPrices)-1]
	if !at.IsZero() {
		d := at.In(budapest()).Format("2006-01-02")
		for _, x := range weekendPrices {
			if d >= x.from && d <= x.to {
				return x.price, x.dessert
			}
		}
		for _, x := range weekendPrices { // a legutóbbi, ami a rendelés előtt volt
			if x.from <= d {
				w = x
			}
		}
	}
	return w.price, w.dessert
}

// ---------------------------------------------------------------- a szöveg feldolgozása

// Priced: egy rendelés árának részletei.
type Priced struct {
	Food, Pack   int
	Exact, Found bool
	Lines        []string // a számolás sorai (a kezelőben látszik)
	Unknown      []string // amit nem tudtunk beárazni (nincs az étlapon / nem egyértelmű)
}

func (r *Priced) line(qty int, name string, price int) {
	r.Lines = append(r.Lines, fmt.Sprintf("%d× %s – %s Ft", qty, name, formatHUF(price)))
}

// offer: egy napi ajánlat / heti menü / hétvégi ajánlat a szövegben.
type offer struct {
	weekend      bool
	qty          int   // hány menü (0 = nincs megadva → 1)
	price        int   // a szövegben megadott ár (0 = nincs)
	courses      int   // 2 / 3, 0 = nincs megadva
	dessert      bool  // desszertet is kértek hozzá
	dessertPrice int   // a desszert megadott ára (hétvégi ajánlat)
	numbered     []int // „1. húsleves + rántottas tál” sorok: soronként a fogások száma
}

var (
	offerQtyRe  = regexp.MustCompile(`(?:^|\s)(\d{1,2})\s*(?:x|×|db|darab|adag)?\s*(?:db\s+)?(?:napi |heti |mai |b |a |c )?(?:menu|ajanlat)`)
	menuWordRe  = regexp.MustCompile(`(?:^|[^a-z])(?:menu|menut|menuk|menuket|menube|menure)(?:[^a-z]|$)`)
	numberedRe  = regexp.MustCompile(`^\s*\d{1,2}[.)]\s+`)
	subMenuRe   = regexp.MustCompile(`^\s*(?:menu\s*\d{1,2}\.?|\d{1,2}\.?\s*menu)\s*:?\s*$`) // „menü 1.:”
	priceLineRe = regexp.MustCompile(`^\s*\(?\s*\d[\d\s .\x{00a0}\x{202f}]*\s*ft\s*\)?\s*$`)
	sizeRe      = regexp.MustCompile(`(?i)\b(32|50)\s*(?:cm|centis?|centi|-?es|-?as)\b`)
	innerQtyRe  = regexp.MustCompile(`(?i)([^\d,;+\s:])\s+(\d{1,2})\s*(x|×|db)?\s+([^\d\s])`)
	parenRe     = regexp.MustCompile(`\([^)]*\)`)
	dropRe      = regexp.MustCompile(`(?:^|\s)(?:helyett|nem\s+(?:szeretn\S*|ker\S*|kell\S*)|ne\s+legyen|ha\s+nem)(?:\s|$)`)
	mentesRe    = regexp.MustCompile(`\S*mentes\S*`)
)

func countCourses(s string) int {
	if strings.Contains(s, "desszert") || strings.Contains(s, "haromfogasos") {
		return 3
	}
	if p := splitRe.Split(s, -1); len(p) >= 3 {
		return 3
	}
	return 2
}

// offerHeader: új ajánlat kezdődik-e ezzel a sorral.
func offerHeader(line, n string) *offer {
	weekend := strings.Contains(n, "hetvegi") && (strings.Contains(n, "ajanlat") || menuWordRe.MatchString(n))
	daily := strings.Contains(n, "napi ajanlat") || strings.Contains(n, "heti menu") || strings.Contains(n, "napi menu") ||
		strings.Contains(n, "mai menu") || menuWordRe.MatchString(n)
	if !weekend && !daily {
		return nil
	}
	o := &offer{weekend: weekend}
	if m := offerQtyRe.FindStringSubmatch(n); m != nil {
		o.qty, _ = strconv.Atoi(m[1])
	} else if q, _ := parseQty(n); q > 1 {
		o.qty = q
	}
	if m := explicitPriceRe.FindAllStringSubmatch(line, -1); m != nil {
		o.price = parsePrice(m[0][1])
		if weekend && len(m) > 1 && strings.Contains(n, "desszert") {
			o.dessert, o.dessertPrice = true, parsePrice(m[len(m)-1][1])
		}
	}
	switch {
	case strings.Contains(n, "haromfogasos"):
		o.courses = 3
	case strings.Contains(n, "ketfogasos"):
		o.courses = 2
	}
	if strings.Contains(n, "desszert") {
		o.dessert = true
	}
	// „Menüt szeretnék: húsleves és aranygaluska” – a kettőspont után a menü fogásai
	if i := strings.Index(n, ":"); i >= 0 && !weekend && o.courses == 0 && o.price == 0 {
		if rest := strings.TrimSpace(n[i+1:]); rest != "" {
			o.courses = countCourses(rest)
		}
	}
	return o
}

// detail: az ajánlathoz tartozó sor (fogás, ár, darabszám) – true, ha elnyelte.
func (o *offer) detail(line, n string) bool {
	switch {
	case strings.HasPrefix(n, "leves:") || strings.HasPrefix(n, "foetel:") || strings.HasPrefix(n, "foetel :"):
		return true
	case strings.HasPrefix(n, "desszert:"):
		o.dessert = true
		return true
	case strings.HasPrefix(n, "+ desszert") || strings.HasPrefix(n, "+desszert"):
		o.dessert = true
		if m := explicitPriceRe.FindAllStringSubmatch(line, -1); m != nil {
			o.dessertPrice = parsePrice(m[len(m)-1][1])
		}
		return true
	case priceLineRe.MatchString(n):
		if o.price == 0 {
			o.price = parsePrice(n)
		}
		return true
	case subMenuRe.MatchString(n):
		o.numbered = append(o.numbered, 0) // a fogások száma a fejlécből
		return true
	case numberedRe.MatchString(n):
		o.numbered = append(o.numbered, countCourses(n))
		return true
	case strings.Trim(n, "-–— ") == "":
		return true
	}
	if m := offerQtyRe.FindStringSubmatch(n); m != nil && menuWordRe.MatchString(n) && !strings.Contains(n, "napi ajanlat") && !strings.Contains(n, "heti menu") {
		o.qty, _ = strconv.Atoi(m[1]) // „2 menüt kérek”
		return true
	}
	return false
}

// distrust: a vendég által írt szövegben az ár átírható, ezért csak akkor fogadjuk el, ha egyezik a miénkkel.
// Ha nem egyezik, a saját árunkkal számolunk, és becslésnek jelöljük (a személyzet ránéz).
func (o *offer) distrust(at time.Time) {
	want, dessert := dailyTwo, 0
	if o.weekend {
		want, dessert = weekendAt(at)
	} else if o.courses == 3 || (o.courses == 0 && o.dessert) {
		want = dailyThree
	}
	if o.price != want {
		o.price = 0
	}
	if o.dessertPrice != dessert {
		o.dessertPrice = 0
	}
}

func (r *Priced) addOffer(o *offer, at time.Time, packs *[]packLine) (guess bool) {
	type menu struct{ courses int }
	var ms []menu
	def := o.courses
	if o.dessert {
		def = 3
	}
	if def == 0 {
		def = 2
	}
	if len(o.numbered) > 0 {
		for _, c := range o.numbered {
			if c == 0 || (c == 2 && def == 3) {
				c = def
			}
			ms = append(ms, menu{c})
		}
	} else {
		for i := 0; i < max(o.qty, 1); i++ {
			ms = append(ms, menu{def})
		}
	}
	if o.weekend {
		base, dz := weekendAt(at)
		guess = o.price == 0 || (o.dessert && o.dessertPrice == 0)
		if o.price > 0 {
			base = o.price
		}
		if o.dessertPrice > 0 {
			dz = o.dessertPrice
		}
		unit := base
		name := "Hétvégi ajánlat"
		if o.dessert {
			unit += dz
			name += " + desszert"
		}
		n := len(ms)
		r.Food += unit * n
		r.line(n, name, unit*n)
		*packs = append(*packs, packLine{"", packSoup, n}, packLine{"", packTray, n})
		if o.dessert {
			*packs = append(*packs, packLine{"", packTray, n})
		}
		r.Found = true
		return guess
	}
	two, three := dailyTwo, dailyThree
	switch {
	case o.price > 0 && o.courses == 3:
		three = o.price
	case o.price > 0 && o.courses == 2 && !o.dessert:
		two = o.price
	case o.price > 0 && o.courses == 2 && o.dessert: // kétfogásosat választott, de desszertet is kért
		two, three = o.price, o.price+(dailyThree-dailyTwo)
		guess = true
	case o.price > 0 && o.courses == 0:
		two, three = o.price, o.price
	default:
		guess = true
	}
	cnt := map[int]int{}
	for _, m := range ms {
		cnt[m.courses]++
	}
	for _, c := range []int{2, 3} {
		n := cnt[c]
		if n == 0 {
			continue
		}
		p, name := two, "Napi ajánlat (kétfogásos)"
		if c == 3 {
			p, name = three, "Napi ajánlat (háromfogásos)"
		}
		r.Food += p * n
		r.line(n, name, p*n)
		*packs = append(*packs, packLine{"", packSoup, n}, packLine{"", packTray, n})
		if c == 3 {
			*packs = append(*packs, packLine{"", packTray, n})
		}
	}
	r.Found = true
	return guess
}

// sentences: egy szabadon írt sor mondatokra bontása (.!? után; a „32cm.” vagy „okt.30.” nem gond,
// mert az ajánlatok sorai ide már nem jutnak el).
func sentences(s string) []string {
	var out []string
	rs := []rune(s)
	start := 0
	for i := 0; i < len(rs); i++ {
		c := rs[i]
		cut := c == '!' || c == '?'
		if c == '.' {
			next := rune(0)
			if i+1 < len(rs) {
				next = rs[i+1]
			}
			prevDigit := i > 0 && unicode.IsDigit(rs[i-1])
			cut = next == 0 || unicode.IsSpace(next) || (unicode.IsUpper(next) && !prevDigit)
			if prevDigit && i-1 == start { // „1. húsleves” – sorszám
				cut = false
			}
		}
		if cut {
			if p := strings.TrimSpace(string(rs[start:i])); p != "" {
				out = append(out, p)
			}
			start = i + 1
		}
	}
	if p := strings.TrimSpace(string(rs[start:])); p != "" {
		out = append(out, p)
	}
	return out
}

// cleanPart: a „nélkül” és „-mentes” szavak (és amire vonatkoznak) kivétele.
func cleanPart(p string) string {
	p = mentesRe.ReplaceAllString(p, " ")
	f := strings.Fields(p)
	for i := 0; i < len(f); i++ {
		if n := norm(f[i]); n == "nelkul" || n == "nelkul." || n == "nelkul," {
			from := i - 1
			if from > 0 {
				if pn := norm(strings.Trim(f[from], ".,!")); pn == "salata" || pn == "szosz" || pn == "martas" || pn == "ontet" || pn == "salatat" {
					from-- // „Coleslaw saláta nélkül”
				}
			}
			from = max(from, 0)
			f = append(f[:from], f[i+1:]...)
			i = from - 1
		}
	}
	return strings.Join(f, " ")
}

// freeSegments: egy szabadon írt sor tételekre bontva (mennyiséggel együtt).
func freeSegments(line string) []string {
	line = sizeRe.ReplaceAllString(line, "${1}cm")
	line = innerQtyRe.ReplaceAllString(line, "${1}, ${2}${3} ${4}")
	line = parenRe.ReplaceAllStringFunc(line, func(s string) string { return strings.NewReplacer(",", " ", ";", " ", "+", " ").Replace(s) })
	var segs []string
	for _, sent := range sentences(line) {
		var parts []string
		for _, p := range splitRe.Split(sent, -1) {
			if dropRe.MatchString(" " + norm(p) + " ") { // „X helyett Y”, „nem kérek…”, „ha nem jár hozzá…”
				continue
			}
			if p = strings.TrimSpace(cleanPart(p)); p != "" {
				parts = append(parts, p)
			}
		}
		segs = append(segs, splitSegments(strings.Join(parts, ", "))...)
	}
	return segs
}

var toppingWords = map[string]bool{"sonka": true, "sonkas": true, "sajt": true, "sajtos": true, "kukorica": true, "kukoricas": true,
	"hagyma": true, "lilahagyma": true, "hagymas": true, "gomba": true, "gombas": true, "szalami": true, "szalamis": true,
	"tejfol": true, "tejfolos": true, "paradicsom": true, "paradicsomos": true, "bacon": true, "baconos": true, "kolbasz": true,
	"kolbaszos": true, "tonhal": true, "tonhalas": true, "ananasz": true, "ananaszos": true, "olajbogyo": true, "paprika": true,
	"paprikas": true, "csirkes": true, "csirkemell": true, "alap": true, "alappal": true, "pepperoni": true, "jalapeno": true}

// toppingsOnly: a pizzát csak feltét-szavak alapján találtuk (pl. sonka → sonkás pizzakoszorú) – ez saját összeállítás.
func toppingsOnly(sig []string, used []bool) bool {
	n := 0
	for j, t := range sig {
		if used[j] && !toppingWords[t] && t != "pizza" {
			return false
		}
		if toppingWords[t] {
			n++
		}
	}
	return n >= 2
}

// priceSegment: egy tétel beárazása („2 adag gulyásleves”).
func (r *Priced) priceSegment(seg string, at time.Time, packs *[]packLine) {
	qty, rest := parseQty(strings.ToLower(seg))
	all := tokens(rest)
	var sig []string
	for _, t := range all {
		if len(t) >= 3 && !stopWords[t] && !noise[t] && !(t[0] >= '0' && t[0] <= '9') {
			sig = append(sig, t)
		}
	}
	if len(sig) == 0 {
		return
	}
	hint := sectionHint(all)
	matched := false
	for round := 0; round < 4 && len(sig) > 0; round++ {
		ref, used := bestMatch(sig, rest, hint, false)
		if ref == nil && hint != "" && round > 0 {
			ref, used = bestMatch(sig, rest, "", false) // a „pizza” mellé kért köret
		}
		if ref == nil {
			break
		}
		// „Cigánypecsenye fűszeres steakburgonyával”: előbb a főétel; a „rakott burgonya” viszont
		// nem hasábburgonya – ha a köret a szöveg első (nem általános) szavát nem magyarázza, más étel
		if round == 0 && roleFor(ref.sec, ref.it) == roleSide && !used[0] && !generic[sig[0]] {
			if ref, used = bestMatch(sig, rest, hint, true); ref == nil || !used[0] {
				break
			}
		}
		if round == 0 && hint == "pizzak" && toppingsOnly(sig, used) {
			break // „pizza sonka, sajt, kukorica” → Kívánság pizza (lent)
		}
		label, price := pickVariant(ref.it, rest)
		label, price = priceAt(ref.it, label, price, at)
		name := ref.it.Name
		if label != "" {
			name += " " + label
		}
		r.Food += price * qty
		r.line(qty, name, price*qty)
		*packs = append(*packs, packLine{roleFor(ref.sec, ref.it), packForAt(ref.sec, ref.it, label, at), qty})
		r.Found, matched = true, true
		burger := len(ref.it.Variants) > 0 && strings.Contains(ref.it.Variants[0].Label, " · ") || ref.sec == "burger-boxok"
		var left []string
		for j, t := range sig {
			if !used[j] && !(burger && burgerWord(t)) && !(ref.sec == "pizzak" && (toppingWords[t] || t == "pizza")) {
				left = append(left, t)
			}
		}
		sig = left
		qty = 1
		if hint != "" && ref.sec == hint {
			hint = "" // a többi szó bármi lehet (pl. köret a főétel mellé)
		}
	}
	if matched {
		return
	}
	// pizza a saját feltéteivel → Kívánság pizza
	if hint == "pizzak" {
		n := 0
		for _, t := range sig {
			if toppingWords[t] {
				n++
			}
		}
		if it := menuIdx["pizzak-kivansag-pizza"]; it != nil && n >= 2 {
			label, price := pickVariant(it, rest)
			r.Food += price * qty
			r.line(qty, it.Name+" "+label, price*qty)
			*packs = append(*packs, packLine{"", packForAt("pizzak", it, label, at), qty})
			r.Found = true
			return
		}
	}
	r.Unknown = append(r.Unknown, clip(strings.TrimSpace(seg), 70))
}

// priceItems: az ételek és a dobozok ára a rendelés szövegéből, a rendelés napján érvényes árakkal.
func priceItems(items string, at time.Time) Priced {
	var r Priced
	exact := true
	guest := strings.HasPrefix(strings.TrimSpace(items), quickPrefix) // a vendég írta: a benne lévő árakat nem hisszük el
	var packs []packLine
	var cur *offer
	var free []string
	flush := func() {
		if cur != nil {
			if guest {
				cur.distrust(at)
			}
			if r.addOffer(cur, at, &packs) {
				exact = false
			}
			cur = nil
		}
	}
	for _, raw := range strings.Split(items, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, quickPrefix) {
			continue
		}
		if guest && !adventGiftRe.MatchString(line) && (cartLineRe.MatchString(line) || strings.HasPrefix(line, "Adventi kedvezmény")) {
			line = strings.TrimSpace(tailPriceRe.ReplaceAllString(line, "")) // „1× Pizza – 100 Ft”: az étlap ára számít
			exact = false
		}
		n := norm(line)
		// weboldali kosár: „2× Pizza – 4 600 Ft” és „Csomagolás (elviteles dobozok) – 600 Ft”
		if strings.HasPrefix(n, "csomagolas") && strings.Contains(line, "Ft") {
			if guest {
				continue
			}
			if m := explicitPriceRe.FindAllStringSubmatch(line, -1); m != nil {
				p := parsePrice(m[len(m)-1][1])
				r.Pack += p
				r.Found = true
				r.Lines = append(r.Lines, line)
			}
			continue
		}
		// adventi kedvezmény: „Adventi kedvezmény (ADV-…): −10% a burger boxokra – −780 Ft”
		if strings.HasPrefix(line, "Adventi kedvezmény") {
			if m := discountRe.FindStringSubmatch(line); m != nil {
				flush()
				r.Food -= parsePrice(m[1])
				r.Lines = append(r.Lines, line)
				continue
			}
		}
		if cartLineRe.MatchString(line) {
			flush()
			m := explicitPriceRe.FindAllStringSubmatch(line, -1)
			r.Food += parsePrice(m[len(m)-1][1])
			r.Found = true
			r.Lines = append(r.Lines, line)
			continue
		}
		if cur != nil && cur.detail(line, n) {
			continue
		}
		if o := offerHeader(line, n); o != nil {
			flush()
			cur = o
			continue
		}
		flush()
		free = append(free, line)
	}
	flush()
	for _, line := range free {
		exact = false
		for _, seg := range freeSegments(line) {
			r.priceSegment(seg, at, &packs)
		}
	}
	if pk := packTotal(packs); pk > 0 {
		r.Pack += pk
		r.Lines = append(r.Lines, fmt.Sprintf("Dobozok – %s Ft", formatHUF(pk)))
	}
	r.Exact = exact && r.Found && len(r.Unknown) == 0
	return r
}

// totalText: a végösszeg szövege a rendelés adatai közé (szövegből számolt árnál).
func totalText(o *Order) string {
	switch {
	case o.Total <= 0:
		return "az árat egyeztetni kell (szabadon leírt rendelés)"
	case o.TotalManual:
		return formatHUF(o.Total) + " Ft (megadva)"
	case o.TotalEst:
		return "kb. " + formatHUF(o.Total) + " Ft (becslés a leírás alapján – egyeztetni)"
	}
	return formatHUF(o.Total) + " Ft"
}

// applyPrice: a rendelés árának (újra)számolása. A kézzel megadott összeget nem bántja.
func applyPrice(o *Order) {
	if o.TotalManual {
		return
	}
	r := priceItems(o.Items, o.Created)
	o.Food, o.Pack = r.Food, r.Pack
	o.Calc, o.Unknown = r.Lines, r.Unknown
	o.TotalEst = r.Found && !r.Exact
	o.Total = 0
	if r.Found {
		o.Total = r.Food + r.Pack + max(o.DeliveryFee, 0)
	}
}
