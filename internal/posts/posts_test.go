package posts

import (
	"context"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

type fake struct {
	posts   []instagram.Post
	removed []string
}

func (f *fake) Posts(context.Context) ([]instagram.Post, error) { return slices.Clone(f.posts), nil }

func (f *fake) ArchivePost(_ context.Context, id string) error {
	f.removed = append(f.removed, "archive "+id)

	return nil
}

func (f *fake) DeletePost(_ context.Context, id string) error {
	f.removed = append(f.removed, "delete "+id)

	return nil
}

func TestPosts(t *testing.T) {
	ctx := context.Background()
	client := &fake{posts: []instagram.Post{
		{ID: "new", TakenAt: time.Unix(200, 0)},
		{ID: "old", TakenAt: time.Unix(100, 0)},
	}}
	store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
	s := NewService(client, store)
	r := job.NewRunner(map[job.Kind]job.Action{job.Archive: {Prepare: s.ArchiveStep}, job.Delete: {Prepare: s.DeleteStep}}, store.Check)

	if list, _, err := s.List(ctx, false); err != nil || list[0].ID != "old" || list[0].Selected {
		t.Fatalf("posts: %+v %v", list, err)
	}
	// "new" is left unselected, "gone" is no longer on the profile.
	if err := s.Select([]string{"old", "gone"}, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Start([]job.Task{{Kind: job.Archive, IDs: []string{"old", "new", "gone"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if j := r.Status(); j.State != job.Finished || j.Done != 1 || j.Left != 2 {
		t.Fatalf("job: %+v", j)
	}
	if list, _, err := s.List(ctx, false); err != nil || len(list) != 1 || list[0].ID != "new" {
		t.Fatalf("cache after run: %+v %v", list, err)
	}
	if ticked, err := store.Ticked(selection.Posts); err != nil || len(ticked) != 0 {
		t.Fatalf("selection after run: %v %v", ticked, err)
	}

	if err := s.Select([]string{"new"}, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Start([]job.Task{{Kind: job.Delete, IDs: []string{"new"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if !slices.Equal(client.removed, []string{"archive old", "delete new"}) {
		t.Fatalf("removed: %v", client.removed)
	}
}
