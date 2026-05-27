package tui

import (
	"strings"
	"testing"
)

func TestStatusBar_Idle(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollIdle, "")
	if !strings.Contains(sb.View(), "idle") {
		t.Error("expected idle")
	}
}

func TestStatusBar_Fetching(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollFetching, "")
	if !strings.Contains(sb.View(), "fetching") {
		t.Error("expected fetching")
	}
}

func TestStatusBar_Error(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollError, "timeout")
	if !strings.Contains(sb.View(), "error") {
		t.Error("expected error")
	}
}

func TestStatusBar_ErrorMsg(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollError, "timeout")
	if !strings.Contains(sb.View(), "timeout") {
		t.Error("expected error message in view")
	}
}

func TestStatusBar_SetWidth(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetWidth(120)
	if sb.width != 120 {
		t.Errorf("expected width 120, got %d", sb.width)
	}
}
