// Package follows compares who we follow with who follows us. It unfollows ticked
// accounts, removes ticked followers and cuts both sides of ticked mutual follows.
package follows

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/selection"
)

// Client is what this package needs from Instagram.
type Client interface {
	Followers(ctx context.Context) (map[int64]instagram.User, error)
	Following(ctx context.Context) (map[int64]instagram.User, error)
	Friendship(ctx context.Context, id int64) (following, followedBy bool, err error)
	Unfollow(ctx context.Context, id int64) error
	Remove(ctx context.Context, col instagram.Collection, id string) error
}

// Report is how the two sides compare, sorted by username.
type Report struct {
	NotFollowingBack []instagram.User `json:"notFollowingBack"` // we follow them, they don't follow us
	NotFollowedBack  []instagram.User `json:"notFollowedBack"`  // they follow us, we don't follow them
	Mutual           []instagram.User `json:"mutual"`           // both follow each other
	ReadAt           time.Time        `json:"readAt"`
}

// Service builds reports and caches the last one.
type Service struct {
	client Client
	store  *selection.Store

	mu     sync.Mutex
	report *Report
}

// NewService returns a Service.
func NewService(client Client, store *selection.Store) *Service {
	return &Service{client: client, store: store}
}

// Report returns the cached report, reading the account again on refresh or the first time.
func (s *Service) Report(ctx context.Context, refresh bool) (Report, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.report == nil || refresh {
		report, err := s.read(ctx)
		if err != nil {
			return Report{}, err
		}
		s.report = &report
	}

	return *s.report, nil
}

func (s *Service) read(ctx context.Context) (Report, error) {
	g, ctx := errgroup.WithContext(ctx)

	var followers, following map[int64]instagram.User
	g.Go(func() (err error) {
		if followers, err = s.client.Followers(ctx); err != nil {
			return fmt.Errorf("getting followers: %w", err)
		}

		return nil
	})
	g.Go(func() (err error) {
		if following, err = s.client.Following(ctx); err != nil {
			return fmt.Errorf("getting following: %w", err)
		}

		return nil
	})
	if err := g.Wait(); err != nil {
		return Report{}, err
	}

	return Report{
		NotFollowingBack: pick(following, followers, false),
		NotFollowedBack:  pick(followers, following, false),
		Mutual:           pick(following, followers, true),
		ReadAt:           time.Now(),
	}, nil
}

// pick returns the users of src that are, or are not, in other.
func pick(src, other map[int64]instagram.User, in bool) []instagram.User {
	var users []instagram.User
	for id, u := range src {
		if _, ok := other[id]; ok == in {
			users = append(users, u)
		}
	}
	slices.SortFunc(users, byUsername)

	return users
}

func byUsername(a, b instagram.User) int { return cmp.Compare(a.Username, b.Username) }

// update moves an account to where it now belongs in the cached report.
func (s *Service) update(user instagram.User, following, followedBy bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.report == nil {
		return
	}
	r := s.report
	r.NotFollowingBack = without(r.NotFollowingBack, user.ID)
	r.NotFollowedBack = without(r.NotFollowedBack, user.ID)
	r.Mutual = without(r.Mutual, user.ID)
	switch {
	case following && followedBy:
		r.Mutual = with(r.Mutual, user)
	case following:
		r.NotFollowingBack = with(r.NotFollowingBack, user)
	case followedBy:
		r.NotFollowedBack = with(r.NotFollowedBack, user)
	}
}

// with and without return a new slice: reports already handed out share the old one.
func with(users []instagram.User, user instagram.User) []instagram.User {
	users = append(slices.Clone(users), user)
	slices.SortFunc(users, byUsername)

	return users
}

func without(users []instagram.User, id int64) []instagram.User {
	var rest []instagram.User
	for _, u := range users {
		if u.ID != id {
			rest = append(rest, u)
		}
	}

	return rest
}
