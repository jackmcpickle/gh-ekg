# gh-ekg Implementation Design

Supplements SCOPE.md with concrete implementation decisions, package boundaries, API surfaces, and visual design. SCOPE.md remains the source of truth for *what* to build; this doc covers *how*.

---

## Tech Stack

| Component | Choice |
|-----------|--------|
| Language | Go |
| TUI framework | Bubble Tea v2 + Lipgloss + Bubbles |
| GitHub API | go-gh v2 (`github.com/cli/go-gh/v2`) |
| SQLite driver | modernc.org/sqlite (pure Go, CGo-free) |
| Charts | NimbleMarkets/ntcharts (Bubble Tea native) |
| Distribution | gh extension (`gh extension install`, invoked as `gh ekg`) |

---

## 1. Package Structure

```
gh-ekg/
├── main.go                          # preflight, init DB, start poller, run TUI
├── go.mod
├── internal/
│   ├── github/
│   │   ├── client.go                # REST client wrapping go-gh
│   │   └── types.go                 # API response types
│   ├── store/
│   │   ├── store.go                 # Store struct, CRUD methods
│   │   ├── migrations.go            # Migration runner
│   │   └── migrations/
│   │       └── 001_initial.sql
│   ├── poller/
│   │   └── poller.go                # Background fetcher, adaptive cadence
│   └── tui/
│       ├── app.go                   # Root model (router), global keys
│       ├── dashboard.go             # Category tile grid (landing screen)
│       ├── branches.go              # Branch tile grid (drill-down from category)
│       ├── runs.go                  # Run list (terrain rows) + event filter
│       ├── detail.go                # Run detail (jobs/steps)
│       ├── trend.go                 # Trend chart (ntcharts)
│       ├── logs.go                  # Log viewer (viewport)
│       ├── dispatch.go              # Dispatch form (dynamic inputs)
│       ├── tiles.go                 # Shared tile rendering (hearts, borders, grid layout)
│       ├── theme.go                 # BotW color palette, styles
│       ├── statusbar.go             # Bottom bar: poll state, DB size, rate limit
│       ├── header.go                # Top bar: breadcrumb + branding
│       └── messages.go              # Shared message types
```

**Dependency direction:**
- `github` → knows nothing else
- `store` → knows nothing else
- `poller` → depends on `github` + `store`
- `tui` → depends on `store` (reads) + `github` (actuation)
- Poller ↔ TUI communicate via channels, no import coupling

---

## 2. Visual Design — BotW Aesthetic

### Color Palette

Inspired by Breath of the Wild's clean, soft UI.

| Element | Color | Hex |
|---------|-------|-----|
| Background | Deep slate | `#1b2838` |
| Tile border (idle) | Soft blue-gray | `#6b8fa3` |
| Tile border (selected) | Sheikah blue | `#5ba4cf` |
| Tile border (active run) | Warm amber | `#f5a623` / `#c47f17` (pulse pair) |
| Hearts (full) | Coral red | `#e85d75` |
| Hearts (empty) | Dim gray | `#4a5568` |
| Success | Sage green | `#7fb685` |
| Failure | Soft red | `#e06c75` |
| Running | Amber | `#f5a623` |
| Primary text | Off-white parchment | `#e8e1d5` |
| Secondary text | Muted blue | `#8ba4b8` |
| Row bg (success) | Faint green tint | `#1b2e28` |
| Row bg (failure) | Faint red tint | `#2e1b1b` |
| Row bg (running) | Faint amber tint | `#2e2818` |

### Typography & Borders

- Selected tiles: double-line box drawing (`╔═╗║╚═╝`) + Sheikah blue
- Unselected tiles: single-line box drawing (`┌─┐│└─┘`) + soft blue-gray
- Active tiles: amber border with color pulse animation (1s tick, alternates `#f5a623` / `#c47f17`)
- Active tile spinner: cycles `⟳ ◐ ◑ ◒ ◓`
- Heart characters: `♥` (full) `♡` (empty)

### Header (always visible, top)

```
♥ gh-ekg ─── owner/repo ─── PR Checks > main
```

Breadcrumb updates on navigation. `♥` is the home icon. `Esc` walks back through levels.

### Status Bar (always visible, bottom)

```
─── ♥ gh-ekg ──── repo: owner/name ──── ● 10s ──── 4.2MB ──── 4832/5000 ───
```

`●` color: green (healthy), amber (active runs), red (rate limited/error).

---

## 3. Navigation & Screens

### Flow

```
Dashboard (category tiles) → Branch tiles → Terrain run rows → Detail panel → Trend/Logs
```

Tiles for top two levels, styled lists/panels below.

### Screen Enum

```go
type Screen int
const (
    ScreenDashboard Screen = iota  // category tiles
    ScreenBranches                 // branch tiles within a category
    ScreenRuns                     // terrain run rows
    ScreenDetail                   // run detail (jobs/steps)
    ScreenTrend                    // duration chart
    ScreenLogs                     // log viewer
    ScreenDispatch                 // dispatch form
)
```

### Root Model

```go
type App struct {
    screen    Screen
    store     *store.Store
    client    *github.Client
    pollCh    <-chan PollComplete
    boostCh   chan<- BoostRequest
    repoID    int64
    owner     string
    repo      string
    header    Header
    statusBar StatusBar

    dashboard  Dashboard
    branches   BranchView
    runs       RunList
    detail     RunDetail
    trend      TrendView
    logs       LogViewer
    dispatch   DispatchForm
}
```

### Keyboard Navigation

**Global:** `q` quit, `r` refresh, `Esc` back one level

**Tile grids (Dashboard, Branches):**
- Arrow keys / `h j k l` for 2D grid navigation
- `Enter` on healthy tile: drill into next level
- `Enter` on failed tile: jump directly to failing step's logs (§4)
- `Tab` linear cycle (accessibility)

**Run list:** `j/k` or arrows for row selection, `Enter` on failed row: jump to failing step logs, `Enter` on pass/running: drill to detail, `/` event filter

**Detail:** `t` trend, `l` logs, `R` rerun, `c` cancel, `d` dispatch

---

## 4. Error Bubbling & Jump-to-Failure

The killer UX feature: surface the failing step name at every navigation level, and let `Enter` jump directly to that step's logs — skipping all intermediate screens.

### How it works

The poller already fetches jobs+steps for failed/in-progress runs. When a run has `conclusion=failure`, the store can identify the first failing step (ordered by step number within the first failing job). This `FailureInfo{RunID, RunNumber, WorkflowName, JobName, StepName}` is returned alongside health/summary queries.

### Error display per level

**Dashboard tile** — shows first failure from latest failed run:
```
┌── PR Checks ─────────┐
│  ♥♥♥♥♥♥♥♡♡♡          │
│  CI, Lint             │
│  ✗ #481 test ── FAIL  │  ← failing step surfaced
│  feature/auth  28m    │
└───────────────────────┘
```

**Branch tile** — shows failing step per workflow:
```
┌── feature/auth ──────┐
│  ♥♥♥♥♡♡♡♡♡♡         │
│  CI: ✗ test          │  ← which step broke
│  Lint: ✓             │
│  28m ago              │
└──────────────────────┘
```

**Terrain run row** — failing step name inline:
```
  ✗  #481   CI    pr    feature/auth    jack    1m58s    ✗ test    28m ago
```

### Jump-to-failure navigation

`Enter` on any failed item at any level jumps directly to that step's log viewer. The breadcrumb fills in all intermediate levels (so `Esc` walks back normally), but the user never has to manually click through run → job → step → logs.

Implementation: when `Enter` is pressed on a failed tile/row, emit `JumpToFailure{RunID, JobID, StepName}` instead of the normal `NavigateTo*` message. The router sets up the full breadcrumb stack (dashboard → category → branch → run → detail → logs) but renders the logs screen immediately.

### Multiple failures

When a run has multiple failing steps, the tile/row shows the first failure only. The detail screen (reached via `Esc` from the jumped-to logs) shows all failures. No cycling — the detail screen is the right place for multi-failure triage.

### Store query

```go
LatestFailure(repoID int64, events []string) (*FailureInfo, error)
BranchFailures(repoID int64, branch string, events []string) ([]FailureInfo, error)
```

```sql
SELECT r.github_id, r.run_number, w.name as workflow_name,
       j.name as job_name, s.name as step_name
FROM step s
JOIN job j ON s.job_id = j.github_id
JOIN run r ON j.run_id = r.github_id
JOIN workflow w ON r.workflow_id = w.github_id
WHERE r.repo_id = ? AND r.event IN (?) AND r.conclusion = 'failure'
  AND s.conclusion = 'failure'
ORDER BY r.created_at DESC, j.github_id ASC, s.number ASC
LIMIT 1
```

---

## 5. Dashboard Screen (Category Tiles)

### Auto-categorization

Workflows grouped by their most frequent trigger event:

| Category | Trigger events |
|----------|---------------|
| PR Checks | `pull_request`, `pull_request_target` |
| Recurring | `schedule` |
| Deployments | `push` to default/release branches, `release` |
| Manual | `workflow_dispatch` |

A workflow with mixed triggers is placed by its most common recent trigger. If a category has no workflows, it's hidden.

### Category Tile Layout

Healthy state:
```
┌── PR Checks ─────────┐
│  ♥♥♥♥♥♥♥♥♥♥          │
│  CI, Lint             │
│  2 workflows          │
│  Last: ✓ 12m ago     │
└───────────────────────┘
```

Failed state (Enter jumps to failing step logs):
```
┌── PR Checks ─────────┐
│  ♥♥♥♥♥♥♥♡♡♡          │
│  CI, Lint             │
│  ✗ #481 test ── FAIL  │
│  feature/auth  28m    │
└───────────────────────┘
```

Active state (animated):
```
╔══ PR Checks ══ ⟳ ════╗     ← amber border, pulsing
║  ♥♥♥♥♥♥♥♥♥♡          ║
║  CI, Lint             ║
║  ⟳ #483 running 1m02s ║
║  feature/auth         ║
╚═══════════════════════╝
```

### Health Calculation

10 hearts = last 10 trigger events for the category. An event is healthy if all workflows in the category passed for that event. Aggregate across workflows.

### Responsive Grid

- Min tile width: 24 chars
- 4 cols at 100+ terminal width, 3 at 80+, 2 at 60+, 1 below 60
- Tiles with no recent runs: dimmed but visible

---

## 6. Branch Tiles Screen

Drill into a category → see branch-level tiles. Enter on a failed branch tile jumps to that branch's failing step logs.

```
┌── feature/auth ──────┐  ┌── main ───────────┐
│  ♥♥♥♥♡♡♡♡♡♡         │  │  ♥♥♥♥♥♥♥♥♥♥      │
│  CI: ✗ test          │  │  CI: ✓  Lint: ✓   │
│  Lint: ✓             │  │  Last: 1h ago      │
│  28m ago              │  │  8 runs today      │
└──────────────────────┘  └────────────────────┘
```

Hearts = last 10 runs for this branch within the category's workflows. Per-workflow status shows the failing step name (not just ✗). Same grid reflow rules as dashboard.

---

## 7. Run List Screen (Terrain Rows)

Full-width rows with background tinted by status. "Flat terrain" feel. Failed rows show the failing step name — Enter jumps directly to that step's logs.

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ✓  #482   CI    push    main    jack    2m14s              12m ago
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ✗  #481   CI    pr      feature/auth    jack    1m58s    ✗ test    28m ago
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  ⟳  #480   CI    push    main    bot     running            just now
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

- Row bg: faint green (success), faint red (failure), faint amber (running)
- Selected row: Sheikah blue highlight
- `/` toggles event filter (pr / schedule / dispatch / push / all)
- Columns: status glyph, run#, workflow, event, branch, actor, duration, failing step (if failed), age
- Enter on failed row: jump-to-failure (§4). Enter on passing/running row: drill to detail.

---

## 8. Data Layer (SQLite)

### Schema additions to SCOPE.md

```sql
CREATE TABLE schema_version (
  version    INTEGER PRIMARY KEY,
  applied_at TEXT NOT NULL DEFAULT (datetime('now'))
);
```

ETag tracking:
```sql
ALTER TABLE repo ADD COLUMN etag TEXT;
```

### Pragmas (both handles)

```sql
PRAGMA journal_mode = WAL;
PRAGMA synchronous = NORMAL;
PRAGMA busy_timeout = 5000;
PRAGMA foreign_keys = ON;
PRAGMA cache_size = -2000;
```

### Dual-handle pattern

```go
type Store struct {
    writer *sql.DB  // MaxOpenConns=1
    reader *sql.DB  // MaxOpenConns=4
}
```

### Store API

**Write path (poller):**
- `UpsertRepo(owner, name string) (int64, error)`
- `UpsertWorkflow(w *github.Workflow) error`
- `UpsertRun(r *github.Run) error`
- `UpsertJobs(jobs []github.Job) error`
- `UpsertSteps(steps []github.Step) error`
- `CacheRunLog(runID int64, payload []byte) error`

**Read path (TUI):**
- `ListWorkflows(repoID int64) ([]Workflow, error)`
- `ListRuns(workflowID int64, opts RunFilter) ([]Run, error)`
- `ListRunsByCategory(repoID int64, events []string) ([]Run, error)`
- `ListBranchesForCategory(repoID int64, events []string) ([]BranchSummary, error)`
- `CategoryHealth(repoID int64, events []string, limit int) ([]HealthPoint, error)`
- `BranchHealth(repoID int64, branch string, events []string, limit int) ([]HealthPoint, error)`
- `GetRun(runID int64) (*Run, error)`
- `ListJobs(runID int64) ([]Job, error)`
- `ListSteps(jobID int64) ([]Step, error)`
- `GetRunLog(runID int64) ([]byte, bool, error)`
- `TrendData(workflowID int64, name string, level TrendLevel, limit int) ([]TrendPoint, error)`
- `ActiveRunCount(repoID int64) (int, error)`
- `DBSize() (int64, error)`
- `LatestFailure(repoID int64, events []string) (*FailureInfo, error)`
- `BranchFailures(repoID int64, branch string, events []string) ([]FailureInfo, error)`

**Maintenance:**
- `CullOlderThan(days int, logsOnly bool) (int, error)`

### Migration runner

On startup: read `schema_version`, run unapplied `migrations/*.sql` in order, each in a transaction.

### Data directory

`$XDG_DATA_HOME/gh-ekg/` (defaults to `~/.local/share/gh-ekg/`). DB file: `<owner>-<repo>.db`.

---

## 9. GitHub Client

Wraps go-gh v2 REST client.

```go
type Client struct {
    rest *api.RESTClient
}

func NewClient() (*Client, error)

// Read
func (c *Client) ListRuns(owner, repo string, page int) ([]Run, error)
func (c *Client) ListJobs(owner, repo string, runID int64) ([]Job, error)
func (c *Client) ListWorkflows(owner, repo string) ([]Workflow, error)
func (c *Client) DownloadRunLog(owner, repo string, runID int64) ([]byte, error)

// Actuation
func (c *Client) RerunRun(owner, repo string, runID int64, failedOnly bool) error
func (c *Client) CancelRun(owner, repo string, runID int64) error
func (c *Client) DispatchWorkflow(owner, repo string, workflowID int64, ref string, inputs map[string]string) error
func (c *Client) GetWorkflowFile(owner, repo, path string) ([]byte, error)

// Rate limit
func (c *Client) RateLimit() (remaining int, resetAt time.Time, err error)
```

403 on actuation → "Missing `workflow` scope — run `gh auth refresh -s workflow`".

---

## 10. Poller

### Lifecycle

```
main.go creates Poller{client, store, signalCh, boostCh}
main.go calls poller.Run(ctx) in a goroutine
ctx cancel → clean stop
```

### Adaptive cadence

- Active (>=1 in_progress/queued run): 10s
- Idle (all terminal): 60s
- Rate limited (remaining < 10): 120s

### Each tick

1. Fetch runs list (page 1, 30 runs)
2. Upsert to SQLite
3. For in_progress/queued: fetch jobs+steps
4. Adjust ticker based on `ActiveRunCount`
5. Send `PollComplete{Error, ActiveCount, RateRemaining}` on signal channel

### Drill-down boost

TUI sends `BoostRequest{RunID}` → poller fetches that run's jobs/steps immediately.

### Error handling

Network errors: ring buffer (status bar reads), keep previous data, retry next tick. Never crash.

---

## 11. Entry Point Startup Sequence

1. Check `gh` installed (`exec.LookPath("gh")`)
2. `gh auth status` — fail → friendly message + exit
3. Detect repo: parse git remote origin → `owner/repo`. Fall back to `--repo` flag.
4. Resolve data dir, create if needed
5. Open SQLite, run migrations
6. Create `github.Client` via go-gh
7. Start poller goroutine with cancellable context
8. Start Bubble Tea program (blocking)
9. Cancel context → poller stops → close DB

---

## 12. Trend Data

Query pattern (step level):
```sql
SELECT r.run_number, s.duration_ms, r.conclusion
FROM step s
JOIN job j ON s.job_id = j.github_id
JOIN run r ON j.run_id = r.github_id
WHERE r.workflow_id = ? AND s.name = ?
ORDER BY r.created_at DESC
LIMIT ?
```

Returns `[]TrendPoint{RunNumber, DurationMs, Failed}` for ntcharts. Step matching by name; renames start fresh series.

---

## 13. Log Fetching

1. User opens log view → check `run_log` cache
2. Cache miss → `GET /repos/{owner}/{repo}/actions/runs/{id}/logs` → zip
3. Unzip, store per-step text as JSON in `run_log.payload`
4. Display selected step's log in viewport
5. In-progress runs: "Logs available when run completes"

---

## 14. Actuation

- `R` → rerun (prompt: all jobs / failed only)
- `c` → cancel in-progress run
- `d` → dispatch (fetch workflow YAML, parse inputs, render form, submit)

After actuation: `BoostRequest` → immediate re-poll.

---

## 15. Culling

`X` → cull dialog: "Delete runs older than N days? [logs only / everything]"
- Logs only: delete `run_log` where `run.created_at < threshold`
- Everything: cascade `step → job → run → run_log`

---

## 16. Testing Strategy

| Layer | Approach |
|-------|----------|
| `store` | Real SQLite in-memory. Test migrations, upserts, health/trend queries. |
| `github` | Interface the client. Mock in poller tests. |
| `poller` | Mock HTTP server + real SQLite. Verify cadence, error resilience. |
| `tui` | Programmatic `Update()` calls per screen model. Verify navigation, message routing. |

---

## 17. gh Extension Details

- Binary: `gh-ekg`
- Install: `gh extension install owner/gh-ekg`
- Invoke: `gh ekg` or `gh ekg --repo owner/name`
- Release: goreleaser cross-platform binaries → GitHub Releases
