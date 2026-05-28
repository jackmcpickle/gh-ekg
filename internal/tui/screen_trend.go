package tui

import "charm.land/lipgloss/v2"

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
