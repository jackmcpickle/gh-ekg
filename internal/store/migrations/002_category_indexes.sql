CREATE INDEX IF NOT EXISTS idx_run_repo_event ON run(repo_id, event, created_at);
CREATE INDEX IF NOT EXISTS idx_run_branch ON run(head_branch, repo_id);
