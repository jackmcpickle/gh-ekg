package poller

import (
	"context"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// PollResult carries the outcome of a single fetch cycle.
type PollResult struct {
	Error error
}

// Poller bridges the GitHub client and the SQLite store.
type Poller struct {
	client github.Client
	store  *store.Store
	owner  string
	repo   string
	repoID int64
}

// New constructs a Poller.
func New(client github.Client, st *store.Store, owner, repo string, repoID int64) *Poller {
	return &Poller{
		client: client,
		store:  st,
		owner:  owner,
		repo:   repo,
		repoID: repoID,
	}
}

// FetchOnce fetches workflows and runs from GitHub, upserts them into the store.
func (p *Poller) FetchOnce(ctx context.Context) PollResult {
	workflows, err := p.client.ListWorkflows(p.owner, p.repo)
	if err != nil {
		return PollResult{Error: err}
	}

	for _, w := range workflows {
		sw := store.Workflow{
			GithubID: w.ID,
			RepoID:   p.repoID,
			Name:     w.Name,
			Path:     w.Path,
			State:    w.State,
		}
		if err := p.store.UpsertWorkflow(sw); err != nil {
			return PollResult{Error: err}
		}
	}

	runs, err := p.client.ListRuns(p.owner, p.repo, 1)
	if err != nil {
		return PollResult{Error: err}
	}

	for _, r := range runs {
		conclusion := ""
		if r.Conclusion != nil {
			conclusion = *r.Conclusion
		}

		var durationMs int64
		if r.RunStartedAt != nil {
			durationMs = r.UpdatedAt.Sub(*r.RunStartedAt).Milliseconds()
		}

		startedAt := ""
		if r.RunStartedAt != nil {
			startedAt = r.RunStartedAt.Format(time.RFC3339)
		}

		sr := store.Run{
			GithubID:   r.ID,
			WorkflowID: r.WorkflowID,
			RepoID:     p.repoID,
			RunNumber:  r.RunNumber,
			Event:      r.Event,
			Status:     r.Status,
			Conclusion: conclusion,
			HeadBranch: r.HeadBranch,
			HeadSHA:    r.HeadSHA,
			Actor:      r.Actor.Login,
			CreatedAt:  r.CreatedAt.Format(time.RFC3339),
			StartedAt:  startedAt,
			UpdatedAt:  r.UpdatedAt.Format(time.RFC3339),
			DurationMs: durationMs,
		}
		if err := p.store.UpsertRun(sr); err != nil {
			return PollResult{Error: err}
		}
	}

	return PollResult{}
}

// Run loops, calling FetchOnce whenever a signal arrives on refreshCh.
// Stops when ctx is cancelled.
func (p *Poller) Run(ctx context.Context, refreshCh <-chan struct{}, resultCh chan<- PollResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshCh:
			result := p.FetchOnce(ctx)
			select {
			case resultCh <- result:
			case <-ctx.Done():
				return
			}
		}
	}
}
