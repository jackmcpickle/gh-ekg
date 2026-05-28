package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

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
		a.selectedWfID = a.selectedRun.WorkflowID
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
		if a.prevScreen == ScreenTerrainRows {
			a.screen = ScreenTerrainRows
			a.prevScreen = 0
			return a, a.loadTerrainData
		}
		a.screen = ScreenDashboard
		return a, a.loadDashboardData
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
