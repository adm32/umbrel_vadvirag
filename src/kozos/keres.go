// Package kozos: amit a Rendelések és az Irányítópult közösen használ: belépés (jelszó + kód),
// a kérések eredete, QR-kód.
package kozos

import (
	"net"
	"net/http"
	"net/netip"
	"strings"
)

// ViaInternet: a kérés a nyilvános interneten (Cloudflare vagy Tailscale Funnel) keresztül érkezett.
// Ezeket a fejléceket kívülről nem lehet eltüntetni.
func ViaInternet(r *http.Request) bool {
	return r.Header.Get("CF-Connecting-IP") != "" || r.Header.Get("Tailscale-Funnel-Request") != ""
}

// HTTPS: a látogató böngészője titkosított kapcsolaton van (akkor is, ha a tunnel mögött már http megy).
func HTTPS(r *http.Request) bool {
	return r.TLS != nil || r.Header.Get("X-Forwarded-Proto") == "https" || strings.Contains(r.Header.Get("Cf-Visitor"), `"https"`)
}

// RemoteIP: a látogató címe. A CF-Connecting-IP az első, mert azt a Cloudflare mindig felülírja,
// a többi fejlécbe viszont bárki bármit írhat.
func RemoteIP(r *http.Request) string {
	if v := strings.TrimSpace(r.Header.Get("CF-Connecting-IP")); v != "" {
		return v
	}
	if r.Header.Get("Tailscale-Funnel-Request") != "" {
		if v := strings.TrimSpace(strings.Split(r.Header.Get("X-Forwarded-For"), ",")[0]); v != "" {
			return v
		}
	}
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

// addrKey: a próbálkozások számolásához; IPv6-nál a /64-es hálózat, mert azon belül egy gépnek bármennyi címe lehet.
func addrKey(ip string) string {
	if a, err := netip.ParseAddr(ip); err == nil && a.Is6() && !a.Is4In6() {
		if p, err := a.Prefix(64); err == nil {
			return p.String()
		}
	}
	return ip
}

// OwnPagesOnly: módosító kérést csak a saját lapjainkról fogad el. A SameSite süti az aldomainek között nem véd
// (a weboldal és a rendeléskezelő „same-site”), a böngésző Sec-Fetch-Site fejléce viszont megmondja, honnan jön.
// Régi böngésző és szerver nem küldi, azt átengedjük.
func OwnPagesOnly(next http.Handler, public func(path string) bool) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			if s := r.Header.Get("Sec-Fetch-Site"); (s == "cross-site" || s == "same-site") && !(public != nil && public(r.URL.Path)) {
				writeJSON(w, http.StatusForbidden, map[string]string{"error": "Ezt csak az alkalmazás saját lapjáról lehet."})
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}

// StaffHeaders: a személyzeti lapok ne kerüljenek be a keresőkbe, és a böngésző csak https-en nyissa meg őket.
func StaffHeaders(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Robots-Tag", "noindex, nofollow")
	if HTTPS(r) {
		w.Header().Set("Strict-Transport-Security", "max-age=15552000")
	}
}
