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
	return nil, nil
}

func (m *mockClient) RateLimit() (*github.RateLimitInfo, error) {
	return &github.RateLimitInfo{Remaining: 5000}, nil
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

	p := New(client, s, "owner", "repo", repoID)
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

	p := New(client, s, "owner", "repo", repoID)
	result := p.FetchOnce(context.Background())
	if result.Error == nil {
		t.Fatal("expected error")
	}
}

func TestRun_ManualRefresh(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, CreatedAt: now, UpdatedAt: now}},
	}
	s, repoID := newTestStoreForPoller(t)

	p := New(client, s, "owner", "repo", repoID)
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
