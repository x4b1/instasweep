package main

import (
	"time"

	"github.com/x4b1/instasweep/internal/chats"
	"github.com/x4b1/instasweep/internal/collections"
	"github.com/x4b1/instasweep/internal/follows"
	"github.com/x4b1/instasweep/internal/instagram"
	"github.com/x4b1/instasweep/internal/job"
	"github.com/x4b1/instasweep/internal/posts"
	"github.com/x4b1/instasweep/internal/selection"
	"github.com/x4b1/instasweep/internal/server"
)

const (
	chatGap = time.Second
	// carefulGap is for unfollows, posts and collections, which Instagram limits much harder.
	carefulGap = 20 * time.Second
)

// wire builds the services and tells the job runner how each kind is removed.
func wire(client *instagram.Client, store *selection.Store) (server.Services, *job.Runner) {
	chatService := chats.NewService(client, store)
	postService := posts.NewService(client, store)
	followService := follows.NewService(client, store)
	collectionService := collections.NewService(client, store)

	actions := map[job.Kind]job.Action{
		job.Chats:    {Gap: chatGap, Prepare: chatService.Step},
		job.Unfollow: {Gap: carefulGap, Prepare: followService.Step},
		// Two removals per account, so twice the gap.
		job.Disconnect:     {Gap: 2 * carefulGap, Prepare: followService.MutualStep},
		job.MutualUnfollow: {Gap: carefulGap, Prepare: followService.MutualUnfollowStep},
		job.Followers:      {Gap: carefulGap, Prepare: followService.FollowersStep},
		job.Archive:        {Gap: carefulGap, Prepare: postService.ArchiveStep},
		job.Delete:         {Gap: carefulGap, Prepare: postService.DeleteStep},
	}
	for _, col := range collections.All() {
		actions[job.Kind(col)] = job.Action{Gap: carefulGap, Prepare: func() job.Step { return collectionService.Step(col) }}
	}
	jobs := job.NewRunner(actions, store.Check)

	return server.Services{
		Chats:       chatService,
		Posts:       postService,
		Follows:     followService,
		Collections: collectionService,
		Jobs:        jobs,
		Privacy:     client,
	}, jobs
}
