package tui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func (a *App) updateTerrain(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	total := len(a.terrainRuns)
	visible := a.contentHeight()

	switch msg.String() {
	case "j", "down":
		if total > 0 && a.terrainCursor < total-1 {
			a.terrainCursor++
			a.terrainOffset = clampOffset(a.terrainCursor, a.terrainOffset, visible)
		}
	case "k", "up":
		if a.terrainCursor > 0 {
			a.terrainCursor--
			a.terrainOffset = clampOffset(a.terrainCursor, a.terrainOffset, visible)
		}
	case "/":
		if len(a.eventFilters) > 0 {
			a.eventFilterIdx = (a.eventFilterIdx + 1) % len(a.eventFilters)
			a.eventFilter = a.eventFilters[a.eventFilterIdx]
			return a, a.loadTerrainData
		}
	case "enter":
		if a.terrainCursor < total {
			tr := a.terrainRuns[a.terrainCursor]
			if tr.Conclusion == "failure" && tr.FailingStep != "" {
				return a, a.jumpToFailure(store.FailureInfo{
					RunID:        tr.GithubID,
					RunNumber:    tr.RunNumber,
					WorkflowName: tr.WorkflowName,
					StepName:     tr.FailingStep,
				})
			}
			a.prevScreen = ScreenTerrainRows
			a.selectedRun = tr.Run
			a.screen = ScreenRunDetail
			a.jobCursor = 0
			a.jobOffset = 0
			a.jobs = nil
			a.steps = nil
			return a, a.loadJobs
		}
	case "d":
		if a.terrainCursor < total {
			a.selectedWfID = a.terrainRuns[a.terrainCursor].WorkflowID
			return a, a.loadWorkflowInputs
		}
	case "t":
		if a.terrainCursor < total {
			a.selectedWfID = a.terrainRuns[a.terrainCursor].WorkflowID
			a.prevScreen = ScreenTerrainRows
			return a, a.loadTrendData
		}
	case "esc":
		a.screen = ScreenBranches
		return a, a.loadBranchData
	}
	return a, nil
}

func (a *App) renderTerrainScreen() string {
	headerStr := a.header.View()
	statusStr := a.statusBar.View()

	visible := a.contentHeight()

	if len(a.terrainRuns) == 0 {
		emptyMsg := lipgloss.NewStyle().Foreground(ColorSecondary).Width(a.width).Align(lipgloss.Center).Render("No runs found")
		contentStyle := lipgloss.NewStyle().Height(visible).Width(a.width)
		return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(emptyMsg), statusStr)
	}

	end := a.terrainOffset + visible
	if end > len(a.terrainRuns) {
		end = len(a.terrainRuns)
	}

	// Column widths
	colGlyph := 4
	colNum := 7
	colWf := 14
	colEvent := 10
	colActor := 10
	colDur := 9
	colFail := 14
	colAge := 10
	fixedWidth := colGlyph + colNum + colWf + colEvent + colActor + colDur + colFail + colAge
	colBranch := a.width - fixedWidth
	if colBranch < 8 {
		colBranch = 8
	}

	var lines []string
	for i := a.terrainOffset; i < end; i++ {
		tr := a.terrainRuns[i]
		selected := i == a.terrainCursor

		glyph := StatusGlyph(tr.Status, tr.Conclusion)
		glyphStyle := lipgloss.NewStyle().Foreground(StatusColor(tr.Status, tr.Conclusion))

		durStr := ""
		if tr.DurationMs > 0 {
			durStr = FormatDuration(tr.DurationMs)
		} else if tr.Status == "in_progress" || tr.Status == "queued" {
			durStr = "running"
		}

		failStr := ""
		if tr.FailingStep != "" {
			failStr = "✗ " + truncate(tr.FailingStep, colFail-4)
		}

		ageStr := ""
		if t, err := time.Parse(time.RFC3339, tr.CreatedAt); err == nil {
			ageStr = FormatAge(t)
		}

		row := fmt.Sprintf(" %s  #%-5d %-*s %-*s %-*s %-*s %-*s %-*s %-*s",
			glyphStyle.Render(glyph),
			tr.RunNumber,
			colWf, truncate(tr.WorkflowName, colWf),
			colEvent, truncate(tr.Event, colEvent),
			colBranch, truncate(tr.HeadBranch, colBranch),
			colActor, truncate(tr.Actor, colActor),
			colDur, durStr,
			colFail, failStr,
			colAge, ageStr,
		)

		// Background color based on status
		var bgColor color.Color
		switch {
		case tr.Conclusion == "failure":
			bgColor = ColorRowFailure
		case tr.Conclusion == "success":
			bgColor = ColorRowSuccess
		default:
			bgColor = ColorRowRunning
		}

		rowStyle := lipgloss.NewStyle().Width(a.width).Background(bgColor)
		if selected {
			rowStyle = rowStyle.Foreground(ColorSelected).Bold(true)
		}

		lines = append(lines, rowStyle.Render(row))
	}

	content := strings.Join(lines, "\n")
	contentStyle := lipgloss.NewStyle().Height(visible).Width(a.width)

	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
}
