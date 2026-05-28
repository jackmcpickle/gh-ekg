# gh-ekg

Local GitHub Actions TUI with health hearts.

<!-- TODO: Add screenshot -->

## Install

```
gh extension install jackmcpickle/gh-ekg
```

Or download a binary from [Releases](https://github.com/jackmcpickle/gh-ekg/releases).

## Usage

```
gh ekg                        # auto-detect repo from cwd
gh ekg --repo owner/name      # explicit repo
gh ekg --version              # print version
```

Requires `gh` CLI installed and authenticated (`gh auth login`).

## Navigation

The TUI has five screens you drill through:

1. **Dashboard** — category tiles (PR Checks, Recurring, Deployments, Manual) with health hearts showing recent run outcomes. Failed items jump straight to logs on Enter.
2. **Branches** — per-branch tiles showing workflow status for the selected category.
3. **Terrain** — full-width run rows with status coloring. Filter by event with `/`.
4. **Detail** — jobs and steps for a selected run. Rerun, cancel, or view logs from here.
5. **Logs** — step-level log viewer for a completed run.

**Trend** overlays an ASCII duration chart (`t`) from Terrain or Detail, and returns on Esc.

## Keybindings

| Key | Action |
|-----|--------|
| `j` / `k` or up/down arrows | Navigate rows |
| `h` / `l` or left/right arrows | Navigate grid columns |
| `Enter` | Drill in (failed items jump straight to logs) |
| `Esc` | Back one level |
| `r` | Refresh (trigger poll) |
| `t` | Trend chart for current workflow |
| `l` | View logs (from Detail) |
| `R` | Rerun — prompts `a`ll or `f`ailed |
| `c` | Cancel in-progress run |
| `d` | Dispatch workflow |
| `/` | Cycle event filter (all / pull_request / schedule / workflow_dispatch / push) |
| `X` | Cull old runs/logs |
| `q` | Quit |

## Architecture

- Background poller writes GitHub API data to a per-repo SQLite database.
- TUI reads from SQLite — it never blocks on network in the render path.
- Auth piggybacks the `gh` CLI token; no separate credentials needed.
- Pure Go, no CGO (uses `modernc.org/sqlite`).

## Development

```
go build && ./gh-ekg
go test ./...
```

## License

TODO
