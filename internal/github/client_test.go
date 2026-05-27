package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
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
