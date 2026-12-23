package follows

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"testing"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

type fake struct {
	followers, following map[int64]instagram.User
	err                  error
	unfollowed           []int64
	removed              []string
}

func (f *fake) Remove(_ context.Context, col instagram.Collection, id string) error {
	f.removed = append(f.removed, string(col)+" "+id)

	return nil
}

// Account 2 turns out to follow us; we already stopped following account 3.
func (f *fake) Friendship(_ context.Context, id int64) (bool, bool, error) {
	return id != 3, id == 2, nil
}

func (f *fake) Unfollow(_ context.Context, id int64) error {
	f.unfollowed = append(f.unfollowed, id)

	return nil
}

func (f *fake) Followers(context.Context) (map[int64]instagram.User, error) {
	return f.followers, f.err
}

func (f *fake) Following(context.Context) (map[int64]instagram.User, error) {
	return f.following, nil
}

func TestReport(t *testing.T) {
	both := instagram.User{Username: "both"}
	src := &fake{
		followers: map[int64]instagram.User{1: both, 2: {Username: "fan"}},
		following: map[int64]instagram.User{1: both, 3: {Username: "z"}, 4: {Username: "a"}},
	}
	s := NewService(src, nil)

	r, err := s.Report(context.Background(), false)
	if err != nil {
		t.Fatal(err)
	}
	if n := r.NotFollowingBack; len(n) != 2 || n[0].Username != "a" || n[1].Username != "z" {
		t.Errorf("not following back: %+v", n)
	}
	if n := r.NotFollowedBack; len(n) != 1 || n[0].Username != "fan" {
		t.Errorf("not followed back: %+v", n)
	}

	if m := r.Mutual; len(m) != 1 || m[0].Username != "both" {
		t.Errorf("mutual: %+v", m)
	}

	src.err = instagram.ErrAuth
	if _, err := s.Report(context.Background(), false); err != nil {
		t.Errorf("cached report: %v", err)
	}
	if _, err := s.Report(context.Background(), true); !errors.Is(err, instagram.ErrAuth) {
		t.Errorf("refresh must keep the cause: %v", err)
	}
}

func TestUnfollow(t *testing.T) {
	client := &fake{following: map[int64]instagram.User{}}
	for _, id := range []int64{1, 2, 3, 4} {
		client.following[id] = instagram.User{ID: id, Username: fmt.Sprint("u", id)}
	}
	store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
	s := NewService(client, store)
	r := job.NewRunner(map[job.Kind]job.Action{job.Unfollow: {Prepare: s.Step}}, store.Check)
	// 4 is left unselected, 9 is not in the report.
	if err := store.Set(selection.Users, []string{"1", "2", "3", "9"}, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Start([]job.Task{{Kind: job.Unfollow, IDs: []string{"1", "2", "3", "4", "9"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if j := r.Status(); j.State != job.Finished || j.Done != 1 || j.Total != 5 || j.Left != 4 || j.Last != "u1" {
		t.Fatalf("job: %+v", j)
	}
	if !slices.Equal(client.unfollowed, []int64{1}) {
		t.Fatalf("unfollowed: %v", client.unfollowed)
	}
	if report, err := s.Report(context.Background(), false); err != nil || len(report.NotFollowingBack) != 3 {
		t.Fatalf("report after run: %+v %v", report, err)
	}
	if ids, err := s.Selected(); err != nil || len(ids) != 0 {
		t.Fatalf("selection after run: %v %v", ids, err)
	}
}

func TestDisconnect(t *testing.T) {
	// The fake answers: 1 we follow only, 2 both, 3 neither any more.
	users := map[int64]instagram.User{}
	for _, id := range []int64{1, 2, 3, 4} {
		users[id] = instagram.User{ID: id, Username: fmt.Sprint("u", id)}
	}
	client := &fake{followers: users, following: users}
	store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
	s := NewService(client, store)
	r := job.NewRunner(map[job.Kind]job.Action{job.Disconnect: {Prepare: s.MutualStep}}, func() error { return nil })
	// 4 is left unticked. A tick for unfollowing must not count here.
	if err := store.Set(selection.Mutual, []string{"1", "2", "3"}, true); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(selection.Users, []string{"4"}, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Start([]job.Task{{Kind: job.Disconnect, IDs: []string{"1", "2", "3", "4"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if j := r.Status(); j.State != job.Finished || j.Done != 2 || j.Left != 2 {
		t.Fatalf("job: %+v", j)
	}
	if !slices.Equal(client.unfollowed, []int64{1, 2}) || !slices.Equal(client.removed, []string{"followers 2"}) {
		t.Fatalf("unfollowed %v, removed %v", client.unfollowed, client.removed)
	}
	if report, err := s.Report(context.Background(), false); err != nil || len(report.Mutual) != 2 {
		t.Fatalf("report after run: %+v %v", report, err)
	}
}

// Removing a follower keeps whom we follow, and unfollowing a mutual keeps the follower.
func TestOneSideOfMutual(t *testing.T) {
	users := map[int64]instagram.User{2: {ID: 2, Username: "u2"}, 5: {ID: 5, Username: "u5"}}
	for kind, want := range map[job.Kind][2]int{job.Followers: {1, 0}, job.MutualUnfollow: {0, 1}} {
		client := &fake{followers: users, following: users}
		store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
		s := NewService(client, store)
		r := job.NewRunner(map[job.Kind]job.Action{
			job.Followers:      {Prepare: s.FollowersStep},
			job.MutualUnfollow: {Prepare: s.MutualUnfollowStep},
		}, func() error { return nil })
		if err := errors.Join(store.Set(selection.Followers, []string{"2"}, true), store.Set(selection.MutualUnfollow, []string{"2"}, true)); err != nil {
			t.Fatal(err)
		}
		if err := r.Start([]job.Task{{Kind: kind, IDs: []string{"2"}}}); err != nil {
			t.Fatal(err)
		}
		r.Wait()
		report, err := s.Report(context.Background(), false)
		// The fake answers that account 2 both is followed by us and follows us.
		if err != nil || len(report.Mutual) != 1 || len(report.NotFollowingBack) != want[0] || len(report.NotFollowedBack) != want[1] {
			t.Fatalf("%s: %+v %v", kind, report, err)
		}
		if len(client.removed) != want[0] || len(client.unfollowed) != want[1] {
			t.Fatalf("%s: removed %v, unfollowed %v", kind, client.removed, client.unfollowed)
		}
	}
}
