package tui

import (
	"strings"
	"testing"
)

func TestStatusBar_Idle(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollIdle, "")
	if !strings.Contains(sb.View(), "60s") {
		t.Error("expected cadence 60s")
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
	if !strings.Contains(sb.View(), "timeout") {
		t.Error("expected error message")
	}
}

func TestStatusBar_ErrorMsg(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetStatus(PollError, "timeout")
	if !strings.Contains(sb.View(), "timeout") {
		t.Error("expected error message in view")
	}
}

func TestStatusBar_PollInfo(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 120)
	sb.SetStatus(PollIdle, "")
	sb.SetPollInfo(2, 4800)
	view := sb.View()
	if !strings.Contains(view, "10s") {
		t.Error("expected active cadence 10s")
	}
	if !strings.Contains(view, "2 running") {
		t.Error("expected active count")
	}
	if !strings.Contains(view, "4800/5000") {
		t.Error("expected rate limit")
	}
}

func TestStatusBar_RateLimited(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 120)
	sb.SetPollInfo(0, 5)
	if sb.cadence != "120s" {
		t.Errorf("expected cadence 120s, got %s", sb.cadence)
	}
}

func TestStatusBar_SetWidth(t *testing.T) {
	sb := NewStatusBar("owner", "repo", 80)
	sb.SetWidth(120)
	if sb.width != 120 {
		t.Errorf("expected width 120, got %d", sb.width)
	}
}
