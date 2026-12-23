// Package chats lists the direct message chats and deletes the ticked ones.
package chats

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

// relist is how long a listing is trusted before checking again for new messages.
const relist = 10 * time.Minute

// Client is what this package needs from Instagram.
type Client interface {
	Chats(ctx context.Context) ([]instagram.Chat, error)
	DeleteChat(ctx context.Context, id string) error
}

// Candidate is a chat that can be deleted. Only selected ones are.
type Candidate struct {
	instagram.Chat
	Selected bool `json:"selected"`
}

// Service caches the listing and deletes chats.
type Service struct {
	client Client
	store  *selection.Store

	fetch sync.Mutex // one inbox listing at a time

	mu     sync.Mutex // guards the fields below
	chats  []instagram.Chat
	readAt time.Time
}

// NewService returns a Service.
func NewService(client Client, store *selection.Store) *Service {
	return &Service{client: client, store: store}
}

// List returns the deletable chats in deletion order and when they were read.
// The inbox is only read again on refresh or the first time.
func (s *Service) List(ctx context.Context, refresh bool) ([]Candidate, time.Time, error) {
	s.fetch.Lock()
	defer s.fetch.Unlock()

	s.mu.Lock()
	stale := refresh || s.readAt.IsZero()
	s.mu.Unlock()

	if stale {
		chats, err := s.client.Chats(ctx)
		if err != nil {
			return nil, time.Time{}, err
		}
		chats = eligible(chats)
		s.mu.Lock()
		s.chats, s.readAt = chats, time.Now()
		s.mu.Unlock()
	}

	ticked, err := s.store.Ticked(selection.Chats)
	if err != nil {
		return nil, time.Time{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	list := make([]Candidate, len(s.chats))
	for i, ch := range s.chats {
		list[i] = Candidate{Chat: ch, Selected: ticked[ch.ID]}
	}

	return list, s.readAt, nil
}

// Select marks chats to be deleted, or unmarks them.
func (s *Service) Select(ids []string, selected bool) error {
	return s.store.Set(selection.Chats, ids, selected)
}

// Step deletes the chats that are still ticked and have no message newer than
// the ones listed when the run was started.
func (s *Service) Step() job.Step {
	// What the user was looking at when they confirmed.
	seen := map[string]time.Time{}
	s.mu.Lock()
	for _, ch := range s.chats {
		seen[ch.ID] = ch.LastActivity
	}
	s.mu.Unlock()

	var listed time.Time
	current := map[string]instagram.Chat{}

	return func(ctx context.Context, id string) (string, job.Outcome, error) {
		// Listed again: a chat with a new message must not be deleted.
		if listed.IsZero() || time.Since(listed) > relist {
			list, _, err := s.List(ctx, true)
			if err != nil {
				return "", job.Skipped, err
			}
			clear(current)
			for _, ch := range list {
				current[ch.ID] = ch.Chat
			}
			listed = time.Now()
		}
		if ctx.Err() != nil {
			return "", job.Skipped, ctx.Err()
		}

		ticked, err := s.store.Ticked(selection.Chats)
		if err != nil {
			return "", job.Skipped, err
		}
		chat, ok := current[id]
		before, shown := seen[id]
		if !ok || (shown && chat.LastActivity.After(before)) {
			// Forget it, or it would come back already selected.
			return "", job.Skipped, s.Select([]string{id}, false)
		}
		// Never listed to the user (the app restarted): leave it, still ticked.
		if !shown || !ticked[id] {
			return "", job.Skipped, nil
		}

		// A stop must not abort a deletion in flight: we would not know if it happened.
		if err := s.client.DeleteChat(context.WithoutCancel(ctx), id); err != nil {
			return "", job.Skipped, fmt.Errorf("at %q: %w", chat.Name, err)
		}
		slog.Info("deleted chat", "name", chat.Name)
		if err := s.Select([]string{id}, false); err != nil {
			return "", job.Skipped, err
		}

		s.mu.Lock()
		s.chats = slices.DeleteFunc(s.chats, func(ch instagram.Chat) bool { return ch.ID == id })
		s.mu.Unlock()

		return chat.Name, job.Removed, nil
	}
}

// eligible picks message requests and one-to-one chats, requests first, then oldest.
func eligible(chats []instagram.Chat) []instagram.Chat {
	var list []instagram.Chat
	for _, ch := range chats {
		if !ch.Group {
			list = append(list, ch)
		}
	}
	slices.SortStableFunc(list, func(a, b instagram.Chat) int {
		if a.Request != b.Request {
			if a.Request {
				return -1
			}

			return 1
		}

		return a.LastActivity.Compare(b.LastActivity)
	})

	return list
}
