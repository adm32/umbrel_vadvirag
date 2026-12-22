package main

// Biztonsági fejlécek: az Irányítópult lapjain csak a saját, beépített szkriptjeink futhatnak (a tartalmuk
// ujjlenyomata alapján), és adat csak a saját szerverre mehet. Ha egy vendég nevében vagy üzenetében kód
// lenne, a böngésző akkor sem futtatná le.

import (
	"crypto/sha256"
	"encoding/base64"
	"net/http"
	"regexp"
	"strings"

	"vadvirag/kozos"
)

var inlineScriptRe = regexp.MustCompile(`(?s)<script>(.*?)</script>`)

var pagePolicy = func() string {
	var hashes []string
	for _, f := range []string{"index.html", "login.html", "setup.html"} {
		b, err := webRoot.ReadFile("web/" + f)
		if err != nil {
			b, _ = authWeb.ReadFile("authweb/" + f)
		}
		for _, m := range inlineScriptRe.FindAllSubmatch(b, -1) {
			h := sha256.Sum256(m[1])
			hashes = append(hashes, "'sha256-"+base64.StdEncoding.EncodeToString(h[:])+"'")
		}
	}
	// frame-src: az adventi előnézet a weboldalt ágyazza be
	return "default-src 'self'; script-src 'self' " + strings.Join(hashes, " ") + "; style-src 'self' 'unsafe-inline'; img-src 'self' data:; " +
		"frame-src https: http:; object-src 'none'; base-uri 'none'; form-action 'self'; frame-ancestors 'self'"
}()

func secHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Content-Security-Policy", pagePolicy)
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "SAMEORIGIN")
		h.Set("Referrer-Policy", "same-origin")
		kozos.StaffHeaders(w, r)
		next.ServeHTTP(w, r)
	})
}
