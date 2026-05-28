package store

import (
	"fmt"
	"testing"
)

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

func seedJob(t *testing.T, s *Store, ghID, runID int64, name string) {
	t.Helper()
	if err := s.UpsertJob(Job{GithubID: ghID, RunID: runID, Name: name, Status: "completed", Conclusion: "success"}); err != nil {
		t.Fatal(err)
	}
}

func seedStep(t *testing.T, s *Store, jobID int64, number int, name string, durationMs int64) {
	t.Helper()
	if err := s.UpsertStep(Step{JobID: jobID, Number: number, Name: name, Status: "completed", Conclusion: "success", DurationMs: durationMs}); err != nil {
		t.Fatal(err)
	}
}

func seedRunFull(t *testing.T, s *Store, repoID, wfID, ghID int64, num int, event, status, conclusion, branch, createdAt string) {
	t.Helper()
	if err := s.UpsertRun(Run{
		GithubID: ghID, WorkflowID: wfID, RepoID: repoID,
		RunNumber: num, Event: event, Status: status, Conclusion: conclusion,
		HeadBranch: branch, Actor: "jack", CreatedAt: createdAt,
	}); err != nil {
		t.Fatal(err)
	}
}

func seedJobFull(t *testing.T, s *Store, ghID, runID int64, name, status, conclusion string) {
	t.Helper()
	if err := s.UpsertJob(Job{GithubID: ghID, RunID: runID, Name: name, Status: status, Conclusion: conclusion}); err != nil {
		t.Fatal(err)
	}
}

func seedStepFull(t *testing.T, s *Store, jobID int64, number int, name, status, conclusion string) {
	t.Helper()
	if err := s.UpsertStep(Step{JobID: jobID, Number: number, Name: name, Status: status, Conclusion: conclusion}); err != nil {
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

func TestListJobs(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")
	seedJob(t, s, 5000, 1000, "build")
	seedJob(t, s, 5001, 1000, "test")

	jobs, err := s.ListJobs(1000)
	if err != nil {
		t.Fatal(err)
	}
	if len(jobs) != 2 {
		t.Fatalf("got %d, want 2", len(jobs))
	}
	if jobs[0].GithubID != 5000 {
		t.Errorf("first job github_id = %d, want 5000 (ordered by github_id)", jobs[0].GithubID)
	}
	if jobs[1].Name != "test" {
		t.Errorf("second job name = %q, want test", jobs[1].Name)
	}
}

func TestListSteps(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")
	seedJob(t, s, 5000, 1000, "build")
	seedStep(t, s, 5000, 3, "lint", 3000)
	seedStep(t, s, 5000, 1, "checkout", 1000)
	seedStep(t, s, 5000, 2, "build", 2000)

	steps, err := s.ListSteps(5000)
	if err != nil {
		t.Fatal(err)
	}
	if len(steps) != 3 {
		t.Fatalf("got %d, want 3", len(steps))
	}
	if steps[0].Number != 1 {
		t.Errorf("first step number = %d, want 1 (ordered by number)", steps[0].Number)
	}
	if steps[0].Name != "checkout" {
		t.Errorf("first step name = %q, want checkout", steps[0].Name)
	}
	if steps[2].Number != 3 {
		t.Errorf("last step number = %d, want 3", steps[2].Number)
	}
}

func TestActiveRunCount(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "queued", "", "2024-01-01T00:00:00Z")
	seedRun(t, s, repoID, 100, 1001, 2, "push", "in_progress", "", "2024-01-02T00:00:00Z")
	seedRun(t, s, repoID, 100, 1002, 3, "push", "completed", "success", "2024-01-03T00:00:00Z")
	seedRun(t, s, repoID, 100, 1003, 4, "push", "completed", "failure", "2024-01-04T00:00:00Z")

	count, err := s.ActiveRunCount(repoID)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Errorf("active count = %d, want 2", count)
	}
}

func TestTrendData(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	for i := 1; i <= 5; i++ {
		s.UpsertRun(Run{
			GithubID: int64(1000 + i), WorkflowID: 100, RepoID: repoID,
			RunNumber: i, Status: "completed", Conclusion: "success",
			DurationMs: int64(i * 10000),
			CreatedAt:  fmt.Sprintf("2024-01-%02dT00:00:00Z", i),
		})
	}

	points, err := s.TrendData(100, 3)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 3 {
		t.Fatalf("got %d points, want 3", len(points))
	}
	// Most recent first (DESC)
	if points[0].RunNumber != 5 {
		t.Errorf("first point run_number = %d, want 5", points[0].RunNumber)
	}
	if points[0].DurationMs != 50000 {
		t.Errorf("first point duration = %d, want 50000", points[0].DurationMs)
	}
	if points[2].RunNumber != 3 {
		t.Errorf("last point run_number = %d, want 3", points[2].RunNumber)
	}
}

func TestGetRunLog_NotCached(t *testing.T) {
	s := newTestStore(t)
	payload, found, err := s.GetRunLog(9999)
	if err != nil {
		t.Fatal(err)
	}
	if found {
		t.Error("expected found=false")
	}
	if payload != nil {
		t.Errorf("payload = %v, want nil", payload)
	}
}

func TestGetRunLog_AfterCache(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")

	want := []byte(`{"log":"data"}`)
	if err := s.CacheRunLog(1000, want); err != nil {
		t.Fatal(err)
	}

	got, found, err := s.GetRunLog(1000)
	if err != nil {
		t.Fatal(err)
	}
	if !found {
		t.Fatal("expected found=true")
	}
	if string(got) != string(want) {
		t.Errorf("payload = %q, want %q", got, want)
	}
}

func TestListRunsFiltered_All(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")
	seedRun(t, s, repoID, 100, 1001, 2, "pull_request", "completed", "success", "2024-01-02T00:00:00Z")

	runs, err := s.ListRunsFiltered(100, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 2 {
		t.Fatalf("got %d, want 2", len(runs))
	}
}

func TestListRunsFiltered_Push(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")
	seedRun(t, s, repoID, 100, 1001, 2, "pull_request", "completed", "success", "2024-01-02T00:00:00Z")

	runs, err := s.ListRunsFiltered(100, "push")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("got %d, want 1", len(runs))
	}
	if runs[0].Event != "push" {
		t.Errorf("event = %q, want push", runs[0].Event)
	}
}

func TestListRunsFiltered_NoMatch(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRun(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "2024-01-01T00:00:00Z")

	runs, err := s.ListRunsFiltered(100, "schedule")
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 0 {
		t.Fatalf("got %d, want 0", len(runs))
	}
}

func TestDBSize(t *testing.T) {
	s := newTestStore(t)
	size, err := s.DBSize()
	if err != nil {
		t.Fatal(err)
	}
	if size < 0 {
		t.Errorf("size = %d, want >= 0", size)
	}
}

func TestStepTrendData(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")

	// Create 3 runs, each with a job and a "checkout" step
	for i := 1; i <= 3; i++ {
		runGHID := int64(1000 + i)
		jobGHID := int64(5000 + i)
		s.UpsertRun(Run{
			GithubID: runGHID, WorkflowID: 100, RepoID: repoID,
			RunNumber: i, Status: "completed", Conclusion: "success",
			CreatedAt: fmt.Sprintf("2024-01-%02dT00:00:00Z", i),
		})
		s.UpsertJob(Job{GithubID: jobGHID, RunID: runGHID, Name: "build", Status: "completed", Conclusion: "success"})
		s.UpsertStep(Step{JobID: jobGHID, Number: 1, Name: "checkout", Status: "completed", Conclusion: "success", DurationMs: int64(i * 1000)})
		s.UpsertStep(Step{JobID: jobGHID, Number: 2, Name: "build", Status: "completed", Conclusion: "success", DurationMs: int64(i * 5000)})
	}

	points, err := s.StepTrendData(100, "checkout", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(points) != 3 {
		t.Fatalf("got %d points, want 3", len(points))
	}
	// Most recent first
	if points[0].RunNumber != 3 {
		t.Errorf("first point run_number = %d, want 3", points[0].RunNumber)
	}
	if points[0].DurationMs != 3000 {
		t.Errorf("first point duration = %d, want 3000", points[0].DurationMs)
	}

	// Verify filtering by step name
	buildPoints, err := s.StepTrendData(100, "build", 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(buildPoints) != 3 {
		t.Fatalf("build points = %d, want 3", len(buildPoints))
	}
	if buildPoints[0].DurationMs != 15000 {
		t.Errorf("build first duration = %d, want 15000", buildPoints[0].DurationMs)
	}
}

func TestInClause(t *testing.T) {
	clause, args := inClause([]string{"push", "pull_request", "schedule"})
	if clause != "IN (?,?,?)" {
		t.Errorf("clause = %q, want IN (?,?,?)", clause)
	}
	if len(args) != 3 {
		t.Fatalf("args len = %d, want 3", len(args))
	}
	if args[0].(string) != "push" || args[1].(string) != "pull_request" || args[2].(string) != "schedule" {
		t.Errorf("args = %v, want [push pull_request schedule]", args)
	}
}

func TestCategoryHealth_ReturnsLastN(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	conclusions := []string{"success", "failure", "success", "success", "failure", "success", "failure", "success", "success", "failure", "success", "failure", "success", "failure", "success"}
	for i, c := range conclusions {
		seedRunFull(t, s, repoID, 100, int64(1000+i), i+1, "push", "completed", c, "main", fmt.Sprintf("2024-01-%02dT00:00:00Z", i+1))
	}

	got, err := s.CategoryHealth(repoID, []string{"push"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 10 {
		t.Fatalf("got %d, want 10", len(got))
	}
	// Most recent first: index 14 (i=14) => "success"
	if got[0].Conclusion != "success" {
		t.Errorf("first = %q, want success", got[0].Conclusion)
	}
}

func TestCategoryHealth_FiltersByEvent(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "main", "2024-01-01T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1001, 2, "pull_request", "completed", "failure", "main", "2024-01-02T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1002, 3, "schedule", "completed", "success", "main", "2024-01-03T00:00:00Z")

	got, err := s.CategoryHealth(repoID, []string{"push", "schedule"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
}

func TestCategoryHealth_Empty(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)

	got, err := s.CategoryHealth(repoID, []string{"push"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Fatalf("got %d, want 0", len(got))
	}
}

func TestBranchHealth_FiltersByBranch(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "main", "2024-01-01T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1001, 2, "push", "completed", "failure", "feature", "2024-01-02T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1002, 3, "push", "completed", "success", "main", "2024-01-03T00:00:00Z")

	got, err := s.BranchHealth(repoID, "main", []string{"push"}, 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	for _, h := range got {
		if h.Conclusion != "success" {
			t.Errorf("branch=main should all be success, got %q", h.Conclusion)
		}
	}
}

func TestListBranchesForCategory(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "main", "2024-01-01T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1001, 2, "push", "completed", "failure", "main", "2024-01-05T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1002, 3, "push", "completed", "success", "dev", "2024-01-03T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1003, 4, "push", "completed", "success", "feature", "2024-01-02T00:00:00Z")

	got, err := s.ListBranchesForCategory(repoID, []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 3 {
		t.Fatalf("got %d branches, want 3", len(got))
	}
	// most recent first: main (Jan 5), dev (Jan 3), feature (Jan 2)
	if got[0].Branch != "main" {
		t.Errorf("first branch = %q, want main", got[0].Branch)
	}
	if got[0].RunCount != 2 {
		t.Errorf("main run count = %d, want 2", got[0].RunCount)
	}
	if got[0].LastConclusion != "failure" {
		t.Errorf("main last conclusion = %q, want failure", got[0].LastConclusion)
	}
	if got[1].Branch != "dev" {
		t.Errorf("second branch = %q, want dev", got[1].Branch)
	}
	if got[2].Branch != "feature" {
		t.Errorf("third branch = %q, want feature", got[2].Branch)
	}
}

func TestListBranchesForCategory_Cap20(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	for i := 0; i < 25; i++ {
		seedRunFull(t, s, repoID, 100, int64(1000+i), i+1, "push", "completed", "success",
			fmt.Sprintf("branch-%02d", i), fmt.Sprintf("2024-01-%02dT%02d:00:00Z", (i/24)+1, i%24))
	}

	got, err := s.ListBranchesForCategory(repoID, []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 20 {
		t.Fatalf("got %d branches, want 20 (capped)", len(got))
	}
}

func TestLatestFailure_FindsFailingStep(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	seedJobFull(t, s, 5000, 1000, "build", "completed", "failure")
	seedStepFull(t, s, 5000, 1, "checkout", "completed", "success")
	seedStepFull(t, s, 5000, 2, "compile", "completed", "failure")
	seedStepFull(t, s, 5000, 3, "test", "completed", "failure")

	got, err := s.LatestFailure(repoID, []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected non-nil FailureInfo")
	}
	if got.RunID != 1000 {
		t.Errorf("RunID = %d, want 1000", got.RunID)
	}
	if got.StepName != "compile" {
		t.Errorf("StepName = %q, want compile (first failing)", got.StepName)
	}
	if got.JobName != "build" {
		t.Errorf("JobName = %q, want build", got.JobName)
	}
}

func TestLatestFailure_NoFailures(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "main", "2024-01-01T00:00:00Z")

	got, err := s.LatestFailure(repoID, []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Errorf("expected nil, got %+v", got)
	}
}

func TestLatestFailure_FirstFailingStep(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	// Job 5000 (lower github_id) has failure at step 3
	seedJobFull(t, s, 5000, 1000, "build", "completed", "failure")
	seedStepFull(t, s, 5000, 1, "checkout", "completed", "success")
	seedStepFull(t, s, 5000, 2, "setup", "completed", "success")
	seedStepFull(t, s, 5000, 3, "compile", "completed", "failure")
	// Job 5001 (higher github_id) has failure at step 1
	seedJobFull(t, s, 5001, 1000, "test", "completed", "failure")
	seedStepFull(t, s, 5001, 1, "run-tests", "completed", "failure")

	got, err := s.LatestFailure(repoID, []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected non-nil")
	}
	// First by job github_id ASC (5000), then step number ASC (3)
	if got.JobName != "build" {
		t.Errorf("JobName = %q, want build (lower github_id)", got.JobName)
	}
	if got.StepName != "compile" {
		t.Errorf("StepName = %q, want compile (first failing in first job)", got.StepName)
	}
}

func TestBranchFailures_FiltersByBranch(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	// Failure on main
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	seedJobFull(t, s, 5000, 1000, "build", "completed", "failure")
	seedStepFull(t, s, 5000, 1, "compile", "completed", "failure")
	// Failure on feature
	seedRunFull(t, s, repoID, 100, 1001, 2, "push", "completed", "failure", "feature", "2024-01-02T00:00:00Z")
	seedJobFull(t, s, 5001, 1001, "test", "completed", "failure")
	seedStepFull(t, s, 5001, 1, "unit-test", "completed", "failure")

	got, err := s.BranchFailures(repoID, "main", []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d, want 1 (main only)", len(got))
	}
	if got[0].StepName != "compile" {
		t.Errorf("StepName = %q, want compile", got[0].StepName)
	}
}

func TestListTerrainRuns(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedWorkflow(t, s, repoID, 200, "Deploy")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "success", "main", "2024-01-01T00:00:00Z")
	seedRunFull(t, s, repoID, 200, 2000, 2, "push", "completed", "success", "main", "2024-01-02T00:00:00Z")

	got, err := s.ListTerrainRuns(repoID, "main", []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	// Most recent first
	if got[0].WorkflowName != "Deploy" {
		t.Errorf("first WorkflowName = %q, want Deploy", got[0].WorkflowName)
	}
	if got[1].WorkflowName != "CI" {
		t.Errorf("second WorkflowName = %q, want CI", got[1].WorkflowName)
	}
}

func TestListTerrainRuns_FailingStep(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	seedJobFull(t, s, 5000, 1000, "build", "completed", "failure")
	seedStepFull(t, s, 5000, 1, "checkout", "completed", "success")
	seedStepFull(t, s, 5000, 2, "compile", "completed", "failure")

	got, err := s.ListTerrainRuns(repoID, "main", []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d, want 1", len(got))
	}
	if got[0].FailingStep != "compile" {
		t.Errorf("FailingStep = %q, want compile", got[0].FailingStep)
	}
}

func TestWorkflowStatusForBranch(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedWorkflow(t, s, repoID, 200, "Deploy")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	seedRunFull(t, s, repoID, 100, 1001, 2, "push", "completed", "success", "main", "2024-01-02T00:00:00Z")
	seedRunFull(t, s, repoID, 200, 2000, 3, "push", "completed", "success", "main", "2024-01-03T00:00:00Z")

	got, err := s.WorkflowStatusForBranch(repoID, "main", []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d, want 2", len(got))
	}
	// Find CI
	var ci, deploy *WorkflowStatus
	for i := range got {
		switch got[i].WorkflowName {
		case "CI":
			ci = &got[i]
		case "Deploy":
			deploy = &got[i]
		}
	}
	if ci == nil || deploy == nil {
		t.Fatal("missing CI or Deploy")
	}
	if ci.Conclusion != "success" {
		t.Errorf("CI conclusion = %q, want success (latest)", ci.Conclusion)
	}
	if deploy.Conclusion != "success" {
		t.Errorf("Deploy conclusion = %q, want success", deploy.Conclusion)
	}
}

func TestWorkflowStatusForBranch_IncludesFailingStep(t *testing.T) {
	s := newTestStore(t)
	repoID := seedRepo(t, s)
	seedWorkflow(t, s, repoID, 100, "CI")
	seedRunFull(t, s, repoID, 100, 1000, 1, "push", "completed", "failure", "main", "2024-01-01T00:00:00Z")
	seedJobFull(t, s, 5000, 1000, "build", "completed", "failure")
	seedStepFull(t, s, 5000, 1, "checkout", "completed", "success")
	seedStepFull(t, s, 5000, 2, "compile", "completed", "failure")

	got, err := s.WorkflowStatusForBranch(repoID, "main", []string{"push"})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Fatalf("got %d, want 1", len(got))
	}
	if got[0].FailingStep != "compile" {
		t.Errorf("FailingStep = %q, want compile", got[0].FailingStep)
	}
	if got[0].Conclusion != "failure" {
		t.Errorf("Conclusion = %q, want failure", got[0].Conclusion)
	}
}
