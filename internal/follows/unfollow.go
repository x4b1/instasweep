package follows

import (
	"context"
	"fmt"
	"log/slog"
	"maps"
	"slices"
	"strconv"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

// Selected returns the IDs of the accounts marked to be unfollowed.
func (s *Service) Selected() ([]string, error) {
	return s.ticked(selection.Users)
}

// SelectedMutual returns the IDs of the mutual follows marked to be cut.
func (s *Service) SelectedMutual() ([]string, error) {
	return s.ticked(selection.Mutual)
}

// SelectedMutualUnfollow returns the IDs of the mutual follows marked to be unfollowed.
func (s *Service) SelectedMutualUnfollow() ([]string, error) {
	return s.ticked(selection.MutualUnfollow)
}

// SelectedFollowers returns the IDs of the followers marked to be removed.
func (s *Service) SelectedFollowers() ([]string, error) {
	return s.ticked(selection.Followers)
}

func (s *Service) ticked(list string) ([]string, error) {
	ticked, err := s.store.Ticked(list)
	if err != nil {
		return nil, err
	}

	return slices.Collect(maps.Keys(ticked)), nil
}

// Step unfollows the ticked accounts that still do not follow us.
func (s *Service) Step() job.Step {
	return s.step(selection.Users, func(r Report) []instagram.User { return r.NotFollowingBack },
		func(ctx context.Context, id int64, following, followedBy bool) (bool, error) {
			if !following || followedBy {
				return false, nil
			}

			// A stop must not abort an unfollow in flight: we would not know if it happened.
			return true, s.client.Unfollow(context.WithoutCancel(ctx), id)
		}, false)
}

// MutualUnfollowStep unfollows the ticked mutual follows, which keep following us.
func (s *Service) MutualUnfollowStep() job.Step {
	return s.step(selection.MutualUnfollow, func(r Report) []instagram.User { return r.Mutual },
		func(ctx context.Context, id int64, following, _ bool) (bool, error) {
			if !following {
				return false, nil
			}

			return true, s.client.Unfollow(context.WithoutCancel(ctx), id)
		}, false)
}

// FollowersStep removes the ticked followers. Whom we follow stays as it is.
func (s *Service) FollowersStep() job.Step {
	followers := func(r Report) []instagram.User { return append(slices.Clone(r.NotFollowedBack), r.Mutual...) }

	return s.step(selection.Followers, followers,
		func(ctx context.Context, id int64, _, followedBy bool) (bool, error) {
			if !followedBy {
				return false, nil
			}

			return true, s.client.Remove(context.WithoutCancel(ctx), instagram.Followers, strconv.FormatInt(id, 10))
		}, true)
}

// MutualStep unfollows the ticked mutual follows and removes them as followers.
func (s *Service) MutualStep() job.Step {
	return s.step(selection.Mutual, func(r Report) []instagram.User { return r.Mutual },
		func(ctx context.Context, id int64, following, followedBy bool) (bool, error) {
			// Both or neither as far as a stop goes. One side already gone is left
			// as is, so running again finishes an account that failed half way.
			ctx = context.WithoutCancel(ctx)
			if followedBy {
				if err := s.client.Remove(ctx, instagram.Followers, strconv.FormatInt(id, 10)); err != nil {
					return false, fmt.Errorf("removing follower: %w", err)
				}
			}
			if following {
				if err := s.client.Unfollow(ctx, id); err != nil {
					return false, fmt.Errorf("unfollowing: %w", err)
				}
			}

			return following || followedBy, nil
		}, false)
}

// step runs cut on the accounts of a list that are still ticked. cut reports
// whether it removed anything: the follower when dropsFollower, else whom we
// follow, and both when neither side is left.
func (s *Service) step(
	list string,
	from func(Report) []instagram.User,
	cut func(ctx context.Context, id int64, following, followedBy bool) (bool, error),
	dropsFollower bool,
) job.Step {
	var users map[string]instagram.User
	untick := func(id string) error { return s.store.Set(list, []string{id}, false) }

	return func(ctx context.Context, id string) (string, job.Outcome, error) {
		if users == nil {
			report, err := s.Report(ctx, false)
			if err != nil {
				return "", job.Skipped, err
			}
			users = map[string]instagram.User{}
			for _, u := range from(report) {
				users[strconv.FormatInt(u.ID, 10)] = u
			}
		}

		ticked, err := s.store.Ticked(list)
		if err != nil {
			return "", job.Skipped, err
		}
		user, ok := users[id]
		if !ok {
			return "", job.Skipped, untick(id)
		}
		if !ticked[id] {
			return "", job.Skipped, nil
		}

		// Asked per account: the listing can be old or incomplete.
		following, followedBy, err := s.client.Friendship(ctx, user.ID)
		if err != nil {
			return "", job.Skipped, fmt.Errorf("at %q: %w", user.Username, err)
		}
		if ctx.Err() != nil {
			return "", job.Skipped, ctx.Err()
		}
		removed, err := cut(ctx, user.ID, following, followedBy)
		if err != nil {
			return "", job.Skipped, fmt.Errorf("at %q: %w", user.Username, err)
		}
		if !removed {
			return "", job.Spared, untick(id)
		}
		slog.Info("removed follow", "list", list, "username", user.Username)
		switch {
		case dropsFollower:
			s.update(user, following, false)
		case list == selection.Mutual:
			s.update(user, false, false)
		default:
			s.update(user, false, followedBy)
		}
		if err := untick(id); err != nil {
			return "", job.Skipped, err
		}

		return user.Username, job.Removed, nil
	}
}
