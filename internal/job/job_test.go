package job

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"
)

func TestRunner(t *testing.T) {
	var removed []string
	var failure error
	action := func(prefix string) Action {
		return Action{Prepare: func() Step {
			return func(_ context.Context, id string) (string, Outcome, error) {
				if id == "keep" {
					return "", Spared, nil
				}
				if failure != nil {
					return "", Skipped, failure
				}
				removed = append(removed, prefix+id)

				return id, Removed, nil
			}
		}}
	}
	var checked error
	r := NewRunner(map[Kind]Action{"a": action("a"), "b": action("b")}, func() error { return checked })
	queue := []Task{{Kind: "a", IDs: []string{"1", "keep"}}, {Kind: "b", IDs: []string{"2"}}}

	for _, tasks := range [][]Task{nil, {{Kind: "nope"}}} {
		if err := r.Start(tasks); !errors.Is(err, ErrInvalid) {
			t.Errorf("%v: %v", tasks, err)
		}
	}
	checked = errors.New("unreadable")
	if err := r.Start(queue); !errors.Is(err, checked) || r.Status().State != Idle {
		t.Fatalf("check: %v", err)
	}
	checked = nil

	if err := r.Start(queue); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if s := r.Status().Steps; !slices.Equal(s, []Tally{{Done: 1, Left: 1}, {Done: 1}}) {
		t.Fatalf("steps: %+v", s)
	}
	if s := r.Status(); s.State != Finished || s.Done != 2 || s.Left != 1 || s.Total != 3 || s.Step != 2 || s.Kind != "b" || s.Last != "2" {
		t.Fatalf("status: %+v", s)
	}
	if !slices.Equal(removed, []string{"a1", "b2"}) {
		t.Fatalf("removed: %v", removed)
	}

	// An error in one task leaves the next untouched.
	failure, removed = errors.New("feedback_required"), nil
	if err := r.Start(queue); err != nil {
		t.Fatal(err)
	}
	r.Wait()
	if s := r.Status(); s.State != Failed || s.Step != 1 || s.Done != 0 || s.Error != "feedback_required" || len(removed) != 0 {
		t.Fatalf("status: %+v %v", s, removed)
	}
}

func TestStop(t *testing.T) {
	steps := 0
	r := NewRunner(map[Kind]Action{Chats: {Gap: time.Hour, Prepare: func() Step {
		return func(context.Context, string) (string, Outcome, error) {
			steps++

			return "", Removed, nil
		}
	}}}, func() error { return nil })
	queue := []Task{{Kind: Chats, IDs: []string{"1", "2"}}}

	if err := r.Start(queue); err != nil {
		t.Fatal(err)
	}
	for r.Status().Done == 0 {
		time.Sleep(time.Millisecond)
	}
	if err := r.Start(queue); !errors.Is(err, ErrRunning) {
		t.Fatalf("second run: %v", err)
	}
	if s := r.Status(); s.SecondsLeft != 7200 || s.SecondsPerChat != 7200 {
		t.Errorf("estimate: %+v", s)
	}
	r.Close()
	if s := r.Status(); s.State != Stopped || steps != 1 {
		t.Fatalf("stop: %+v %d", s, steps)
	}
}
