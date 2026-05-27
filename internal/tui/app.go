package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// Pane identifies which pane has focus.
type Pane int

const (
	PaneWorkflows Pane = iota
	PaneRuns
)

// App is the root Bubble Tea model: header + two-pane content + status bar.
type App struct {
	store  *store.Store
	repoID int64
	owner  string
	repo   string

	refreshCh chan<- struct{}
	pollCh    <-chan poller.PollResult
	boostCh   chan<- int64

	focusedPane    Pane
	workflowCursor int
	workflowOffset int
	runCursor      int
	runOffset      int
	workflows      []store.Workflow
	runs           []store.Run
	selectedWfID   int64

	header    Header
	statusBar StatusBar
	width     int
	height    int
}

// NewApp constructs an App wired to the real store and poller.
func NewApp(
	st *store.Store,
	owner, repo string,
	repoID int64,
	refreshCh chan<- struct{},
	pollCh <-chan poller.PollResult,
	boostCh chan<- int64,
) *App {
	return &App{
		store:     st,
		owner:     owner,
		repo:      repo,
		repoID:    repoID,
		refreshCh: refreshCh,
		pollCh:    pollCh,
		boostCh:   boostCh,
		header:    NewHeader(owner, repo, 80),
		statusBar: NewStatusBar(owner, repo, 80),
	}
}

// Init loads workflows and starts listening on the poll channel.
func (a *App) Init() tea.Cmd {
	cmds := []tea.Cmd{
		a.loadWorkflows,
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

		// pane-specific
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
			case "esc":
				a.focusedPane = PaneWorkflows
			}
		}
		return a, nil

	case WorkflowsLoadedMsg:
		a.workflows = msg.Workflows
		a.workflowCursor = 0
		a.workflowOffset = 0
		if len(a.workflows) > 0 {
			a.selectedWfID = a.workflows[0].GithubID
		}
		return a, a.loadRuns

	case RunsLoadedMsg:
		a.runs = msg.Runs
		a.runCursor = 0
		a.runOffset = 0
		return a, nil

	case PollCompleteMsg:
		if msg.Result.Error != nil {
			a.statusBar.SetStatus(PollError, msg.Result.Error.Error())
		} else {
			a.statusBar.SetStatus(PollIdle, "")
		}
		cmds := []tea.Cmd{a.loadWorkflows}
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

	content := lipgloss.JoinHorizontal(
		lipgloss.Top,
		wfStyle.Render(wfPane),
		runStyle.Render(runPane),
	)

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
	title := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Bold(true).
		Render(" Runs")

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
	runs, _ := a.store.ListRuns(a.selectedWfID)
	return RunsLoadedMsg{Runs: runs}
}

// waitForPoll returns a Cmd that blocks until a PollResult arrives on ch.
func waitForPoll(ch <-chan poller.PollResult) tea.Cmd {
	return func() tea.Msg {
		result := <-ch
		return PollCompleteMsg{Result: result}
	}
}
