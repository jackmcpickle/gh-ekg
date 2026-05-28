package tui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func TestJumpToFailureFromDashboard(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenDashboard
	a.selectedCategory = &DefaultCategories[0]

	m, _ := a.Update(JumpToFailureMsg{Info: store.FailureInfo{RunID: 1, RunNumber: 42, StepName: "test"}})
	a = m.(*App)

	if a.screen != ScreenLogs {
		t.Fatalf("want ScreenLogs, got %d", a.screen)
	}
	if a.breadcrumb == nil {
		t.Fatal("breadcrumb should be set")
	}
	if a.breadcrumb.FromScreen != ScreenDashboard {
		t.Fatalf("want FromScreen=ScreenDashboard, got %d", a.breadcrumb.FromScreen)
	}
	if a.selectedRun.GithubID != 1 {
		t.Fatalf("want selectedRun.GithubID=1, got %d", a.selectedRun.GithubID)
	}
	if a.selectedRun.RunNumber != 42 {
		t.Fatalf("want RunNumber=42, got %d", a.selectedRun.RunNumber)
	}
	if !a.logFetching {
		t.Fatal("logFetching should be true")
	}
}

func TestJumpToFailureFromBranch(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.selectedCategory = &DefaultCategories[0]
	a.selectedBranch = "main"

	m, _ := a.Update(JumpToFailureMsg{Info: store.FailureInfo{RunID: 5, RunNumber: 99, StepName: "lint"}})
	a = m.(*App)

	if a.screen != ScreenLogs {
		t.Fatalf("want ScreenLogs, got %d", a.screen)
	}
	if a.breadcrumb == nil {
		t.Fatal("breadcrumb should be set")
	}
	if a.breadcrumb.FromScreen != ScreenBranches {
		t.Fatalf("want FromScreen=ScreenBranches, got %d", a.breadcrumb.FromScreen)
	}
	if a.breadcrumb.Branch != "main" {
		t.Fatalf("want breadcrumb.Branch=main, got %q", a.breadcrumb.Branch)
	}
}

func TestJumpToFailureFromTerrain(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.selectedCategory = &DefaultCategories[0]
	a.selectedBranch = "feat"

	m, _ := a.Update(JumpToFailureMsg{Info: store.FailureInfo{RunID: 10, RunNumber: 200, StepName: "build"}})
	a = m.(*App)

	if a.screen != ScreenLogs {
		t.Fatalf("want ScreenLogs, got %d", a.screen)
	}
	if a.breadcrumb == nil {
		t.Fatal("breadcrumb should be set")
	}
	if a.breadcrumb.FromScreen != ScreenTerrainRows {
		t.Fatalf("want FromScreen=ScreenTerrainRows, got %d", a.breadcrumb.FromScreen)
	}
}

func TestEscFromJumpedLogs_ReturnsToCaller(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenLogs
	a.logContent = "some logs"
	a.breadcrumb = &Breadcrumb{
		Category:   &DefaultCategories[0],
		Branch:     "main",
		FromScreen: ScreenDashboard,
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = m.(*App)

	if a.screen != ScreenDashboard {
		t.Fatalf("want ScreenDashboard, got %d", a.screen)
	}
	if a.breadcrumb != nil {
		t.Fatal("breadcrumb should be nil after returning")
	}
	if a.logContent != "" {
		t.Fatal("logContent should be cleared")
	}
	if cmd == nil {
		t.Fatal("expected loadDashboardData cmd")
	}
}

func TestEscFromNormalLogs_ReturnsToDetail(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenLogs
	a.logContent = "some logs"

	m, _ := a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = m.(*App)

	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
	if a.breadcrumb != nil {
		t.Fatal("breadcrumb should remain nil")
	}
	if a.logContent != "" {
		t.Fatal("logContent should be cleared")
	}
}

func TestEscFromDetailToTerrain(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.prevScreen = ScreenTerrainRows
	a.selectedCategory = &DefaultCategories[0]

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = m.(*App)

	if a.screen != ScreenTerrainRows {
		t.Fatalf("want ScreenTerrainRows, got %d", a.screen)
	}
	if a.prevScreen != 0 {
		t.Fatalf("want prevScreen reset to 0, got %d", a.prevScreen)
	}
	if cmd == nil {
		t.Fatal("expected loadTerrainData cmd")
	}
}

func TestDashboardEnterOnFailedTile_JumpsToFailure(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenDashboard
	a.dashboardFailures = map[string]*store.FailureInfo{
		DefaultCategories[0].Name: {RunID: 1, RunNumber: 42, StepName: "test"},
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	a = m.(*App)

	if a.selectedCategory == nil {
		t.Fatal("selectedCategory should be set")
	}
	if cmd == nil {
		t.Fatal("expected jumpToFailure cmd")
	}
	msg := cmd()
	if jumpMsg, ok := msg.(JumpToFailureMsg); !ok {
		t.Fatalf("want JumpToFailureMsg, got %T", msg)
	} else if jumpMsg.Info.RunNumber != 42 {
		t.Fatalf("want RunNumber=42, got %d", jumpMsg.Info.RunNumber)
	}
}

func TestBranchEnterOnFailedBranch_JumpsToFailure(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenBranches
	a.branchSummaries = []store.BranchSummary{
		{Branch: "main", LastConclusion: "failure", RunCount: 5},
	}
	a.branchFailures = map[string][]store.FailureInfo{
		"main": {{RunID: 3, RunNumber: 77, StepName: "lint"}},
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	a = m.(*App)

	if a.selectedBranch != "main" {
		t.Fatalf("want selectedBranch=main, got %q", a.selectedBranch)
	}
	if cmd == nil {
		t.Fatal("expected jumpToFailure cmd")
	}
	msg := cmd()
	if jumpMsg, ok := msg.(JumpToFailureMsg); !ok {
		t.Fatalf("want JumpToFailureMsg, got %T", msg)
	} else if jumpMsg.Info.RunNumber != 77 {
		t.Fatalf("want RunNumber=77, got %d", jumpMsg.Info.RunNumber)
	}
}

func TestTerrainEnterOnFailedRow_JumpsToFailure(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = []store.TerrainRun{
		{
			Run:          store.Run{GithubID: 2, RunNumber: 481, Status: "completed", Conclusion: "failure"},
			WorkflowName: "CI",
			FailingStep:  "test",
		},
	}

	_, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil {
		t.Fatal("expected jumpToFailure cmd")
	}
	msg := cmd()
	if jumpMsg, ok := msg.(JumpToFailureMsg); !ok {
		t.Fatalf("want JumpToFailureMsg, got %T", msg)
	} else {
		if jumpMsg.Info.RunID != 2 {
			t.Fatalf("want RunID=2, got %d", jumpMsg.Info.RunID)
		}
		if jumpMsg.Info.StepName != "test" {
			t.Fatalf("want StepName=test, got %q", jumpMsg.Info.StepName)
		}
	}
}

func TestTerrainEnterOnSuccessRow_GoesToDetail(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = []store.TerrainRun{
		{
			Run:          store.Run{GithubID: 1, RunNumber: 482, Status: "completed", Conclusion: "success"},
			WorkflowName: "CI",
		},
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	a = m.(*App)

	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
	if a.prevScreen != ScreenTerrainRows {
		t.Fatalf("want prevScreen=ScreenTerrainRows, got %d", a.prevScreen)
	}
	if cmd == nil {
		t.Fatal("expected loadJobs cmd")
	}
}

func TestEscFromJumpedLogs_ReturnsToBranches(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenLogs
	a.logContent = "fail logs"
	a.selectedCategory = &DefaultCategories[0]
	a.breadcrumb = &Breadcrumb{
		Category:   &DefaultCategories[0],
		Branch:     "dev",
		FromScreen: ScreenBranches,
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = m.(*App)

	if a.screen != ScreenBranches {
		t.Fatalf("want ScreenBranches, got %d", a.screen)
	}
	if a.breadcrumb != nil {
		t.Fatal("breadcrumb should be nil")
	}
	if cmd == nil {
		t.Fatal("expected loadBranchData cmd")
	}
}

func TestEscFromJumpedLogs_ReturnsToTerrain(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenLogs
	a.logContent = "fail logs"
	a.selectedCategory = &DefaultCategories[0]
	a.breadcrumb = &Breadcrumb{
		Category:   &DefaultCategories[0],
		Branch:     "main",
		FromScreen: ScreenTerrainRows,
	}

	m, cmd := a.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	a = m.(*App)

	if a.screen != ScreenTerrainRows {
		t.Fatalf("want ScreenTerrainRows, got %d", a.screen)
	}
	if a.breadcrumb != nil {
		t.Fatal("breadcrumb should be nil")
	}
	if cmd == nil {
		t.Fatal("expected loadTerrainData cmd")
	}
}
