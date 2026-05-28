package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"

	"github.com/jackmcpickle/gh-ekg/internal/github"
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// Screen identifies which screen is displayed.
type Screen int

const (
	ScreenDashboard   Screen = iota
	ScreenBranches
	ScreenTerrainRows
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

	screen       Screen
	selectedWfID int64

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
		return a, tea.Batch(a.loadDashboardData, a.loadDBSize)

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
		switch a.screen {
		case ScreenDashboard:
			cmds = append(cmds, a.loadDashboardData)
		case ScreenBranches:
			cmds = append(cmds, a.loadBranchData)
		case ScreenTerrainRows:
			cmds = append(cmds, a.loadTerrainData)
		case ScreenRunDetail:
			cmds = append(cmds, a.loadJobs)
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
	// Update header breadcrumb based on current screen.
	switch a.screen {
	case ScreenBranches:
		if a.selectedCategory != nil {
			a.header = a.header.SetBreadcrumb(a.selectedCategory.Label)
		}
		return a.renderBranchesScreen()
	case ScreenTerrainRows:
		if a.selectedCategory != nil {
			a.header = a.header.SetBreadcrumb(a.selectedCategory.Label, a.selectedBranch)
		}
		return a.renderTerrainScreen()
	case ScreenRunDetail:
		parts := []string{}
		if a.selectedCategory != nil {
			parts = append(parts, a.selectedCategory.Label)
		}
		if a.selectedBranch != "" {
			parts = append(parts, a.selectedBranch)
		}
		parts = append(parts, fmt.Sprintf("#%d", a.selectedRun.RunNumber))
		a.header = a.header.SetBreadcrumb(parts...)
		return a.renderDetailScreen()
	case ScreenTrend:
		a.header = a.header.SetBreadcrumb("Trend")
		return a.renderTrendScreen()
	case ScreenLogs:
		a.header = a.header.SetBreadcrumb(fmt.Sprintf("Logs #%d", a.selectedRun.RunNumber))
		return a.renderLogScreen()
	case ScreenDispatch:
		a.header = a.header.SetBreadcrumb("Dispatch")
		return a.renderDispatchScreen()
	default:
		a.header = a.header.SetBreadcrumb()
		return a.renderDashboardScreen()
	}
}

func (a *App) contentHeight() int {
	h := a.height - 2
	if h < 1 {
		h = 1
	}
	return h
}
