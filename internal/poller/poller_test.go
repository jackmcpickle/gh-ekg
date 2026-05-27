package poller

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type mockClient struct {
	workflows []github.Workflow
	runs      []github.Run
	jobs      []github.Job
	rateInfo  *github.RateLimitInfo
	err       error
}

func (m *mockClient) ListWorkflows(owner, repo string) ([]github.Workflow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.workflows, nil
}

func (m *mockClient) ListRuns(owner, repo string, page int) ([]github.Run, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.runs, nil
}

func (m *mockClient) ListJobs(owner, repo string, runID int64) ([]github.Job, error) {
	return m.jobs, nil
}

func (m *mockClient) RateLimit() (*github.RateLimitInfo, error) {
	if m.rateInfo != nil {
		return m.rateInfo, nil
	}
	return &github.RateLimitInfo{Remaining: 5000}, nil
}

func (m *mockClient) DownloadRunLog(owner, repo string, runID int64) ([]byte, error) {
	return nil, nil
}
func (m *mockClient) RerunRun(owner, repo string, runID int64, failedOnly bool) error {
	return m.err
}
func (m *mockClient) CancelRun(owner, repo string, runID int64) error {
	return m.err
}
func (m *mockClient) DispatchWorkflow(owner, repo string, workflowID int64, ref string, inputs map[string]string) error {
	return m.err
}
func (m *mockClient) GetWorkflowFile(owner, repo, path string) ([]byte, error) {
	return nil, nil
}

func newTestStoreForPoller(t *testing.T) (*store.Store, int64) {
	t.Helper()
	s, err := store.New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	id, _ := s.UpsertRepo("owner", "repo")
	return s, id
}

func TestFetchOnce_Success(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Event: "push", Status: "completed", CreatedAt: now, UpdatedAt: now}},
	}
	s, repoID := newTestStoreForPoller(t)
	boostCh := make(chan int64, 1)

	p := New(client, s, "owner", "repo", repoID, boostCh)
	result := p.FetchOnce(context.Background())
	if result.Error != nil {
		t.Fatal(result.Error)
	}

	workflows, _ := s.ListWorkflows(repoID)
	if len(workflows) != 1 {
		t.Fatalf("got %d workflows, want 1", len(workflows))
	}
	runs, _ := s.ListRuns(1)
	if len(runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(runs))
	}
}

func TestFetchOnce_ClientError(t *testing.T) {
	client := &mockClient{err: fmt.Errorf("network error")}
	s, repoID := newTestStoreForPoller(t)
	boostCh := make(chan int64, 1)

	p := New(client, s, "owner", "repo", repoID, boostCh)
	result := p.FetchOnce(context.Background())
	if result.Error == nil {
		t.Fatal("expected error")
	}
}

func TestFetchOnce_FetchesJobsForActiveRuns(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Status: "in_progress", CreatedAt: now, UpdatedAt: now}},
		jobs: []github.Job{{
			ID: 200, RunID: 100, Name: "build", Status: "in_progress",
			Steps: []github.Step{{Number: 1, Name: "Checkout", Status: "completed"}},
		}},
	}
	s, repoID := newTestStoreForPoller(t)
	boostCh := make(chan int64, 1)

	p := New(client, s, "owner", "repo", repoID, boostCh)
	result := p.FetchOnce(context.Background())
	if result.Error != nil {
		t.Fatal(result.Error)
	}
	if result.ActiveCount != 1 {
		t.Fatalf("got ActiveCount=%d, want 1", result.ActiveCount)
	}

	jobs, _ := s.ListJobs(100)
	if len(jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(jobs))
	}
	steps, _ := s.ListSteps(200)
	if len(steps) != 1 {
		t.Fatalf("got %d steps, want 1", len(steps))
	}
}

func TestFetchOnce_RateRemaining(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Status: "completed", CreatedAt: now, UpdatedAt: now}},
		rateInfo:  &github.RateLimitInfo{Remaining: 42},
	}
	s, repoID := newTestStoreForPoller(t)
	boostCh := make(chan int64, 1)

	p := New(client, s, "owner", "repo", repoID, boostCh)
	result := p.FetchOnce(context.Background())
	if result.RateRemaining != 42 {
		t.Fatalf("got RateRemaining=%d, want 42", result.RateRemaining)
	}
}

func TestRun_ManualRefresh(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, CreatedAt: now, UpdatedAt: now}},
	}
	s, repoID := newTestStoreForPoller(t)
	boostCh := make(chan int64, 1)

	p := New(client, s, "owner", "repo", repoID, boostCh)
	ctx, cancel := context.WithCancel(context.Background())
	refreshCh := make(chan struct{}, 1)
	resultCh := make(chan PollResult, 1)

	go p.Run(ctx, refreshCh, resultCh)

	refreshCh <- struct{}{}
	result := <-resultCh
	if result.Error != nil {
		t.Fatal(result.Error)
	}

	cancel()
}

func TestRun_BoostFetchesJobs(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Status: "in_progress", CreatedAt: now, UpdatedAt: now}},
		jobs: []github.Job{{
			ID: 200, RunID: 100, Name: "build", Status: "in_progress",
			Steps: []github.Step{{Number: 1, Name: "Checkout", Status: "completed"}},
		}},
	}
	s, repoID := newTestStoreForPoller(t)

	s.UpsertWorkflow(store.Workflow{GithubID: 1, RepoID: repoID, Name: "CI"})
	s.UpsertRun(store.Run{GithubID: 100, WorkflowID: 1, RepoID: repoID, RunNumber: 1, Status: "in_progress"})

	boostCh := make(chan int64, 1)
	p := New(client, s, "owner", "repo", repoID, boostCh)
	ctx, cancel := context.WithCancel(context.Background())
	refreshCh := make(chan struct{})
	resultCh := make(chan PollResult, 1)

	go p.Run(ctx, refreshCh, resultCh)

	boostCh <- int64(100)
	result := <-resultCh
	if result.Error != nil {
		t.Fatal(result.Error)
	}

	jobs, _ := s.ListJobs(100)
	if len(jobs) != 1 {
		t.Fatalf("got %d jobs, want 1", len(jobs))
	}

	cancel()
}

func TestAdjustCadence(t *testing.T) {
	boostCh := make(chan int64, 1)
	p := &Poller{boostCh: boostCh}
	ticker := time.NewTicker(CadenceIdle)
	defer ticker.Stop()

	got := p.adjustCadence(ticker, CadenceIdle, PollResult{ActiveCount: 2, RateRemaining: 5000})
	if got != CadenceActive {
		t.Fatalf("got %v, want CadenceActive", got)
	}

	got = p.adjustCadence(ticker, CadenceActive, PollResult{ActiveCount: 0, RateRemaining: 5})
	if got != CadenceRateLimited {
		t.Fatalf("got %v, want CadenceRateLimited", got)
	}

	got = p.adjustCadence(ticker, CadenceRateLimited, PollResult{ActiveCount: 0, RateRemaining: 5000})
	if got != CadenceIdle {
		t.Fatalf("got %v, want CadenceIdle", got)
	}
}
