package server

import (
	"context"
	"net/http"
	"time"

	"github.com/x4b1/instasweep/internal/posts"
)

type postsResponse struct {
	Posts  []posts.Candidate `json:"posts"`
	ReadAt time.Time         `json:"readAt"`
}

func (a api) getPosts(w http.ResponseWriter, r *http.Request) {
	list, readAt, err := a.Posts.List(context.WithoutCancel(r.Context()), refresh(r))
	if err != nil {
		fail(w, err)
		return
	}
	reply(w, postsResponse{Posts: list, ReadAt: readAt})
}
