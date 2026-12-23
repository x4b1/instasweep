package collections

import (
	"context"
	"path/filepath"
	"slices"
	"testing"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

type fake struct {
	items   []instagram.Item
	older   []instagram.Item // a second batch
	removed []string
}

func (f *fake) List(_ context.Context, _ instagram.Collection, cursor string) ([]instagram.Item, string, error) {
	switch {
	case cursor != "":
		return slices.Clone(f.older), "", nil
	case f.older != nil:
		return slices.Clone(f.items), "older", nil
	}

	return slices.Clone(f.items), "", nil
}

func (f *fake) Remove(_ context.Context, col instagram.Collection, id string) error {
	f.removed = append(f.removed, string(col)+" "+id)

	return nil
}

func setup(t *testing.T, client *fake) (*Service, *job.Runner) {
	t.Helper()
	store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
	s := NewService(client, store)
	actions := map[job.Kind]job.Action{}
	for _, col := range All() {
		actions[job.Kind(col)] = job.Action{Prepare: func() job.Step { return s.Step(col) }}
	}

	return s, job.NewRunner(actions, store.Check)
}

func TestRemove(t *testing.T) {
	client := &fake{items: []instagram.Item{{ID: "a"}, {ID: "b"}}}
	s, r := setup(t, client)
	if err := s.Select("likes", []string{"a", "gone"}, true); err != nil {
		t.Fatal(err)
	}
	if err := s.Select("saved", []string{"b"}, true); err != nil {
		t.Fatal(err)
	}

	if err := r.Start([]job.Task{{Kind: "likes", IDs: []string{"a", "b", "gone"}}, {Kind: "saved", IDs: []string{"b"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	// "b" is not ticked under likes, "gone" is not listed.
	if j := r.Status(); j.State != job.Finished || j.Done != 2 || j.Left != 2 {
		t.Fatalf("job: %+v", j)
	}
	if !slices.Equal(client.removed, []string{"likes a", "saved b"}) {
		t.Fatalf("removed: %v", client.removed)
	}
	sel, err := s.Selection()
	if err != nil || len(sel["likes"].IDs)+len(sel["saved"].IDs) != 0 || *sel["likes"].Read != 1 || sel["tagged"].Read != nil {
		t.Fatalf("selection after run: %v %v", sel, err)
	}
}

func TestBatches(t *testing.T) {
	ctx := context.Background()
	client := &fake{items: []instagram.Item{{ID: "a"}}, older: []instagram.Item{{ID: "a"}, {ID: "z"}}}
	s, r := setup(t, client)
	for _, read := range []Read{Cached, Fresh} {
		if l, err := s.List(ctx, "likes", read); err != nil || len(l.Items) != 1 || !l.More {
			t.Fatalf("read %d: %+v %v", read, l, err)
		}
	}
	// Ticked further down than what is read, as after a restart.
	if err := s.Select("likes", []string{"z"}, true); err != nil {
		t.Fatal(err)
	}
	if err := r.Start([]job.Task{{Kind: "likes", IDs: []string{"z"}}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if j := r.Status(); j.Done != 1 || !slices.Equal(client.removed, []string{"likes z"}) {
		t.Fatalf("job: %+v %v", j, client.removed)
	}
	if l, err := s.List(ctx, "likes", More); err != nil || len(l.Items) != 1 || l.More {
		t.Fatalf("after: %+v %v", l, err)
	}
}
