// Package server serves the backoffice: a JSON API and the built frontend.
package server

import (
	"context"
	"errors"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"time"

	"github.com/x4b1/instasweep/internal/chats"
	"github.com/x4b1/instasweep/internal/collections"
	"github.com/x4b1/instasweep/internal/follows"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/posts"
)

// Services is what the API exposes.
type Services struct {
	Chats       *chats.Service
	Posts       *posts.Service
	Follows     *follows.Service
	Collections *collections.Service
	Jobs        *job.Runner
	Privacy     Privacy
}

type api struct{ Services }

// NewHandler routes the API and serves the frontend in assets.
func NewHandler(assets fs.FS, services Services) http.Handler {
	a := api{services}

	mux := http.NewServeMux()
	mux.Handle("GET /", http.FileServerFS(assets))
	mux.Handle("GET /profile-photo", newPhotoProxy())
	mux.HandleFunc("GET /api/follows", a.getFollows)
	mux.HandleFunc("POST /api/follows/plan", a.planFollows)
	mux.HandleFunc("GET /api/chats", a.getChats)
	mux.HandleFunc("POST /api/chats/select", selectWith(a.Chats.Select))
	mux.HandleFunc("GET /api/posts", a.getPosts)
	mux.HandleFunc("POST /api/posts/select", selectWith(a.Posts.Select))
	mux.HandleFunc("GET /api/items/{kind}", a.getItems)
	mux.HandleFunc("POST /api/items/{kind}/select", a.selectItems)
	mux.HandleFunc("GET /api/selection", a.getSelection)
	mux.HandleFunc("GET /api/privacy", a.getPrivacy)
	mux.HandleFunc("POST /api/privacy/contacts", a.unlinkContacts)
	mux.HandleFunc("POST /api/privacy/private", a.setPrivate)
	mux.HandleFunc("GET /api/job", a.getJob)
	mux.HandleFunc("POST /api/job", a.startJob)
	mux.HandleFunc("DELETE /api/job", a.stopJob)

	return protect(mux)
}

// Run serves h on the loopback interface until ctx is done.
// Loopback only: it exposes private data and can remove things from the account.
func Run(ctx context.Context, port string, h http.Handler) error {
	srv := &http.Server{
		Addr:    net.JoinHostPort("127.0.0.1", port),
		Handler: h,
		// No write timeout: the first read of a big account takes minutes.
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       time.Minute,
	}
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", srv.Addr)
	if err != nil {
		return err
	}
	slog.Info("backoffice ready", "url", "http://localhost:"+port)

	served := make(chan error, 1)
	go func() { served <- srv.Serve(listener) }()

	select {
	case err := <-served:
		return err
	case <-ctx.Done():
	}

	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	// A long read still in flight is dropped when the time is up.
	if err := srv.Shutdown(shutdown); err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return err
	}

	return nil
}
