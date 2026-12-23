package server

import (
	"context"
	"net/http"
	"time"

	"github.com/x4b1/instasweep/internal/chats"
)

type chatsResponse struct {
	Chats  []chats.Candidate `json:"chats"`
	ReadAt time.Time         `json:"readAt"`
}

func (a api) getChats(w http.ResponseWriter, r *http.Request) {
	list, readAt, err := a.Chats.List(context.WithoutCancel(r.Context()), refresh(r))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, chatsResponse{Chats: list, ReadAt: readAt})
}
