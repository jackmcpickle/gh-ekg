package tui

import (
	"strings"
	"testing"
	"time"

	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func TestStatusGlyph(t *testing.T) {
	tests := []struct {
		status, conclusion, want string
	}{
		{"completed", "success", "✓"},
		{"completed", "failure", "✗"},
		{"completed", "cancelled", "⊘"},
		{"in_progress", "", "⟳"},
		{"queued", "", "○"},
	}
	for _, tt := range tests {
		t.Run(tt.status+"_"+tt.conclusion, func(t *testing.T) {
			got := StatusGlyph(tt.status, tt.conclusion)
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatDuration(t *testing.T) {
	tests := []struct {
		ms   int64
		want string
	}{
		{0, "0s"},
		{500, "0s"},
		{5000, "5s"},
		{65000, "1m05s"},
		{3661000, "1h01m"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatDuration(tt.ms)
			if got != tt.want {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		n    int64
		want string
	}{
		{0, "0 B"},
		{512, "512 B"},
		{1024, "1.0 KB"},
		{1536, "1.5 KB"},
		{1048576, "1.0 MB"},
		{2621440, "2.5 MB"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatBytes(tt.n)
			if got != tt.want {
				t.Errorf("got %q", got)
			}
		})
	}
}

func makeHealth(conclusions ...string) []store.CategoryHealth {
	h := make([]store.CategoryHealth, len(conclusions))
	for i, c := range conclusions {
		h[i] = store.CategoryHealth{Conclusion: c}
	}
	return h
}

func stripANSI(s string) string {
	var out strings.Builder
	i := 0
	for i < len(s) {
		if s[i] == '\x1b' && i+1 < len(s) && s[i+1] == '[' {
			i += 2
			for i < len(s) && s[i] != 'm' {
				i++
			}
			i++
		} else {
			out.WriteByte(s[i])
			i++
		}
	}
	return out.String()
}

func countHearts(s, heart string) int {
	return strings.Count(stripANSI(s), heart)
}

func TestRenderHearts_AllSuccess(t *testing.T) {
	health := makeHealth(
		"success", "success", "success", "success", "success",
		"success", "success", "success", "success", "success",
	)
	result := RenderHearts(health, 10)
	if countHearts(result, "♥") != 10 {
		t.Errorf("want 10 full hearts, got %q", stripANSI(result))
	}
	if countHearts(result, "♡") != 0 {
		t.Errorf("want 0 empty hearts, got %q", stripANSI(result))
	}
}

func TestRenderHearts_Mixed(t *testing.T) {
	health := makeHealth("success", "failure", "success", "cancelled", "success")
	result := RenderHearts(health, 5)
	if countHearts(result, "♥") != 3 {
		t.Errorf("want 3 full hearts, got %q", stripANSI(result))
	}
	if countHearts(result, "♡") != 2 {
		t.Errorf("want 2 empty hearts, got %q", stripANSI(result))
	}
}

func TestRenderHearts_PadEmpty(t *testing.T) {
	health := makeHealth("success", "success", "success")
	result := RenderHearts(health, 10)
	if countHearts(result, "♥") != 3 {
		t.Errorf("want 3 full hearts, got %q", stripANSI(result))
	}
	if countHearts(result, "♡") != 7 {
		t.Errorf("want 7 empty hearts, got %q", stripANSI(result))
	}
}

func TestRenderHearts_Empty(t *testing.T) {
	result := RenderHearts(nil, 10)
	if countHearts(result, "♥") != 0 {
		t.Errorf("want 0 full hearts, got %q", stripANSI(result))
	}
	if countHearts(result, "♡") != 10 {
		t.Errorf("want 10 empty hearts, got %q", stripANSI(result))
	}
}

func TestDefaultCategories(t *testing.T) {
	if len(DefaultCategories) != 4 {
		t.Fatalf("want 4 categories, got %d", len(DefaultCategories))
	}
	expected := []struct {
		name   string
		events []string
	}{
		{"pr_checks", []string{"pull_request", "pull_request_target"}},
		{"recurring", []string{"schedule"}},
		{"deployments", []string{"push", "release"}},
		{"manual", []string{"workflow_dispatch"}},
	}
	for i, e := range expected {
		cat := DefaultCategories[i]
		if cat.Name != e.name {
			t.Errorf("[%d] name: want %q got %q", i, e.name, cat.Name)
		}
		if len(cat.Events) != len(e.events) {
			t.Errorf("[%d] events len: want %d got %d", i, len(e.events), len(cat.Events))
			continue
		}
		for j, ev := range e.events {
			if cat.Events[j] != ev {
				t.Errorf("[%d][%d] event: want %q got %q", i, j, ev, cat.Events[j])
			}
		}
	}
}

func TestFormatAge(t *testing.T) {
	now := time.Now()
	tests := []struct {
		t    time.Time
		want string
	}{
		{now.Add(-30 * time.Second), "just now"},
		{now.Add(-2 * time.Minute), "2m ago"},
		{now.Add(-90 * time.Minute), "1h ago"},
		{now.Add(-48 * time.Hour), "2d ago"},
	}
	for _, tt := range tests {
		t.Run(tt.want, func(t *testing.T) {
			got := FormatAge(tt.t)
			if got != tt.want {
				t.Errorf("got %q", got)
			}
		})
	}
}
