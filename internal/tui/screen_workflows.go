package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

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
