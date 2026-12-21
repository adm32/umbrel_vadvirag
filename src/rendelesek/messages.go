package main

// Üzenetek a weboldalról: asztalfoglalás, rendezvény-ajánlatkérés, egyéb kérdés.
// A weboldal a /api/public/message végpontra küldi; a kezelőprogramban a boríték ikon alatt látszanak.

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Message struct {
	ID     int       `json:"id"`
	At     time.Time `json:"at"`
	Kind   string    `json:"kind"` // asztal | rendezveny | egyeb
	Name   string    `json:"name"`
	Phone  string    `json:"phone,omitempty"`
	Email  string    `json:"email,omitempty"`
	Date   string    `json:"date,omitempty"`
	Time   string    `json:"time,omitempty"`
	Guests int       `json:"guests,omitempty"`
	Text   string    `json:"text,omitempty"`
	Lang   string    `json:"lang,omitempty"`
	Done   bool      `json:"done,omitempty"`
	Client string    `json:"client,omitempty"` // az eszköz (IP) hash-e – a letiltáshoz
	// e-mailek: Ack = „megkaptuk” (azonnal, magától), Conf = „visszaigazoljuk” (amikor a személyzet elfogadja)
	AckState  string    `json:"ack_state,omitempty"`  // sent | failed | none | limit
	ConfState string    `json:"conf_state,omitempty"` // sending | sent | failed | none
	ConfErr   string    `json:"conf_err,omitempty"`
	ConfAt    time.Time `json:"conf_at,omitempty"`
}

var (
	msgMu    sync.Mutex
	msgTimes []time.Time
	msgLast  = map[string]time.Time{}
)

var msgKinds = map[string]string{"asztal": "Asztalfoglalás", "rendezveny": "Rendezvény", "egyeb": "Üzenet"}

func (a *App) msgPath() string { return filepath.Join(a.dataDir, "uzenetek.json") }

func (a *App) loadMessages() []Message {
	var ms []Message
	if b, err := os.ReadFile(a.msgPath()); err == nil {
		json.Unmarshal(b, &ms)
	}
	return ms
}

func (a *App) saveMessages(ms []Message) error {
	if len(ms) > 500 {
		ms = ms[len(ms)-500:]
	}
	b, _ := json.MarshalIndent(ms, "", " ")
	tmp := a.msgPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0600); err != nil {
		return err
	}
	return os.Rename(tmp, a.msgPath())
}

func (a *App) unreadMessages() int {
	msgMu.Lock()
	defer msgMu.Unlock()
	n := 0
	for _, m := range a.loadMessages() {
		if !m.Done {
			n++
		}
	}
	return n
}

// POST /api/public/message
func (a *App) handlePublicMessage(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Kind, Name, Phone, Email, Date, Time, Text, Lang, Website string
		Guests                                                    int
	}
	if err := json.NewDecoder(io.LimitReader(r.Body, 32<<10)).Decode(&in); err != nil {
		publicErr(w, 400, "Hibás kérés.")
		return
	}
	if in.Website != "" { // robot
		writeJSON(w, 200, map[string]any{"ok": true})
		return
	}
	if _, ok := msgKinds[in.Kind]; !ok {
		in.Kind = "egyeb"
	}
	in.Name, in.Phone, in.Email = clip(strings.TrimSpace(in.Name), 80), clip(strings.TrimSpace(in.Phone), 30), clip(strings.TrimSpace(in.Email), 120)
	in.Date, in.Time, in.Text, in.Lang = clip(in.Date, 20), clip(in.Time, 10), clip(strings.TrimSpace(in.Text), 2000), clip(in.Lang, 5)
	if !dateRe.MatchString(in.Date) { // a dátum az automatikus válaszlevélbe is bekerül: csak igazi dátum lehet
		in.Date = ""
	}
	if !timeRe.MatchString(in.Time) {
		in.Time = ""
	}
	if in.Guests < 0 || in.Guests > 1000 {
		in.Guests = 0
	}
	if in.Name == "" {
		publicErr(w, 400, "Kérjük, add meg a neved.")
		return
	}
	if len([]rune(in.Phone)) < 6 && !strings.Contains(in.Email, "@") {
		publicErr(w, 400, "Adj meg telefonszámot vagy e-mail címet, hogy válaszolni tudjunk.")
		return
	}
	if in.Text == "" && in.Date == "" {
		publicErr(w, 400, "Írd meg röviden, miben segíthetünk.")
		return
	}

	now := time.Now()
	key := norm(in.Name + "|" + in.Phone + "|" + in.Email + "|" + in.Text)
	msgMu.Lock()
	if t, ok := msgLast[key]; ok && now.Sub(t) < 10*time.Minute { // dupla küldés
		msgMu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true, "dup": true})
		return
	}
	msgMu.Unlock()
	g := keysOf(in.Phone, in.Email, clientKey(r), "")
	if !a.admit(w, "msg", g) {
		return
	}
	msgMu.Lock()
	keep := msgTimes[:0]
	for _, t := range msgTimes {
		if now.Sub(t) < 10*time.Minute {
			keep = append(keep, t)
		}
	}
	msgTimes = keep
	if t, ok := msgLast[key]; ok && now.Sub(t) < 10*time.Minute {
		msgMu.Unlock()
		writeJSON(w, 200, map[string]any{"ok": true, "dup": true})
		return
	}
	if len(msgTimes) >= 30 { // végső biztosíték, ha sok különböző helyről jönne
		msgMu.Unlock()
		publicErr(w, 429, "Most nem tudjuk fogadni az üzenetet – kérjük, hívj minket telefonon!")
		return
	}
	msgTimes = append(msgTimes, now)
	msgLast[key] = now
	for k, t := range msgLast {
		if now.Sub(t) > 10*time.Minute {
			delete(msgLast, k)
		}
	}
	ms := a.loadMessages()
	id := 1
	if len(ms) > 0 {
		id = ms[len(ms)-1].ID + 1
	}
	m := Message{ID: id, At: now, Kind: in.Kind, Name: in.Name, Phone: in.Phone, Email: in.Email,
		Date: in.Date, Time: in.Time, Guests: in.Guests, Text: in.Text, Lang: in.Lang, Client: g.client}
	ms = append(ms, m)
	err := a.saveMessages(ms)
	msgMu.Unlock()
	if err != nil {
		publicErr(w, 500, "Nem sikerült elmenteni az üzenetet. Kérjük, hívj minket telefonon!")
		return
	}
	go a.notifyMessage(m)
	go a.msgMail(m.ID, false)
	writeJSON(w, 200, map[string]any{"ok": true})
}

func (a *App) notifyMessage(m Message) {
	body, pub := m.Text, "Nyisd meg a Rendelések appot (Üzenetek)."
	if m.Date != "" {
		d := m.Date
		if m.Time != "" {
			d += " " + m.Time
		}
		if m.Guests > 0 {
			d += fmt.Sprintf(", %d fő", m.Guests)
		}
		body, pub = d+"\n"+body, d
	}
	if len([]rune(body)) > 140 {
		body = string([]rune(body)[:140]) + "…"
	}
	a.ntfyNotify("message", msgKinds[m.Kind], pub, 3, "envelope") // külső szerver: név és szöveg nélkül
	if push != nil && push.count() > 0 {
		push.broadcast(map[string]any{"title": msgKinds[m.Kind] + " – " + m.Name, "body": strings.TrimSpace(body), "tag": fmt.Sprintf("msg-%d", m.ID), "url": "/#uzenetek"})
	}
}

// GET /api/messages – legújabb elöl
func (a *App) handleMessages(w http.ResponseWriter, r *http.Request) {
	msgMu.Lock()
	ms := a.loadMessages()
	msgMu.Unlock()
	out := make([]Message, 0, len(ms))
	for i := len(ms) - 1; i >= 0; i-- {
		out = append(out, ms[i])
	}
	writeJSON(w, 200, out)
}

// POST /api/messages/{id}/done  {"done":true|false, "confirm":true}
// confirm: asztalfoglalásnál / jelentkezésnél a vendég visszaigazoló e-mailt kap (ha még nem kapott).
func (a *App) handleMessageDone(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(r.PathValue("id"))
	var in struct{ Done, Confirm bool }
	json.NewDecoder(io.LimitReader(r.Body, 1024)).Decode(&in)
	msgMu.Lock()
	ms := a.loadMessages()
	for i := range ms {
		if ms[i].ID == id {
			ms[i].Done = in.Done
			send := in.Done && in.Confirm && canConfirm(ms[i]) && ms[i].ConfState != "sent" && ms[i].ConfState != "sending"
			if send {
				ms[i].ConfState, ms[i].ConfErr = "sending", ""
			}
			err := a.saveMessages(ms)
			m := ms[i]
			msgMu.Unlock()
			if err != nil {
				writeJSON(w, 500, map[string]string{"error": err.Error()})
				return
			}
			if send {
				go a.msgMail(id, true)
			}
			writeJSON(w, 200, m)
			return
		}
	}
	msgMu.Unlock()
	writeJSON(w, 404, map[string]string{"error": "nincs ilyen üzenet"})
}

// ---------------------------------------------------------------- e-mailek a vendégnek

// canConfirm: visszaigazolható-e e-mailben (asztalfoglalás vagy esemény-jelentkezés, e-mail címmel).
func canConfirm(m Message) bool { return m.Kind == "asztal" && emailRe.MatchString(m.Email) }

var (
	signupRe = regexp.MustCompile(`^(?:Jelentkezés|Sign-up|Anmeldung):\s*(.+?)\s*\(`)
	kidsRe   = regexp.MustCompile(`(?i)(?:gyerekek száma|number of children|anzahl der kinder)\s*:\s*(\d{1,3})`)
	urlRe    = regexp.MustCompile(`(?i)(?:https?://|www\.)\S*|\S+\.(?:com|hu|net|org|ru|io|xyz|info|top)\b\S*`)
)

// ackLimit: az automatikus válasz nem lehet levélbomba: címzettenként naponta 2, összesen naponta 40.
var (
	ackMu    sync.Mutex
	ackTo    = map[string][]time.Time{}
	ackTotal []time.Time
)

func ackAllowed(to string, now time.Time) bool {
	ackMu.Lock()
	defer ackMu.Unlock()
	keep := func(ts []time.Time) []time.Time {
		out := ts[:0]
		for _, t := range ts {
			if now.Sub(t) < 24*time.Hour {
				out = append(out, t)
			}
		}
		return out
	}
	ackTotal = keep(ackTotal)
	k := strings.ToLower(to)
	ackTo[k] = keep(ackTo[k])
	if len(ackTo[k]) >= 2 || len(ackTotal) >= 40 {
		return false
	}
	ackTo[k] = append(ackTo[k], now)
	ackTotal = append(ackTotal, now)
	for x, ts := range ackTo {
		if len(ts) == 0 {
			delete(ackTo, x)
		}
	}
	return true
}

// safeName: a vendég neve a levélben – linkek nélkül, röviden (a nevet bárki bármire kitöltheti).
func safeName(n string) string {
	n = strings.TrimSpace(urlRe.ReplaceAllString(n, ""))
	n = strings.Trim(n, " .,:;!?-")
	if n == "" {
		return ""
	}
	return clip(n, 40)
}

// msgWhen: „december 5. (szombat) 18:00” – a vendég nyelvén.
func msgWhen(m Message) string {
	d, err := time.Parse("2006-01-02", m.Date)
	if err != nil {
		return strings.TrimSpace(m.Date + " " + m.Time)
	}
	var s string
	switch m.Lang {
	case "en":
		s = d.Format("Monday, 2 January")
	case "de":
		de := []string{"Sonntag", "Montag", "Dienstag", "Mittwoch", "Donnerstag", "Freitag", "Samstag"}
		dm := []string{"Januar", "Februar", "März", "April", "Mai", "Juni", "Juli", "August", "September", "Oktober", "November", "Dezember"}
		s = fmt.Sprintf("%s, %d. %s", de[d.Weekday()], d.Day(), dm[d.Month()-1])
	default:
		s = fmt.Sprintf("%s %d. (%s)", huMonths[d.Month()], d.Day(), huDays[d.Weekday()])
	}
	if m.Time != "" {
		s += " " + m.Time
	}
	return s
}

// msgDraft: confirm=false → „megkaptuk”, confirm=true → „visszaigazoljuk”.
func (a *App) msgDraft(m Message, confirm bool) *MailDraft {
	if !emailRe.MatchString(m.Email) {
		return nil
	}
	c := a.conf()
	tel := c.EtteremTelefon
	if tel == "" {
		tel = "06 20 339 5099"
	}
	name := safeName(m.Name)
	what := ""
	if g := signupRe.FindStringSubmatch(m.Text); g != nil {
		what = safeName(g[1])
	}
	kids := ""
	if g := kidsRe.FindStringSubmatch(m.Text); g != nil {
		kids = g[1]
	}
	when := msgWhen(m)
	lang := m.Lang
	if lang != "en" && lang != "de" {
		lang = "hu"
	}
	var subj, body string
	switch lang {
	case "en":
		hi := "Hello"
		if name != "" {
			hi = "Dear " + name
		}
		det := when
		if what != "" {
			det = what + " – " + when
		}
		if kids != "" {
			det += ", children: " + kids
		} else if m.Guests > 0 {
			det += fmt.Sprintf(", %d people", m.Guests)
		}
		switch {
		case confirm:
			subj = "Vadvirág Restaurant – your booking is confirmed"
			body = hi + ",\n\nWe are happy to confirm your booking:\n" + det + "\n\nWe look forward to seeing you! If your plans change, please let us know: " + tel + "\n"
		case m.Kind == "egyeb":
			subj = "Vadvirág Restaurant – we have received your message"
			body = hi + ",\n\nThank you, we have received your message and will reply soon.\n"
		default:
			subj = "Vadvirág Restaurant – we have received your request"
			body = hi + ",\n\nThank you, we have received your request:\n" + det + "\n\nWe will confirm it soon. If anything is urgent, call us: " + tel + "\n"
		}
		body += "\nVadvirág Restaurant · Zalaudvarnok · " + tel + "\n"
	case "de":
		hi := "Hallo"
		if name != "" {
			hi = "Hallo " + name
		}
		det := when
		if what != "" {
			det = what + " – " + when
		}
		if kids != "" {
			det += ", Kinder: " + kids
		} else if m.Guests > 0 {
			det += fmt.Sprintf(", %d Personen", m.Guests)
		}
		switch {
		case confirm:
			subj = "Restaurant Vadvirág – Ihre Reservierung ist bestätigt"
			body = hi + ",\n\ngerne bestätigen wir Ihre Reservierung:\n" + det + "\n\nWir freuen uns auf Sie! Falls sich etwas ändert, sagen Sie uns bitte Bescheid: " + tel + "\n"
		case m.Kind == "egyeb":
			subj = "Restaurant Vadvirág – wir haben Ihre Nachricht erhalten"
			body = hi + ",\n\nvielen Dank, wir haben Ihre Nachricht erhalten und melden uns bald.\n"
		default:
			subj = "Restaurant Vadvirág – wir haben Ihre Anfrage erhalten"
			body = hi + ",\n\nvielen Dank, wir haben Ihre Anfrage erhalten:\n" + det + "\n\nWir bestätigen sie in Kürze. Wenn es dringend ist, rufen Sie uns an: " + tel + "\n"
		}
		body += "\nRestaurant Vadvirág · Zalaudvarnok · " + tel + "\n"
	default:
		hi := "Kedves Vendégünk!"
		if name != "" {
			hi = "Kedves " + name + "!"
		}
		det := when
		if what != "" {
			det = what + " – " + when
		}
		if kids != "" {
			det += ", " + kids + " gyerek"
		} else if m.Guests > 0 {
			det += fmt.Sprintf(", %d fő", m.Guests)
		}
		noun := map[string]string{"asztal": "az asztalfoglalásodat", "rendezveny": "az ajánlatkérésedet"}[m.Kind]
		if what != "" {
			noun = "a jelentkezésedet"
		}
		switch {
		case confirm:
			subj = "Vadvirág Étterem – visszaigazolás: asztalfoglalás"
			if what != "" {
				subj = "Vadvirág Étterem – visszaigazolás: " + what
			}
			body = hi + "\n\nÖrömmel visszaigazoljuk " + noun + ":\n" + det + "\n\nSzeretettel várunk! Ha közben valami változik, kérjük, jelezd nekünk: " + tel + "\n"
		case m.Kind == "egyeb":
			subj = "Vadvirág Étterem – megkaptuk az üzenetedet"
			body = hi + "\n\nKöszönjük, megkaptuk az üzenetedet, hamarosan válaszolunk.\n"
		case m.Kind == "rendezveny":
			subj = "Vadvirág Étterem – megkaptuk az ajánlatkérésedet"
			body = hi + "\n\nKöszönjük, megkaptuk az ajánlatkérésedet:\n" + det + "\n\nHamarosan jelentkezünk a részletekkel. Ha sürgős, hívj minket: " + tel + "\n"
		default:
			subj = "Vadvirág Étterem – megkaptuk " + noun
			body = hi + "\n\nKöszönjük, megkaptuk " + noun + ":\n" + det + "\n\nHamarosan visszaigazoljuk e-mailben. Ha addig bármi változik, hívj minket: " + tel + "\n"
		}
		body += "\nVadvirág Étterem · Zalaudvarnok · " + tel + "\n"
	}
	return &MailDraft{To: m.Email, Subject: subj, Body: body}
}

// msgMail: az üzenethez tartozó e-mail elküldése és az eredmény mentése.
func (a *App) msgMail(id int, confirm bool) {
	msgMu.Lock()
	var m *Message
	ms := a.loadMessages()
	for i := range ms {
		if ms[i].ID == id {
			m = &ms[i]
		}
	}
	if m == nil {
		msgMu.Unlock()
		return
	}
	d := a.msgDraft(*m, confirm)
	state, errTxt := "", ""
	switch {
	case d == nil:
		state, errTxt = "none", "nincs e-mail cím"
	case !a.smtpEnabled():
		state, errTxt = "none", "az e-mail küldés nincs beállítva"
	case !confirm && !ackAllowed(d.To, time.Now()):
		state = "limit"
	}
	if state != "" {
		if confirm {
			m.ConfState, m.ConfErr = state, errTxt
		} else {
			m.AckState = state
		}
		a.saveMessages(ms)
		msgMu.Unlock()
		return
	}
	msgMu.Unlock()

	err := sendMail(a.conf().SMTP, d.To, d.Subject, d.Body)

	msgMu.Lock()
	defer msgMu.Unlock()
	ms = a.loadMessages()
	for i := range ms {
		if ms[i].ID != id {
			continue
		}
		st := "sent"
		if err != nil {
			st = "failed"
			log.Printf("Üzenet e-mail hiba (#%d): %v", id, err)
		}
		if confirm {
			ms[i].ConfState, ms[i].ConfAt, ms[i].ConfErr = st, time.Now(), ""
			if err != nil {
				ms[i].ConfErr = err.Error()
			}
		} else {
			ms[i].AckState = st
		}
		a.saveMessages(ms)
	}
}
