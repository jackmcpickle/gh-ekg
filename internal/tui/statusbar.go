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
	owner         string
	repo          string
	width         int
	status        PollStatus
	errMsg        string
	activeCount   int
	rateRemaining int
	cadence       string
	dbSize        int64
}

func NewStatusBar(owner, repo string, width int) StatusBar {
	return StatusBar{owner: owner, repo: repo, width: width, cadence: "60s", rateRemaining: -1}
}

func (sb *StatusBar) SetStatus(s PollStatus, errMsg string) {
	sb.status = s
	sb.errMsg = errMsg
}

func (sb *StatusBar) SetPollInfo(activeCount, rateRemaining int) {
	sb.activeCount = activeCount
	sb.rateRemaining = rateRemaining
	switch {
	case rateRemaining >= 0 && rateRemaining < 10:
		sb.cadence = "120s"
	case activeCount > 0:
		sb.cadence = "10s"
	default:
		sb.cadence = "60s"
	}
}

func (sb *StatusBar) SetDBSize(size int64) {
	sb.dbSize = size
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
		indicator = dot + " " + sb.cadence
	case PollFetching:
		dot := lipgloss.NewStyle().Foreground(ColorRunning).Render("●")
		indicator = dot + " fetching"
	case PollError:
		dot := lipgloss.NewStyle().Foreground(ColorFailure).Render("●")
		if sb.errMsg != "" {
			indicator = dot + " " + sb.errMsg
		} else {
			indicator = dot + " error"
		}
	}

	repo := fmt.Sprintf("%s/%s", sb.owner, sb.repo)

	var extras []string
	if sb.dbSize > 0 {
		extras = append(extras, "DB: "+FormatBytes(sb.dbSize))
	}
	if sb.activeCount > 0 {
		extras = append(extras, fmt.Sprintf("%d running", sb.activeCount))
	}
	if sb.rateRemaining >= 0 {
		extras = append(extras, fmt.Sprintf("%d/5000", sb.rateRemaining))
	}

	content := fmt.Sprintf(" gh-ekg  %s  %s", repo, indicator)
	if len(extras) > 0 {
		content += "  " + strings.Join(extras, "  ")
	}
	content += " "

	if sb.width > len(content) {
		pad := sb.width - len(content)
		content = strings.Repeat("─", pad/2) + content
	}

	return base.Width(sb.width).Render(content)
}
