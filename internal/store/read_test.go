package store

import "testing"

func seedRepo(t *testing.T, s *Store) int64 {
	t.Helper()
	id, err := s.UpsertRepo("owner", "repo")
	if err != nil {
		t.Fatal(err)
	}
	return id
}

func seedWorkflow(t *testing.T, s *Store, repoID, ghID int64, name string) {
	t.Helper()
	if err := s.UpsertWorkflow(Workflow{GithubID: ghID, RepoID: repoID, Name: name}); err != nil {
		t.Fatal(err)
	}
}

func seedRun(t *testing.T, s *Store, repoID, wfID, ghID int64, num int, event, status, conclusion, createdAt string) {
	t.Helper()
	if err := s.UpsertRun(Run{
		GithubID: ghID, WorkflowID: wfID, RepoID: repoID,
		RunNumber: num, Event: event, Status: status, Conclusion: conclusion,
		HeadBranch: "main", Actor: "jack", CreatedAt: createdAt,
	}); err != nil {
		t.Fatal(err)
	}
}

func TestListWorkflows(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedWorkflow(t, s, repoID, 200, "Deploy")

	workflows, err := s.ListWorkflows(repoID)
	if err != nil {
		t.Fatal(err)
	}
	if len(workflows) != 2 {
		t.Fatalf("got %d, want 2", len(workflows))
	}
	if workflows[0].Name != "CI" {
		t.Errorf("first = %q, want CI (sorted by name)", workflows[0].Name)
	}
}

func TestListWorkflows_Empty(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	workflows, err := s.ListWorkflows(repoID)
	if err != nil {
		t.Fatal(err)
	}
	if len(workflows) != 0 {
		t.Fatalf("got %d, want 0", len(workflows))
	}
}

func TestListRuns(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedWorkflow(t, s, repoID, 200, "Deploy")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")
	seedRun(t, s, repoID, 100, 1001, 2, "push", "completed", "failure", "2024-01-02T00:00:00Z")
	seedRun(t, s, repoID, 200, 2000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")

	runs, err := s.ListRuns(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("got %d, want 2", len(runs))
	}
	if runs[0].RunNumber != 2 {
		t.Errorf("first run# = %d, want 2 (desc order)", runs[0].RunNumber)
	}
}

func TestListRuns_Empty(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	runs, err := s.ListRuns(100)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 0 {
		t.Fatalf("got %d, want 0", len(runs))
	}
}
