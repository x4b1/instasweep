// Package job runs removals one at a time, in the background and at a careful pace.
// It knows nothing about what is removed: each feature provides its Step.
package job

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math/rand/v2"
	"slices"
	"sync"
	"time"
)

// Kind is what a task removes. Collections are kinds named after themselves.
type Kind string

// The kinds that are not collections.
const (
	Chats    Kind = "chats"
	Unfollow Kind = "unfollow"
	// Disconnect unfollows a mutual follow and removes it as a follower.
	Disconnect Kind = "disconnect"
	// MutualUnfollow unfollows a mutual follow, which keeps following us.
	MutualUnfollow Kind = "mutualUnfollow"
	// Followers removes a follower, which we may keep following.
	Followers Kind = "followers"
	Archive   Kind = "archive"
	Delete    Kind = "delete"
)

// State is the phase of a run.
type State string

// Possible states of a run.
const (
	Idle     State = "idle"
	Running  State = "running"
	Stopping State = "stopping"
	Finished State = "finished"
	Stopped  State = "stopped"
	Failed   State = "failed"
)

// Outcome is what a step did with one item.
type Outcome int

// Possible outcomes.
const (
	Skipped Outcome = iota // left alone without asking Instagram
	Spared                 // left alone after asking Instagram
	Removed
)

// Step removes one item, unless it must be left alone, and names what it removed.
// Once ctx is done it must not start a removal, nor abort one in flight.
type Step func(ctx context.Context, id string) (name string, outcome Outcome, err error)

// Action is how one kind is removed.
type Action struct {
	// Each wait between removals is between the gap and three times the gap.
	Gap time.Duration
	// Prepare makes the step for one task. It is called when the run is started.
	Prepare func() Step
}

// Task is one kind of removal within a run.
type Task struct {
	Kind Kind     `json:"kind"`
	IDs  []string `json:"ids"`
}

// Tally is what a run did with one task.
type Tally struct {
	Done int `json:"done"`
	Left int `json:"left"`
}

// Status describes the current or last run.
type Status struct {
	Kind        Kind    `json:"kind"`  // of the task in progress
	Kinds       []Kind  `json:"kinds"` // of every task in the run
	Step        int     `json:"step"`  // the task in progress, from 1
	State       State   `json:"state"`
	Steps       []Tally `json:"steps"` // one per task, in the order of Kinds
	Done        int     `json:"done"`
	Total       int     `json:"total"`
	Left        int     `json:"left"` // selected items the run left alone
	Last        string  `json:"last"`
	Error       string  `json:"error"`
	SecondsLeft int     `json:"secondsLeft"`
	// Average waits, to estimate a run before starting it.
	SecondsPerChat     int `json:"secondsPerChat"`
	SecondsPerUnfollow int `json:"secondsPerUnfollow"`
	SecondsPerPost     int `json:"secondsPerPost"`
}

var (
	// ErrRunning reports that a run is already in progress.
	ErrRunning = errors.New("a run is already in progress")
	// ErrInvalid reports tasks that cannot be run.
	ErrInvalid = errors.New("invalid queue")
)

type pending struct {
	gap  time.Duration
	step Step
	ids  []string
	left int
}

// Runner runs one queue of tasks at a time: they share the account's rate limit.
type Runner struct {
	actions map[Kind]Action
	check   func() error

	mu     sync.Mutex // guards the fields below
	status Status
	queue  []pending
	cancel context.CancelFunc

	runs sync.WaitGroup
}

// NewRunner returns a Runner for the given actions. A run does not start if check fails.
func NewRunner(actions map[Kind]Action, check func() error) *Runner {
	return &Runner{actions: actions, check: check, status: Status{State: Idle}}
}

// Status returns a snapshot of the current or last run.
func (r *Runner) Status() Status {
	r.mu.Lock()
	defer r.mu.Unlock()

	s := r.status
	s.Steps = slices.Clone(s.Steps)
	s.SecondsPerChat = r.average(Chats)
	s.SecondsPerUnfollow = r.average(Unfollow)
	s.SecondsPerPost = r.average(Archive)
	if s.State == Running {
		var left time.Duration
		for _, p := range r.queue {
			left += time.Duration(p.left) * 2 * p.gap
		}
		s.SecondsLeft = int(left.Seconds())
	}

	return s
}

func (r *Runner) average(kind Kind) int {
	return int((2 * r.actions[kind].Gap).Seconds())
}

// Start runs the tasks one after another in the background.
func (r *Runner) Start(tasks []Task) error {
	if len(tasks) == 0 {
		return fmt.Errorf("%w: nothing to do", ErrInvalid)
	}
	status := Status{State: Running, Kind: tasks[0].Kind, Step: 1}
	queue := make([]pending, 0, len(tasks))
	for _, t := range tasks {
		action, ok := r.actions[t.Kind]
		if !ok {
			return fmt.Errorf("%w: unknown kind %q", ErrInvalid, t.Kind)
		}
		// Prepared before locking: it may be slow, or ask for the status.
		queue = append(queue, pending{gap: action.Gap, step: action.Prepare(), ids: slices.Clone(t.IDs), left: len(t.IDs)})
		status.Kinds = append(status.Kinds, t.Kind)
		status.Total += len(t.IDs)
		status.Steps = append(status.Steps, Tally{})
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if r.status.State == Running || r.status.State == Stopping {
		return ErrRunning
	}
	// Fail now rather than in the background.
	if err := r.check(); err != nil {
		return err
	}
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel, r.status, r.queue = cancel, status, queue
	r.runs.Go(func() { r.run(ctx, queue) })

	return nil
}

// Stop ends the run before its next removal.
func (r *Runner) Stop() {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.status.State == Running {
		r.status.State = Stopping
		r.cancel()
	}
}

// Wait blocks until the run ends.
func (r *Runner) Wait() {
	r.runs.Wait()
}

// Close stops the run and waits for it to end.
func (r *Runner) Close() {
	r.Stop()
	r.Wait()
}

func (r *Runner) run(ctx context.Context, queue []pending) {
	err := r.removeAll(ctx, queue)

	r.mu.Lock()
	defer r.mu.Unlock()
	r.cancel()
	switch {
	case errors.Is(err, context.Canceled):
		r.status.State = Stopped
	case err != nil:
		r.status.State, r.status.Error = Failed, err.Error()
	default:
		r.status.State = Finished
	}
	slog.Info("run ended", "kind", r.status.Kind, "state", r.status.State, "removed", r.status.Done, "left", r.status.Left, "total", r.status.Total, "error", r.status.Error)
}

// removeAll stops the whole queue at the first error.
func (r *Runner) removeAll(ctx context.Context, queue []pending) error {
	var owed time.Duration // the gap still to wait, after the last item that reached Instagram
	for n := range queue {
		r.mu.Lock()
		r.status.Kind, r.status.Step = r.status.Kinds[n], n+1
		r.mu.Unlock()

		for _, id := range queue[n].ids {
			if owed > 0 {
				select {
				case <-ctx.Done():
					return ctx.Err()
				case <-time.After(owed + rand.N(2*owed+1)):
				}
				owed = 0
			}
			if ctx.Err() != nil {
				return ctx.Err()
			}
			name, outcome, err := queue[n].step(ctx, id)
			if err != nil {
				return err
			}
			if outcome != Skipped {
				owed = queue[n].gap
			}

			r.mu.Lock()
			queue[n].left--
			if outcome == Removed {
				r.status.Done++
				r.status.Steps[n].Done++
				r.status.Last = name
			} else {
				r.status.Left++
				r.status.Steps[n].Left++
			}
			r.mu.Unlock()
		}
	}

	return nil
}
