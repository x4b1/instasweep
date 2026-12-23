package follows

import (
	"context"
	"errors"
	"slices"
	"strconv"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/selection"
)

// Action is what is planned for one account. Empty means not decided.
type Action string

// Possible actions.
const (
	Unfollow       Action = "unfollow"
	RemoveFollower Action = "followers"
	Both           Action = "both"
	Keep           Action = "keep"
)

// ErrAction is an action that does not exist.
var ErrAction = errors.New("unknown action")

// An account is in at most one of these.
var planLists = []string{selection.Users, selection.Mutual, selection.MutualUnfollow, selection.Followers, selection.Keep}

// Plan sets what to do with some accounts. Those the action does not apply to,
// such as removing someone who does not follow us, are left as they were.
func (s *Service) Plan(ctx context.Context, ids []string, action Action) error {
	if !slices.Contains([]Action{"", Unfollow, RemoveFollower, Both, Keep}, action) {
		return ErrAction
	}
	report, err := s.Report(ctx, false)
	if err != nil {
		return err
	}
	following, followedBy := map[string]bool{}, map[string]bool{}
	mark := func(in map[string]bool, users ...[]instagram.User) {
		for _, list := range users {
			for _, u := range list {
				in[strconv.FormatInt(u.ID, 10)] = true
			}
		}
	}
	mark(following, report.NotFollowingBack, report.Mutual)
	mark(followedBy, report.NotFollowedBack, report.Mutual)

	targets := map[string]string{} // list each account goes to; empty for none
	for _, id := range ids {
		mutual := following[id] && followedBy[id]
		switch {
		case action == "":
			targets[id] = ""
		case action == Keep:
			targets[id] = selection.Keep
		case action == Unfollow && mutual:
			targets[id] = selection.MutualUnfollow
		case action == Unfollow && following[id]:
			targets[id] = selection.Users
		case action == RemoveFollower && followedBy[id]:
			targets[id] = selection.Followers
		case action == Both && mutual:
			targets[id] = selection.Mutual
		}
	}

	return s.store.Assign(planLists, targets)
}

// Kept returns the IDs of the accounts marked to be left alone.
func (s *Service) Kept() ([]string, error) {
	return s.ticked(selection.Keep)
}
