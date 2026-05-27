CREATE TABLE IF NOT EXISTS repo (
  id          INTEGER PRIMARY KEY,
  owner       TEXT NOT NULL,
  name        TEXT NOT NULL,
  etag        TEXT,
  UNIQUE(owner, name)
);

CREATE TABLE IF NOT EXISTS workflow (
  github_id   INTEGER PRIMARY KEY,
  repo_id     INTEGER NOT NULL REFERENCES repo(id),
  name        TEXT NOT NULL,
  path        TEXT,
  state       TEXT
);

CREATE TABLE IF NOT EXISTS run (
  github_id     INTEGER PRIMARY KEY,
  workflow_id   INTEGER NOT NULL REFERENCES workflow(github_id),
  repo_id       INTEGER NOT NULL REFERENCES repo(id),
  run_number    INTEGER,
  event         TEXT,
  status        TEXT,
  conclusion    TEXT,
  head_branch   TEXT,
  head_sha      TEXT,
  actor         TEXT,
  created_at    TEXT,
  started_at    TEXT,
  updated_at    TEXT,
  duration_ms   INTEGER
);
CREATE INDEX IF NOT EXISTS idx_run_workflow_created ON run(workflow_id, created_at);
CREATE INDEX IF NOT EXISTS idx_run_event ON run(event);

CREATE TABLE IF NOT EXISTS job (
  github_id   INTEGER PRIMARY KEY,
  run_id      INTEGER NOT NULL REFERENCES run(github_id),
  name        TEXT,
  status      TEXT,
  conclusion  TEXT,
  started_at  TEXT,
  completed_at TEXT,
  duration_ms INTEGER
);
CREATE INDEX IF NOT EXISTS idx_job_run ON job(run_id);

CREATE TABLE IF NOT EXISTS step (
  id          INTEGER PRIMARY KEY,
  job_id      INTEGER NOT NULL REFERENCES job(github_id),
  number      INTEGER,
  name        TEXT,
  status      TEXT,
  conclusion  TEXT,
  started_at  TEXT,
  completed_at TEXT,
  duration_ms INTEGER,
  UNIQUE(job_id, number)
);
CREATE INDEX IF NOT EXISTS idx_step_job ON step(job_id);

CREATE TABLE IF NOT EXISTS run_log (
  run_id      INTEGER PRIMARY KEY REFERENCES run(github_id),
  fetched_at  TEXT,
  payload     BLOB
);
