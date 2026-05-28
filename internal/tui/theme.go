package tui

import (
	"fmt"
	"image/color"
	"strings"
	"time"

	"charm.land/lipgloss/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

var (
	ColorBackground = lipgloss.Color("#1b2838")
	ColorBorder     = lipgloss.Color("#6b8fa3")
	ColorSelected   = lipgloss.Color("#5ba4cf")
	ColorSuccess    = lipgloss.Color("#7fb685")
	ColorFailure    = lipgloss.Color("#e06c75")
	ColorRunning    = lipgloss.Color("#f5a623")
	ColorPrimary    = lipgloss.Color("#e8e1d5")
	ColorSecondary  = lipgloss.Color("#8ba4b8")
	ColorHeartFull  = lipgloss.Color("#e85d75")
	ColorHeartEmpty = lipgloss.Color("#4a5568")
	ColorRowSuccess = lipgloss.Color("#1b2e28")
	ColorRowFailure = lipgloss.Color("#2e1b1b")
	ColorRowRunning = lipgloss.Color("#2e2818")
)

func StatusGlyph(status, conclusion string) string {
	if status == "completed" {
		switch conclusion {
		case "success":
			return "✓"
		case "failure":
			return "✗"
		case "cancelled":
			return "⊘"
		default:
			return "?"
		}
	}
	switch status {
	case "in_progress":
		return "⟳"
	case "queued":
		return "○"
	default:
		return "?"
	}
}

func StatusColor(status, conclusion string) color.Color {
	if status == "completed" {
		switch conclusion {
		case "success":
			return ColorSuccess
		case "failure":
			return ColorFailure
		case "cancelled":
			return ColorSecondary
		default:
			return ColorSecondary
		}
	}
	switch status {
	case "in_progress":
		return ColorRunning
	case "queued":
		return ColorSecondary
	default:
		return ColorSecondary
	}
}

func FormatDuration(ms int64) string {
	secs := ms / 1000
	if secs < 1 {
		return "0s"
	}
	if secs < 60 {
		return fmt.Sprintf("%ds", secs)
	}
	mins := secs / 60
	secs = secs % 60
	if mins < 60 {
		return fmt.Sprintf("%dm%02ds", mins, secs)
	}
	hours := mins / 60
	mins = mins % 60
	return fmt.Sprintf("%dh%02dm", hours, mins)
}

func FormatBytes(n int64) string {
	switch {
	case n < 1024:
		return fmt.Sprintf("%d B", n)
	case n < 1024*1024:
		return fmt.Sprintf("%.1f KB", float64(n)/1024)
	default:
		return fmt.Sprintf("%.1f MB", float64(n)/(1024*1024))
	}
}

func FormatAge(t time.Time) string {
	d := time.Since(t)
	if d < time.Minute {
		return "just now"
	}
	if d < time.Hour {
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	}
	if d < 24*time.Hour {
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	}
	return fmt.Sprintf("%dd ago", int(d.Hours()/24))
}

func RenderHearts(health []store.CategoryHealth, max int) string {
	fullHeart := lipgloss.NewStyle().Foreground(ColorHeartFull).Render("♥")
	emptyHeart := lipgloss.NewStyle().Foreground(ColorHeartEmpty).Render("♡")
	var sb strings.Builder
	for i := 0; i < max; i++ {
		if i < len(health) && health[i].Conclusion == "success" {
			sb.WriteString(fullHeart)
		} else {
			sb.WriteString(emptyHeart)
		}
	}
	return sb.String()
}
