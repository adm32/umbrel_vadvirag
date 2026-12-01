package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func guardApp(t *testing.T) *App {
	lim = &limiter{hits: map[string][]time.Time{}}
	rlMu.Lock()
	rlTimes, rlRecent = nil, map[string]time.Time{}
	rlMu.Unlock()
	a := newApp(Config{Dijak: defaultFees(), Menetidok: defaultDriveTimes(), EtteremTelefon: "06 20 339 5099"}, &Store{NextID: 1})
	a.dataDir = t.TempDir()
	return a
}

func postQuick(a *App, ip, phone, text string) *httptest.ResponseRecorder {
	body, _ := json.Marshal(map[string]string{"text": text, "name": "Teszt Elek", "phone": phone, "mode": "pickup"})
	r := httptest.NewRequest("POST", "/api/public/quick", strings.NewReader(string(body)))
	r.RemoteAddr = "172.18.0.5:5555" // a weboldal konténere
	r.Header.Set("X-Vadvirag-Client", ip)
	w := httptest.NewRecorder()
	a.handlePublicQuick(w, r)
	return w
}

// Egy ember nem tudja elárasztani a konyhát, a többi vendég közben rendelhet.
func TestFloodOneGuest(t *testing.T) {
	a := guardApp(t)
	ok := 0
	for i := 0; i < 20; i++ {
		// más-más telefonszám és szöveg, ugyanarról az IP-ről
		if w := postQuick(a, "84.1.2.3", "06 30 111 22"+string(rune('0'+i%10))+string(rune('0'+i/10)), "1 gulyásleves "+strings.Repeat("x", i)); w.Code == 200 {
			ok++
		}
	}
	if ok != 5 {
		t.Fatalf("egy IP-ről 20 próbálkozásból %d ment át, 5 kellene", ok)
	}
	if w := postQuick(a, "91.5.6.7", "06 70 999 8888", "2 pizza margherita"); w.Code != 200 {
		t.Fatalf("egy másik vendég nem tudott rendelni: %d %s", w.Code, w.Body)
	}
	if n := len(a.st.Orders); n != 6 {
		t.Fatalf("%d rendelés jött létre, 6 kellene", n)
	}
	if a.st.Orders[0].Client == "" || a.st.Orders[0].Client == a.st.Orders[5].Client {
		t.Fatal("a rendelés eszköz-azonosítója hiányzik vagy nem különbözik")
	}
}

// Ugyanarról a telefonszámról sem jöhet végtelen rendelés, akkor sem, ha más-más eszközről jön.
func TestFloodOnePhone(t *testing.T) {
	a := guardApp(t)
	ok := 0
	for i := 0; i < 10; i++ {
		if w := postQuick(a, "10.0.0."+string(rune('1'+i)), "+36 30 123 4567", "valami "+strings.Repeat("y", i)); w.Code == 200 {
			ok++
		}
	}
	if ok != 3 {
		t.Fatalf("egy telefonszámról %d rendelés ment át, 3 kellene", ok)
	}
}

// A dupla kattintás nem számít külön rendelésnek, és nem is fogy tőle a keret.
func TestDoubleClick(t *testing.T) {
	a := guardApp(t)
	var tok string
	for i := 0; i < 5; i++ {
		w := postQuick(a, "84.1.2.3", "06 30 555 6666", "1 rántott sertésszelet")
		if w.Code != 200 {
			t.Fatalf("dupla küldés hibát adott: %d", w.Code)
		}
		var d struct{ Token string }
		json.Unmarshal(w.Body.Bytes(), &d)
		if tok != "" && d.Token != tok {
			t.Fatal("a dupla küldés új rendelést csinált")
		}
		tok = d.Token
	}
	if len(a.st.Orders) != 1 {
		t.Fatalf("%d rendelés, 1 kellene", len(a.st.Orders))
	}
}

// Letiltás: a kéretlen rendelő összes várakozó rendelése eltűnik, és utána nem tud rendelni.
func TestBlockGuest(t *testing.T) {
	a := guardApp(t)
	postQuick(a, "84.1.2.3", "06 30 111 2222", "1 pizza")
	postQuick(a, "84.1.2.3", "06 30 111 2222", "2 pizza")
	postQuick(a, "91.5.6.7", "06 70 999 8888", "1 gulyásleves") // ártatlan vendég
	w := httptest.NewRecorder()
	r := httptest.NewRequest("POST", "/api/orders/1/block", strings.NewReader("{}"))
	r.SetPathValue("id", "1")
	a.handleBlockOrder(w, r)
	if w.Code != 200 || !strings.Contains(w.Body.String(), `"closed":2`) {
		t.Fatalf("letiltás: %d %s", w.Code, w.Body)
	}
	for _, o := range a.st.Orders {
		bad := o.Phone == "06 30 111 2222"
		if bad != (o.Status == StRejected && o.Test) {
			t.Errorf("#%d %s: %s test=%v", o.ID, o.Phone, o.Status, o.Test)
		}
	}
	lim = &limiter{hits: map[string][]time.Time{}}
	if w := postQuick(a, "84.1.2.3", "06 20 000 1111", "3 pizza"); w.Code != http.StatusForbidden {
		t.Fatalf("letiltott eszközről: %d", w.Code)
	}
	if w := postQuick(a, "8.8.8.8", "06 30 111 2222", "4 pizza"); w.Code != http.StatusForbidden {
		t.Fatalf("letiltott telefonszámról: %d", w.Code)
	}
	if w := postQuick(a, "91.5.6.7", "06 70 999 8888", "még egy gulyásleves"); w.Code != 200 {
		t.Fatalf("ártatlan vendég: %d", w.Code)
	}
}

// A belső fejlécet csak a belső hálózatról fogadjuk el (kívülről nem lehet vele másnak látszani).
func TestClientKeyTrust(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.RemoteAddr = "203.0.113.9:4000"
	r.Header.Set("X-Vadvirag-Client", "1.2.3.4")
	r2 := httptest.NewRequest("GET", "/", nil)
	r2.RemoteAddr = "203.0.113.9:4001"
	if clientKey(r) != clientKey(r2) {
		t.Fatal("kívülről küldött fejléc megváltoztatta az azonosítót")
	}
}

// Mikulás-jelentkezés: azonnali „megkaptuk”, a „Visszaigazolom” után visszaigazoló levél.
func TestSignupMails(t *testing.T) {
	a := guardApp(t)
	m := Message{Kind: "asztal", Name: "Kiss Anna", Email: "anna@example.com", Date: "2026-12-05", Time: "18:00",
		Text: "Jelentkezés: Mikulás a Vadvirágban (december 5., szombat 18:00). Gyerekek száma: 2", Lang: "hu"}
	ack, conf := a.msgDraft(m, false), a.msgDraft(m, true)
	for _, want := range []string{"Kedves Kiss Anna!", "megkaptuk a jelentkezésedet", "Mikulás a Vadvirágban – december 5. (szombat) 18:00, 2 gyerek"} {
		if !strings.Contains(ack.Body, want) {
			t.Errorf("megkaptuk-levél: hiányzik %q\n%s", want, ack.Body)
		}
	}
	if !strings.Contains(conf.Body, "Örömmel visszaigazoljuk a jelentkezésedet") || !strings.Contains(conf.Subject, "Mikulás a Vadvirágban") {
		t.Errorf("visszaigazolás: %s\n%s", conf.Subject, conf.Body)
	}
	// link a névben nem kerülhet a levélbe
	m.Name = "http://spam.example Bob"
	if d := a.msgDraft(m, false); strings.Contains(d.Body, "spam.example") {
		t.Error("link került a levélbe")
	}
	// levélbomba ellen: egy címre naponta legfeljebb 2 automatikus válasz
	now := time.Now()
	if !ackAllowed("x@example.com", now) || !ackAllowed("X@example.com", now) || ackAllowed("x@example.com", now) {
		t.Error("az automatikus válasz korlátja nem működik")
	}
	// e-mail nélkül nincs mit küldeni, a gomb sima „Kész”
	if canConfirm(Message{Kind: "asztal", Phone: "06301234567"}) || canConfirm(Message{Kind: "egyeb", Email: "a@b.hu"}) {
		t.Error("canConfirm")
	}
}
