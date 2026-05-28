package tui

import (
	"fmt"
	"sort"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"github.com/jackmcpickle/gh-ekg/internal/logparse"
)

func (a *App) updateLogs(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	lines := strings.Split(a.logContent, "\n")
	visible := a.contentHeight()

	switch msg.String() {
	case "j", "down":
		if a.logOffset < len(lines)-visible {
			a.logOffset++
		}
	case "k", "up":
		if a.logOffset > 0 {
			a.logOffset--
		}
	case "esc":
		if a.breadcrumb != nil {
			fromScreen := a.breadcrumb.FromScreen
			a.breadcrumb = nil
			a.logContent = ""
			a.logOffset = 0
			a.screen = fromScreen
			switch fromScreen {
			case ScreenDashboard:
				return a, a.loadDashboardData
			case ScreenBranches:
				return a, a.loadBranchData
			case ScreenTerrainRows:
				return a, a.loadTerrainData
			}
			return a, nil
		}
		a.screen = ScreenRunDetail
		a.logContent = ""
		a.logOffset = 0
	}
	return a, nil
}

func (a *App) renderLogScreen() string {
	headerStr := a.header.View()
	contentHeight := a.contentHeight()

	titleStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	dimStyle := lipgloss.NewStyle().Foreground(ColorSecondary)

	var content string
	if a.logFetching {
		content = dimStyle.Render(" Loading logs...")
	} else if a.logContent == "" {
		content = dimStyle.Render(" No log content")
	} else {
		lines := strings.Split(a.logContent, "\n")
		end := a.logOffset + contentHeight
		if end > len(lines) {
			end = len(lines)
		}
		start := a.logOffset
		if start > len(lines) {
			start = len(lines)
		}
		visible := lines[start:end]

		title := titleStyle.Render(fmt.Sprintf(" Logs — Run #%d", a.selectedRun.RunNumber))
		scrollInfo := dimStyle.Render(fmt.Sprintf(" [%d/%d]", a.logOffset+1, len(lines)))
		content = title + scrollInfo + "\n" + strings.Join(visible, "\n")
	}

	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)
	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
}

func formatLogs(logs *logparse.RunLogs) string {
	if logs == nil || len(logs.Jobs) == 0 {
		return "(no log content)"
	}

	jobNames := make([]string, 0, len(logs.Jobs))
	for name := range logs.Jobs {
		jobNames = append(jobNames, name)
	}
	sort.Strings(jobNames)

	var b strings.Builder
	for _, jobName := range jobNames {
		steps := logs.Jobs[jobName]
		fmt.Fprintf(&b, "=== %s ===\n", jobName)

		stepNums := make([]int, 0, len(steps))
		for n := range steps {
			stepNums = append(stepNums, n)
		}
		sort.Ints(stepNums)

		for _, n := range stepNums {
			fmt.Fprintf(&b, "--- Step %d ---\n", n)
			b.WriteString(steps[n])
			if !strings.HasSuffix(steps[n], "\n") {
				b.WriteString("\n")
			}
			b.WriteString("\n")
		}
	}
	return b.String()
}
