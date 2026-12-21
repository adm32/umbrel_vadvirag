package main

// Rövid linkek (rovidlinkek.json): vadviragetterem.com/heti → a megfelelő oldal, a kampány jelével.
// Így a plakátra, szórólapra, Facebookra könnyen beírható cím kerül, és az Irányítópult megmutatja,
// melyik mennyi látogatót hozott.

import (
	_ "embed"
	"encoding/json"
	"log"
	"net/http"
	"net/url"
	"strings"
)

//go:embed rovidlinkek.json
var linksJSON []byte

type shortLink struct {
	To       string `json:"to"`
	Source   string `json:"source"`
	Campaign string `json:"campaign"`
}

var shortLinks = func() map[string]shortLink {
	raw, out := map[string]json.RawMessage{}, map[string]shortLink{}
	if err := json.Unmarshal(linksJSON, &raw); err != nil {
		log.Printf("rovidlinkek.json hibás: %v", err)
		return out
	}
	for k, v := range raw {
		var l shortLink
		if k != "_info" && json.Unmarshal(v, &l) == nil && strings.HasPrefix(l.To, "/") {
			out["/"+k] = l
		}
	}
	return out
}()

// target: a céloldal a kampány jelével („/?utm_source=…&utm_campaign=…#ajanlat”).
func (l shortLink) target() string {
	path, hash, _ := strings.Cut(l.To, "#")
	q := url.Values{"utm_source": {l.Source}, "utm_campaign": {l.Campaign}}
	if hash != "" {
		hash = "#" + hash
	}
	return path + "?" + q.Encode() + hash
}

// shortLinkFor: a beírt cím (kis- és nagybetűvel, a végén perjellel is jó).
func shortLinkFor(path string) (shortLink, bool) {
	l, ok := shortLinks[strings.ToLower(strings.TrimRight(path, "/"))]
	return l, ok
}

func redirectShort(w http.ResponseWriter, r *http.Request, l shortLink) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Robots-Tag", "noindex")
	http.Redirect(w, r, l.target(), http.StatusFound)
}
