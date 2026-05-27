# GitHub Actions TUI — Design Spec

A local-only terminal app for inspecting, comparing, and controlling GitHub Actions for the repo you're standing in. Built in Go with Bubble Tea, piggybacking on the `gh` CLI for auth, SQLite for history.

---

## 1. Core decisions (settled)

| Decision | Choice |
|---|---|
| Form factor | Local TUI, single user, single repo per session |
| Language / framework | Go + Bubble Tea (Lipgloss, Bubbles) |
| Auth | Piggyback `gh` CLI — no token storage of our own |
| Scope | The repo in the current directory (override with `--repo owner/name`) |
| Storage | Local SQLite |
| Freshness | Background polling, adaptive interval |
| Actuation | Re-run, cancel, dispatch — via keybindings |
| Logs | Lazy — fetched only when a run is opened |
| Retention | Keep everything; user culls manually by age |
| Compare | Trend graph of a workflow/step duration over its past runs |
| Trigger filter | PR / schedule / dispatch / push etc. as a filter dimension |

---

## 2. Auth — the `gh` piggyback

No OAuth app, no device flow, no keychain code. We inherit whatever the user already authenticated.

- **Token:** shell out to `gh auth token` to get a usable token, OR — cleaner — shell out to `gh api ...` directly and let `gh` handle auth, headers, pagination, and rate-limit retry for us.
- **Recommendation:** use `gh api` as the transport for *reads* (it gives you `--paginate` and sane defaults for free), and use the raw token only where you need something `gh` doesn't wrap nicely.
- **Preflight:** on startup, run `gh auth status`. If not logged in, print a friendly message telling the user to run `gh auth login` and exit. Don't try to do auth ourselves.
- **Scopes:** re-run/cancel/dispatch need `repo`/`workflow` scope. If `gh` was authed without them, the actuation API calls will 403 — catch that and surface "your gh login is missing the workflow scope; run `gh auth refresh -s workflow`."

This is why option A wins: zero secret handling on our side. The token never touches our SQLite.

---

## 3. Repo detection

1. Look for `.git` in the current dir (walk up to find the repo root).
2. Read the `origin` remote URL, parse `owner/repo` from it (handle both `git@github.com:owner/repo.git` and `https://github.com/owner/repo.git`).
3. If multiple remotes or `origin` is missing → prompt, or require `--repo`.
4. If no git repo at all → require `--repo owner/name`, otherwise error out.

The resolved `owner/repo` is the session identity and the SQLite partition key.

---

## 4. Polling architecture

A background goroutine polls the GitHub API and writes to SQLite. The TUI reads only from SQLite — never blocks on the network. This keeps the UI responsive and means the DB is the single source of truth on screen.

```
┌──────────────┐     gh api      ┌──────────────┐
│  poller      │ ──────────────> │   GitHub     │
│  (goroutine) │ <────────────── │   Actions    │
└──────┬───────┘                 └──────────────┘
       │ upsert (idempotent on github_id)
       v
┌──────────────┐    reads only   ┌──────────────┐
│   SQLite     │ <────────────── │  Bubble Tea  │
└──────────────┘                 │   UI         │
                                  └──────────────┘
```

### Adaptive cadence

- **Active** (≥1 run `in_progress` or `queued`): poll fast — ~5–10s.
- **Idle** (everything terminal): poll slow — ~60s, or only on manual refresh (`r`).
- **Drill-down boost:** when a run is *open* in the UI and it's still in progress, poll *that run's* jobs/steps each active tick; for terminal runs, fetch once and stop.

### What each tick fetches

- The runs list for the repo (cheap, paginated).
- For in-progress runs only: their jobs + steps (more expensive, so gated on state).
- Logs are **never** fetched on a tick — only on explicit open (see §6).

### Rate limit hygiene

- Use conditional requests / ETags where `gh api` exposes them, or lean on `gh`'s built-in handling.
- Back off on `403 rate limit` and surface remaining quota in a status line.

---

## 5. Data model (SQLite)

Idempotent upserts keyed on GitHub's numeric IDs so re-polls and any future backfill never double-insert.

```sql
-- one row per repo you've ever opened
CREATE TABLE repo (
  id          INTEGER PRIMARY KEY,
  owner       TEXT NOT NULL,
  name        TEXT NOT NULL,
  UNIQUE(owner, name)
);

CREATE TABLE workflow (
  github_id   INTEGER PRIMARY KEY,   -- GitHub's workflow id
  repo_id     INTEGER NOT NULL REFERENCES repo(id),
  name        TEXT NOT NULL,
  path        TEXT,                  -- .github/workflows/ci.yml
  state       TEXT                   -- active / disabled
);

CREATE TABLE run (
  github_id     INTEGER PRIMARY KEY, -- GitHub's run id
  workflow_id   INTEGER NOT NULL REFERENCES workflow(github_id),
  repo_id       INTEGER NOT NULL REFERENCES repo(id),
  run_number    INTEGER,
  event         TEXT,                -- pull_request / schedule / workflow_dispatch / push ...
  status        TEXT,                -- queued / in_progress / completed
  conclusion    TEXT,                -- success / failure / cancelled / null
  head_branch   TEXT,
  head_sha      TEXT,
  actor         TEXT,
  created_at    TEXT,                -- ISO8601
  started_at    TEXT,
  updated_at    TEXT,
  duration_ms   INTEGER              -- computed; the column the trend graph reads
);
CREATE INDEX idx_run_workflow_created ON run(workflow_id, created_at);
CREATE INDEX idx_run_event ON run(event);

CREATE TABLE job (
  github_id   INTEGER PRIMARY KEY,
  run_id      INTEGER NOT NULL REFERENCES run(github_id),
  name        TEXT,
  status      TEXT,
  conclusion  TEXT,
  started_at  TEXT,
  completed_at TEXT,
  duration_ms INTEGER
);
CREATE INDEX idx_job_run ON job(run_id);

CREATE TABLE step (
  id          INTEGER PRIMARY KEY,   -- synthetic; steps have no stable global id
  job_id      INTEGER NOT NULL REFERENCES job(github_id),
  number      INTEGER,
  name        TEXT,
  status      TEXT,
  conclusion  TEXT,
  started_at  TEXT,
  completed_at TEXT,
  duration_ms INTEGER,
  UNIQUE(job_id, number)             -- dedup key for steps
);
CREATE INDEX idx_step_job ON step(job_id);

-- lazy-fetched, cached per run
CREATE TABLE run_log (
  run_id      INTEGER PRIMARY KEY REFERENCES run(github_id),
  fetched_at  TEXT,
  -- option A: store unzipped per-step text in a child table
  -- option B: store the raw zip blob and unzip on read
  payload     BLOB
);
```

Notes:

- `duration_ms` is denormalised onto `run`, `job`, `step` so the trend graph is a cheap indexed query, not a runtime computation across joins.
- Steps have no stable cross-run ID from GitHub, so dedup on `(job_id, step_number)`.
- Trend-over-time matches steps across runs by **name** within the same workflow — so a renamed step starts a fresh series (worth noting in the UI).

---

## 6. Logs — lazy ingest

- Logs are fetched **only** when the user opens a run's log view.
- GitHub serves run logs as a **zip**. Download once, unzip, store per-step text (or store the zip blob and unzip on read — your call; per-step text makes the UI faster, the blob saves space).
- Cache in `run_log`. Subsequent opens read from SQLite.
- In-progress runs: GitHub's full zip isn't available until completion, so for live runs either stream the per-job logs endpoint or just show "logs available on completion" and fetch once it's terminal.

---

## 7. Retention — user-driven culling

No automatic 30-day drop (that was a cloud-cost concern; local disk is cheap). Instead:

- A command / keybinding: `cull` → prompt for an age threshold ("drop runs older than N days").
- Culling deletes `run_log` payloads first (the heavy part) and optionally the run/job/step metadata too — offer "logs only" vs "everything" so the user can keep lightweight history for trends while reclaiming log space.
- Show current DB size in the status bar so the user knows when to cull.

---

## 8. Screens & navigation

```
┌─ Workflows ──────────┐   ┌─ Runs ───────────────────────┐
│ > CI                 │   │ #482  ✓ pull_request  2m14s   │
│   Nightly            │ → │ #481  ✗ pull_request  1m58s   │
│   Deploy             │   │ #480  ✓ schedule      3m02s   │
│   Release            │   │ #479  ⟳ push          running │
└──────────────────────┘   └──────────────────────────────┘
                                        │ enter
                                        v
┌─ Run #482 ───────────────────────────────────────────────┐
│ Jobs:  build ✓ 1m02s   test ✓ 1m10s   lint ✓ 0m02s        │
│ ┌─ Steps (build) ─────────────────────────────────────┐   │
│ │ ✓ Checkout            3s                             │   │
│ │ ✓ Setup Go            8s                             │   │
│ │ ✓ Build              48s   [t] trend  [l] logs       │   │
│ └─────────────────────────────────────────────────────┘   │
└───────────────────────────────────────────────────────────┘
                                        │ t
                                        v
┌─ Trend: "Build" step, last 30 runs ──────────────────────┐
│  60s ┤                          ╭╮                        │
│  40s ┤        ╭╮      ╭─╮      ╭─╯╰─╮   ╭──                │
│  20s ┤╭───────╯╰──────╯ ╰──────╯    ╰───╯                  │
│   0s ┼────────────────────────────────────────────────    │
│      └ #453 ......................................  #482   │
│  red markers = failed runs                                │
└───────────────────────────────────────────────────────────┘
```

- **Pane 1 — Workflows:** every workflow in the repo, with last-run status glyph.
- **Pane 2 — Runs:** runs for the selected workflow. Filterable by trigger event (§9). Shows status, event, duration, branch.
- **Run detail:** jobs as columns/rows, steps for the selected job, each with its conclusion + duration.
- **Trend view:** the headline feature — duration over the last N runs for the selected **workflow**, **job**, or **step**. Failed runs marked. This is `chartjs`-style sparkline territory rendered in the terminal (e.g. via a braille/block plotting lib, or hand-rolled with Lipgloss).

---

## 9. Trigger filtering

`run.event` is the dimension. In the Runs pane, a filter toggle cycles/multi-selects:

- `pull_request`
- `schedule`
- `workflow_dispatch`
- `push`
- *(all)*

Could also **group** the runs list by event rather than just filter — offer both as a view toggle.

---

## 10. Actuation (keybindings)

All via the `gh` token, so GitHub's own repo permissions are enforced naturally — if the user can't re-run on GitHub, the API 403s and we surface it.

| Key | Action | Context |
|---|---|---|
| `R` | Re-run | selected run (offer: all jobs / failed jobs only) |
| `c` | Cancel | selected in-progress run |
| `d` | Dispatch | selected `workflow_dispatch`-enabled workflow (prompt for inputs + ref) |
| `r` | Manual refresh | anywhere |
| `t` | Trend | selected workflow/job/step |
| `l` | Logs | selected run/job (lazy fetch) |
| `/` | Filter by trigger | Runs pane |
| `enter` | Drill in | any list |
| `esc` | Back | any detail |
| `q` | Quit | anywhere |

- **Dispatch** needs to read the workflow's `workflow_dispatch.inputs` to build a prompt form. Bubbles `textinput` per input.
- After any actuation, optimistically bump the poller to **active** cadence so the UI reflects the new run quickly.

---

## 11. Build order (suggested)

1. **Skeleton:** `gh auth status` preflight, repo detection, SQLite schema + migrations.
2. **Read path:** poller fetches runs list → SQLite → Workflows/Runs panes render. Manual refresh only.
3. **Adaptive polling:** add the active/idle cadence + drill-down boost.
4. **Drill-down:** jobs/steps for a run.
5. **Trend view:** the duration graph — the differentiating feature.
6. **Lazy logs:** zip fetch + unzip + cache + viewer.
7. **Actuation:** re-run, cancel, dispatch.
8. **Trigger filter/group** + **cull** command + DB-size status bar.

Ship after step 5 is genuinely useful; 6–8 are the polish that make it daily-driver.

---

## 12. Open considerations (not blockers)

- **Step→step matching across runs by name** breaks on renames — acceptable, just flag it in the trend view.
- **Terminal graph rendering** — pick a plotting approach early (braille lib like `guptarohit/asciigraph`, or a custom Lipgloss bar renderer). The trend view leans on it heavily.
- **`gh` not installed** — detect and tell the user, same as not-authed.
- **Monorepo with many workflows** — Workflows pane may need its own scroll/filter; cheap to add.
