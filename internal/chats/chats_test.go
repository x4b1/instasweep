package chats

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

type fake struct {
	chats   []instagram.Chat
	deleted []string
	err     error
}

func (f *fake) Chats(context.Context) ([]instagram.Chat, error) { return f.chats, nil }

func (f *fake) DeleteChat(_ context.Context, id string) error {
	if f.err == nil {
		f.deleted = append(f.deleted, id)
	}

	return f.err
}

func setup(t *testing.T, client *fake) (*Service, *job.Runner) {
	t.Helper()
	store := selection.NewStore(filepath.Join(t.TempDir(), "state.json"))
	s := NewService(client, store)

	return s, job.NewRunner(map[job.Kind]job.Action{job.Chats: {Prepare: s.Step}}, store.Check)
}

func run(t *testing.T, r *job.Runner, ids []string) job.Status {
	t.Helper()
	if err := r.Start([]job.Task{{Kind: job.Chats, IDs: ids}}); err != nil {
		t.Fatal(err)
	}
	r.Wait()

	return r.Status()
}

func TestDelete(t *testing.T) {
	ctx := context.Background()
	old := time.Now().AddDate(-2, 0, 0)
	client := &fake{chats: []instagram.Chat{
		{ID: "kept", LastActivity: old},
		{ID: "recent", LastActivity: time.Now()},
		{ID: "group", LastActivity: old, Group: true},
		{ID: "unknown"},
		{ID: "req", LastActivity: time.Now(), Request: true},
	}}
	ids := make([]string, 0, 30)
	for n := range 30 {
		id := fmt.Sprint(n)
		ids = append(ids, id)
		client.chats = append(client.chats, instagram.Chat{ID: id, LastActivity: old})
	}
	s, r := setup(t, client)
	shown := append([]string{"req", "kept", "recent", "group", "unknown", "gone"}, ids...)

	if err := s.Select(append([]string{"req", "recent", "group", "unknown", "gone"}, ids...), true); err != nil {
		t.Fatal(err)
	}
	list, _, err := s.List(ctx, false)
	if err != nil || len(list) != 34 || list[0].ID != "req" {
		t.Fatalf("eligible: %d %v", len(list), err)
	}
	// A message arrives after the list was shown.
	client.chats = slices.Clone(client.chats)
	client.chats[1].LastActivity = time.Now()
	if j := run(t, r, shown); j.State != job.Finished || j.Done != 32 || j.Total != 36 || j.Left != 4 {
		t.Fatalf("job: %+v", j)
	}
	if list, _, _ = s.List(ctx, false); len(list) != 2 || list[0].ID != "kept" || list[1].ID != "recent" || list[0].Selected || list[1].Selected {
		t.Fatalf("cache after run: %+v", list)
	}
	for _, id := range client.deleted {
		if id == "kept" || id == "recent" || id == "group" {
			t.Fatalf("deleted protected chat %s", id)
		}
	}
	if ticked, err := s.store.Ticked(selection.Chats); err != nil || len(ticked) != 0 {
		t.Fatalf("selection after run: %v %v", ticked, err)
	}

	if err := s.Select(ids, true); err != nil {
		t.Fatal(err)
	}
	// The fake still lists deleted chats: show them again, as the page would.
	if _, _, err := s.List(ctx, true); err != nil {
		t.Fatal(err)
	}
	client.err = errors.New("feedback_required")
	if j := run(t, r, ids); j.State != job.Failed || j.Done != 0 || !strings.Contains(j.Error, "feedback_required") {
		t.Fatalf("job: %+v", j)
	}
}

// A run confirmed on a page left open across a restart must not wipe what was ticked.
func TestUnlistedStayTicked(t *testing.T) {
	client := &fake{chats: []instagram.Chat{{ID: "1"}}}
	s, r := setup(t, client)
	if err := s.Select([]string{"1", "gone"}, true); err != nil {
		t.Fatal(err)
	}
	if j := run(t, r, []string{"1", "gone"}); j.State != job.Finished || j.Done != 0 || len(client.deleted) != 0 {
		t.Fatalf("job: %+v %v", j, client.deleted)
	}
	if ticked, err := s.store.Ticked(selection.Chats); err != nil || !ticked["1"] || ticked["gone"] {
		t.Fatalf("selection: %v %v", ticked, err)
	}
}
