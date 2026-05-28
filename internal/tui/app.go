package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// Pane identifies which pane has focus.
type Pane int

const (
	PaneWorkflows Pane = iota
	PaneRuns
)

// Screen identifies which screen is displayed.
type Screen int

const (
	ScreenDashboard    Screen = iota
	ScreenBranches
	ScreenTerrainRows
	ScreenWorkflowRuns
	ScreenRunDetail
	ScreenTrend
	ScreenLogs
	ScreenDispatch
)

var cullDayOptions = []int{7, 14, 30, 90}

// Breadcrumb tracks where the user jumped from so Esc can walk back.
type Breadcrumb struct {
	Category   *Category
	Branch     string
	FromScreen Screen
}

// App is the root Bubble Tea model: header + two-pane content + status bar.
type App struct {
	store  *store.Store
	client github.Client
	repoID int64
	owner  string
	repo   string

	refreshCh chan<- struct{}
	pollCh    <-chan poller.PollResult
	boostCh   chan<- int64

	screen      Screen
	focusedPane    Pane
	workflowCursor int
	workflowOffset int
	runCursor      int
	runOffset      int
	workflows      []store.Workflow
	runs           []store.Run
	selectedWfID   int64

	selectedRun  store.Run
	jobs         []store.Job
	steps        []store.Step
	jobCursor    int
	jobOffset    int
	trendPoints  []store.TrendPoint
	trendTitle   string
	prevScreen   Screen
	breadcrumb   *Breadcrumb

	logContent  string
	logOffset   int
	logFetching bool

	eventFilter    string
	eventFilterIdx int
	eventFilters   []string

	rerunPrompt  bool
	cullPrompt   bool
	cullDayIdx   int
	cullLogsOnly bool

	dashboardCursor   int
	dashboardHealth   map[string][]store.CategoryHealth
	dashboardFailures map[string]*store.FailureInfo
	selectedCategory  *Category
	animFrame         int

	branchSummaries []store.BranchSummary
	branchCursor    int
	branchHealth    map[string][]store.CategoryHealth
	branchFailures  map[string][]store.FailureInfo
	branchWfStatus  map[string][]store.WorkflowStatus
	selectedBranch  string

	terrainRuns   []store.TerrainRun
	terrainCursor int
	terrainOffset int

	dispatchInputs []DispatchInput
	dispatchValues []string
	dispatchRef    string
	dispatchCursor int

	header    Header
	statusBar StatusBar
	width     int
	height    int
}

// NewApp constructs an App wired to the real store and poller.
func NewApp(
	st *store.Store,
	client github.Client,
	owner, repo string,
	repoID int64,
	refreshCh chan<- struct{},
	pollCh <-chan poller.PollResult,
	boostCh chan<- int64,
) *App {
	return &App{
		store:     st,
		client:    client,
		owner:     owner,
		repo:      repo,
		repoID:    repoID,
		refreshCh: refreshCh,
		pollCh:    pollCh,
		boostCh:   boostCh,
		eventFilters: []string{"", "pull_request", "schedule", "workflow_dispatch", "push"},
		header:       NewHeader(owner, repo, 80),
		statusBar:    NewStatusBar(owner, repo, 80),
	}
}

// Init loads dashboard data and starts listening on the poll channel.
func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{
		a.loadDashboardData,
		a.loadDBSize,
	}
	if a.pollCh != nil {
		cmds = append(cmds, waitForPoll(a.pollCh))
	}
	return tea.Batch(cmds...)
}

// Update handles messages.
func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		a.header = a.header.SetWidth(msg.Width)
		a.statusBar.SetWidth(msg.Width)
		return a, nil

	case tea.KeyPressMsg:
		// global keys
		switch msg.String() {
		case "q", "ctrl+c":
			return a, tea.Quit
		case "r":
			if a.refreshCh != nil {
				select {
				case a.refreshCh <- struct{}{}:
				default:
				}
			}
			return a, nil
		}

		switch a.screen {
		case ScreenDashboard:
			return a.updateDashboard(msg)
		case ScreenBranches:
			return a.updateBranches(msg)
		case ScreenTerrainRows:
			return a.updateTerrain(msg)
		case ScreenWorkflowRuns:
			return a.updateWorkflowRuns(msg)
		case ScreenRunDetail:
			return a.updateRunDetail(msg)
		case ScreenLogs:
			return a.updateLogs(msg)
		case ScreenDispatch:
			return a.updateDispatch(msg)
		case ScreenTrend:
			switch msg.String() {
			case "esc":
				a.screen = a.prevScreen
			}
		}
		return a, nil

	case WorkflowsLoadedMsg:
		a.workflows = msg.Workflows
		if a.selectedWfID != 0 {
			found := false
			for i, w := range a.workflows {
				if w.GithubID == a.selectedWfID {
					a.workflowCursor = i
					a.workflowOffset = clampOffset(a.workflowCursor, a.workflowOffset, a.contentHeight()-1)
					found = true
					break
				}
			}
			if !found {
				a.workflowCursor = 0
				a.workflowOffset = 0
				if len(a.workflows) > 0 {
					a.selectedWfID = a.workflows[0].GithubID
				}
			}
		} else if len(a.workflows) > 0 {
			a.selectedWfID = a.workflows[0].GithubID
		}
		return a, a.loadRuns

	case RunsLoadedMsg:
		a.runs = msg.Runs
		if a.runCursor >= len(a.runs) {
			a.runCursor = 0
			a.runOffset = 0
		}
		return a, nil

	case JobsLoadedMsg:
		a.jobs = msg.Jobs
		a.jobCursor = 0
		a.jobOffset = 0
		a.steps = nil
		if len(a.jobs) > 0 {
			return a, a.loadSteps
		}
		return a, nil

	case StepsLoadedMsg:
		a.steps = msg.Steps
		return a, nil

	case LogLoadedMsg:
		a.logFetching = false
		if msg.Error != nil {
			a.logContent = "Error loading logs: " + msg.Error.Error()
		} else {
			a.logContent = msg.Content
		}
		return a, nil

	case DispatchFormMsg:
		if msg.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Error.Error())
			return a, nil
		}
		a.dispatchInputs = msg.Inputs
		a.dispatchValues = make([]string, len(msg.Inputs))
		for i, inp := range msg.Inputs {
			a.dispatchValues[i] = inp.Default
		}
		a.dispatchRef = "main"
		a.dispatchCursor = 0
		a.screen = ScreenDispatch
		return a, nil

	case ActuationResultMsg:
		if msg.Error != nil {
			errStr := msg.Error.Error()
			if strings.Contains(errStr, "403") {
				errStr = "Missing workflow scope — run: gh auth refresh -s workflow"
			}
			a.statusBar.SetStatus(PollError, errStr)
		} else {
			a.statusBar.SetStatus(PollIdle, msg.Action+" succeeded")
			if a.boostCh != nil {
				select {
				case a.boostCh <- a.selectedRun.GithubID:
				default:
				}
			}
		}
		return a, nil

	case TrendDataMsg:
		a.trendPoints = msg.Points
		a.trendTitle = msg.Title
		a.screen = ScreenTrend
		return a, nil

	case CullResultMsg:
		if msg.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Error.Error())
		} else {
			a.statusBar.SetStatus(PollIdle, fmt.Sprintf("Culled %d runs", msg.Count))
		}
		return a, tea.Batch(a.loadWorkflows, a.loadDBSize)

	case DBSizeMsg:
		a.statusBar.SetDBSize(msg.Size)
		return a, nil

	case TerrainDataMsg:
		a.terrainRuns = msg.Runs
		a.terrainCursor = 0
		a.terrainOffset = 0
		return a, nil

	case BranchDataMsg:
		a.branchSummaries = msg.Branches
		a.branchHealth = msg.Health
		a.branchFailures = msg.Failures
		a.branchWfStatus = msg.WfStatus
		a.branchCursor = 0
		return a, nil

	case JumpToFailureMsg:
		a.breadcrumb = &Breadcrumb{
			Category:   a.selectedCategory,
			Branch:     a.selectedBranch,
			FromScreen: a.screen,
		}
		a.selectedRun = store.Run{GithubID: msg.Info.RunID, RunNumber: msg.Info.RunNumber}
		a.screen = ScreenLogs
		a.logContent = ""
		a.logOffset = 0
		a.logFetching = true
		return a, a.fetchLog

	case DashboardDataMsg:
		a.dashboardHealth = msg.Health
		a.dashboardFailures = msg.Failures
		var cmd tea.Cmd
		if msg.HasActive {
			cmd = animTick()
		}
		return a, cmd

	case AnimTickMsg:
		a.animFrame++
		if a.screen == ScreenDashboard {
			hasActive := false
			for _, healths := range a.dashboardHealth {
				for _, h := range healths {
					if h.Conclusion == "" {
						hasActive = true
						break
					}
				}
			}
			if hasActive {
				return a, animTick()
			}
		}
		return a, nil

	case PollCompleteMsg:
		if msg.Result.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Result.Error.Error())
		} else {
			a.statusBar.SetStatus(PollIdle, "")
			a.statusBar.SetPollInfo(msg.Result.ActiveCount, msg.Result.RateRemaining)
		}
		cmds := []tea.Cmd{a.loadDBSize}
		if a.screen == ScreenDashboard {
			cmds = append(cmds, a.loadDashboardData)
		} else if a.screen == ScreenBranches {
			cmds = append(cmds, a.loadBranchData)
		} else if a.screen == ScreenTerrainRows {
			cmds = append(cmds, a.loadTerrainData)
		} else {
			cmds = append(cmds, a.loadWorkflows)
			if a.screen == ScreenRunDetail {
				cmds = append(cmds, a.loadJobs)
			}
		}
		if a.pollCh != nil {
			cmds = append(cmds, waitForPoll(a.pollCh))
		}
		return a, tea.Batch(cmds...)
	}

	return a, nil
}

// View renders the two-pane layout.
func (a *App) View() tea.View {
	v := tea.NewView(a.render())
	v.AltScreen = true
	return v
}

func (a *App) render() string {
	switch a.screen {
	case ScreenDashboard:
		return a.renderDashboardScreen()
	case ScreenBranches:
		return a.renderBranchesScreen()
	case ScreenTerrainRows:
		return a.renderTerrainScreen()
	case ScreenRunDetail:
		return a.renderDetailScreen()
	case ScreenTrend:
		return a.renderTrendScreen()
	case ScreenLogs:
		return a.renderLogScreen()
	case ScreenDispatch:
		return a.renderDispatchScreen()
	default:
		return a.renderWorkflowRunsScreen()
	}
}

func (a *App) contentHeight() int {
	h := a.height - 2
	if h < 1 {
		h = 1
	}
	return h
}
