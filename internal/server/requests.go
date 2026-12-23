package server

import (
	"encoding/json"
	"net/http"
)

const maxBody = 1 << 20

type selectRequest struct {
	IDs      []string `json:"ids"`
	Selected bool     `json:"selected"`
}

// Reads are not tied to the request (context.WithoutCancel): closing the tab
// must not throw away a slow read.

// refresh reports whether the caller wants Instagram read again.
func refresh(r *http.Request) bool {
	return r.URL.Query().Has("refresh")
}

func decode(w http.ResponseWriter, r *http.Request, v any) bool {
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(v); err != nil {
		http.Error(w, "invalid request: "+err.Error(), http.StatusBadRequest)
		return false
	}

	return true
}

// selectWith handles ticking and unticking, whatever set does it on.
func selectWith(set func(ids []string, selected bool) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req selectRequest
		if !decode(w, r, &req) {
			return
		}
		if err := set(req.IDs, req.Selected); err != nil {
			fail(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}
