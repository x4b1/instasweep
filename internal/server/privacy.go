package server

import (
	"context"
	"net/http"
)

// Privacy reads and makes the one-off changes to the account.
type Privacy interface {
	UnlinkContacts(ctx context.Context) error
	SetPrivate(ctx context.Context) error
	IsPrivate(ctx context.Context) (bool, error)
}

type privacyResponse struct {
	Private bool `json:"private"`
}

func (a api) getPrivacy(w http.ResponseWriter, r *http.Request) {
	private, err := a.Privacy.IsPrivate(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, privacyResponse{Private: private})
}

func (a api) unlinkContacts(w http.ResponseWriter, r *http.Request) {
	change(w, r, a.Privacy.UnlinkContacts)
}

func (a api) setPrivate(w http.ResponseWriter, r *http.Request) {
	change(w, r, a.Privacy.SetPrivate)
}

// change runs a one-off change to the account.
func change(w http.ResponseWriter, r *http.Request, apply func(context.Context) error) {
	// Not tied to the request: we would not know if a change cut short happened.
	if err := apply(context.WithoutCancel(r.Context())); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
