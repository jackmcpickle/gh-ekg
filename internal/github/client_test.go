package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestListWorkflows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/actions/workflows" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(WorkflowsResponse{
			TotalCount: 1,
			Workflows:  []Workflow{{ID: 1, Name: "CI", Path: ".github/workflows/ci.yml", State: "active"}},
		})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	workflows, err := c.ListWorkflows("owner", "repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(workflows) != 1 {
		t.Fatalf("got %d workflows, want 1", len(workflows))
	}
	if workflows[0].Name != "CI" {
		t.Errorf("name = %q, want CI", workflows[0].Name)
	}
}

func TestListRuns(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(RunsResponse{
			TotalCount:   1,
			WorkflowRuns: []Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Event: "push", Status: "completed"}},
		})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	runs, err := c.ListRuns("owner", "repo", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(runs))
	}
}

func TestListRuns_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"rate limit exceeded"}`))
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	_, err := c.ListRuns("owner", "repo", 1)
	if err == nil {
		t.Fatal("expected error on 403")
	}
}

func TestListJobs(t *testing.T) {
	started := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	completed := time.Date(2025, 1, 1, 0, 5, 0, 0, time.UTC)
	success := "success"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/actions/runs/42/jobs" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(JobsResponse{
			TotalCount: 2,
			Jobs: []Job{
				{
					ID: 1, RunID: 42, Name: "build", Status: "completed", Conclusion: &success,
					StartedAt: &started, CompletedAt: &completed,
					Steps: []Step{
						{Number: 1, Name: "Checkout", Status: "completed", Conclusion: &success, StartedAt: &started, CompletedAt: &completed},
						{Number: 2, Name: "Build", Status: "completed", Conclusion: &success, StartedAt: &started, CompletedAt: &completed},
					},
				},
				{
					ID: 2, RunID: 42, Name: "test", Status: "in_progress", Conclusion: nil,
					StartedAt: &started, CompletedAt: nil,
					Steps: []Step{
						{Number: 1, Name: "Checkout", Status: "completed", Conclusion: &success, StartedAt: &started, CompletedAt: &completed},
					},
				},
			},
		})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	jobs, err := c.ListJobs("owner", "repo", 42)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d jobs, want 2", len(jobs))
	}
	if jobs[0].Name != "build" {
		t.Errorf("job[0].Name = %q, want build", jobs[0].Name)
	}
	if jobs[0].Conclusion == nil || *jobs[0].Conclusion != "success" {
		t.Errorf("job[0].Conclusion = %v, want success", jobs[0].Conclusion)
	}
	if len(jobs[0].Steps) != 2 {
		t.Fatalf("job[0] got %d steps, want 2", len(jobs[0].Steps))
	}
	if jobs[1].Conclusion != nil {
		t.Errorf("job[1].Conclusion = %v, want nil", jobs[1].Conclusion)
	}
	if jobs[1].CompletedAt != nil {
		t.Errorf("job[1].CompletedAt = %v, want nil", jobs[1].CompletedAt)
	}
}

func TestRateLimit(t *testing.T) {
	resetUnix := int64(1735700000)

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/rate_limit" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		w.Write([]byte(`{"resources":{"core":{"limit":5000,"remaining":4999,"reset":1735700000}}}`))
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	info, err := c.RateLimit()
	if err != nil {
		t.Fatal(err)
	}
	if info.Remaining != 4999 {
		t.Errorf("remaining = %d, want 4999", info.Remaining)
	}
	expected := time.Unix(resetUnix, 0)
	if !info.ResetAt.Equal(expected) {
		t.Errorf("resetAt = %v, want %v", info.ResetAt, expected)
	}
}
