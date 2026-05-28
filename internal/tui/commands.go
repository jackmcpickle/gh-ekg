package tui

import (
	"fmt"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jackmcpickle/gh-ekg/internal/logparse"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// loadWorkflows is a tea.Cmd that reads workflows from the store.
func (a *App) loadWorkflows() tea.Msg {
	if a.store == nil {
		return WorkflowsLoadedMsg{}
	}
	wfs, _ := a.store.ListWorkflows(a.repoID)
	return WorkflowsLoadedMsg{Workflows: wfs}
}

// loadRuns is a tea.Cmd that reads runs from the store.
func (a *App) loadRuns() tea.Msg {
	if a.store == nil || a.selectedWfID == 0 {
		return RunsLoadedMsg{}
	}
	runs, _ := a.store.ListRunsFiltered(a.selectedWfID, a.eventFilter)
	return RunsLoadedMsg{Runs: runs}
}

// loadJobs is a tea.Cmd that reads jobs for the selected run.
func (a *App) loadJobs() tea.Msg {
	if a.store == nil || a.selectedRun.GithubID == 0 {
		return JobsLoadedMsg{}
	}
	jobs, _ := a.store.ListJobs(a.selectedRun.GithubID)
	return JobsLoadedMsg{Jobs: jobs}
}

// loadSteps is a tea.Cmd that reads steps for the selected job.
func (a *App) loadSteps() tea.Msg {
	if a.store == nil || len(a.jobs) == 0 {
		return StepsLoadedMsg{}
	}
	steps, _ := a.store.ListSteps(a.jobs[a.jobCursor].GithubID)
	return StepsLoadedMsg{Steps: steps}
}

func (a *App) loadTrendData() tea.Msg {
	if a.store == nil || a.selectedWfID == 0 {
		return TrendDataMsg{}
	}
	var title string
	for _, w := range a.workflows {
		if w.GithubID == a.selectedWfID {
			title = w.Name
			break
		}
	}
	points, _ := a.store.TrendData(a.selectedWfID, 30)
	return TrendDataMsg{Points: points, Title: " " + title + " — Duration Trend"}
}

func (a *App) loadDBSize() tea.Msg {
	if a.store == nil {
		return DBSizeMsg{}
	}
	size, _ := a.store.DBSize()
	return DBSizeMsg{Size: size}
}

func (a *App) executeCull() tea.Msg {
	if a.store == nil {
		return CullResultMsg{Error: fmt.Errorf("no store")}
	}
	days := cullDayOptions[a.cullDayIdx]
	count, err := a.store.CullOlderThan(days, a.cullLogsOnly)
	return CullResultMsg{Count: count, Error: err}
}

// waitForPoll returns a Cmd that blocks until a PollResult arrives on ch.
func waitForPoll(ch <-chan poller.PollResult) tea.Cmd {
	return func() tea.Msg {
		result := <-ch
		return PollCompleteMsg{Result: result}
	}
}

func (a *App) loadWorkflowInputs() tea.Msg {
	if a.client == nil || len(a.workflows) == 0 {
		return DispatchFormMsg{Error: fmt.Errorf("no client or workflow")}
	}
	wf := a.workflows[a.workflowCursor]
	if wf.Path == "" {
		return DispatchFormMsg{Error: fmt.Errorf("workflow has no path")}
	}
	content, err := a.client.GetWorkflowFile(a.owner, a.repo, wf.Path)
	if err != nil {
		return DispatchFormMsg{Error: err}
	}
	inputs, err := parseWorkflowInputs(content)
	if err != nil {
		return DispatchFormMsg{Error: err}
	}
	return DispatchFormMsg{Inputs: inputs}
}

func (a *App) loadTerrainData() tea.Msg {
	if a.selectedCategory == nil {
		return TerrainDataMsg{}
	}
	runs, _ := a.store.ListTerrainRuns(a.repoID, a.selectedBranch, a.selectedCategory.Events)
	return TerrainDataMsg{Runs: runs}
}

func (a *App) loadBranchData() tea.Msg {
	if a.selectedCategory == nil {
		return BranchDataMsg{}
	}
	events := a.selectedCategory.Events
	branches, _ := a.store.ListBranchesForCategory(a.repoID, events)

	health := make(map[string][]store.CategoryHealth)
	failures := make(map[string][]store.FailureInfo)
	wfStatus := make(map[string][]store.WorkflowStatus)

	for _, b := range branches {
		h, _ := a.store.BranchHealth(a.repoID, b.Branch, events, 10)
		health[b.Branch] = h
		f, _ := a.store.BranchFailures(a.repoID, b.Branch, events)
		failures[b.Branch] = f
		ws, _ := a.store.WorkflowStatusForBranch(a.repoID, b.Branch, events)
		wfStatus[b.Branch] = ws
	}
	return BranchDataMsg{Branches: branches, Health: health, Failures: failures, WfStatus: wfStatus}
}

func (a *App) loadDashboardData() tea.Msg {
	health := make(map[string][]store.CategoryHealth)
	failures := make(map[string]*store.FailureInfo)
	hasActive := false
	if a.store != nil {
		for _, cat := range DefaultCategories {
			h, _ := a.store.CategoryHealth(a.repoID, cat.Events, 10)
			health[cat.Name] = h
			f, _ := a.store.LatestFailure(a.repoID, cat.Events)
			failures[cat.Name] = f
			for _, ch := range h {
				if ch.Conclusion == "" {
					hasActive = true
				}
			}
		}
	}
	return DashboardDataMsg{Health: health, Failures: failures, HasActive: hasActive}
}

func (a *App) jumpToFailure(info store.FailureInfo) tea.Cmd {
	return func() tea.Msg {
		return JumpToFailureMsg{Info: info}
	}
}

func animTick() tea.Cmd {
	return tea.Tick(500*time.Millisecond, func(time.Time) tea.Msg {
		return AnimTickMsg{}
	})
}

func (a *App) fetchLog() tea.Msg {
	if a.store == nil || a.selectedRun.GithubID == 0 {
		return LogLoadedMsg{Error: fmt.Errorf("no run selected")}
	}

	payload, found, err := a.store.GetRunLog(a.selectedRun.GithubID)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}
	if found {
		logs, err := logparse.Decode(payload)
		if err != nil {
			return LogLoadedMsg{Error: err}
		}
		return LogLoadedMsg{Content: formatLogs(logs)}
	}

	if a.client == nil {
		return LogLoadedMsg{Error: fmt.Errorf("no client available")}
	}

	zipData, err := a.client.DownloadRunLog(a.owner, a.repo, a.selectedRun.GithubID)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}

	parsed, err := logparse.ParseZip(zipData)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}

	encoded, err := parsed.Encode()
	if err != nil {
		return LogLoadedMsg{Error: err}
	}
	a.store.CacheRunLog(a.selectedRun.GithubID, encoded)

	return LogLoadedMsg{Content: formatLogs(parsed)}
}
