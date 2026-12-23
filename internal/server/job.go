package server

import (
	"net/http"

	"github.com/x4b1/instasweep/internal/job"
)

type jobRequest struct {
	Tasks []job.Task `json:"tasks"`
}

func (a api) getJob(w http.ResponseWriter, _ *http.Request) {
	reply(w, a.Jobs.Status())
}

func (a api) startJob(w http.ResponseWriter, r *http.Request) {
	var req jobRequest
	if !decode(w, r, &req) {
		return
	}
	if err := a.Jobs.Start(req.Tasks); err != nil {
		fail(w, err)
		return
	}
	reply(w, a.Jobs.Status())
}

func (a api) stopJob(w http.ResponseWriter, _ *http.Request) {
	a.Jobs.Stop()
	reply(w, a.Jobs.Status())
}
