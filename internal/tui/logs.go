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

func (a *App) fetchLog() tea.Msg {
	if a.store == nil || a.selectedRun.GithubID == 0 {
		return LogLoadedMsg{Error: fmt.Errorf("no run selected")}
	}

	payload, found, err := a.store.GetRunLog(a.selectedRun.GithubID)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}
	if found {
		logs, err := logparse.Decode(payload)
		if err != nil {
			return LogLoadedMsg{Error: err}
		}
		return LogLoadedMsg{Content: formatLogs(logs)}
	}

	if a.client == nil {
		return LogLoadedMsg{Error: fmt.Errorf("no client available")}
	}

	zipData, err := a.client.DownloadRunLog(a.owner, a.repo, a.selectedRun.GithubID)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}

	parsed, err := logparse.ParseZip(zipData)
	if err != nil {
		return LogLoadedMsg{Error: err}
	}

	encoded, err := parsed.Encode()
	if err != nil {
		return LogLoadedMsg{Error: err}
	}
	a.store.CacheRunLog(a.selectedRun.GithubID, encoded)

	return LogLoadedMsg{Content: formatLogs(parsed)}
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
