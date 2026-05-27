package store

import "time"

// UpsertRepo inserts or ignores a repo row and returns its id.
func (s *Store) UpsertRepo(owner, name string) (int64, error) {
	_, err := s.writer.Exec(
		`INSERT INTO repo (owner, name) VALUES (?, ?) ON CONFLICT(owner, name) DO NOTHING`,
		owner, name,
	)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.writer.QueryRow(`SELECT id FROM repo WHERE owner = ? AND name = ?`, owner, name).Scan(&id)
	return id, err
}

// UpsertWorkflow inserts or updates a workflow row.
func (s *Store) UpsertWorkflow(w Workflow) error {
	_, err := s.writer.Exec(
		`INSERT INTO workflow (github_id, repo_id, name, path, state)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(github_id) DO UPDATE SET
		   repo_id = excluded.repo_id,
		   name    = excluded.name,
		   path    = excluded.path,
		   state   = excluded.state`,
		w.GithubID, w.RepoID, w.Name, w.Path, w.State,
	)
	return err
}

// UpsertJob inserts or updates a job row.
func (s *Store) UpsertJob(j Job) error {
	_, err := s.writer.Exec(
		`INSERT INTO job (github_id, run_id, name, status, conclusion, started_at, completed_at, duration_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(github_id) DO UPDATE SET
		   run_id       = excluded.run_id,
		   name         = excluded.name,
		   status       = excluded.status,
		   conclusion   = excluded.conclusion,
		   started_at   = excluded.started_at,
		   completed_at = excluded.completed_at,
		   duration_ms  = excluded.duration_ms`,
		j.GithubID, j.RunID, j.Name, j.Status, j.Conclusion, j.StartedAt, j.CompletedAt, j.DurationMs,
	)
	return err
}

// UpsertStep inserts or updates a step row.
func (s *Store) UpsertStep(st Step) error {
	_, err := s.writer.Exec(
		`INSERT INTO step (job_id, number, name, status, conclusion, started_at, completed_at, duration_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(job_id, number) DO UPDATE SET
		   name         = excluded.name,
		   status       = excluded.status,
		   conclusion   = excluded.conclusion,
		   started_at   = excluded.started_at,
		   completed_at = excluded.completed_at,
		   duration_ms  = excluded.duration_ms`,
		st.JobID, st.Number, st.Name, st.Status, st.Conclusion, st.StartedAt, st.CompletedAt, st.DurationMs,
	)
	return err
}

// CacheRunLog inserts or updates a run_log payload.
func (s *Store) CacheRunLog(runID int64, payload []byte) error {
	_, err := s.writer.Exec(
		`INSERT INTO run_log (run_id, fetched_at, payload)
		 VALUES (?, datetime('now'), ?)
		 ON CONFLICT(run_id) DO UPDATE SET
		   fetched_at = datetime('now'),
		   payload    = excluded.payload`,
		runID, payload,
	)
	return err
}

// CullOlderThan deletes runs (and dependents) older than days.
// If logsOnly, only run_log rows are deleted. Returns count of affected rows.
func (s *Store) CullOlderThan(days int, logsOnly bool) (int, error) {
	cutoff := time.Now().AddDate(0, 0, -days).Format(time.RFC3339)

	if logsOnly {
		res, err := s.writer.Exec(
			`DELETE FROM run_log WHERE run_id IN (SELECT github_id FROM run WHERE created_at < ?)`,
			cutoff,
		)
		if err != nil {
			return 0, err
		}
		n, _ := res.RowsAffected()
		return int(n), nil
	}

	tx, err := s.writer.Begin()
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()

	stmts := []string{
		`DELETE FROM step WHERE job_id IN (SELECT github_id FROM job WHERE run_id IN (SELECT github_id FROM run WHERE created_at < ?))`,
		`DELETE FROM job WHERE run_id IN (SELECT github_id FROM run WHERE created_at < ?)`,
		`DELETE FROM run_log WHERE run_id IN (SELECT github_id FROM run WHERE created_at < ?)`,
	}
	for _, q := range stmts {
		if _, err := tx.Exec(q, cutoff); err != nil {
			return 0, err
		}
	}

	res, err := tx.Exec(`DELETE FROM run WHERE created_at < ?`, cutoff)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()

	if err := tx.Commit(); err != nil {
		return 0, err
	}
	return int(n), nil
}

// UpsertRun inserts or updates a run row.
func (s *Store) UpsertRun(r Run) error {
	_, err := s.writer.Exec(
		`INSERT INTO run (github_id, workflow_id, repo_id, run_number, event, status, conclusion,
		                  head_branch, head_sha, actor, created_at, started_at, updated_at, duration_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(github_id) DO UPDATE SET
		   workflow_id = excluded.workflow_id,
		   repo_id     = excluded.repo_id,
		   run_number  = excluded.run_number,
		   event       = excluded.event,
		   status      = excluded.status,
		   conclusion  = excluded.conclusion,
		   head_branch = excluded.head_branch,
		   head_sha    = excluded.head_sha,
		   actor       = excluded.actor,
		   created_at  = excluded.created_at,
		   started_at  = excluded.started_at,
		   updated_at  = excluded.updated_at,
		   duration_ms = excluded.duration_ms`,
		r.GithubID, r.WorkflowID, r.RepoID, r.RunNumber, r.Event, r.Status, r.Conclusion,
		r.HeadBranch, r.HeadSHA, r.Actor, r.CreatedAt, r.StartedAt, r.UpdatedAt, r.DurationMs,
	)
	return err
}
