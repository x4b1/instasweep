package server

import (
	"net"
	"net/http"
	"strings"
)

// protect rejects cross-site writes, cross-site API reads and DNS rebinding.
func protect(h http.Handler) http.Handler {
	h = http.NewCrossOriginProtection().Handler(h)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "localhost" && host != "127.0.0.1") {
			http.Error(w, "forbidden host", http.StatusForbidden)
			return
		}
		// Reads are GETs, which the cross-origin check lets through, and they make us call Instagram.
		if site := r.Header.Get("Sec-Fetch-Site"); strings.HasPrefix(r.URL.Path, "/api/") && (site == "cross-site" || site == "same-site") {
			http.Error(w, "forbidden origin", http.StatusForbidden)
			return
		}
		h.ServeHTTP(w, r)
	})
}
