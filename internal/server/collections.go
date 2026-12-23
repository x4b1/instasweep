package server

import (
	"context"
	"net/http"

	"github.com/x4b1/instasweep/internal/collections"
	"github.com/x4b1/instasweep/internal/instagram"
)

func (a api) getItems(w http.ResponseWriter, r *http.Request) {
	col, ok := collection(w, r)
	if !ok {
		return
	}
	read := collections.Cached
	switch {
	case refresh(r):
		read = collections.Fresh
	case r.URL.Query().Has("more"):
		read = collections.More
	}
	list, err := a.Collections.List(context.WithoutCancel(r.Context()), col, read)
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, list)
}

func (a api) selectItems(w http.ResponseWriter, r *http.Request) {
	col, ok := collection(w, r)
	if !ok {
		return
	}
	selectWith(func(ids []string, selected bool) error {
		return a.Collections.Select(col, ids, selected)
	})(w, r)
}

func (a api) getSelection(w http.ResponseWriter, _ *http.Request) {
	ticked, err := a.Collections.Selection()
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, ticked)
}

func collection(w http.ResponseWriter, r *http.Request) (instagram.Collection, bool) {
	col := instagram.Collection(r.PathValue("kind"))
	if !collections.Known(col) {
		http.NotFound(w, r)
		return "", false
	}

	return col, true
}
