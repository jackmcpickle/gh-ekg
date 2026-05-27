package tui

import (
	"strings"
	"testing"
)

func TestHeaderView(t *testing.T) {
	h := NewHeader("owner", "repo", 80)
	view := h.View()
	for _, want := range []string{"gh-ekg", "owner/repo"} {
		if !strings.Contains(view, want) {
			t.Errorf("header missing %q in %q", want, view)
		}
	}
}

func TestHeaderSetWidth(t *testing.T) {
	h := NewHeader("owner", "repo", 80)
	h2 := h.SetWidth(100)
	if h.width == h2.width {
		t.Error("SetWidth should return copy with new width")
	}
	if h2.width != 100 {
		t.Errorf("expected width 100, got %d", h2.width)
	}
}
