package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func TestBranchesEnterFromDashboard(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, cmd := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.screen != ScreenBranches {
		t.Fatalf("want ScreenBranches, got %d", a.screen)
	}
	if a.selectedCategory == nil {
		t.Fatal("selectedCategory should be set")
	}
	if cmd == nil {
		t.Fatal("expected loadBranchData cmd")
	}
}

func TestBranchDataMsgUpdatesBranches(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.branchCursor = 3 // should reset

	msg := BranchDataMsg{
		Branches: []store.BranchSummary{
			{Branch: "main", LastConclusion: "success", RunCount: 5},
			{Branch: "dev", LastConclusion: "failure", RunCount: 2},
		},
		Health: map[string][]store.CategoryHealth{
			"main": {{Conclusion: "success"}},
			"dev":  {{Conclusion: "failure"}},
		},
		Failures: map[string][]store.FailureInfo{
			"dev": {{RunNumber: 10, StepName: "lint"}},
		},
		WfStatus: map[string][]store.WorkflowStatus{
			"main": {{WorkflowName: "CI", Conclusion: "success"}},
		},
	}
	m, _ := a.Update(msg)
	a = m.(*App)

	if len(a.branchSummaries) != 2 {
		t.Fatalf("want 2 branches, got %d", len(a.branchSummaries))
	}
	if a.branchCursor != 0 {
		t.Fatalf("want cursor reset to 0, got %d", a.branchCursor)
	}
	if len(a.branchHealth["main"]) != 1 {
		t.Fatal("want main health populated")
	}
	if len(a.branchFailures["dev"]) != 1 {
		t.Fatal("want dev failures populated")
	}
	if len(a.branchWfStatus["main"]) != 1 {
		t.Fatal("want main wfStatus populated")
	}
}

func TestBranchNavigateDown(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.width = 60 // 2 columns
	a.branchSummaries = []store.BranchSummary{
		{Branch: "main"}, {Branch: "dev"}, {Branch: "feat"}, {Branch: "fix"},
	}

	m, _ := a.Update(pressKey("j"))
	a = m.(*App)
	if a.branchCursor != 2 {
		t.Fatalf("after j: want cursor=2, got %d", a.branchCursor)
	}
}

func TestBranchNavigateRight(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.branchSummaries = []store.BranchSummary{
		{Branch: "main"}, {Branch: "dev"}, {Branch: "feat"},
	}

	m, _ := a.Update(pressKey("l"))
	a = m.(*App)
	if a.branchCursor != 1 {
		t.Fatalf("after l: want cursor=1, got %d", a.branchCursor)
	}
}

func TestBranchEnterTransitions(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.branchSummaries = []store.BranchSummary{
		{Branch: "main", LastConclusion: "success", RunCount: 5},
	}

	m, cmd := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.screen != ScreenWorkflowRuns {
		t.Fatalf("want ScreenWorkflowRuns, got %d", a.screen)
	}
	if a.selectedBranch != "main" {
		t.Fatalf("want selectedBranch=main, got %q", a.selectedBranch)
	}
	if cmd == nil {
		t.Fatal("expected loadWorkflows cmd")
	}
}

func TestBranchEscReturnsToDashboard(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.branchSummaries = []store.BranchSummary{{Branch: "main"}}

	m, cmd := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenDashboard {
		t.Fatalf("want ScreenDashboard, got %d", a.screen)
	}
	if cmd == nil {
		t.Fatal("expected loadDashboardData cmd")
	}
}

func TestRenderBranchTile_WithFailure(t *testing.T) {
	a := newTestApp(t, nil, nil)
	branch := store.BranchSummary{Branch: "feature/broken", LastConclusion: "failure", RunCount: 3}
	health := []store.CategoryHealth{{Conclusion: "failure"}, {Conclusion: "success"}}
	failures := []store.FailureInfo{{RunNumber: 10, StepName: "lint"}}
	wfStatus := []store.WorkflowStatus{
		{WorkflowName: "CI", Conclusion: "failure", FailingStep: "test"},
		{WorkflowName: "Lint", Conclusion: "success"},
	}

	tile := a.renderBranchTile(branch, health, failures, wfStatus, 30, false)

	if !strings.Contains(tile, "feature/broken") {
		t.Fatal("tile should contain branch name")
	}
	if !strings.Contains(tile, "CI") {
		t.Fatal("tile should contain workflow name CI")
	}
	if !strings.Contains(tile, "test") {
		t.Fatal("tile should contain failing step")
	}
	if !strings.Contains(tile, "Lint") {
		t.Fatal("tile should contain workflow name Lint")
	}
}

func TestRenderBranchTile_Healthy(t *testing.T) {
	a := newTestApp(t, nil, nil)
	branch := store.BranchSummary{Branch: "main", LastConclusion: "success", RunCount: 10}
	health := []store.CategoryHealth{{Conclusion: "success"}, {Conclusion: "success"}}
	wfStatus := []store.WorkflowStatus{
		{WorkflowName: "CI", Conclusion: "success"},
	}

	tile := a.renderBranchTile(branch, health, nil, wfStatus, 30, false)

	if !strings.Contains(tile, "main") {
		t.Fatal("tile should contain branch name")
	}
	if !strings.Contains(tile, "CI") {
		t.Fatal("tile should contain workflow name")
	}
}
