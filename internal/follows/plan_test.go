package follows

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"testing"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/selection"
)

func TestPlan(t *testing.T) {
	ctx := context.Background()
	// 1 is mutual, 2 follows us only, 3 we follow only.
	client := &fake{
		followers: map[int64]instagram.User{1: {ID: 1}, 2: {ID: 2}},
		following: map[int64]instagram.User{1: {ID: 1}, 3: {ID: 3}},
	}
	s := NewService(client, selection.NewStore(filepath.Join(t.TempDir(), "state.json")))
	lists := func() map[string][]string {
		got := map[string][]string{}
		for _, l := range planLists {
			ids, err := s.ticked(l)
			if err != nil {
				t.Fatal(err)
			}
			if len(ids) > 0 {
				slices.Sort(ids)
				got[l] = ids
			}
		}

		return got
	}
	check := func(action Action, ids []string, want map[string][]string) {
		t.Helper()
		if err := s.Plan(ctx, ids, action); err != nil {
			t.Fatal(err)
		}
		got := lists()
		if len(got) != len(want) {
			t.Fatalf("%q: got %v, want %v", action, got, want)
		}
		for l, ids := range want {
			if !slices.Equal(got[l], ids) {
				t.Fatalf("%q: got %v, want %v", action, got, want)
			}
		}
	}
	all := []string{"1", "2", "3", "9"}
	check(Unfollow, all, map[string][]string{"mutualUnfollow": {"1"}, "users": {"3"}})
	// Where it does not apply, what was planned stays.
	check(RemoveFollower, all, map[string][]string{"followers": {"1", "2"}, "users": {"3"}})
	check(Both, all, map[string][]string{"mutual": {"1"}, "followers": {"2"}, "users": {"3"}})
	check(Keep, []string{"1", "3"}, map[string][]string{"keep": {"1", "3"}, "followers": {"2"}})
	check("", all, map[string][]string{})
	if err := s.Plan(ctx, all, "nope"); !errors.Is(err, ErrAction) {
		t.Fatalf("unknown action: %v", err)
	}
}
