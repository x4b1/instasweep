package server

import (
	"context"
	"net/http"

	"github.com/x4b1/instasweep/internal/follows"
)

type followsResponse struct {
	follows.Report
	Selected       []string `json:"selected"`       // IDs of the accounts to unfollow
	SelectedMutual []string `json:"selectedMutual"` // IDs of the mutual follows to cut
	// IDs of the mutual follows to unfollow only, and of the followers to remove.
	SelectedMutualUnfollow []string `json:"selectedMutualUnfollow"`
	SelectedFollowers      []string `json:"selectedFollowers"`
	Keep                   []string `json:"keep"`
}

func (a api) getFollows(w http.ResponseWriter, r *http.Request) {
	report, err := a.Follows.Report(context.WithoutCancel(r.Context()), refresh(r))
	if err != nil {
		fail(w, err)
		return
	}
	selected, err := a.Follows.Selected()
	if err != nil {
		fail(w, err)
		return
	}
	mutual, err := a.Follows.SelectedMutual()
	if err != nil {
		fail(w, err)
		return
	}
	unfollow, err := a.Follows.SelectedMutualUnfollow()
	if err != nil {
		fail(w, err)
		return
	}
	followers, err := a.Follows.SelectedFollowers()
	if err != nil {
		fail(w, err)
		return
	}
	keep, err := a.Follows.Kept()
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, followsResponse{Keep: keep, Report: report, Selected: selected, SelectedMutual: mutual, SelectedMutualUnfollow: unfollow, SelectedFollowers: followers})
}

func (a api) planFollows(w http.ResponseWriter, r *http.Request) {
	var req struct {
		IDs    []string       `json:"ids"`
		Action follows.Action `json:"action"`
	}
	if !decode(w, r, &req) {
		return
	}
	if err := a.Follows.Plan(context.WithoutCancel(r.Context()), req.IDs, req.Action); err != nil {
		fail(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
