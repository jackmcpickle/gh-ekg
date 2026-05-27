package store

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
