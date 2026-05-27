package poller

import (
	"context"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

const (
	CadenceActive      = 10 * time.Second
	CadenceIdle        = 60 * time.Second
	CadenceRateLimited = 120 * time.Second
	rateLimitThreshold = 10
)

type PollResult struct {
	Error         error
	ActiveCount   int
	RateRemaining int
}

type Poller struct {
	client  github.Client
	store   *store.Store
	owner   string
	repo    string
	repoID  int64
	boostCh <-chan int64
}

func New(client github.Client, st *store.Store, owner, repo string, repoID int64, boostCh <-chan int64) *Poller {
	return &Poller{
		client:  client,
		store:   st,
		owner:   owner,
		repo:    repo,
		repoID:  repoID,
		boostCh: boostCh,
	}
}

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
		sr := convertRun(r, p.repoID)
		if err := p.store.UpsertRun(sr); err != nil {
			return PollResult{Error: err}
		}

		if r.Status == "in_progress" || r.Status == "queued" {
			if err := p.fetchJobsForRun(r.ID); err != nil {
				return PollResult{Error: err}
			}
		}
	}

	activeCount, _ := p.store.ActiveRunCount(p.repoID)
	rateRemaining := 5000
	if info, err := p.client.RateLimit(); err == nil && info != nil {
		rateRemaining = info.Remaining
	}

	return PollResult{ActiveCount: activeCount, RateRemaining: rateRemaining}
}

func (p *Poller) fetchJobsForRun(runID int64) error {
	jobs, err := p.client.ListJobs(p.owner, p.repo, runID)
	if err != nil {
		return err
	}

	for _, j := range jobs {
		sj := convertJob(j)
		if err := p.store.UpsertJob(sj); err != nil {
			return err
		}
		for _, s := range j.Steps {
			ss := convertStep(s, j.ID)
			if err := p.store.UpsertStep(ss); err != nil {
				return err
			}
		}
	}
	return nil
}

func (p *Poller) Run(ctx context.Context, refreshCh <-chan struct{}, resultCh chan<- PollResult) {
	cadence := CadenceIdle
	ticker := time.NewTicker(cadence)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshCh:
			result := p.FetchOnce(ctx)
			p.sendResult(ctx, resultCh, result)
			cadence = p.adjustCadence(ticker, cadence, result)
		case <-ticker.C:
			result := p.FetchOnce(ctx)
			p.sendResult(ctx, resultCh, result)
			cadence = p.adjustCadence(ticker, cadence, result)
		case runID := <-p.boostCh:
			if err := p.fetchJobsForRun(runID); err == nil {
				p.sendResult(ctx, resultCh, PollResult{})
			}
		}
	}
}

func (p *Poller) sendResult(ctx context.Context, resultCh chan<- PollResult, result PollResult) {
	select {
	case resultCh <- result:
	case <-ctx.Done():
	}
}

func (p *Poller) adjustCadence(ticker *time.Ticker, current time.Duration, result PollResult) time.Duration {
	var target time.Duration
	switch {
	case result.RateRemaining < rateLimitThreshold:
		target = CadenceRateLimited
	case result.ActiveCount > 0:
		target = CadenceActive
	default:
		target = CadenceIdle
	}
	if target != current {
		ticker.Reset(target)
	}
	return target
}

func convertRun(r github.Run, repoID int64) store.Run {
	conclusion := ""
	if r.Conclusion != nil {
		conclusion = *r.Conclusion
	}
	var durationMs int64
	startedAt := ""
	if r.RunStartedAt != nil {
		durationMs = r.UpdatedAt.Sub(*r.RunStartedAt).Milliseconds()
		startedAt = r.RunStartedAt.Format(time.RFC3339)
	}
	return store.Run{
		GithubID:   r.ID,
		WorkflowID: r.WorkflowID,
		RepoID:     repoID,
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
}

func convertJob(j github.Job) store.Job {
	conclusion := ""
	if j.Conclusion != nil {
		conclusion = *j.Conclusion
	}
	startedAt := ""
	if j.StartedAt != nil {
		startedAt = j.StartedAt.Format(time.RFC3339)
	}
	completedAt := ""
	if j.CompletedAt != nil {
		completedAt = j.CompletedAt.Format(time.RFC3339)
	}
	var durationMs int64
	if j.StartedAt != nil && j.CompletedAt != nil {
		durationMs = j.CompletedAt.Sub(*j.StartedAt).Milliseconds()
	}
	return store.Job{
		GithubID:    j.ID,
		RunID:       j.RunID,
		Name:        j.Name,
		Status:      j.Status,
		Conclusion:  conclusion,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		DurationMs:  durationMs,
	}
}

func convertStep(s github.Step, jobID int64) store.Step {
	conclusion := ""
	if s.Conclusion != nil {
		conclusion = *s.Conclusion
	}
	startedAt := ""
	if s.StartedAt != nil {
		startedAt = s.StartedAt.Format(time.RFC3339)
	}
	completedAt := ""
	if s.CompletedAt != nil {
		completedAt = s.CompletedAt.Format(time.RFC3339)
	}
	var durationMs int64
	if s.StartedAt != nil && s.CompletedAt != nil {
		durationMs = s.CompletedAt.Sub(*s.StartedAt).Milliseconds()
	}
	return store.Step{
		JobID:       jobID,
		Number:      s.Number,
		Name:        s.Name,
		Status:      s.Status,
		Conclusion:  conclusion,
		StartedAt:   startedAt,
		CompletedAt: completedAt,
		DurationMs:  durationMs,
	}
}
