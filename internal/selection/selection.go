// Package selection remembers, across restarts, what the user ticked for removal.
package selection

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"sync"
)

// The lists of ticks. Those without a field of their own are kept under Items.
const (
	Chats = "chats"
	Users = "users" // accounts to unfollow
	Posts = "posts"
	// Mutual is accounts to unfollow and remove as followers. Apart from Users, so that
	// someone ticked to unfollow who then follows back is not also removed.
	Mutual = "mutual"
	// MutualUnfollow is mutual follows to unfollow while they keep following us.
	MutualUnfollow = "mutualUnfollow"
	// Followers is followers to remove. The name is the one the ticks are saved under.
	Followers = "followers"
	// Keep is accounts to leave alone.
	Keep = "keep"
)

// file is the format on disk. Changing it loses what users have ticked.
type file struct {
	Chats map[string]bool            `json:"chats"`
	Users map[string]bool            `json:"users"`
	Posts map[string]bool            `json:"posts"`
	Items map[string]map[string]bool `json:"items"` // by collection
}

// Store keeps the ticked IDs of every list in one file.
type Store struct {
	path string
	mu   sync.Mutex
}

// NewStore returns a Store saving to path.
func NewStore(path string) *Store {
	return &Store{path: path}
}

// Ticked returns the IDs marked in a list.
func (s *Store) Ticked(list string) (map[string]bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := s.load()
	if err != nil {
		return nil, err
	}

	return f.list(list), nil
}

// Set marks IDs in a list, or unmarks them.
func (s *Store) Set(list string, ids []string, ticked bool) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := s.load()
	if err != nil {
		return err
	}
	marked := f.list(list)
	for _, id := range ids {
		if ticked {
			marked[id] = true
		} else {
			delete(marked, id)
		}
	}

	return s.save(f)
}

// Assign takes each ID out of every one of lists and puts it in the one targets
// names, if any, all at once.
func (s *Store) Assign(lists []string, targets map[string]string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	f, err := s.load()
	if err != nil {
		return err
	}
	for id, target := range targets {
		for _, name := range lists {
			delete(f.list(name), id)
		}
		if target != "" {
			f.list(target)[id] = true
		}
	}

	return s.save(f)
}

// Check fails if the file cannot be read.
func (s *Store) Check() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := s.load()

	return err
}

// load fails on an unreadable file: treating it as empty would lose the selection.
func (s *Store) load() (file, error) {
	var f file
	b, err := os.ReadFile(s.path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return f, err
	default:
		if err := json.Unmarshal(b, &f); err != nil {
			return f, fmt.Errorf("%s: %w", s.path, err)
		}
	}
	if f.Chats == nil {
		f.Chats = map[string]bool{}
	}
	if f.Users == nil {
		f.Users = map[string]bool{}
	}
	if f.Posts == nil {
		f.Posts = map[string]bool{}
	}
	if f.Items == nil {
		f.Items = map[string]map[string]bool{}
	}

	return f, nil
}

// save replaces the file atomically.
func (s *Store) save(f file) error {
	b, err := json.Marshal(f)
	if err != nil {
		return err
	}
	if err := os.WriteFile(s.path+".tmp", b, 0o600); err != nil {
		return err
	}

	return os.Rename(s.path+".tmp", s.path)
}

// list returns the map behind a name, so that changes to it are saved.
func (f file) list(name string) map[string]bool {
	switch name {
	case Chats:
		return f.Chats
	case Users:
		return f.Users
	case Posts:
		return f.Posts
	}
	if f.Items[name] == nil {
		f.Items[name] = map[string]bool{}
	}

	return f.Items[name]
}
