package main

import (
	"path/filepath"
	"testing"

	"github.com/x4b1/instasweep/internal/collections"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/selection"
)

func TestEveryKindCanRun(t *testing.T) {
	_, jobs := wire(nil, selection.NewStore(filepath.Join(t.TempDir(), "state.json")))
	tasks := []job.Task{{Kind: job.Chats}, {Kind: job.Unfollow}, {Kind: job.Disconnect}, {Kind: job.MutualUnfollow}, {Kind: job.Followers}, {Kind: job.Archive}, {Kind: job.Delete}}
	for _, col := range collections.All() {
		tasks = append(tasks, job.Task{Kind: job.Kind(col)})
	}
	// No items: nothing reaches Instagram.
	if err := jobs.Start(tasks); err != nil {
		t.Fatal(err)
	}
	jobs.Close()
}
