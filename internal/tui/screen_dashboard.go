package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func (a *App) updateDashboard(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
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

	cols := a.dashboardCols()
	total := len(DefaultCategories)

	switch msg.String() {
	case "j", "down":
		if a.dashboardCursor+cols < total {
			a.dashboardCursor += cols
		}
	case "k", "up":
		if a.dashboardCursor-cols >= 0 {
			a.dashboardCursor -= cols
		}
	case "l", "right":
		if a.dashboardCursor+1 < total {
			a.dashboardCursor++
		}
	case "h", "left":
		if a.dashboardCursor > 0 {
			a.dashboardCursor--
		}
	case "X":
		a.cullPrompt = true
		a.cullDayIdx = 0
		a.cullLogsOnly = false
		return a, nil
	case "enter":
		if a.dashboardCursor < total {
			cat := DefaultCategories[a.dashboardCursor]
			failure := a.dashboardFailures[cat.Name]
			if failure != nil {
				a.selectedCategory = &cat
				return a, a.jumpToFailure(*failure)
			}
			a.selectedCategory = &DefaultCategories[a.dashboardCursor]
			a.screen = ScreenBranches
			return a, a.loadBranchData
		}
	}
	return a, nil
}

func (a *App) dashboardCols() int {
	switch {
	case a.width >= 100:
		return 4
	case a.width >= 80:
		return 3
	case a.width >= 60:
		return 2
	default:
		return 1
	}
}

func (a *App) renderDashboardScreen() string {
	headerStr := a.header.View()

	cols := a.dashboardCols()
	tileWidth := a.width/cols - 2
	if tileWidth < 24 {
		tileWidth = 24
	}

	// Sort: categories with health data first, empty ones last
	type catIdx struct {
		idx     int
		hasData bool
	}
	var sorted []catIdx
	for i, cat := range DefaultCategories {
		h := a.dashboardHealth[cat.Name]
		sorted = append(sorted, catIdx{idx: i, hasData: len(h) > 0})
	}
	// Stable sort: data first
	for i := 0; i < len(sorted); i++ {
		for j := i + 1; j < len(sorted); j++ {
			if !sorted[i].hasData && sorted[j].hasData {
				sorted[i], sorted[j] = sorted[j], sorted[i]
			}
		}
	}

	var tiles []string
	for _, ci := range sorted {
		cat := DefaultCategories[ci.idx]
		health := a.dashboardHealth[cat.Name]
		failure := a.dashboardFailures[cat.Name]
		selected := ci.idx == a.dashboardCursor
		tiles = append(tiles, a.renderCategoryTile(cat, health, failure, tileWidth, selected))
	}

	// Arrange in grid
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
		content = grid + "\n" + prompt
	} else {
		content = grid
	}

	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)

	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
}

func (a *App) renderCategoryTile(cat Category, health []store.CategoryHealth, failure *store.FailureInfo, tileWidth int, selected bool) string {
	if tileWidth < 24 {
		tileWidth = 24
	}

	// Determine border style and color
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

	// Content lines
	labelStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	line1 := labelStyle.Render(cat.Label)

	line2 := RenderHearts(health, 10)

	var line3 string
	if failure != nil {
		failStyle := lipgloss.NewStyle().Foreground(ColorFailure)
		line3 = failStyle.Render(fmt.Sprintf("✗ #%d %s", failure.RunNumber, failure.StepName))
	} else if len(health) > 0 {
		okStyle := lipgloss.NewStyle().Foreground(ColorSuccess)
		line3 = okStyle.Render("✓ healthy")
	} else {
		dimStyle := lipgloss.NewStyle().Foreground(ColorSecondary)
		line3 = dimStyle.Render("No recent runs")
	}

	content := strings.Join([]string{line1, line2, line3}, "\n")

	style := lipgloss.NewStyle().
		Border(borderStyle).
		BorderForeground(borderColor).
		Width(tileWidth).
		Padding(0, 1)

	return style.Render(content)
}
