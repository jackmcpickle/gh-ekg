package store

import (
	"database/sql"
	"fmt"
	"strings"
)

// GetWorkflow returns a single workflow by github ID.
func (s *Store) GetWorkflow(githubID int64) (*Workflow, error) {
	var w Workflow
	err := s.reader.QueryRow(
		`SELECT github_id, repo_id, name, COALESCE(path,''), COALESCE(state,'')
		 FROM workflow WHERE github_id = ?`, githubID,
	).Scan(&w.GithubID, &w.RepoID, &w.Name, &w.Path, &w.State)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get workflow: %w", err)
	}
	return &w, nil
}

// ListWorkflows returns all workflows for the given repo, ordered by name.
func (s *Store) ListWorkflows(repoID int64) ([]Workflow, error) {
	rows, err := s.reader.Query(
		`SELECT github_id, repo_id, name, COALESCE(path,''), COALESCE(state,'')
		 FROM workflow WHERE repo_id = ? ORDER BY name`,
		repoID,
	)
	if err != nil {
		return nil, fmt.Errorf("list workflows: %w", err)
	}
	defer rows.Close()

	var out []Workflow
	for rows.Next() {
		var w Workflow
		if err := rows.Scan(&w.GithubID, &w.RepoID, &w.Name, &w.Path, &w.State); err != nil {
			return nil, fmt.Errorf("scan workflow: %w", err)
		}
		out = append(out, w)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []Workflow{}
	}
	return out, nil
}

// ListRunsFiltered returns runs optionally filtered by event type. Empty event returns all.
func (s *Store) ListRunsFiltered(workflowID int64, event string) ([]Run, error) {
	if event == "" {
		return s.ListRuns(workflowID)
	}
	rows, err := s.reader.Query(
		`SELECT github_id, workflow_id, repo_id, run_number, COALESCE(event,''), COALESCE(status,''),
		        COALESCE(conclusion,''), COALESCE(head_branch,''), COALESCE(head_sha,''), COALESCE(actor,''),
		        COALESCE(created_at,''), COALESCE(started_at,''), COALESCE(updated_at,''),
		        COALESCE(duration_ms,0)
		 FROM run WHERE workflow_id = ? AND event = ? ORDER BY created_at DESC LIMIT 50`,
		workflowID, event,
	)
	if err != nil {
		return nil, fmt.Errorf("list runs filtered: %w", err)
	}
	defer rows.Close()

	var out []Run
	for rows.Next() {
		var r Run
		if err := rows.Scan(
			&r.GithubID, &r.WorkflowID, &r.RepoID, &r.RunNumber,
			&r.Event, &r.Status, &r.Conclusion, &r.HeadBranch, &r.HeadSHA, &r.Actor,
			&r.CreatedAt, &r.StartedAt, &r.UpdatedAt, &r.DurationMs,
		); err != nil {
			return nil, fmt.Errorf("scan run: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []Run{}
	}
	return out, nil
}

// ListRuns returns the most recent 50 runs for the given workflow, ordered by created_at DESC.
func (s *Store) ListRuns(workflowID int64) ([]Run, error) {
	rows, err := s.reader.Query(
		`SELECT github_id, workflow_id, repo_id, run_number, COALESCE(event,''), COALESCE(status,''),
		        COALESCE(conclusion,''), COALESCE(head_branch,''), COALESCE(head_sha,''), COALESCE(actor,''),
		        COALESCE(created_at,''), COALESCE(started_at,''), COALESCE(updated_at,''),
		        COALESCE(duration_ms,0)
		 FROM run WHERE workflow_id = ? ORDER BY created_at DESC LIMIT 50`,
		workflowID,
	)
	if err != nil {
		return nil, fmt.Errorf("list runs: %w", err)
	}
	defer rows.Close()

	var out []Run
	for rows.Next() {
		var r Run
		if err := rows.Scan(
			&r.GithubID, &r.WorkflowID, &r.RepoID, &r.RunNumber,
			&r.Event, &r.Status, &r.Conclusion, &r.HeadBranch, &r.HeadSHA, &r.Actor,
			&r.CreatedAt, &r.StartedAt, &r.UpdatedAt, &r.DurationMs,
		); err != nil {
			return nil, fmt.Errorf("scan run: %w", err)
		}
		out = append(out, r)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []Run{}
	}
	return out, nil
}

// ListJobs returns all jobs for the given run, ordered by github_id.
func (s *Store) ListJobs(runID int64) ([]Job, error) {
	rows, err := s.reader.Query(
		`SELECT github_id, run_id, COALESCE(name,''), COALESCE(status,''),
		        COALESCE(conclusion,''), COALESCE(started_at,''), COALESCE(completed_at,''),
		        COALESCE(duration_ms,0)
		 FROM job WHERE run_id = ? ORDER BY github_id`,
		runID,
	)
	if err != nil {
		return nil, fmt.Errorf("list jobs: %w", err)
	}
	defer rows.Close()

	var out []Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.GithubID, &j.RunID, &j.Name, &j.Status, &j.Conclusion, &j.StartedAt, &j.CompletedAt, &j.DurationMs); err != nil {
			return nil, fmt.Errorf("scan job: %w", err)
		}
		out = append(out, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []Job{}
	}
	return out, nil
}

// ListSteps returns all steps for the given job, ordered by number.
func (s *Store) ListSteps(jobID int64) ([]Step, error) {
	rows, err := s.reader.Query(
		`SELECT id, job_id, COALESCE(number,0), COALESCE(name,''), COALESCE(status,''),
		        COALESCE(conclusion,''), COALESCE(started_at,''), COALESCE(completed_at,''),
		        COALESCE(duration_ms,0)
		 FROM step WHERE job_id = ? ORDER BY number`,
		jobID,
	)
	if err != nil {
		return nil, fmt.Errorf("list steps: %w", err)
	}
	defer rows.Close()

	var out []Step
	for rows.Next() {
		var st Step
		if err := rows.Scan(&st.ID, &st.JobID, &st.Number, &st.Name, &st.Status, &st.Conclusion, &st.StartedAt, &st.CompletedAt, &st.DurationMs); err != nil {
			return nil, fmt.Errorf("scan step: %w", err)
		}
		out = append(out, st)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []Step{}
	}
	return out, nil
}

// ActiveRunCount returns the number of queued or in-progress runs for a repo.
func (s *Store) ActiveRunCount(repoID int64) (int, error) {
	var count int
	err := s.reader.QueryRow(
		`SELECT COUNT(*) FROM run WHERE repo_id = ? AND status IN ('queued', 'in_progress')`,
		repoID,
	).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("active run count: %w", err)
	}
	return count, nil
}

// TrendData returns the most recent limit runs for a workflow as trend points.
func (s *Store) TrendData(workflowID int64, limit int) ([]TrendPoint, error) {
	rows, err := s.reader.Query(
		`SELECT run_number, COALESCE(duration_ms,0), COALESCE(conclusion,'')
		 FROM run WHERE workflow_id = ? ORDER BY created_at DESC LIMIT ?`,
		workflowID, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("trend data: %w", err)
	}
	defer rows.Close()

	var out []TrendPoint
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.RunNumber, &p.DurationMs, &p.Conclusion); err != nil {
			return nil, fmt.Errorf("scan trend: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []TrendPoint{}
	}
	return out, nil
}

// GetRunLog returns the cached log payload for a run.
func (s *Store) GetRunLog(runID int64) ([]byte, bool, error) {
	var payload []byte
	err := s.reader.QueryRow(`SELECT payload FROM run_log WHERE run_id = ?`, runID).Scan(&payload)
	if err == sql.ErrNoRows {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, fmt.Errorf("get run log: %w", err)
	}
	return payload, true, nil
}

// DBSize returns the database file size in bytes using page_count * page_size.
func (s *Store) DBSize() (int64, error) {
	var pageCount, pageSize int64
	if err := s.reader.QueryRow("PRAGMA page_count").Scan(&pageCount); err != nil {
		return 0, fmt.Errorf("page_count: %w", err)
	}
	if err := s.reader.QueryRow("PRAGMA page_size").Scan(&pageSize); err != nil {
		return 0, fmt.Errorf("page_size: %w", err)
	}
	return pageCount * pageSize, nil
}

// StepTrendData returns trend points for a specific step name across recent runs.
func (s *Store) StepTrendData(workflowID int64, stepName string, limit int) ([]TrendPoint, error) {
	rows, err := s.reader.Query(
		`SELECT run.run_number, COALESCE(step.duration_ms,0), COALESCE(step.conclusion,'')
		 FROM step
		 JOIN job ON job.github_id = step.job_id
		 JOIN run ON run.github_id = job.run_id
		 WHERE run.workflow_id = ? AND step.name = ?
		 ORDER BY run.created_at DESC LIMIT ?`,
		workflowID, stepName, limit,
	)
	if err != nil {
		return nil, fmt.Errorf("step trend data: %w", err)
	}
	defer rows.Close()

	var out []TrendPoint
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.RunNumber, &p.DurationMs, &p.Conclusion); err != nil {
			return nil, fmt.Errorf("scan step trend: %w", err)
		}
		out = append(out, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []TrendPoint{}
	}
	return out, nil
}

// inClause builds an IN (?,?,?) clause and matching args slice.
func inClause(events []string) (string, []any) {
	placeholders := make([]string, len(events))
	args := make([]any, len(events))
	for i, e := range events {
		placeholders[i] = "?"
		args[i] = e
	}
	return "IN (" + strings.Join(placeholders, ",") + ")", args
}

// CategoryHealth returns last N run conclusions for runs matching any of the given events.
func (s *Store) CategoryHealth(repoID int64, events []string, limit int) ([]CategoryHealth, error) {
	in, args := inClause(events)
	allArgs := []any{repoID}
	allArgs = append(allArgs, args...)
	allArgs = append(allArgs, limit)

	rows, err := s.reader.Query(
		fmt.Sprintf(`SELECT COALESCE(conclusion,'') FROM run WHERE repo_id = ? AND event %s ORDER BY created_at DESC LIMIT ?`, in),
		allArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("category health: %w", err)
	}
	defer rows.Close()

	var out []CategoryHealth
	for rows.Next() {
		var h CategoryHealth
		if err := rows.Scan(&h.Conclusion); err != nil {
			return nil, fmt.Errorf("scan category health: %w", err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []CategoryHealth{}
	}
	return out, nil
}

// BranchHealth returns last N run conclusions for a specific branch and events.
func (s *Store) BranchHealth(repoID int64, branch string, events []string, limit int) ([]CategoryHealth, error) {
	in, args := inClause(events)
	allArgs := []any{repoID, branch}
	allArgs = append(allArgs, args...)
	allArgs = append(allArgs, limit)

	rows, err := s.reader.Query(
		fmt.Sprintf(`SELECT COALESCE(conclusion,'') FROM run WHERE repo_id = ? AND head_branch = ? AND event %s ORDER BY created_at DESC LIMIT ?`, in),
		allArgs...,
	)
	if err != nil {
		return nil, fmt.Errorf("branch health: %w", err)
	}
	defer rows.Close()

	var out []CategoryHealth
	for rows.Next() {
		var h CategoryHealth
		if err := rows.Scan(&h.Conclusion); err != nil {
			return nil, fmt.Errorf("scan branch health: %w", err)
		}
		out = append(out, h)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []CategoryHealth{}
	}
	return out, nil
}

// ListBranchesForCategory returns distinct branches with latest conclusion and run count.
func (s *Store) ListBranchesForCategory(repoID int64, events []string) ([]BranchSummary, error) {
	in, args := inClause(events)

	query := fmt.Sprintf(`
		SELECT head_branch, COUNT(*) as run_count,
		       (SELECT COALESCE(conclusion,'') FROM run r2
		        WHERE r2.head_branch = r.head_branch AND r2.repo_id = r.repo_id
		          AND r2.event %s
		        ORDER BY r2.created_at DESC LIMIT 1) as last_conclusion,
		       MAX(created_at) as latest
		FROM run r
		WHERE repo_id = ? AND event %s
		GROUP BY head_branch
		ORDER BY latest DESC
		LIMIT 20`, in, in)

	// Args order: subquery events, outer repo_id, outer events
	allArgs := make([]any, 0, len(args)*2+1)
	allArgs = append(allArgs, args...)
	allArgs = append(allArgs, repoID)
	allArgs = append(allArgs, args...)

	rows, err := s.reader.Query(query, allArgs...)
	if err != nil {
		return nil, fmt.Errorf("list branches: %w", err)
	}
	defer rows.Close()

	var out []BranchSummary
	for rows.Next() {
		var b BranchSummary
		var latest string
		if err := rows.Scan(&b.Branch, &b.RunCount, &b.LastConclusion, &latest); err != nil {
			return nil, fmt.Errorf("scan branch: %w", err)
		}
		out = append(out, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []BranchSummary{}
	}
	return out, nil
}

// LatestFailure finds the most recent failed run and its first failing step.
func (s *Store) LatestFailure(repoID int64, events []string) (*FailureInfo, error) {
	in, args := inClause(events)
	allArgs := []any{repoID}
	allArgs = append(allArgs, args...)

	query := fmt.Sprintf(`
		SELECT r.github_id, r.run_number, COALESCE(w.name,''), COALESCE(j.name,''), COALESCE(s.name,'')
		FROM run r
		JOIN workflow w ON w.github_id = r.workflow_id
		JOIN job j ON j.run_id = r.github_id
		JOIN step s ON s.job_id = j.github_id
		WHERE r.repo_id = ? AND r.event %s
		  AND r.conclusion = 'failure'
		  AND s.conclusion = 'failure'
		ORDER BY r.created_at DESC, j.github_id ASC, s.number ASC
		LIMIT 1`, in)

	var fi FailureInfo
	err := s.reader.QueryRow(query, allArgs...).Scan(
		&fi.RunID, &fi.RunNumber, &fi.WorkflowName, &fi.JobName, &fi.StepName,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("latest failure: %w", err)
	}
	return &fi, nil
}

// BranchFailures returns recent failures for a specific branch.
func (s *Store) BranchFailures(repoID int64, branch string, events []string) ([]FailureInfo, error) {
	in, args := inClause(events)
	allArgs := []any{repoID, branch}
	allArgs = append(allArgs, args...)

	query := fmt.Sprintf(`
		SELECT r.github_id, r.run_number, COALESCE(w.name,''), COALESCE(j.name,''), COALESCE(s.name,'')
		FROM run r
		JOIN workflow w ON w.github_id = r.workflow_id
		JOIN job j ON j.run_id = r.github_id
		JOIN step s ON s.job_id = j.github_id
		WHERE r.repo_id = ? AND r.head_branch = ? AND r.event %s
		  AND r.conclusion = 'failure'
		  AND s.conclusion = 'failure'
		ORDER BY r.created_at DESC, j.github_id ASC, s.number ASC
		LIMIT 10`, in)

	rows, err := s.reader.Query(query, allArgs...)
	if err != nil {
		return nil, fmt.Errorf("branch failures: %w", err)
	}
	defer rows.Close()

	var out []FailureInfo
	for rows.Next() {
		var fi FailureInfo
		if err := rows.Scan(&fi.RunID, &fi.RunNumber, &fi.WorkflowName, &fi.JobName, &fi.StepName); err != nil {
			return nil, fmt.Errorf("scan branch failure: %w", err)
		}
		out = append(out, fi)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []FailureInfo{}
	}
	return out, nil
}

// ListTerrainRuns returns runs with workflow name and failing step for a branch.
func (s *Store) ListTerrainRuns(repoID int64, branch string, events []string) ([]TerrainRun, error) {
	in, args := inClause(events)
	allArgs := []any{repoID, branch}
	allArgs = append(allArgs, args...)

	query := fmt.Sprintf(`
		SELECT r.github_id, r.workflow_id, r.repo_id, r.run_number,
		       COALESCE(r.event,''), COALESCE(r.status,''), COALESCE(r.conclusion,''),
		       COALESCE(r.head_branch,''), COALESCE(r.head_sha,''), COALESCE(r.actor,''),
		       COALESCE(r.created_at,''), COALESCE(r.started_at,''), COALESCE(r.updated_at,''),
		       COALESCE(r.duration_ms,0),
		       COALESCE(w.name,''),
		       COALESCE((
		         SELECT s.name FROM step s
		         JOIN job j ON j.github_id = s.job_id
		         WHERE j.run_id = r.github_id AND s.conclusion = 'failure'
		         ORDER BY j.github_id ASC, s.number ASC LIMIT 1
		       ),'')
		FROM run r
		JOIN workflow w ON w.github_id = r.workflow_id
		WHERE r.repo_id = ? AND r.head_branch = ? AND r.event %s
		ORDER BY r.created_at DESC
		LIMIT 50`, in)

	rows, err := s.reader.Query(query, allArgs...)
	if err != nil {
		return nil, fmt.Errorf("list terrain runs: %w", err)
	}
	defer rows.Close()

	var out []TerrainRun
	for rows.Next() {
		var tr TerrainRun
		if err := rows.Scan(
			&tr.GithubID, &tr.WorkflowID, &tr.RepoID, &tr.RunNumber,
			&tr.Event, &tr.Status, &tr.Conclusion, &tr.HeadBranch, &tr.HeadSHA, &tr.Actor,
			&tr.CreatedAt, &tr.StartedAt, &tr.UpdatedAt, &tr.DurationMs,
			&tr.WorkflowName, &tr.FailingStep,
		); err != nil {
			return nil, fmt.Errorf("scan terrain run: %w", err)
		}
		out = append(out, tr)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []TerrainRun{}
	}
	return out, nil
}

// WorkflowStatusForBranch returns latest conclusion per workflow for a branch.
func (s *Store) WorkflowStatusForBranch(repoID int64, branch string, events []string) ([]WorkflowStatus, error) {
	in, args := inClause(events)
	allArgs := []any{repoID, branch}
	allArgs = append(allArgs, args...)

	query := fmt.Sprintf(`
		SELECT w.name, COALESCE(r.conclusion,''),
		       COALESCE((
		         SELECT s.name FROM step s
		         JOIN job j ON j.github_id = s.job_id
		         WHERE j.run_id = r.github_id AND s.conclusion = 'failure'
		         ORDER BY j.github_id ASC, s.number ASC LIMIT 1
		       ),'')
		FROM run r
		JOIN workflow w ON w.github_id = r.workflow_id
		WHERE r.repo_id = ? AND r.head_branch = ? AND r.event %s
		  AND r.created_at = (
		    SELECT MAX(r2.created_at) FROM run r2
		    WHERE r2.workflow_id = r.workflow_id AND r2.repo_id = r.repo_id
		      AND r2.head_branch = r.head_branch AND r2.event %s
		  )
		GROUP BY w.github_id`, in, in)

	// Duplicate event args for the subquery
	allArgs = append(allArgs, args...)

	rows, err := s.reader.Query(query, allArgs...)
	if err != nil {
		return nil, fmt.Errorf("workflow status: %w", err)
	}
	defer rows.Close()

	var out []WorkflowStatus
	for rows.Next() {
		var ws WorkflowStatus
		if err := rows.Scan(&ws.WorkflowName, &ws.Conclusion, &ws.FailingStep); err != nil {
			return nil, fmt.Errorf("scan workflow status: %w", err)
		}
		out = append(out, ws)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows err: %w", err)
	}
	if out == nil {
		out = []WorkflowStatus{}
	}
	return out, nil
}
