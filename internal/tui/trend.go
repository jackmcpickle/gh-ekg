package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/guptarohit/asciigraph"

	"github.com/jackmcpickle/gh-ekg/internal/store"
)

// renderTrend renders an ASCII chart of run durations with failure markers.
func renderTrend(points []store.TrendPoint, title string, width, height int) string {
	if len(points) == 0 {
		return lipgloss.NewStyle().
			Foreground(ColorSecondary).
			Italic(true).
			Render("No trend data available")
	}

	// Reverse: store returns DESC, chart needs ASC (oldest left).
	reversed := make([]store.TrendPoint, len(points))
	for i, p := range points {
		reversed[len(points)-1-i] = p
	}

	// Convert to seconds for Y axis.
	data := make([]float64, len(reversed))
	for i, p := range reversed {
		data[i] = float64(p.DurationMs) / 1000.0
	}

	// Chart dimensions.
	chartWidth := width - 12
	if chartWidth < 20 {
		chartWidth = 20
	}
	chartHeight := height - 6
	if chartHeight < 5 {
		chartHeight = 5
	}

	// Caption: run number range.
	caption := fmt.Sprintf("#%d → #%d", reversed[0].RunNumber, reversed[len(reversed)-1].RunNumber)

	chart := asciigraph.Plot(data,
		asciigraph.Height(chartHeight),
		asciigraph.Width(chartWidth),
		asciigraph.Caption(caption),
	)

	// Legend: mark failed runs.
	var failedNums []string
	for _, p := range reversed {
		if p.Conclusion == "failure" {
			failedNums = append(failedNums, fmt.Sprintf("#%d", p.RunNumber))
		}
	}

	titleStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	chartStyle := lipgloss.NewStyle().Foreground(ColorSecondary)
	failStyle := lipgloss.NewStyle().Foreground(ColorFailure)

	var parts []string
	parts = append(parts, titleStyle.Render(title))
	parts = append(parts, "")
	parts = append(parts, chartStyle.Render(chart))
	parts = append(parts, "")

	if len(failedNums) > 0 {
		parts = append(parts, failStyle.Render("✗ Failed: "+strings.Join(failedNums, ", ")))
	}

	return strings.Join(parts, "\n")
}

// TrendDataMsg carries trend data into the TUI update loop.
type TrendDataMsg struct {
	Points []store.TrendPoint
	Title  string
}
