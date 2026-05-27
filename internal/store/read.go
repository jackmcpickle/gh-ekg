package store

import "fmt"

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
