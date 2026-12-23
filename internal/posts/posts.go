// Package posts lists our posts and archives or deletes the ticked ones.
package posts

import (
	"context"
	"fmt"
	"log/slog"
	"slices"
	"sync"
	"time"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

// Client is what this package needs from Instagram.
type Client interface {
	Posts(ctx context.Context) ([]instagram.Post, error)
	ArchivePost(ctx context.Context, id string) error
	DeletePost(ctx context.Context, id string) error
}

// Candidate is a post that can be archived or deleted. Only selected ones are.
type Candidate struct {
	instagram.Post
	Selected bool `json:"selected"`
}

// Service caches the listing and removes posts.
type Service struct {
	client Client
	store  *selection.Store

	fetch sync.Mutex // one profile listing at a time

	mu     sync.Mutex // guards the fields below
	posts  []instagram.Post
	readAt time.Time
}

// NewService returns a Service.
func NewService(client Client, store *selection.Store) *Service {
	return &Service{client: client, store: store}
}

// List returns our posts, oldest first, and when they were read.
// The profile is only read again on refresh or the first time.
func (s *Service) List(ctx context.Context, refresh bool) ([]Candidate, time.Time, error) {
	s.fetch.Lock()
	defer s.fetch.Unlock()

	s.mu.Lock()
	stale := refresh || s.readAt.IsZero()
	s.mu.Unlock()

	if stale {
		posts, err := s.client.Posts(ctx)
		if err != nil {
			return nil, time.Time{}, err
		}
		slices.SortStableFunc(posts, func(a, b instagram.Post) int { return a.TakenAt.Compare(b.TakenAt) })
		s.mu.Lock()
		s.posts, s.readAt = posts, time.Now()
		s.mu.Unlock()
	}

	ticked, err := s.store.Ticked(selection.Posts)
	if err != nil {
		return nil, time.Time{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]Candidate, len(s.posts))
	for i, p := range s.posts {
		list[i] = Candidate{Post: p, Selected: ticked[p.ID]}
	}

	return list, s.readAt, nil
}

// Select marks posts to be archived or deleted, or unmarks them.
func (s *Service) Select(ids []string, selected bool) error {
	return s.store.Set(selection.Posts, ids, selected)
}

// ArchiveStep hides the ticked posts from the profile.
func (s *Service) ArchiveStep() job.Step {
	return s.step("archived post", s.client.ArchivePost)
}

// DeleteStep deletes the ticked posts for good.
func (s *Service) DeleteStep() job.Step {
	return s.step("deleted post", s.client.DeletePost)
}

func (s *Service) step(done string, remove func(context.Context, string) error) job.Step {
	var current map[string]instagram.Post

	return func(ctx context.Context, id string) (string, job.Outcome, error) {
		if current == nil {
			list, _, err := s.List(ctx, true)
			if err != nil {
				return "", job.Skipped, err
			}
			current = map[string]instagram.Post{}
			for _, p := range list {
				current[p.ID] = p.Post
			}
		}
		if ctx.Err() != nil {
			return "", job.Skipped, ctx.Err()
		}

		ticked, err := s.store.Ticked(selection.Posts)
		if err != nil {
			return "", job.Skipped, err
		}
		post, ok := current[id]
		if !ok {
			return "", job.Skipped, s.Select([]string{id}, false)
		}
		if !ticked[id] {
			return "", job.Skipped, nil
		}

		name := "post from " + post.TakenAt.Format(time.DateOnly)
		if err := remove(context.WithoutCancel(ctx), id); err != nil {
			return "", job.Skipped, fmt.Errorf("at %s: %w", name, err)
		}
		slog.Info(done, "code", post.Code, "takenAt", post.TakenAt)
		if err := s.Select([]string{id}, false); err != nil {
			return "", job.Skipped, err
		}

		s.mu.Lock()
		s.posts = slices.DeleteFunc(s.posts, func(p instagram.Post) bool { return p.ID == id })
		s.mu.Unlock()

		return name, job.Removed, nil
	}
}
