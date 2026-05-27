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

func TestUpsertJob(t *testing.T) {
	s := newTestStore(t)
	repoID, _ := s.UpsertRepo("owner", "repo")
	s.UpsertWorkflow(Workflow{GithubID: 100, RepoID: repoID, Name: "CI"})
	s.UpsertRun(Run{GithubID: 1000, WorkflowID: 100, RepoID: repoID, RunNumber: 1, CreatedAt: "2024-01-01T00:00:00Z"})

	err := s.UpsertJob(Job{GithubID: 5000, RunID: 1000, Name: "build", Status: "completed", Conclusion: "success", DurationMs: 120000})
	if err != nil {
		t.Fatal(err)
	}

	// Update conclusion
	err = s.UpsertJob(Job{GithubID: 5000, RunID: 1000, Name: "build", Status: "completed", Conclusion: "failure", DurationMs: 130000})
	if err != nil {
		t.Fatal(err)
	}

	var conclusion string
	var dur int64
	s.reader.QueryRow("SELECT conclusion, duration_ms FROM job WHERE github_id = 5000").Scan(&conclusion, &dur)
	if conclusion != "failure" {
		t.Errorf("conclusion = %q, want failure", conclusion)
	}
	if dur != 130000 {
		t.Errorf("duration_ms = %d, want 130000", dur)
	}
}

func TestUpsertStep(t *testing.T) {
	s := newTestStore(t)
	repoID, _ := s.UpsertRepo("owner", "repo")
	s.UpsertWorkflow(Workflow{GithubID: 100, RepoID: repoID, Name: "CI"})
	s.UpsertRun(Run{GithubID: 1000, WorkflowID: 100, RepoID: repoID, RunNumber: 1, CreatedAt: "2024-01-01T00:00:00Z"})
	s.UpsertJob(Job{GithubID: 5000, RunID: 1000, Name: "build"})

	err := s.UpsertStep(Step{JobID: 5000, Number: 1, Name: "checkout", Status: "completed", Conclusion: "success", DurationMs: 5000})
	if err != nil {
		t.Fatal(err)
	}

	// Upsert same job_id+number, update name
	err = s.UpsertStep(Step{JobID: 5000, Number: 1, Name: "checkout v4", Status: "completed", Conclusion: "success", DurationMs: 6000})
	if err != nil {
		t.Fatal(err)
	}

	var name string
	var dur int64
	s.reader.QueryRow("SELECT name, duration_ms FROM step WHERE job_id = 5000 AND number = 1").Scan(&name, &dur)
	if name != "checkout v4" {
		t.Errorf("name = %q, want 'checkout v4'", name)
	}
	if dur != 6000 {
		t.Errorf("duration_ms = %d, want 6000", dur)
	}

	// Verify only one row exists (upsert, not duplicate)
	var count int
	s.reader.QueryRow("SELECT COUNT(*) FROM step WHERE job_id = 5000 AND number = 1").Scan(&count)
	if count != 1 {
		t.Errorf("count = %d, want 1", count)
	}
}
