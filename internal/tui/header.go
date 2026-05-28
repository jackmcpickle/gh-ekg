package tui

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
)

// Header renders the top bar with optional breadcrumb trail.
type Header struct {
	owner      string
	repo       string
	width      int
	breadcrumb string
}

func NewHeader(owner, repo string, width int) Header {
	return Header{owner: owner, repo: repo, width: width}
}

// SetWidth returns a copy with the new width.
func (h Header) SetWidth(w int) Header {
	h.width = w
	return h
}

// SetBreadcrumb returns a copy with updated breadcrumb trail.
func (h Header) SetBreadcrumb(parts ...string) Header {
	h.breadcrumb = strings.Join(parts, " > ")
	return h
}

func (h Header) View() string {
	style := lipgloss.NewStyle().
		Foreground(ColorPrimary).
		Background(ColorBackground).
		Bold(true)

	repo := fmt.Sprintf("%s/%s", h.owner, h.repo)
	content := fmt.Sprintf(" gh-ekg  %s", repo)
	if h.breadcrumb != "" {
		content += "  " + h.breadcrumb
	}
	content += " "

	if h.width > len(content) {
		pad := h.width - len(content)
		content += strings.Repeat("─", pad)
	}

	return style.Width(h.width).Render(content)
}
