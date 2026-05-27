package store

import (
	"database/sql"
	"fmt"
)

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
