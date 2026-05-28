package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func (a *App) updateBranches(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	cols := a.dashboardCols()
	total := len(a.branchSummaries)

	switch msg.String() {
	case "j", "down":
		if a.branchCursor+cols < total {
			a.branchCursor += cols
		}
	case "k", "up":
		if a.branchCursor-cols >= 0 {
			a.branchCursor -= cols
		}
	case "l", "right":
		if a.branchCursor+1 < total {
			a.branchCursor++
		}
	case "h", "left":
		if a.branchCursor > 0 {
			a.branchCursor--
		}
	case "enter":
		if a.branchCursor < total {
			branch := a.branchSummaries[a.branchCursor].Branch
			failures := a.branchFailures[branch]
			if len(failures) > 0 {
				a.selectedBranch = branch
				return a, a.jumpToFailure(failures[0])
			}
			a.selectedBranch = branch
			a.screen = ScreenTerrainRows
			return a, a.loadTerrainData
		}
	case "esc":
		a.screen = ScreenDashboard
		return a, a.loadDashboardData
	}
	return a, nil
}

func (a *App) renderBranchesScreen() string {
	headerStr := a.header.View()

	cols := a.dashboardCols()
	tileWidth := a.width/cols - 2
	if tileWidth < 24 {
		tileWidth = 24
	}

	var tiles []string
	for i, b := range a.branchSummaries {
		health := a.branchHealth[b.Branch]
		failures := a.branchFailures[b.Branch]
		wfStatus := a.branchWfStatus[b.Branch]
		selected := i == a.branchCursor
		tiles = append(tiles, a.renderBranchTile(b, health, failures, wfStatus, tileWidth, selected))
	}

	var rows []string
	for i := 0; i < len(tiles); i += cols {
		end := i + cols
		if end > len(tiles) {
			end = len(tiles)
		}
		rows = append(rows, lipgloss.JoinHorizontal(lipgloss.Top, tiles[i:end]...))
	}
	grid := lipgloss.JoinVertical(lipgloss.Left, rows...)

	contentHeight := a.height - 2
	if contentHeight < 1 {
		contentHeight = 1
	}
	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)

	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(grid), statusStr)
}

func (a *App) renderBranchTile(branch store.BranchSummary, health []store.CategoryHealth, failures []store.FailureInfo, wfStatus []store.WorkflowStatus, tileWidth int, selected bool) string {
	if tileWidth < 24 {
		tileWidth = 24
	}

	borderStyle := lipgloss.RoundedBorder()
	borderColor := ColorBorder

	hasActive := false
	hasFail := false
	allSuccess := len(health) > 0
	for _, h := range health {
		if h.Conclusion == "" {
			hasActive = true
		}
		if h.Conclusion == "failure" {
			hasFail = true
		}
		if h.Conclusion != "success" {
			allSuccess = false
		}
	}

	switch {
	case selected:
		borderColor = ColorSelected
	case hasActive:
		borderColor = ColorRunning
		if a.animFrame%2 == 0 {
			borderStyle = lipgloss.DoubleBorder()
		}
	case hasFail:
		borderColor = ColorFailure
	case allSuccess:
		borderColor = ColorSuccess
	default:
		borderColor = ColorBorder
	}

	// Line 1: branch name
	labelStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	name := branch.Branch
	// Account for padding (2 chars) and border (2 chars)
	maxName := tileWidth - 2
	if maxName > 0 && len(name) > maxName {
		name = name[:maxName-1] + "~"
	}
	line1 := labelStyle.Render(name)

	// Line 2: hearts
	line2 := RenderHearts(health, 10)

	// Line 3+: per-workflow status (cap at 3)
	var wfLines []string
	for i, ws := range wfStatus {
		if i >= 3 {
			break
		}
		if ws.Conclusion == "failure" {
			failStyle := lipgloss.NewStyle().Foreground(ColorFailure)
			wfLines = append(wfLines, failStyle.Render(fmt.Sprintf("%s: ✗ %s", ws.WorkflowName, ws.FailingStep)))
		} else if ws.Conclusion == "success" {
			okStyle := lipgloss.NewStyle().Foreground(ColorSuccess)
			wfLines = append(wfLines, okStyle.Render(fmt.Sprintf("%s: ✓", ws.WorkflowName)))
		}
	}

	lines := []string{line1, line2}
	lines = append(lines, wfLines...)
	content := strings.Join(lines, "\n")

	style := lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(borderColor).
		Width(tileWidth).
		Padding(0, 1)

	return style.Render(content)
}
