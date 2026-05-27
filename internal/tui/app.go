package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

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
	ScreenWorkflowRuns Screen = iota
	ScreenRunDetail
	ScreenTrend
	ScreenLogs
	ScreenDispatch
)

var cullDayOptions = []int{7, 14, 30, 90}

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

// Init loads workflows and starts listening on the poll channel.
func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{
		a.loadWorkflows,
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

	case PollCompleteMsg:
		if msg.Result.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Result.Error.Error())
		} else {
			a.statusBar.SetStatus(PollIdle, "")
			a.statusBar.SetPollInfo(msg.Result.ActiveCount, msg.Result.RateRemaining)
		}
		cmds := []tea.Cmd{a.loadWorkflows, a.loadDBSize}
		if a.screen == ScreenRunDetail {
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
	switch a.screen {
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

func (a *App) renderWorkflowRunsScreen() string {
	headerStr := a.header.View()

	wfWidth := a.width * 30 / 100
	runWidth := a.width - wfWidth

	wfPane := a.renderWorkflows(wfWidth)
	runPane := a.renderRuns(runWidth)

	contentHeight := a.height - 2 // header + statusbar
	if contentHeight < 1 {
		contentHeight = 1
	}

	wfStyle := lipgloss.NewStyle().
		Height(contentHeight).
		Width(wfWidth).
		BorderRight(true).
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(ColorBorder)

	runStyle := lipgloss.NewStyle().
		Height(contentHeight).
		Width(runWidth)

	panes := lipgloss.JoinHorizontal(
		lipgloss.Top,
		wfStyle.Render(wfPane),
		runStyle.Render(runPane),
	)

	var content string
	if a.cullPrompt {
		days := cullDayOptions[a.cullDayIdx]
		mode := "runs+logs"
		if a.cullLogsOnly {
			mode = "logs only"
		}
		promptStyle := lipgloss.NewStyle().Foreground(ColorRunning).Bold(true)
		prompt := promptStyle.Render(fmt.Sprintf(
			" Cull: [1]7d [2]14d [3]30d [4]90d  selected:%dd  [l]ogs-only:%s  [enter] go  [esc] cancel",
			days, mode,
		))
		content = panes + "\n" + prompt
	} else {
		content = panes
	}

	statusStr := a.statusBar.View()

	return lipgloss.JoinVertical(lipgloss.Left, headerStr, content, statusStr)
}

func (a *App) contentHeight() int {
	h := a.height - 2
	if h < 1 {
		h = 1
	}
	return h
}

func (a *App) renderWorkflows(width int) string {
	title := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render(" Workflows")

	if len(a.workflows) == 0 {
		return title + "\n" + lipgloss.NewStyle().Foreground(ColorSecondary).Render(" (no workflows)")
	}

	visible := a.contentHeight() - 1
	end := a.workflowOffset + visible
	if end > len(a.workflows) {
		end = len(a.workflows)
	}

	lines := []string{title}
	for i := a.workflowOffset; i < end; i++ {
		wf := a.workflows[i]
		cursor := "  "
		style := lipgloss.NewStyle().Foreground(ColorSecondary)
		if i == a.workflowCursor {
			cursor = "> "
			if a.focusedPane == PaneWorkflows {
				style = lipgloss.NewStyle().Foreground(ColorSelected).Bold(true)
			} else {
				style = lipgloss.NewStyle().Foreground(ColorPrimary)
			}
		}
		name := wf.Name
		maxNameWidth := width - 3
		if maxNameWidth > 0 && len(name) > maxNameWidth {
			name = name[:maxNameWidth]
		}
		lines = append(lines, style.Render(cursor+name))
	}
	return strings.Join(lines, "\n")
}

func (a *App) renderRuns(width int) string {
	titleText := " Runs"
	if a.eventFilter != "" {
		titleText += " [" + a.eventFilter + "]"
	}
	title := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render(titleText)

	if len(a.runs) == 0 {
		return title + "\n" + lipgloss.NewStyle().Foreground(ColorSecondary).Render(" (no runs)")
	}

	visible := a.contentHeight() - 1
	end := a.runOffset + visible
	if end > len(a.runs) {
		end = len(a.runs)
	}

	lines := []string{title}
	for i := a.runOffset; i < end; i++ {
		r := a.runs[i]
		cursor := "  "
		baseStyle := lipgloss.NewStyle()
		if i == a.runCursor && a.focusedPane == PaneRuns {
			cursor = "> "
			baseStyle = lipgloss.NewStyle().Bold(true)
		}

		glyph := StatusGlyph(r.Status, r.Conclusion)
		glyphStyle := lipgloss.NewStyle().Foreground(StatusColor(r.Status, r.Conclusion))

		durStr := ""
		if r.DurationMs > 0 {
			durStr = FormatDuration(r.DurationMs)
		} else if r.Status == "in_progress" {
			durStr = "running"
		}

		lineContent := fmt.Sprintf("#%-4d  %-8s  %-20s  %s",
			r.RunNumber,
			r.Event,
			truncate(r.HeadBranch, 20),
			durStr,
		)

		maxWidth := width - 4
		if maxWidth > 0 && len(lineContent) > maxWidth {
			lineContent = lineContent[:maxWidth]
		}

		line := cursor + glyphStyle.Render(glyph) + " " + baseStyle.Render(lineContent)
		lines = append(lines, line)
	}
	return strings.Join(lines, "\n")
}

func (a *App) updateWorkflowRuns(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if a.cullPrompt {
		switch msg.String() {
		case "1":
			a.cullDayIdx = 0
		case "2":
			a.cullDayIdx = 1
		case "3":
			a.cullDayIdx = 2
		case "4":
			a.cullDayIdx = 3
		case "l":
			a.cullLogsOnly = !a.cullLogsOnly
		case "enter":
			a.cullPrompt = false
			return a, a.executeCull
		case "esc":
			a.cullPrompt = false
		}
		return a, nil
	}

	switch msg.String() {
	case "X":
		a.cullPrompt = true
		a.cullDayIdx = 0
		a.cullLogsOnly = false
		return a, nil
	}

	switch a.focusedPane {
	case PaneWorkflows:
		switch msg.String() {
		case "j", "down":
			if len(a.workflows) > 0 && a.workflowCursor < len(a.workflows)-1 {
				a.workflowCursor++
				a.workflowOffset = clampOffset(a.workflowCursor, a.workflowOffset, a.contentHeight()-1)
			}
		case "k", "up":
			if a.workflowCursor > 0 {
				a.workflowCursor--
				a.workflowOffset = clampOffset(a.workflowCursor, a.workflowOffset, a.contentHeight()-1)
			}
		case "enter":
			a.focusedPane = PaneRuns
			if len(a.workflows) > 0 {
				a.selectedWfID = a.workflows[a.workflowCursor].GithubID
			}
			return a, a.loadRuns
		case "d":
			if len(a.workflows) > 0 {
				return a, a.loadWorkflowInputs
			}
		}

	case PaneRuns:
		switch msg.String() {
		case "j", "down":
			if len(a.runs) > 0 && a.runCursor < len(a.runs)-1 {
				a.runCursor++
				a.runOffset = clampOffset(a.runCursor, a.runOffset, a.contentHeight()-1)
			}
		case "k", "up":
			if a.runCursor > 0 {
				a.runCursor--
				a.runOffset = clampOffset(a.runCursor, a.runOffset, a.contentHeight()-1)
			}
		case "enter":
			if len(a.runs) > 0 {
				a.screen = ScreenRunDetail
				a.selectedRun = a.runs[a.runCursor]
				a.jobCursor = 0
				a.jobOffset = 0
				a.jobs = nil
				a.steps = nil
				select {
				case a.boostCh <- a.selectedRun.GithubID:
				default:
				}
				return a, a.loadJobs
			}
		case "t":
			if a.selectedWfID != 0 {
				a.prevScreen = ScreenWorkflowRuns
				return a, a.loadTrendData
			}
		case "/":
			if len(a.eventFilters) > 0 {
				a.eventFilterIdx = (a.eventFilterIdx + 1) % len(a.eventFilters)
				a.eventFilter = a.eventFilters[a.eventFilterIdx]
				return a, a.loadRuns
			}
		case "esc":
			a.focusedPane = PaneWorkflows
		}
	}
	return a, nil
}

func (a *App) updateRunDetail(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	if a.rerunPrompt {
		switch msg.String() {
		case "a":
			a.rerunPrompt = false
			return a, a.rerunAll
		case "f":
			a.rerunPrompt = false
			return a, a.rerunFailed
		case "esc":
			a.rerunPrompt = false
		}
		return a, nil
	}

	switch msg.String() {
	case "j", "down":
		if len(a.jobs) > 0 && a.jobCursor < len(a.jobs)-1 {
			a.jobCursor++
			a.jobOffset = clampOffset(a.jobCursor, a.jobOffset, a.detailJobVisible())
			return a, a.loadSteps
		}
	case "k", "up":
		if a.jobCursor > 0 {
			a.jobCursor--
			a.jobOffset = clampOffset(a.jobCursor, a.jobOffset, a.detailJobVisible())
			return a, a.loadSteps
		}
	case "R":
		a.rerunPrompt = true
		return a, nil
	case "c":
		if a.selectedRun.Status == "in_progress" {
			return a, a.cancelRun
		}
	case "t":
		a.prevScreen = ScreenRunDetail
		return a, a.loadTrendData
	case "l":
		if a.selectedRun.Status == "in_progress" || a.selectedRun.Status == "queued" {
			a.statusBar.SetStatus(PollIdle, "Logs available when run completes")
			return a, nil
		}
		a.screen = ScreenLogs
		a.logContent = ""
		a.logOffset = 0
		a.logFetching = true
		return a, a.fetchLog
	case "esc":
		a.screen = ScreenWorkflowRuns
	}
	return a, nil
}

func (a *App) rerunAll() tea.Msg {
	if a.client == nil {
		return ActuationResultMsg{Action: "rerun", Error: fmt.Errorf("no client")}
	}
	err := a.client.RerunRun(a.owner, a.repo, a.selectedRun.GithubID, false)
	return ActuationResultMsg{Action: "rerun", Error: err}
}

func (a *App) rerunFailed() tea.Msg {
	if a.client == nil {
		return ActuationResultMsg{Action: "rerun-failed", Error: fmt.Errorf("no client")}
	}
	err := a.client.RerunRun(a.owner, a.repo, a.selectedRun.GithubID, true)
	return ActuationResultMsg{Action: "rerun-failed", Error: err}
}

func (a *App) cancelRun() tea.Msg {
	if a.client == nil {
		return ActuationResultMsg{Action: "cancel", Error: fmt.Errorf("no client")}
	}
	err := a.client.CancelRun(a.owner, a.repo, a.selectedRun.GithubID)
	return ActuationResultMsg{Action: "cancel", Error: err}
}

func (a *App) detailJobVisible() int {
	// reserve: header(1) + run info(1) + blank(1) + "Jobs:"(1) = 4 top lines
	// bottom: status bar(1)
	h := a.height - 5
	if h < 1 {
		h = 1
	}
	return h
}

func (a *App) renderDetailScreen() string {
	headerStr := a.header.View()

	r := a.selectedRun
	glyph := StatusGlyph(r.Status, r.Conclusion)
	glyphStyle := lipgloss.NewStyle().Foreground(StatusColor(r.Status, r.Conclusion))
	durStr := ""
	if r.DurationMs > 0 {
		durStr = FormatDuration(r.DurationMs)
	} else if r.Status == "in_progress" {
		durStr = "running"
	}

	runInfo := fmt.Sprintf(" #%d  %s %s  %s  %s  %s",
		r.RunNumber,
		glyphStyle.Render(glyph),
		r.Event,
		truncate(r.HeadBranch, 30),
		r.Actor,
		durStr,
	)

	titleStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	dimStyle := lipgloss.NewStyle().Foreground(ColorSecondary)

	var lines []string
	lines = append(lines, runInfo)
	lines = append(lines, "")
	lines = append(lines, titleStyle.Render(" Jobs"))

	if len(a.jobs) == 0 {
		lines = append(lines, dimStyle.Render("  (loading...)"))
	} else {
		visible := a.detailJobVisible()
		end := a.jobOffset + visible
		if end > len(a.jobs) {
			end = len(a.jobs)
		}
		for i := a.jobOffset; i < end; i++ {
			j := a.jobs[i]
			cursor := "  "
			style := lipgloss.NewStyle()
			if i == a.jobCursor {
				cursor = "> "
				style = lipgloss.NewStyle().Bold(true)
			}
			jGlyph := StatusGlyph(j.Status, j.Conclusion)
			jGlyphStyle := lipgloss.NewStyle().Foreground(StatusColor(j.Status, j.Conclusion))
			jDur := ""
			if j.DurationMs > 0 {
				jDur = FormatDuration(j.DurationMs)
			}
			line := cursor + jGlyphStyle.Render(jGlyph) + " " + style.Render(j.Name)
			if jDur != "" {
				line += dimStyle.Render("  "+jDur)
			}
			lines = append(lines, line)
		}
	}

	lines = append(lines, "")
	lines = append(lines, titleStyle.Render(" Steps"))

	if len(a.steps) == 0 {
		if len(a.jobs) == 0 {
			lines = append(lines, dimStyle.Render("  (loading...)"))
		} else {
			lines = append(lines, dimStyle.Render("  (no steps)"))
		}
	} else {
		for _, s := range a.steps {
			sGlyph := StatusGlyph(s.Status, s.Conclusion)
			sGlyphStyle := lipgloss.NewStyle().Foreground(StatusColor(s.Status, s.Conclusion))
			sDur := ""
			if s.DurationMs > 0 {
				sDur = FormatDuration(s.DurationMs)
			}
			line := fmt.Sprintf("   %s %d. %s", sGlyphStyle.Render(sGlyph), s.Number, s.Name)
			if sDur != "" {
				line += dimStyle.Render("  "+sDur)
			}
			lines = append(lines, line)
		}
	}

	contentHeight := a.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	if a.rerunPrompt {
		promptStyle := lipgloss.NewStyle().Foreground(ColorRunning).Bold(true)
		lines = append(lines, "")
		lines = append(lines, promptStyle.Render(" Rerun: [a]ll jobs  [f]ailed only  [esc] cancel"))
	}

	content := strings.Join(lines, "\n")
	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)

	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
}

func (a *App) renderTrendScreen() string {
	headerStr := a.header.View()
	contentHeight := a.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	content := renderTrend(a.trendPoints, a.trendTitle, a.width, contentHeight)
	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)
	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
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

func clampOffset(cursor, offset, visible int) int {
	if visible <= 0 {
		return 0
	}
	if cursor < offset {
		return cursor
	}
	if cursor >= offset+visible {
		return cursor - visible + 1
	}
	return offset
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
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
