package main

import (
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

// secSite: a weboldal egy álrendeléskezelővel, ami feljegyzi, milyen címeket kapott.
func secSite(t *testing.T) (http.Handler, *[]string) {
	t.Helper()
	got := &[]string{}
	up := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		*got = append(*got, r.URL.EscapedPath())
		if r.URL.Query().Get("elonezet") == strings.Repeat("A", 24) {
			io.WriteString(w, `{"active":true,"preview":{"from":"x"}}`)
			return
		}
		io.WriteString(w, `{"active":false}`)
	}))
	t.Cleanup(up.Close)
	u, _ := url.Parse(up.URL)
	oldUp, oldSite := upstream, site
	upstream = u
	site, _ = fs.Sub(siteRoot, "site")
	t.Cleanup(func() { upstream, site = oldUp, oldSite })
	return routes(), got
}

func get(h http.Handler, path string, hdr ...string) *httptest.ResponseRecorder {
	r := httptest.NewRequest("GET", path, nil)
	for i := 0; i+1 < len(hdr); i += 2 {
		r.Header.Set(hdr[i], hdr[i+1])
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

// A nyilvános weboldalon át a kezelőprogram és a belső portok végpontjai nem érhetők el.
func TestPublicSiteHidesStaff(t *testing.T) {
	h, got := secSite(t)
	for _, p := range []string{"/api/orders", "/api/settings", "/api/backup", "/api/setup", "/login", "/webhook/x", "/dash/orders", "/dash/info", "/stats", "/sessions", "/schedule", "/staff-token",
		"/api/public/../orders", "/rendeles/../api/orders"} {
		if w := get(h, p); w.Code == 200 {
			t.Errorf("GET %s: 200", p)
		}
	}
	for _, p := range []string{"/api/public/..%2Forders", "/api/public/%2e%2e/orders"} {
		get(h, p)
	}
	for _, p := range *got { // ami mégis továbbmegy, az csak nyilvános cím lehet (a rendeléskezelő a kódolt utat sem oldja fel)
		if !strings.HasPrefix(p, "/api/public/") && p != "/rendeles" {
			t.Errorf("továbbított cím: %s", p)
		}
	}
}

func TestPreviewFraming(t *testing.T) {
	h, _ := secSite(t)
	framable := func(p string) bool {
		w := get(h, p)
		return w.Header().Get("X-Frame-Options") == "" || strings.Contains(w.Header().Get("Content-Security-Policy"), "frame-ancestors *")
	}
	if framable("/") || framable("/?elonezet=barmi") || framable("/?elonezet="+strings.Repeat("B", 24)) {
		t.Error("érvényes kulcs nélkül is beágyazható")
	}
	if !framable("/?elonezet=" + strings.Repeat("A", 24)) {
		t.Error("érvényes kulccsal sem ágyazható be")
	}
}

func TestHSTS(t *testing.T) {
	h, _ := secSite(t)
	for _, p := range []string{"/", "/rendeles"} {
		if get(h, p, "X-Forwarded-Proto", "https").Header().Get("Strict-Transport-Security") == "" {
			t.Errorf("%s: nincs HSTS https-en", p)
		}
		if get(h, p).Header().Get("Strict-Transport-Security") != "" {
			t.Errorf("%s: HSTS http-n is", p)
		}
	}
}

// Rövid linkek: élő oldalra visznek, a kampány jele megmarad, és nem takarnak el meglévő oldalt vagy fájlt.
func TestShortLinks(t *testing.T) {
	h, _ := secSite(t)
	if len(shortLinks) < 3 {
		t.Fatal("a rovidlinkek.json üres vagy hibás")
	}
	for p, l := range shortLinks {
		if _, err := fs.Stat(site, strings.TrimPrefix(p, "/")); err == nil || langPages[p] || subPages[p] != "" {
			t.Errorf("%s: ilyen oldal már van", p)
		}
		w := get(h, strings.ToUpper(p)+"/")
		u, err := url.Parse(w.Header().Get("Location"))
		if w.Code != 302 || err != nil || u.Host != "" || campaignOf(u.RawQuery) != l.Source+" · "+l.Campaign {
			t.Errorf("%s: %d %q (%q)", p, w.Code, w.Header().Get("Location"), campaignOf(u.RawQuery))
		}
		if w := get(h, u.Path); w.Code != 200 {
			t.Errorf("%s: a cél (%s) nem él: %d", p, u.Path, w.Code)
		}
	}
}
