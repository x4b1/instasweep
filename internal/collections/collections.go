// Package collections reads the account's collections (likes, saved posts, stories...)
// batch by batch and removes the ticked entries.
package collections

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

var all = []instagram.Collection{
	instagram.Likes, instagram.Saved, instagram.Tagged,
	instagram.Highlights, instagram.Stories, instagram.Groups,
}

// All returns every collection.
func All() []instagram.Collection { return slices.Clone(all) }

// Known reports whether there is such a collection.
func Known(col instagram.Collection) bool { return slices.Contains(all, col) }

// Client is what this package needs from Instagram.
type Client interface {
	List(ctx context.Context, col instagram.Collection, cursor string) ([]instagram.Item, string, error)
	Remove(ctx context.Context, col instagram.Collection, id string) error
}

// Candidate is an entry that can be removed. Only selected ones are.
type Candidate struct {
	instagram.Item
	Selected bool `json:"selected"`
}

// Listing is a collection as last read.
type Listing struct {
	Items  []Candidate `json:"items"`
	More   bool        `json:"more"` // there is more to read
	ReadAt time.Time   `json:"readAt"`
}

// Ticked is what is marked in a collection and how much of it has been read.
type Ticked struct {
	IDs  []string `json:"ids"`
	Read *int     `json:"read"` // nil until the collection is read
	More bool     `json:"more"` // read only in part
}

// Read says how much of a collection to ask Instagram for.
type Read int

// Possible reads.
const (
	Cached Read = iota // only if never read
	Fresh              // the first batch again
	More               // the batch after what we have
)

type cached struct {
	fetch sync.Mutex // one listing of this collection at a time
	items []instagram.Item
	next  string // where to go on reading; empty when all is read
	at    time.Time
}

// Service caches what was read of each collection and removes entries.
type Service struct {
	client Client
	store  *selection.Store

	mu    sync.Mutex // guards cache and what it holds
	cache map[instagram.Collection]*cached
}

// NewService returns a Service.
func NewService(client Client, store *selection.Store) *Service {
	return &Service{client: client, store: store, cache: map[instagram.Collection]*cached{}}
}

func (s *Service) entry(col instagram.Collection) *cached {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.cache[col] == nil {
		s.cache[col] = &cached{}
	}

	return s.cache[col]
}

// List returns what has been read of a collection, reading a batch if asked to.
func (s *Service) List(ctx context.Context, col instagram.Collection, read Read) (Listing, error) {
	cache := s.entry(col)
	cache.fetch.Lock()
	defer cache.fetch.Unlock()

	s.mu.Lock()
	first := read == Fresh || cache.at.IsZero()
	cursor := cache.next
	s.mu.Unlock()

	if first {
		cursor = ""
	}
	if first || (read == More && cursor != "") {
		items, next, err := s.client.List(ctx, col, cursor)
		if err != nil {
			return Listing{}, err
		}
		s.mu.Lock()
		if first {
			cache.items = nil
		}
		seen := map[string]bool{}
		for _, it := range cache.items {
			seen[it.ID] = true
		}
		for _, it := range items {
			if !seen[it.ID] {
				cache.items = append(cache.items, it)
			}
		}
		cache.next, cache.at = next, time.Now()
		s.mu.Unlock()
	}

	ticked, err := s.store.Ticked(string(col))
	if err != nil {
		return Listing{}, err
	}

	s.mu.Lock()
	defer s.mu.Unlock()

	list := Listing{Items: make([]Candidate, len(cache.items)), More: cache.next != "", ReadAt: cache.at}
	for i, it := range cache.items {
		list.Items[i] = Candidate{Item: it, Selected: ticked[it.ID]}
	}

	return list, nil
}

// Select marks entries of a collection to be removed, or unmarks them.
func (s *Service) Select(col instagram.Collection, ids []string, selected bool) error {
	return s.store.Set(string(col), ids, selected)
}

// Selection returns what is marked in every collection, without reading Instagram.
func (s *Service) Selection() (map[instagram.Collection]Ticked, error) {
	out := map[instagram.Collection]Ticked{}
	for _, col := range all {
		ids, err := s.store.Ticked(string(col))
		if err != nil {
			return nil, err
		}
		t := Ticked{IDs: slices.AppendSeq([]string{}, maps.Keys(ids))}

		s.mu.Lock()
		if cache := s.cache[col]; cache != nil && !cache.at.IsZero() {
			n := len(cache.items)
			t.Read = &n
			t.More = cache.next != ""
		}
		s.mu.Unlock()
		out[col] = t
	}

	return out, nil
}

// Step removes the ticked entries of a collection.
func (s *Service) Step(col instagram.Collection) job.Step {
	var listed map[string]instagram.Item
	more := false

	return func(ctx context.Context, id string) (string, job.Outcome, error) {
		// Read on until the item turns up: it can be further down than what we have.
		// shortcut: an item that is gone makes us read to the end; remember misses if that gets slow.
		read := Cached
		for {
			if _, ok := listed[id]; ok || (listed != nil && !more) {
				break
			}
			if ctx.Err() != nil {
				return "", job.Skipped, ctx.Err()
			}
			list, err := s.List(ctx, col, read)
			if err != nil {
				return "", job.Skipped, err
			}
			listed = map[string]instagram.Item{}
			for _, it := range list.Items {
				listed[it.ID] = it.Item
			}
			more, read = list.More, More
		}
		if ctx.Err() != nil {
			return "", job.Skipped, ctx.Err()
		}

		ticked, err := s.store.Ticked(string(col))
		if err != nil {
			return "", job.Skipped, err
		}
		item, ok := listed[id]
		if !ok {
			return "", job.Skipped, s.Select(col, []string{id}, false)
		}
		if !ticked[id] {
			return "", job.Skipped, nil
		}

		name := item.Title
		if name == "" {
			name = item.Subtitle
		}
		if name == "" {
			name = id
		}
		if err := s.client.Remove(context.WithoutCancel(ctx), col, id); err != nil {
			return "", job.Skipped, fmt.Errorf("at %q: %w", name, err)
		}
		slog.Info("removed", "kind", col, "name", name, "id", id, "url", item.URL)
		if err := s.Select(col, []string{id}, false); err != nil {
			return "", job.Skipped, err
		}

		s.mu.Lock()
		if cache := s.cache[col]; cache != nil {
			cache.items = slices.DeleteFunc(cache.items, func(it instagram.Item) bool { return it.ID == id })
		}
		s.mu.Unlock()

		return name, job.Removed, nil
	}
}
