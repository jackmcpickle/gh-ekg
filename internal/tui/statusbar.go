package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// PollStatus represents the current polling state.
type PollStatus int

const (
	PollIdle     PollStatus = iota
	PollFetching            // amber indicator
	PollError               // red indicator + message
)

// StatusBar renders the bottom bar with poll status indicator.
type StatusBar struct {
	owner  string
	repo   string
	width  int
	status PollStatus
	errMsg string
}

func NewStatusBar(owner, repo string, width int) StatusBar {
	return StatusBar{owner: owner, repo: repo, width: width}
}

func (sb *StatusBar) SetStatus(s PollStatus, errMsg string) {
	sb.status = s
	sb.errMsg = errMsg
}

func (sb *StatusBar) SetWidth(w int) {
	sb.width = w
}

func (sb StatusBar) View() string {
	base := lipgloss.NewStyle().
		Background(ColorBackground).
		Foreground(ColorSecondary)

	var indicator string
	switch sb.status {
	case PollIdle:
		dot := lipgloss.NewStyle().Foreground(ColorSuccess).Render("●")
		indicator = dot + " idle"
	case PollFetching:
		dot := lipgloss.NewStyle().Foreground(ColorRunning).Render("●")
		indicator = dot + " fetching"
	case PollError:
		dot := lipgloss.NewStyle().Foreground(ColorFailure).Render("●")
		msg := sb.errMsg
		if msg != "" {
			indicator = dot + fmt.Sprintf(" error: %s", msg)
		} else {
			indicator = dot + " error"
		}
	}

	repo := fmt.Sprintf("%s/%s", sb.owner, sb.repo)
	content := fmt.Sprintf(" gh-ekg  %s  %s ", repo, indicator)

	if sb.width > len(content) {
		pad := sb.width - len(content)
		content = strings.Repeat("─", pad/2) + content
	}

	return base.Width(sb.width).Render(content)
}
