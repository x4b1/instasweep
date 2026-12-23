package server

import (
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type photoProxy struct {
	client *http.Client
}

func newPhotoProxy() photoProxy {
	return photoProxy{client: &http.Client{
		Timeout: 30 * time.Second,
		// A redirect must not lead outside the CDN.
		CheckRedirect: func(r *http.Request, via []*http.Request) error {
			if len(via) >= 10 || !isPhoto(r.URL.String()) {
				return errors.New("redirect not allowed")
			}

			return nil
		},
	}}
}

func (p photoProxy) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	src := r.URL.Query().Get("url")
	if !isPhoto(src) {
		http.Error(w, "not an instagram photo", http.StatusBadRequest)
		return
	}
	req, err := http.NewRequestWithContext(r.Context(), http.MethodGet, src, nil)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	resp, err := p.client.Do(req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadGateway)
		return
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		http.Error(w, "photo unavailable", http.StatusBadGateway)
		return
	}
	w.Header().Set("Content-Type", "image/jpeg")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	_, _ = io.Copy(w, resp.Body) // the status is already sent
}

// isPhoto limits the proxy to Instagram's CDN, so it can't serve foreign pages from our origin.
func isPhoto(raw string) bool {
	u, err := url.Parse(raw)

	return err == nil && u.Scheme == "https" &&
		(strings.HasSuffix(u.Hostname(), ".cdninstagram.com") || strings.HasSuffix(u.Hostname(), ".fbcdn.net"))
}
