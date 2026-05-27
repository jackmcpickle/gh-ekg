package store

import "testing"

func TestUpsertRepo(t *testing.T) {
	s := newTestStore(t)
	id, err := s.UpsertRepo("owner", "repo")
	if err != nil {
		t.Fatal(err)
	}
	if id <= 0 {
		t.Fatalf("expected positive ID, got %d", id)
	}

	id2, err := s.UpsertRepo("owner", "repo")
	if err != nil {
		t.Fatal(err)
	}
	if id != id2 {
		t.Errorf("second upsert returned different ID: %d vs %d", id, id2)
	}
}

func TestUpsertWorkflow(t *testing.T) {
	s := newTestStore(t)
	repoID, _ := s.UpsertRepo("owner", "repo")

	err := s.UpsertWorkflow(Workflow{GithubID: 100, RepoID: repoID, Name: "CI", Path: ".github/workflows/ci.yml", State: "active"})
	if err != nil {
		t.Fatal(err)
	}

	// Update name
	err = s.UpsertWorkflow(Workflow{GithubID: 100, RepoID: repoID, Name: "CI Updated", Path: ".github/workflows/ci.yml", State: "active"})
	if err != nil {
		t.Fatal(err)
	}

	var name string
	s.reader.QueryRow("SELECT name FROM workflow WHERE github_id = 100").Scan(&name)
	if name != "CI Updated" {
		t.Errorf("name = %q, want CI Updated", name)
	}
}

func TestUpsertRun(t *testing.T) {
	s := newTestStore(t)
	repoID, _ := s.UpsertRepo("owner", "repo")
	s.UpsertWorkflow(Workflow{GithubID: 100, RepoID: repoID, Name: "CI"})

	err := s.UpsertRun(Run{
		GithubID: 1000, WorkflowID: 100, RepoID: repoID,
		RunNumber: 1, Event: "push", Status: "completed", Conclusion: "success",
		HeadBranch: "main", Actor: "jack", CreatedAt: "2024-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Update conclusion
	err = s.UpsertRun(Run{
		GithubID: 1000, WorkflowID: 100, RepoID: repoID,
		RunNumber: 1, Event: "push", Status: "completed", Conclusion: "failure",
		HeadBranch: "main", Actor: "jack", CreatedAt: "2024-01-01T00:00:00Z",
	})
	if err != nil {
		t.Fatal(err)
	}

	var conclusion string
	s.reader.QueryRow("SELECT conclusion FROM run WHERE github_id = 1000").Scan(&conclusion)
	if conclusion != "failure" {
		t.Errorf("conclusion = %q, want failure", conclusion)
	}
}
