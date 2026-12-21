package main

// Adatvédelem: a vendégek személyes adatait csak addig őrizzük, amíg kellenek.
//
//   - Rendelés, üzenet, előrendelés, sorsolás: 400 nap (ugyanannyi, mint a weboldal statisztikája és az
//     Irányítópult leghosszabb nézete). Utána a rendelésből kikerül a név, telefon, e-mail, cím, megjegyzés
//     és a szabadon írt szöveg; az összeg, a dátum, a település és a kosár tételei a statisztikához maradnak.
//     Az üzenetek, előrendelések és sorsolási névsorok törlődnek.
//   - Adventi játék: a nyeremény lejárta után 30 nappal a játékosok adatai kikerülnek, csak a számok maradnak.
//
// Az értesítések (ntfy) külső szerveren mennek át, ezért azokba nem kerül név, elérhetőség és szabad szöveg.

import (
	"log"
	"strings"
	"time"
)

const (
	keepPersonal = 400 * 24 * time.Hour
	keepAdvent   = 30 * 24 * time.Hour
	oldText      = "(400 napnál régebbi – a szöveg törölve)"
)

func (a *App) privacyLoop() {
	for {
		a.forgetOld(time.Now())
		time.Sleep(24 * time.Hour)
	}
}

func (a *App) forgetOld(now time.Time) {
	cut := now.Add(-keepPersonal)
	orders := 0
	a.st.mu.Lock()
	for _, o := range a.st.Orders {
		if o.Created.Before(cut) && forgetOrder(o) {
			orders++
		}
	}
	if orders > 0 {
		a.st.saveLocked()
	}
	a.st.mu.Unlock()
	if a.dataDir == "" {
		return
	}

	msgs := 0
	msgMu.Lock()
	ms := a.loadMessages()
	keepM := make([]Message, 0, len(ms))
	for _, m := range ms {
		if !m.At.Before(cut) {
			keepM = append(keepM, m)
		}
	}
	if msgs = len(ms) - len(keepM); msgs > 0 {
		a.saveMessages(keepM)
	}
	msgMu.Unlock()

	preMu.Lock()
	ps := a.loadPreorders()
	keepP := make([]Preorder, 0, len(ps))
	for _, p := range ps {
		if !p.At.Before(cut) {
			keepP = append(keepP, p)
		}
	}
	pres := len(ps) - len(keepP)
	if pres > 0 {
		a.savePreorders(keepP)
	}
	preMu.Unlock()

	raffleMu.Lock()
	rs := a.loadRaffles()
	keepR := make([]Raffle, 0, len(rs))
	for _, r := range rs {
		if !r.At.Before(cut) {
			keepR = append(keepR, r)
		}
	}
	raffles := len(rs) - len(keepR)
	if raffles > 0 {
		a.saveRaffles(keepR)
	}
	raffleMu.Unlock()

	adv := 0
	if c := advent; c != nil && now.After(dayEnd(c.PrizeUntil).Add(keepAdvent)) {
		adventMu.Lock()
		d := a.adventLoad()
		if adv = forgetAdvent(d, a.conf().Titok); adv > 0 {
			a.adventSave(d)
		}
		adventMu.Unlock()
	}
	if orders+msgs+pres+raffles+adv > 0 {
		log.Printf("Adatvédelem: régi személyes adatok törölve – %d rendelés, %d üzenet, %d előrendelés, %d sorsolás, %d adventi bejegyzés", orders, msgs, pres, raffles, adv)
	}
}

// forgetOrder: a személyes adatok kivétele egy régi rendelésből. true = változott valami.
func forgetOrder(o *Order) bool {
	free := o.Source != "web" || strings.HasPrefix(o.Items, quickPrefix) // szabadon írt szöveg: bármi lehet benne
	if o.Name+o.Phone+o.Email+o.Street+o.Note+o.Token+o.Visitor+o.Client == "" && (!free || o.Items == oldText) {
		return false
	}
	o.Name, o.Phone, o.Email, o.Street, o.Note, o.Token, o.Visitor, o.Client = "", "", "", "", "", "", "", ""
	if strings.HasPrefix(o.ExtID, "web:") {
		o.ExtID = "" // ebben is a rendelés követőkódja van
	}
	if free {
		o.Items, o.Calc, o.Unknown = oldText, nil, nil
	}
	extra := map[string]string{}
	for _, k := range []string{"Fizetés módja", "Végösszeg"} {
		if v := o.Extra[k]; v != "" {
			extra[k] = v
		}
	}
	o.Extra = extra
	o.TotalManual, o.TestChecked = true, true // az ár és a teszt-jelölés többé nem számolható újra
	return true
}

// forgetAdvent: a játékosok adatai kikerülnek; a telefonszám helyett egy kód marad, így a számok nem változnak.
func forgetAdvent(d *adventData, salt string) int {
	n := 0
	code := func(tel string) string {
		if tel == "" || strings.HasPrefix(tel, "x") {
			return tel
		}
		n++
		return "x" + custID(salt, tel)
	}
	for i := range d.Opens {
		o := &d.Opens[i]
		o.Tel, o.Device, o.Client = code(o.Tel), "", ""
	}
	for i := range d.Codes {
		c := &d.Codes[i]
		c.Tel, c.Name, c.Phone, c.Email, c.Device, c.Client = code(c.Tel), "", "", "", "", ""
	}
	for i := range d.Winners {
		w := &d.Winners[i]
		w.Tel, w.Name, w.Phone, w.Email = code(w.Tel), "", "", ""
	}
	return n
}

// alertItems: a rendelés tételei egy külső értesítéshez. Szabadon írt rendelésnél a szövegben név, cím vagy
// telefonszám is lehet, ezért abból legfeljebb a napi ajánlat első sora megy ki.
func alertItems(items string) string {
	s := strings.TrimSpace(items)
	if !strings.HasPrefix(s, quickPrefix) {
		return s
	}
	first, _, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(s, quickPrefix)), "\n")
	if m := dailyHeadRe.FindString(first); m != "" {
		return m
	}
	return "Szabadon leírt rendelés"
}
