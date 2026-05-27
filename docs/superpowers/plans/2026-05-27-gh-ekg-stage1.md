# gh-ekg Stage 1 Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Working skeleton — preflight checks, SQLite store with migrations, GitHub client, poller, and a two-pane TUI showing workflows + runs with manual refresh.

**Architecture:** Poller goroutine fetches from GitHub API, upserts to SQLite. TUI reads only from SQLite, never blocks on network. Poller and TUI communicate via channels. Manual refresh only (no adaptive cadence — that's Stage 3).

**Tech Stack:** Go, Bubble Tea v2 (`charm.land/bubbletea/v2`), Lipgloss v2, go-gh v2, modernc.org/sqlite

---

## File Structure

```
gh-ekg/
├── main.go                          # Preflight, init DB, start poller, run TUI
├── go.mod
├── internal/
│   ├── preflight/
│   │   ├── repo.go                  # Parse git remote URL → owner/repo
│   │   ├── repo_test.go
│   │   ├── checks.go               # gh installed? gh auth status?
│   │   ├── checks_test.go
│   │   ├── datadir.go              # XDG_DATA_HOME resolution
│   │   └── datadir_test.go
│   ├── github/
│   │   ├── client.go               # Client interface + REST implementation
│   │   ├── client_test.go
│   │   └── types.go                # API response structs
│   ├── store/
│   │   ├── store.go                # Store struct, dual-handle open, pragmas
│   │   ├── store_test.go
│   │   ├── migrations.go           # Embedded SQL migration runner
│   │   ├── migrations/
│   │   │   └── 001_initial.sql     # Full schema
│   │   ├── types.go                # Store-level types (separate from GitHub types)
│   │   ├── write.go                # UpsertRepo, UpsertWorkflow, UpsertRun
│   │   ├── write_test.go
│   │   ├── read.go                 # ListWorkflows, ListRuns
│   │   └── read_test.go
│   ├── poller/
│   │   ├── poller.go               # FetchOnce + Run loop
│   │   └── poller_test.go
│   └── tui/
│       ├── app.go                  # Root model, pane routing, keyboard
│       ├── app_test.go
│       ├── messages.go             # Shared message types
│       ├── theme.go                # BotW palette, status glyphs, formatters
│       ├── theme_test.go
│       ├── header.go               # Top bar
│       ├── header_test.go
│       ├── statusbar.go            # Bottom bar
│       └── statusbar_test.go
```

**Dependency direction:** github knows nothing. store knows nothing. poller depends on github + store. tui depends on store + poller types (channels). main depends on everything.

---

### Task 1: Initialize Go module + directory skeleton

**Files:**
- Create: `go.mod`, `main.go`
- Create dirs: `internal/preflight/`, `internal/github/`, `internal/store/migrations/`, `internal/poller/`, `internal/tui/`

- [ ] **Step 1: Init module**

```bash
cd /Users/jackmcpickle/Projects/gh-ekg
go mod init github.com/jackmcpickle/gh-ekg
```

- [ ] **Step 2: Create main.go**

```go
package main

import "fmt"

func main() {
	fmt.Println("gh-ekg")
}
```

- [ ] **Step 3: Create directory structure**

```bash
mkdir -p internal/preflight internal/github internal/store/migrations internal/poller internal/tui
```

- [ ] **Step 4: Verify build**

Run: `go build ./...`
Expected: success, no errors

- [ ] **Step 5: Commit**

```bash
git add go.mod main.go internal/
git commit -m "feat: init Go module and directory skeleton"
```

---

### Task 2: Repo detection — parse git remote URL

**Files:**
- Create: `internal/preflight/repo.go`
- Test: `internal/preflight/repo_test.go`

- [ ] **Step 1: Write failing tests**

```go
package preflight

import "testing"

func TestParseRemoteURL(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		owner   string
		repo    string
		wantErr bool
	}{
		{"ssh", "git@github.com:owner/repo.git", "owner", "repo", false},
		{"ssh no .git", "git@github.com:owner/repo", "owner", "repo", false},
		{"https", "https://github.com/owner/repo.git", "owner", "repo", false},
		{"https no .git", "https://github.com/owner/repo", "owner", "repo", false},
		{"https trailing slash", "https://github.com/owner/repo/", "owner", "repo", false},
		{"ssh with port", "ssh://git@github.com:22/owner/repo.git", "owner", "repo", false},
		{"not github", "git@gitlab.com:owner/repo.git", "", "", true},
		{"empty", "", "", "", true},
		{"malformed", "not-a-url", "", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			owner, repo, err := ParseRemoteURL(tt.url)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if owner != tt.owner {
				t.Errorf("owner = %q, want %q", owner, tt.owner)
			}
			if repo != tt.repo {
				t.Errorf("repo = %q, want %q", repo, tt.repo)
			}
		})
	}
}
```

- [ ] **Step 2: Run tests — verify red**

Run: `go test ./internal/preflight/ -v -run TestParseRemoteURL`
Expected: compilation error — `ParseRemoteURL` not defined

- [ ] **Step 3: Implement ParseRemoteURL**

```go
package preflight

import (
	"fmt"
	"net/url"
	"strings"
)

func ParseRemoteURL(rawURL string) (owner, repo string, err error) {
	if rawURL == "" {
		return "", "", fmt.Errorf("empty remote URL")
	}

	if strings.HasPrefix(rawURL, "git@github.com:") {
		path := strings.TrimPrefix(rawURL, "git@github.com:")
		return splitOwnerRepo(path)
	}

	if strings.HasPrefix(rawURL, "ssh://") {
		u, err := url.Parse(rawURL)
		if err != nil {
			return "", "", fmt.Errorf("cannot parse URL: %w", err)
		}
		if u.Hostname() != "github.com" {
			return "", "", fmt.Errorf("not a GitHub URL: %s", rawURL)
		}
		return splitOwnerRepo(strings.TrimPrefix(u.Path, "/"))
	}

	u, err := url.Parse(rawURL)
	if err != nil || u.Host == "" {
		return "", "", fmt.Errorf("cannot parse URL: %s", rawURL)
	}
	if u.Hostname() != "github.com" {
		return "", "", fmt.Errorf("not a GitHub URL: %s", rawURL)
	}
	return splitOwnerRepo(strings.TrimPrefix(u.Path, "/"))
}

func splitOwnerRepo(path string) (string, string, error) {
	path = strings.TrimSuffix(path, ".git")
	path = strings.TrimSuffix(path, "/")
	parts := strings.SplitN(path, "/", 3)
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("cannot extract owner/repo from path: %s", path)
	}
	return parts[0], parts[1], nil
}
```

- [ ] **Step 4: Run tests — verify green**

Run: `go test ./internal/preflight/ -v -run TestParseRemoteURL`
Expected: all PASS

- [ ] **Step 5: Add DetectRepo orchestrator**

```go
import "os/exec"

func DetectRepo(repoFlag string) (owner, repo string, err error) {
	if repoFlag != "" {
		parts := strings.SplitN(repoFlag, "/", 2)
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			return "", "", fmt.Errorf("invalid --repo format, expected owner/repo: %s", repoFlag)
		}
		return parts[0], parts[1], nil
	}

	out, err := exec.Command("git", "remote", "get-url", "origin").Output()
	if err != nil {
		return "", "", fmt.Errorf("no git remote 'origin' found: %w", err)
	}
	return ParseRemoteURL(strings.TrimSpace(string(out)))
}
```

- [ ] **Step 6: Commit**

```bash
git add internal/preflight/repo.go internal/preflight/repo_test.go
git commit -m "feat: git remote URL parser for repo detection"
```

---

### Task 3: Preflight checks — gh CLI + auth

**Files:**
- Create: `internal/preflight/checks.go`
- Test: `internal/preflight/checks_test.go`

- [ ] **Step 1: Write failing tests**

```go
package preflight

import (
	"fmt"
	"testing"
)

type mockRunner struct {
	outputs map[string][]byte
	errors  map[string]error
}

func (m *mockRunner) LookPath(name string) error {
	if err, ok := m.errors["lookpath:"+name]; ok {
		return err
	}
	return nil
}

func (m *mockRunner) Run(name string, args ...string) ([]byte, error) {
	key := name
	for _, a := range args {
		key += " " + a
	}
	if err, ok := m.errors[key]; ok {
		return nil, err
	}
	return m.outputs[key], nil
}

func TestCheckGHInstalled_Found(t *testing.T) {
	r := &mockRunner{errors: map[string]error{}}
	if err := CheckGHInstalled(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGHInstalled_NotFound(t *testing.T) {
	r := &mockRunner{errors: map[string]error{
		"lookpath:gh": fmt.Errorf("not found"),
	}}
	if err := CheckGHInstalled(r); err == nil {
		t.Fatal("expected error")
	}
}

func TestCheckGHAuth_OK(t *testing.T) {
	r := &mockRunner{
		outputs: map[string][]byte{"gh auth status": []byte("Logged in")},
		errors:  map[string]error{},
	}
	if err := CheckGHAuth(r); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestCheckGHAuth_NotAuthenticated(t *testing.T) {
	r := &mockRunner{
		errors: map[string]error{"gh auth status": fmt.Errorf("not logged in")},
	}
	if err := CheckGHAuth(r); err == nil {
		t.Fatal("expected error")
	}
}
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/preflight/ -v -run TestCheckGH`
Expected: compilation error

- [ ] **Step 3: Implement**

```go
package preflight

import (
	"fmt"
	"os/exec"
)

type Runner interface {
	LookPath(name string) error
	Run(name string, args ...string) ([]byte, error)
}

type ExecRunner struct{}

func (ExecRunner) LookPath(name string) error {
	_, err := exec.LookPath(name)
	return err
}

func (ExecRunner) Run(name string, args ...string) ([]byte, error) {
	return exec.Command(name, args...).CombinedOutput()
}

func CheckGHInstalled(r Runner) error {
	if err := r.LookPath("gh"); err != nil {
		return fmt.Errorf("gh CLI not found — install from https://cli.github.com")
	}
	return nil
}

func CheckGHAuth(r Runner) error {
	if _, err := r.Run("gh", "auth", "status"); err != nil {
		return fmt.Errorf("not authenticated — run: gh auth login")
	}
	return nil
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/preflight/ -v -run TestCheckGH`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/preflight/checks.go internal/preflight/checks_test.go
git commit -m "feat: preflight checks for gh CLI and auth"
```

---

### Task 4: Data directory + DB path resolution

**Files:**
- Create: `internal/preflight/datadir.go`
- Test: `internal/preflight/datadir_test.go`

- [ ] **Step 1: Write failing tests**

```go
package preflight

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveDataDir_XDGSet(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "/tmp/xdg-test")
	dir, err := ResolveDataDir()
	if err != nil {
		t.Fatal(err)
	}
	if dir != "/tmp/xdg-test/gh-ekg" {
		t.Errorf("got %q, want /tmp/xdg-test/gh-ekg", dir)
	}
}

func TestResolveDataDir_XDGUnset(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", "")
	dir, err := ResolveDataDir()
	if err != nil {
		t.Fatal(err)
	}
	home, _ := os.UserHomeDir()
	want := filepath.Join(home, ".local", "share", "gh-ekg")
	if dir != want {
		t.Errorf("got %q, want %q", dir, want)
	}
}

func TestDBPath(t *testing.T) {
	got := DBPath("/data/gh-ekg", "owner", "repo")
	if got != "/data/gh-ekg/owner-repo.db" {
		t.Errorf("got %q", got)
	}
}
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/preflight/ -v -run "TestResolve|TestDBPath"`
Expected: compilation error

- [ ] **Step 3: Implement**

```go
package preflight

import (
	"os"
	"path/filepath"
)

func ResolveDataDir() (string, error) {
	base := os.Getenv("XDG_DATA_HOME")
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		base = filepath.Join(home, ".local", "share")
	}
	return filepath.Join(base, "gh-ekg"), nil
}

func DBPath(dataDir, owner, repo string) string {
	return filepath.Join(dataDir, owner+"-"+repo+".db")
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/preflight/ -v -run "TestResolve|TestDBPath"`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/preflight/datadir.go internal/preflight/datadir_test.go
git commit -m "feat: XDG data dir and DB path resolution"
```

---

### Task 5: GitHub API types

**Files:**
- Create: `internal/github/types.go`

- [ ] **Step 1: Define types**

```go
package github

import "time"

type Workflow struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	State string `json:"state"`
}

type WorkflowsResponse struct {
	TotalCount int        `json:"total_count"`
	Workflows  []Workflow `json:"workflows"`
}

type Run struct {
	ID           int64      `json:"id"`
	WorkflowID   int64      `json:"workflow_id"`
	RunNumber    int        `json:"run_number"`
	Event        string     `json:"event"`
	Status       string     `json:"status"`
	Conclusion   *string    `json:"conclusion"`
	HeadBranch   string     `json:"head_branch"`
	HeadSHA      string     `json:"head_sha"`
	Actor        Actor      `json:"actor"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
	RunStartedAt *time.Time `json:"run_started_at"`
}

type Actor struct {
	Login string `json:"login"`
}

type RunsResponse struct {
	TotalCount   int   `json:"total_count"`
	WorkflowRuns []Run `json:"workflow_runs"`
}
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/github/`
Expected: success

- [ ] **Step 3: Commit**

```bash
git add internal/github/types.go
git commit -m "feat: GitHub Actions API response types"
```

---

### Task 6: GitHub client interface + implementation

**Files:**
- Create: `internal/github/client.go`
- Test: `internal/github/client_test.go`

- [ ] **Step 1: Write failing tests with httptest**

```go
package github

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestListWorkflows(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/owner/repo/actions/workflows" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}
		json.NewEncoder(w).Encode(WorkflowsResponse{
			TotalCount: 1,
			Workflows:  []Workflow{{ID: 1, Name: "CI", Path: ".github/workflows/ci.yml", State: "active"}},
		})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	workflows, err := c.ListWorkflows("owner", "repo")
	if err != nil {
		t.Fatal(err)
	}
	if len(workflows) != 1 {
		t.Fatalf("got %d workflows, want 1", len(workflows))
	}
	if workflows[0].Name != "CI" {
		t.Errorf("name = %q, want CI", workflows[0].Name)
	}
}

func TestListRuns(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(RunsResponse{
			TotalCount:   1,
			WorkflowRuns: []Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Event: "push", Status: "completed"}},
		})
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	runs, err := c.ListRuns("owner", "repo", 1)
	if err != nil {
		t.Fatal(err)
	}
	if len(runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(runs))
	}
}

func TestListRuns_APIError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte(`{"message":"rate limit exceeded"}`))
	}))
	defer srv.Close()

	c := NewHTTPClient(srv.Client(), srv.URL)
	_, err := c.ListRuns("owner", "repo", 1)
	if err == nil {
		t.Fatal("expected error on 403")
	}
}
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/github/ -v`
Expected: compilation error

- [ ] **Step 3: Implement client interface + HTTP-based client**

```go
package github

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

type Client interface {
	ListWorkflows(owner, repo string) ([]Workflow, error)
	ListRuns(owner, repo string, page int) ([]Run, error)
}

type HTTPClient struct {
	http    *http.Client
	baseURL string
}

func NewHTTPClient(httpClient *http.Client, baseURL string) *HTTPClient {
	return &HTTPClient{http: httpClient, baseURL: baseURL}
}

func (c *HTTPClient) ListWorkflows(owner, repo string) ([]Workflow, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/actions/workflows", c.baseURL, owner, repo)
	var resp WorkflowsResponse
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	return resp.Workflows, nil
}

func (c *HTTPClient) ListRuns(owner, repo string, page int) ([]Run, error) {
	url := fmt.Sprintf("%s/repos/%s/%s/actions/runs?page=%d&per_page=30", c.baseURL, owner, repo, page)
	var resp RunsResponse
	if err := c.get(url, &resp); err != nil {
		return nil, err
	}
	return resp.WorkflowRuns, nil
}

func (c *HTTPClient) get(url string, out any) error {
	resp, err := c.http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("GitHub API %d: %s", resp.StatusCode, body)
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
```

- [ ] **Step 4: Add go-gh adapter for production**

```go
import ghAPI "github.com/cli/go-gh/v2/pkg/api"

type GHClient struct {
	rest *ghAPI.RESTClient
}

func NewGHClient() (*GHClient, error) {
	client, err := ghAPI.DefaultRESTClient()
	if err != nil {
		return nil, fmt.Errorf("cannot create GitHub client: %w", err)
	}
	return &GHClient{rest: client}, nil
}

func (c *GHClient) ListWorkflows(owner, repo string) ([]Workflow, error) {
	var resp WorkflowsResponse
	err := c.rest.Get(fmt.Sprintf("repos/%s/%s/actions/workflows", owner, repo), &resp)
	if err != nil {
		return nil, err
	}
	return resp.Workflows, nil
}

func (c *GHClient) ListRuns(owner, repo string, page int) ([]Run, error) {
	var resp RunsResponse
	err := c.rest.Get(fmt.Sprintf("repos/%s/%s/actions/runs?page=%d&per_page=30", owner, repo, page), &resp)
	if err != nil {
		return nil, err
	}
	return resp.WorkflowRuns, nil
}
```

Note: The go-gh v2 `RESTClient.Get` method signature needs to be verified. It may use `Get(path, &response)` or `Do(method, path, body, &response)`. Adjust at implementation time.

- [ ] **Step 5: Run — verify green**

Run: `go test ./internal/github/ -v`
Expected: all PASS

- [ ] **Step 6: Commit**

```bash
git add internal/github/client.go internal/github/client_test.go go.mod go.sum
git commit -m "feat: GitHub REST client with interface for testing"
```

---

### Task 7: SQLite store — open, pragmas, migrations

**Files:**
- Create: `internal/store/store.go`, `internal/store/migrations.go`, `internal/store/migrations/001_initial.sql`
- Test: `internal/store/store_test.go`

- [ ] **Step 1: Write 001_initial.sql**

```sql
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
```

- [ ] **Step 2: Write failing tests**

```go
package store

import "testing"

func newTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestNewStore(t *testing.T) {
	s := newTestStore(t)
	_ = s
}

func TestMigrations_CreatesAllTables(t *testing.T) {
	s := newTestStore(t)
	tables := []string{"repo", "workflow", "run", "job", "step", "run_log", "schema_version"}
	for _, table := range tables {
		var name string
		err := s.reader.QueryRow(
			"SELECT name FROM sqlite_master WHERE type='table' AND name=?", table,
		).Scan(&name)
		if err != nil {
			t.Errorf("table %s should exist: %v", table, err)
		}
	}
}

func TestMigrations_Idempotent(t *testing.T) {
	s := newTestStore(t)
	if err := s.runMigrations(); err != nil {
		t.Fatalf("second migration run should be idempotent: %v", err)
	}
}

func TestSchemaVersion_Tracked(t *testing.T) {
	s := newTestStore(t)
	var version int
	err := s.reader.QueryRow("SELECT MAX(version) FROM schema_version").Scan(&version)
	if err != nil {
		t.Fatal(err)
	}
	if version != 1 {
		t.Errorf("version = %d, want 1", version)
	}
}

func TestPragmas_ForeignKeys(t *testing.T) {
	s := newTestStore(t)
	var fk int
	s.reader.QueryRow("PRAGMA foreign_keys").Scan(&fk)
	if fk != 1 {
		t.Error("foreign_keys should be enabled")
	}
}

func TestPragmas_WAL(t *testing.T) {
	s := newTestStore(t)
	var mode string
	s.reader.QueryRow("PRAGMA journal_mode").Scan(&mode)
	if mode != "wal" {
		t.Errorf("journal_mode = %q, want wal", mode)
	}
}
```

- [ ] **Step 3: Run — verify red**

Run: `go test ./internal/store/ -v`
Expected: compilation error

- [ ] **Step 4: Implement store.go**

```go
package store

import (
	"database/sql"
	"fmt"

	_ "modernc.org/sqlite"
)

type Store struct {
	writer *sql.DB
	reader *sql.DB
}

func New(dbPath string) (*Store, error) {
	writer, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open writer: %w", err)
	}
	writer.SetMaxOpenConns(1)

	reader, err := sql.Open("sqlite", dbPath+"?mode=ro")
	if err != nil {
		writer.Close()
		return nil, fmt.Errorf("open reader: %w", err)
	}
	reader.SetMaxOpenConns(4)

	s := &Store{writer: writer, reader: reader}

	for _, db := range []*sql.DB{writer, reader} {
		for _, pragma := range []string{
			"PRAGMA journal_mode = WAL",
			"PRAGMA synchronous = NORMAL",
			"PRAGMA busy_timeout = 5000",
			"PRAGMA foreign_keys = ON",
			"PRAGMA cache_size = -2000",
		} {
			if _, err := db.Exec(pragma); err != nil {
				s.Close()
				return nil, fmt.Errorf("pragma %q: %w", pragma, err)
			}
		}
	}

	if err := s.runMigrations(); err != nil {
		s.Close()
		return nil, fmt.Errorf("migrations: %w", err)
	}

	return s, nil
}

func (s *Store) Close() error {
	s.reader.Close()
	return s.writer.Close()
}
```

Note: `?mode=ro` may not work with modernc.org/sqlite. If it fails, use the same DSN for both and rely on `MaxOpenConns` for the concurrency pattern. Alternatively try `?_pragma=query_only(1)`.

- [ ] **Step 5: Implement migrations.go**

```go
package store

import (
	"embed"
	"fmt"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

func (s *Store) runMigrations() error {
	s.writer.Exec(`CREATE TABLE IF NOT EXISTS schema_version (
		version INTEGER PRIMARY KEY,
		applied_at TEXT NOT NULL DEFAULT (datetime('now'))
	)`)

	var current int
	s.writer.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_version").Scan(&current)

	entries, err := migrationsFS.ReadDir("migrations")
	if err != nil {
		return fmt.Errorf("read migrations dir: %w", err)
	}

	sort.Slice(entries, func(i, j int) bool {
		return entries[i].Name() < entries[j].Name()
	})

	for _, entry := range entries {
		name := entry.Name()
		parts := strings.SplitN(name, "_", 2)
		version, err := strconv.Atoi(parts[0])
		if err != nil {
			continue
		}
		if version <= current {
			continue
		}

		content, err := migrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}

		tx, err := s.writer.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(content)); err != nil {
			tx.Rollback()
			return fmt.Errorf("apply %s: %w", name, err)
		}
		if _, err := tx.Exec("INSERT INTO schema_version (version) VALUES (?)", version); err != nil {
			tx.Rollback()
			return err
		}
		if err := tx.Commit(); err != nil {
			return err
		}
	}
	return nil
}
```

- [ ] **Step 6: Add modernc.org/sqlite dep**

Run: `go get modernc.org/sqlite`

- [ ] **Step 7: Run — verify green**

Run: `go test ./internal/store/ -v`
Expected: all PASS

- [ ] **Step 8: Commit**

```bash
git add internal/store/ go.mod go.sum
git commit -m "feat: SQLite store with dual-handle pattern and migrations"
```

---

### Task 8: Store types

**Files:**
- Create: `internal/store/types.go`

- [ ] **Step 1: Define store-level types**

```go
package store

type Workflow struct {
	GithubID int64
	RepoID   int64
	Name     string
	Path     string
	State    string
}

type Run struct {
	GithubID   int64
	WorkflowID int64
	RepoID     int64
	RunNumber  int
	Event      string
	Status     string
	Conclusion string
	HeadBranch string
	HeadSHA    string
	Actor      string
	CreatedAt  string
	StartedAt  string
	UpdatedAt  string
	DurationMs int64
}
```

- [ ] **Step 2: Verify build**

Run: `go build ./internal/store/`
Expected: success

- [ ] **Step 3: Commit**

```bash
git add internal/store/types.go
git commit -m "feat: store-level types for workflow and run"
```

---

### Task 9: Store write methods — UpsertRepo, UpsertWorkflow, UpsertRun

**Files:**
- Create: `internal/store/write.go`
- Test: `internal/store/write_test.go`

- [ ] **Step 1: Write failing tests**

```go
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
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/store/ -v -run TestUpsert`
Expected: compilation error

- [ ] **Step 3: Implement**

```go
package store

func (s *Store) UpsertRepo(owner, name string) (int64, error) {
	_, err := s.writer.Exec(
		`INSERT INTO repo (owner, name) VALUES (?, ?)
		 ON CONFLICT (owner, name) DO NOTHING`,
		owner, name,
	)
	if err != nil {
		return 0, err
	}
	var id int64
	err = s.writer.QueryRow("SELECT id FROM repo WHERE owner = ? AND name = ?", owner, name).Scan(&id)
	return id, err
}

func (s *Store) UpsertWorkflow(w Workflow) error {
	_, err := s.writer.Exec(
		`INSERT INTO workflow (github_id, repo_id, name, path, state)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT (github_id) DO UPDATE SET
		   name = excluded.name, path = excluded.path, state = excluded.state`,
		w.GithubID, w.RepoID, w.Name, w.Path, w.State,
	)
	return err
}

func (s *Store) UpsertRun(r Run) error {
	_, err := s.writer.Exec(
		`INSERT INTO run (github_id, workflow_id, repo_id, run_number, event, status, conclusion,
		  head_branch, head_sha, actor, created_at, started_at, updated_at, duration_ms)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT (github_id) DO UPDATE SET
		   status = excluded.status, conclusion = excluded.conclusion,
		   updated_at = excluded.updated_at, duration_ms = excluded.duration_ms`,
		r.GithubID, r.WorkflowID, r.RepoID, r.RunNumber, r.Event, r.Status, r.Conclusion,
		r.HeadBranch, r.HeadSHA, r.Actor, r.CreatedAt, r.StartedAt, r.UpdatedAt, r.DurationMs,
	)
	return err
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/store/ -v -run TestUpsert`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/write.go internal/store/write_test.go
git commit -m "feat: store upsert methods for repo, workflow, run"
```

---

### Task 10: Store read methods — ListWorkflows, ListRuns

**Files:**
- Create: `internal/store/read.go`
- Test: `internal/store/read_test.go`

- [ ] **Step 1: Write failing tests**

```go
package store

import "testing"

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
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/store/ -v -run TestList`
Expected: compilation error

- [ ] **Step 3: Implement**

```go
package store

func (s *Store) ListWorkflows(repoID int64) ([]Workflow, error) {
	rows, err := s.reader.Query(
		"SELECT github_id, repo_id, name, COALESCE(path,''), COALESCE(state,'') FROM workflow WHERE repo_id = ? ORDER BY name",
		repoID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Workflow
	for rows.Next() {
		var w Workflow
		if err := rows.Scan(&w.GithubID, &w.RepoID, &w.Name, &w.Path, &w.State); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
}

func (s *Store) ListRuns(workflowID int64) ([]Run, error) {
	rows, err := s.reader.Query(
		`SELECT github_id, workflow_id, repo_id, run_number, COALESCE(event,''),
		        COALESCE(status,''), COALESCE(conclusion,''), COALESCE(head_branch,''),
		        COALESCE(head_sha,''), COALESCE(actor,''), COALESCE(created_at,''),
		        COALESCE(started_at,''), COALESCE(updated_at,''), COALESCE(duration_ms,0)
		 FROM run WHERE workflow_id = ?
		 ORDER BY created_at DESC LIMIT 50`,
		workflowID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []Run
	for rows.Next() {
		var r Run
		if err := rows.Scan(&r.GithubID, &r.WorkflowID, &r.RepoID, &r.RunNumber,
			&r.Event, &r.Status, &r.Conclusion, &r.HeadBranch, &r.HeadSHA,
			&r.Actor, &r.CreatedAt, &r.StartedAt, &r.UpdatedAt, &r.DurationMs); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/store/ -v -run TestList`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/store/read.go internal/store/read_test.go
git commit -m "feat: store read methods for workflows and runs"
```

---

### Task 11: Poller — background fetcher with manual trigger

**Files:**
- Create: `internal/poller/poller.go`
- Test: `internal/poller/poller_test.go`

- [ ] **Step 1: Write failing tests**

```go
package poller

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type mockClient struct {
	workflows []github.Workflow
	runs      []github.Run
	err       error
}

func (m *mockClient) ListWorkflows(owner, repo string) ([]github.Workflow, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.workflows, nil
}

func (m *mockClient) ListRuns(owner, repo string, page int) ([]github.Run, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.runs, nil
}

func newTestStoreForPoller(t *testing.T) (*store.Store, int64) {
	t.Helper()
	s, err := store.New(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	id, _ := s.UpsertRepo("owner", "repo")
	return s, id
}

func TestFetchOnce_Success(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, Event: "push", Status: "completed", CreatedAt: now, UpdatedAt: now}},
	}
	s, repoID := newTestStoreForPoller(t)

	p := New(client, s, "owner", "repo", repoID)
	result := p.FetchOnce(context.Background())
	if result.Error != nil {
		t.Fatal(result.Error)
	}

	workflows, _ := s.ListWorkflows(repoID)
	if len(workflows) != 1 {
		t.Fatalf("got %d workflows, want 1", len(workflows))
	}
	runs, _ := s.ListRuns(1)
	if len(runs) != 1 {
		t.Fatalf("got %d runs, want 1", len(runs))
	}
}

func TestFetchOnce_ClientError(t *testing.T) {
	client := &mockClient{err: fmt.Errorf("network error")}
	s, repoID := newTestStoreForPoller(t)

	p := New(client, s, "owner", "repo", repoID)
	result := p.FetchOnce(context.Background())
	if result.Error == nil {
		t.Fatal("expected error")
	}
}

func TestRun_ManualRefresh(t *testing.T) {
	now := time.Now()
	client := &mockClient{
		workflows: []github.Workflow{{ID: 1, Name: "CI", State: "active"}},
		runs:      []github.Run{{ID: 100, WorkflowID: 1, RunNumber: 1, CreatedAt: now, UpdatedAt: now}},
	}
	s, repoID := newTestStoreForPoller(t)

	p := New(client, s, "owner", "repo", repoID)
	ctx, cancel := context.WithCancel(context.Background())
	refreshCh := make(chan struct{}, 1)
	resultCh := make(chan PollResult, 1)

	go p.Run(ctx, refreshCh, resultCh)

	refreshCh <- struct{}{}
	result := <-resultCh
	if result.Error != nil {
		t.Fatal(result.Error)
	}

	cancel()
}
```

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/poller/ -v`
Expected: compilation error

- [ ] **Step 3: Implement**

```go
package poller

import (
	"context"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type PollResult struct {
	Error error
}

type Poller struct {
	client github.Client
	store  *store.Store
	owner  string
	repo   string
	repoID int64
}

func New(client github.Client, st *store.Store, owner, repo string, repoID int64) *Poller {
	return &Poller{client: client, store: st, owner: owner, repo: repo, repoID: repoID}
}

func (p *Poller) FetchOnce(ctx context.Context) PollResult {
	workflows, err := p.client.ListWorkflows(p.owner, p.repo)
	if err != nil {
		return PollResult{Error: err}
	}
	for _, w := range workflows {
		if err := p.store.UpsertWorkflow(store.Workflow{
			GithubID: w.ID, RepoID: p.repoID, Name: w.Name, Path: w.Path, State: w.State,
		}); err != nil {
			return PollResult{Error: err}
		}
	}

	runs, err := p.client.ListRuns(p.owner, p.repo, 1)
	if err != nil {
		return PollResult{Error: err}
	}
	for _, r := range runs {
		conclusion := ""
		if r.Conclusion != nil {
			conclusion = *r.Conclusion
		}
		var durationMs int64
		if r.RunStartedAt != nil {
			durationMs = r.UpdatedAt.Sub(*r.RunStartedAt).Milliseconds()
		}
		if err := p.store.UpsertRun(store.Run{
			GithubID: r.ID, WorkflowID: r.WorkflowID, RepoID: p.repoID,
			RunNumber: r.RunNumber, Event: r.Event, Status: r.Status,
			Conclusion: conclusion, HeadBranch: r.HeadBranch, HeadSHA: r.HeadSHA,
			Actor: r.Actor.Login,
			CreatedAt:  r.CreatedAt.Format(time.RFC3339),
			UpdatedAt:  r.UpdatedAt.Format(time.RFC3339),
			DurationMs: durationMs,
		}); err != nil {
			return PollResult{Error: err}
		}
	}
	return PollResult{}
}

func (p *Poller) Run(ctx context.Context, refreshCh <-chan struct{}, resultCh chan<- PollResult) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-refreshCh:
			resultCh <- p.FetchOnce(ctx)
		}
	}
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/poller/ -v`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/poller/ go.mod go.sum
git commit -m "feat: poller with manual refresh and store upsert"
```

---

### Task 12: TUI message types + theme

**Files:**
- Create: `internal/tui/messages.go`, `internal/tui/theme.go`
- Test: `internal/tui/theme_test.go`

- [ ] **Step 1: Define message types**

```go
package tui

import (
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type PollCompleteMsg struct {
	Result poller.PollResult
}

type WorkflowsLoadedMsg struct {
	Workflows []store.Workflow
}

type RunsLoadedMsg struct {
	Runs []store.Run
}
```

- [ ] **Step 2: Write failing theme tests**

```go
package tui

import (
	"testing"
	"time"
)

func TestStatusGlyph(t *testing.T) {
	tests := []struct {
		status, conclusion, want string
	}{
		{"completed", "success", "✓"},
		{"completed", "failure", "✗"},
		{"completed", "cancelled", "⊘"},
		{"in_progress", "", "⟳"},
		{"queued", "", "○"},
	}
	for _, tt := range tests {
		t.Run(tt.status+"_"+tt.conclusion, func(t *testing.T) {
			got := StatusGlyph(tt.status, tt.conclusion)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		ms   int64
		want string
	}{
		{0, "0s"},
		{500, "0s"},
		{5000, "5s"},
		{65000, "1m05s"},
		{3661000, "1h01m"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatDuration(tt.ms)
			if got != tt.want {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestFormatAge(t *testing.T) {
	now := time.Now()
	tests := []struct {
		t    time.Time
		want string
	}{
		{now.Add(-30 * time.Second), "just now"},
		{now.Add(-2 * time.Minute), "2m ago"},
		{now.Add(-90 * time.Minute), "1h ago"},
		{now.Add(-48 * time.Hour), "2d ago"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatAge(tt.t)
			if got != tt.want {
				t.Errorf("got %q", got)
			}
		})
	}
}
```

- [ ] **Step 3: Run — verify red**

Run: `go test ./internal/tui/ -v`
Expected: compilation error

- [ ] **Step 4: Implement theme.go**

```go
package tui

import (
	"fmt"
	"time"

	"charm.land/lipgloss/v2"
)

var (
	ColorBackground = lipgloss.Color("#1b2838")
	ColorBorder     = lipgloss.Color("#6b8fa3")
	ColorSelected   = lipgloss.Color("#5ba4cf")
	ColorSuccess    = lipgloss.Color("#7fb685")
	ColorFailure    = lipgloss.Color("#e06c75")
	ColorRunning    = lipgloss.Color("#f5a623")
	ColorPrimary    = lipgloss.Color("#e8e1d5")
	ColorSecondary  = lipgloss.Color("#8ba4b8")
)

func StatusGlyph(status, conclusion string) string {
	switch status {
	case "completed":
		switch conclusion {
		case "success":
			return "✓"
		case "failure":
			return "✗"
		case "cancelled":
			return "⊘"
		default:
			return "?"
		}
	case "in_progress":
		return "⟳"
	case "queued":
		return "○"
	default:
		return "?"
	}
}

func StatusColor(status, conclusion string) lipgloss.Color {
	switch status {
	case "completed":
		if conclusion == "success" {
			return ColorSuccess
		}
		return ColorFailure
	case "in_progress":
		return ColorRunning
	default:
		return ColorSecondary
	}
}

func FormatDuration(ms int64) string {
	d := time.Duration(ms) * time.Millisecond
	h := int(d.Hours())
	m := int(d.Minutes()) % 60
	s := int(d.Seconds()) % 60

	if h > 0 {
		return fmt.Sprintf("%dh%02dm", h, m)
	}
	if m > 0 {
		return fmt.Sprintf("%dm%02ds", m, s)
	}
	return fmt.Sprintf("%ds", s)
}

func FormatAge(t time.Time) string {
	d := time.Since(t)
	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	default:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	}
}
```

- [ ] **Step 5: Add Bubble Tea + Lipgloss deps**

```bash
go get charm.land/bubbletea/v2
go get charm.land/lipgloss/v2
```

Note: If `charm.land` vanity import doesn't resolve, fall back to `github.com/charmbracelet/bubbletea/v2` and `github.com/charmbracelet/lipgloss/v2`. Verify which is correct at implementation time.

- [ ] **Step 6: Run — verify green**

Run: `go test ./internal/tui/ -v`
Expected: all PASS

- [ ] **Step 7: Commit**

```bash
git add internal/tui/messages.go internal/tui/theme.go internal/tui/theme_test.go go.mod go.sum
git commit -m "feat: TUI message types and BotW theme"
```

---

### Task 13: TUI header + status bar

**Files:**
- Create: `internal/tui/header.go`, `internal/tui/statusbar.go`
- Test: `internal/tui/header_test.go`, `internal/tui/statusbar_test.go`

- [ ] **Step 1: Write failing header test**

```go
package tui

import (
	"strings"
	"testing"
)

func TestHeaderView(t *testing.T) {
	h := NewHeader("owner", "repo", 80)
	view := h.View()
	for _, want := range []string{"gh-ekg", "owner/repo"} {
		if !strings.Contains(view, want) {
			t.Errorf("header missing %q in %q", want, view)
		}
	}
}
```

- [ ] **Step 2: Write failing status bar tests**

```go
package tui

import (
	"strings"
	"testing"
)

func TestStatusBar_Idle(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollIdle, "")
	if !strings.Contains(sb.View(), "idle") {
		t.Error("expected idle")
	}
}

func TestStatusBar_Fetching(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollFetching, "")
	if !strings.Contains(sb.View(), "fetching") {
		t.Error("expected fetching")
	}
}

func TestStatusBar_Error(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollError, "timeout")
	if !strings.Contains(sb.View(), "error") {
		t.Error("expected error")
	}
}
```

- [ ] **Step 3: Run — verify red**

Run: `go test ./internal/tui/ -v -run "TestHeader|TestStatusBar"`
Expected: compilation error

- [ ] **Step 4: Implement header.go**

```go
package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

type Header struct {
	owner string
	repo  string
	width int
}

func NewHeader(owner, repo string, width int) Header {
	return Header{owner: owner, repo: repo, width: width}
}

func (h Header) SetWidth(w int) Header {
	h.width = w
	return h
}

func (h Header) View() string {
	title := fmt.Sprintf(" gh-ekg --- %s/%s", h.owner, h.repo)
	style := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Background(ColorBackground).
		Width(h.width)
	remaining := h.width - len(title)
	if remaining > 0 {
		title += " " + strings.Repeat("-", remaining-1)
	}
	return style.Render(title)
}
```

- [ ] **Step 5: Implement statusbar.go**

```go
package tui

import (
	"fmt"

	"charm.land/lipgloss/v2"
)

type PollStatus int

const (
	PollIdle PollStatus = iota
	PollFetching
	PollError
)

type StatusBar struct {
	owner  string
	repo   string
	width  int
	status PollStatus
	errMsg string
}

func NewStatusBar(owner, repo string, width int) StatusBar {
	return StatusBar{owner: owner, repo: repo, width: width}
}

func (sb *StatusBar) SetStatus(s PollStatus, errMsg string) {
	sb.status = s
	sb.errMsg = errMsg
}

func (sb *StatusBar) SetWidth(w int) {
	sb.width = w
}

func (sb StatusBar) View() string {
	var indicator string
	var color lipgloss.Color
	switch sb.status {
	case PollIdle:
		indicator = "idle"
		color = ColorSuccess
	case PollFetching:
		indicator = "fetching"
		color = ColorRunning
	case PollError:
		indicator = fmt.Sprintf("error: %s", sb.errMsg)
		color = ColorFailure
	}

	text := fmt.Sprintf("--- gh-ekg ---- %s/%s ---- %s ---", sb.owner, sb.repo, indicator)

	style := lipgloss.NewStyle().
		Foreground(color).
		Background(ColorBackground).
		Width(sb.width)

	return style.Render(text)
}
```

- [ ] **Step 6: Run — verify green**

Run: `go test ./internal/tui/ -v -run "TestHeader|TestStatusBar"`
Expected: all PASS

- [ ] **Step 7: Commit**

```bash
git add internal/tui/header.go internal/tui/header_test.go internal/tui/statusbar.go internal/tui/statusbar_test.go
git commit -m "feat: TUI header and status bar"
```

---

### Task 14: TUI root model — two-pane layout

**Files:**
- Create: `internal/tui/app.go`
- Test: `internal/tui/app_test.go`

- [ ] **Step 1: Write failing tests**

```go
package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func newTestApp(t *testing.T, workflows []store.Workflow, runs []store.Run) *App {
	t.Helper()
	return &App{
		owner:       "owner",
		repo:        "repo",
		width:       80,
		height:      24,
		focusedPane: PaneWorkflows,
		workflows:   workflows,
		runs:        runs,
		header:      NewHeader("owner", "repo", 80),
		statusBar:   NewStatusBar("owner", "repo", 80),
	}
}

func TestApp_InitialFocus(t *testing.T) {
	app := newTestApp(t, nil, nil)
	if app.focusedPane != PaneWorkflows {
		t.Error("initial focus should be workflows")
	}
}

func TestApp_WorkflowNavigation(t *testing.T) {
	wfs := []store.Workflow{
		{GithubID: 1, Name: "A"},
		{GithubID: 2, Name: "B"},
		{GithubID: 3, Name: "C"},
	}
	app := newTestApp(t, wfs, nil)

	m, _ := app.Update(tea.KeyPressMsg{})
	// Navigate down with j — exact KeyPressMsg construction depends on v2 API
	// Adjust at implementation time
	_ = m
}

func TestApp_EnterFocusesRuns(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 100, Name: "CI"}}
	app := newTestApp(t, wfs, nil)
	// Press Enter
	// Assert focusedPane == PaneRuns
}

func TestApp_EscReturns(t *testing.T) {
	app := newTestApp(t, nil, nil)
	app.focusedPane = PaneRuns
	// Press Esc
	// Assert focusedPane == PaneWorkflows
}

func TestApp_QuitKey(t *testing.T) {
	app := newTestApp(t, nil, nil)
	// Press q
	// Assert cmd == tea.Quit
}
```

Note: Exact `tea.KeyPressMsg` construction depends on Bubble Tea v2 API. The test structure is right — key matching uses `msg.String()` which returns `"j"`, `"k"`, `"enter"`, `"esc"`, `"q"`. Adjust struct initialization at implementation time.

- [ ] **Step 2: Run — verify red**

Run: `go test ./internal/tui/ -v -run TestApp`
Expected: compilation error

- [ ] **Step 3: Implement app.go**

```go
package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type Pane int

const (
	PaneWorkflows Pane = iota
	PaneRuns
)

type App struct {
	store   *store.Store
	repoID  int64
	owner   string
	repo    string

	refreshCh chan<- struct{}
	pollCh    <-chan poller.PollResult

	focusedPane    Pane
	workflowCursor int
	runCursor      int
	workflows      []store.Workflow
	runs           []store.Run
	selectedWfID   int64

	header    Header
	statusBar StatusBar

	width  int
	height int
}

func NewApp(st *store.Store, owner, repo string, repoID int64,
	refreshCh chan<- struct{}, pollCh <-chan poller.PollResult) *App {
	return &App{
		store:     st,
		repoID:    repoID,
		owner:     owner,
		repo:      repo,
		refreshCh: refreshCh,
		pollCh:    pollCh,
		header:    NewHeader(owner, repo, 80),
		statusBar: NewStatusBar(owner, repo, 80),
	}
}

func (a *App) Init() tea.Cmd {
	return tea.Batch(a.loadWorkflows, a.waitForPoll)
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.header = a.header.SetWidth(a.width)
		a.statusBar.SetWidth(a.width)
		return a, nil

	case tea.KeyPressMsg:
		return a.handleKey(msg)

	case WorkflowsLoadedMsg:
		a.workflows = msg.Workflows
		if len(a.workflows) > 0 && a.selectedWfID == 0 {
			a.selectedWfID = a.workflows[0].GithubID
			return a, a.loadRuns
		}
		return a, nil

	case RunsLoadedMsg:
		a.runs = msg.Runs
		a.runCursor = 0
		return a, nil

	case PollCompleteMsg:
		if msg.Result.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Result.Error.Error())
		} else {
			a.statusBar.SetStatus(PollIdle, "")
		}
		return a, tea.Batch(a.loadWorkflows, a.waitForPoll)
	}

	return a, nil
}

func (a *App) handleKey(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "q", "ctrl+c":
		return a, tea.Quit
	case "r":
		a.statusBar.SetStatus(PollFetching, "")
		if a.refreshCh != nil {
			select {
			case a.refreshCh <- struct{}{}:
			default:
			}
		}
		return a, nil
	}

	switch a.focusedPane {
	case PaneWorkflows:
		return a.handleWorkflowKeys(key)
	case PaneRuns:
		return a.handleRunKeys(key)
	}
	return a, nil
}

func (a *App) handleWorkflowKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		if a.workflowCursor < len(a.workflows)-1 {
			a.workflowCursor++
			a.selectedWfID = a.workflows[a.workflowCursor].GithubID
			return a, a.loadRuns
		}
	case "k", "up":
		if a.workflowCursor > 0 {
			a.workflowCursor--
			a.selectedWfID = a.workflows[a.workflowCursor].GithubID
			return a, a.loadRuns
		}
	case "enter":
		if len(a.workflows) > 0 {
			a.focusedPane = PaneRuns
			a.runCursor = 0
		}
	}
	return a, nil
}

func (a *App) handleRunKeys(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "j", "down":
		if a.runCursor < len(a.runs)-1 {
			a.runCursor++
		}
	case "k", "up":
		if a.runCursor > 0 {
			a.runCursor--
		}
	case "esc":
		a.focusedPane = PaneWorkflows
	}
	return a, nil
}

func (a *App) View() tea.View {
	if a.width == 0 {
		return tea.NewView("loading...")
	}

	headerView := a.header.View()
	statusView := a.statusBar.View()
	contentHeight := a.height - lipgloss.Height(headerView) - lipgloss.Height(statusView)

	wfWidth := a.width * 30 / 100
	runWidth := a.width - wfWidth

	wfPane := a.renderWorkflows(wfWidth, contentHeight)
	runPane := a.renderRuns(runWidth, contentHeight)
	content := lipgloss.JoinHorizontal(lipgloss.Top, wfPane, runPane)
	full := lipgloss.JoinVertical(lipgloss.Left, headerView, content, statusView)

	view := tea.NewView(full)
	view.AltScreen = true
	return view
}

func (a *App) renderWorkflows(width, height int) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(" Workflows"))
	b.WriteString("\n")

	for i, wf := range a.workflows {
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(ColorSecondary)
		if i == a.workflowCursor {
			cursor = "> "
			if a.focusedPane == PaneWorkflows {
				style = lipgloss.NewStyle().Foreground(ColorSelected).Bold(true)
			}
		}
		b.WriteString(style.Render(cursor + wf.Name))
		b.WriteString("\n")
	}

	return lipgloss.NewStyle().Width(width).Height(height).
		BorderRight(true).BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ColorBorder).Render(b.String())
}

func (a *App) renderRuns(width, height int) string {
	var b strings.Builder
	b.WriteString(lipgloss.NewStyle().Bold(true).Foreground(ColorPrimary).Render(" Runs"))
	b.WriteString("\n")

	if len(a.runs) == 0 {
		b.WriteString(lipgloss.NewStyle().Foreground(ColorSecondary).Render("  No runs"))
		b.WriteString("\n")
	}

	for i, r := range a.runs {
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(ColorSecondary)
		if i == a.runCursor && a.focusedPane == PaneRuns {
			cursor = "> "
			style = lipgloss.NewStyle().Foreground(ColorSelected).Bold(true)
		}

		glyph := StatusGlyph(r.Status, r.Conclusion)
		glyphStyle := lipgloss.NewStyle().Foreground(StatusColor(r.Status, r.Conclusion))
		dur := FormatDuration(r.DurationMs)

		line := fmt.Sprintf("%s%s  #%-4d %-8s %-12s %-8s %s",
			cursor, glyphStyle.Render(glyph), r.RunNumber, r.Event, r.HeadBranch, dur, r.Actor)
		b.WriteString(style.Render(line))
		b.WriteString("\n")
	}

	return lipgloss.NewStyle().Width(width).Height(height).Padding(0, 1).Render(b.String())
}

func (a *App) loadWorkflows() tea.Msg {
	if a.store == nil {
		return WorkflowsLoadedMsg{}
	}
	workflows, _ := a.store.ListWorkflows(a.repoID)
	return WorkflowsLoadedMsg{Workflows: workflows}
}

func (a *App) loadRuns() tea.Msg {
	if a.store == nil || a.selectedWfID == 0 {
		return RunsLoadedMsg{}
	}
	runs, _ := a.store.ListRuns(a.selectedWfID)
	return RunsLoadedMsg{Runs: runs}
}

func (a *App) waitForPoll() tea.Msg {
	if a.pollCh == nil {
		return nil
	}
	result := <-a.pollCh
	return PollCompleteMsg{Result: result}
}
```

- [ ] **Step 4: Run — verify green**

Run: `go test ./internal/tui/ -v -run TestApp`
Expected: all PASS

- [ ] **Step 5: Commit**

```bash
git add internal/tui/app.go internal/tui/app_test.go
git commit -m "feat: two-pane TUI with workflow/run navigation"
```

---

### Task 15: Main entry point — wire everything

**Files:**
- Modify: `main.go`

- [ ] **Step 1: Implement run() function**

```go
package main

import (
	"context"
	"flag"
	"fmt"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/preflight"
	"github.com/jackmcpickle/gh-ekg/internal/store"
	"github.com/jackmcpickle/gh-ekg/internal/tui"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	repoFlag := flag.String("repo", "", "owner/repo (default: detect from git remote)")
	flag.Parse()

	runner := preflight.ExecRunner{}
	if err := preflight.CheckGHInstalled(runner); err != nil {
		return err
	}
	if err := preflight.CheckGHAuth(runner); err != nil {
		return err
	}

	owner, repo, err := preflight.DetectRepo(*repoFlag)
	if err != nil {
		return fmt.Errorf("cannot detect repo: %w\n\nUse: gh ekg --repo owner/name", err)
	}

	dataDir, err := preflight.ResolveDataDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return err
	}

	st, err := store.New(preflight.DBPath(dataDir, owner, repo))
	if err != nil {
		return err
	}
	defer st.Close()

	client, err := github.NewGHClient()
	if err != nil {
		return err
	}

	repoID, err := st.UpsertRepo(owner, repo)
	if err != nil {
		return err
	}

	refreshCh := make(chan struct{}, 1)
	resultCh := make(chan poller.PollResult, 1)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	p := poller.New(client, st, owner, repo, repoID)
	go p.Run(ctx, refreshCh, resultCh)

	refreshCh <- struct{}{}
	<-resultCh

	app := tui.NewApp(st, owner, repo, repoID, refreshCh, resultCh)
	_, err = tea.NewProgram(app).Run()
	return err
}
```

- [ ] **Step 2: Build**

Run: `go build -o gh-ekg .`
Expected: binary created

- [ ] **Step 3: Smoke test**

Run `./gh-ekg` from a repo with GitHub Actions. Verify:
1. Workflows listed on left
2. Runs for selected workflow on right
3. `j/k` navigate, `Enter` focuses runs, `Esc` returns
4. `r` triggers refresh, status bar updates
5. `q` exits

- [ ] **Step 4: Commit**

```bash
git add main.go
git commit -m "feat: wire main with preflight, store, poller, TUI"
```

---

### Task 16: Full test suite + cleanup

- [ ] **Step 1: Run all tests**

Run: `go test ./... -v`
Expected: all PASS

- [ ] **Step 2: Run vet**

Run: `go vet ./...`
Expected: clean

- [ ] **Step 3: Build final binary**

Run: `go build -o gh-ekg .`
Expected: success

- [ ] **Step 4: End-to-end smoke test**

From a GitHub repo: `./gh-ekg` — navigate all screens, refresh, quit. Verify SQLite DB created at `~/.local/share/gh-ekg/<owner>-<repo>.db`.

- [ ] **Step 5: Commit any fixes**

```bash
git add -A
git commit -m "fix: integration cleanup"
```

---

## Verification

1. `go test ./... -v` — all pass
2. `go build -o gh-ekg .` — binary produced
3. `./gh-ekg` from a GitHub repo:
   - Preflight catches missing gh/auth with clear messages
   - Workflows pane lists workflows
   - Runs pane shows runs for selected workflow, most recent first
   - `j/k/Enter/Esc` navigation works
   - `r` refreshes, `q` quits
   - DB created at `~/.local/share/gh-ekg/<owner>-<repo>.db`
4. `gh extension install .` then `gh ekg` works

---

## Unresolved questions

- `charm.land/bubbletea/v2` or `github.com/charmbracelet/bubbletea/v2`? Vanity domain may not resolve yet
- `tea.KeyPressMsg` exact fields? Plan uses `.String()` matching — need to verify struct construction for tests
- `modernc.org/sqlite` — does `?mode=ro` work for reader handle? Alternative: same DSN, rely on MaxOpenConns
- `go-gh/v2` `RESTClient.Get` exact signature? `Get(path, &resp)` or different?
- Module path `github.com/jackmcpickle/gh-ekg` — what GitHub org for gh extension?
