package main

import (
	"fmt"
	"net/http"
)

const previewCSP = "default-src 'none'; script-src 'self'; style-src 'self' 'unsafe-inline'; " +
	"img-src 'self' data:%s; connect-src 'self'; frame-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"

func (a *appState) protect(next http.Handler) http.Handler {
	remote := ""
	if a.remoteImages {
		remote = " http: https:"
	}
	policy := fmt.Sprintf(previewCSP, remote)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Content-Security-Policy", policy)
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("Cache-Control", "no-store")
		h.Set("Cross-Origin-Resource-Policy", "same-origin")
		if a.allowedHost != "" && r.Host != a.allowedHost {
			http.Error(w, "Invalid host", http.StatusForbidden)
			return
		}
		// The sandbox has an opaque origin and only needs the embedded scripts.
		if r.URL.Path == "/_mdserve/diagram-frame.js" || r.URL.Path == "/_mdserve/assets/mermaid.min.js" {
			h.Set("Cache-Control", "private, no-cache")
			h.Del("Cross-Origin-Resource-Policy")
		} else {
			site, origin := r.Header.Get("Sec-Fetch-Site"), r.Header.Get("Origin")
			if (site != "" && site != "none" && site != "same-origin") || (origin != "" && origin != "http://"+r.Host) {
				http.Error(w, "Cross-origin request denied", http.StatusForbidden)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
