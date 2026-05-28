package tui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func testTerrainRuns() []store.TerrainRun {
	return []store.TerrainRun{
		{
			Run:          store.Run{GithubID: 1, RunNumber: 482, Event: "push", Status: "completed", Conclusion: "success", HeadBranch: "main", Actor: "jack", DurationMs: 134000, CreatedAt: time.Now().Add(-12 * time.Minute).Format(time.RFC3339)},
			WorkflowName: "CI",
		},
		{
			Run:          store.Run{GithubID: 2, RunNumber: 481, Event: "pull_request", Status: "completed", Conclusion: "failure", HeadBranch: "feature/auth", Actor: "jack", DurationMs: 118000, CreatedAt: time.Now().Add(-28 * time.Minute).Format(time.RFC3339)},
			WorkflowName: "CI",
			FailingStep:  "test",
		},
		{
			Run:          store.Run{GithubID: 3, RunNumber: 480, Event: "push", Status: "in_progress", Conclusion: "", HeadBranch: "main", Actor: "bot", DurationMs: 0, CreatedAt: time.Now().Add(-1 * time.Minute).Format(time.RFC3339)},
			WorkflowName: "CI",
		},
	}
}

func TestTerrainDataMsgUpdatesRuns(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainCursor = 2

	runs := testTerrainRuns()
	m, _ := a.Update(TerrainDataMsg{Runs: runs})
	a = m.(*App)

	if len(a.terrainRuns) != 3 {
		t.Fatalf("want 3 runs, got %d", len(a.terrainRuns))
	}
	if a.terrainCursor != 0 {
		t.Fatalf("want cursor reset to 0, got %d", a.terrainCursor)
	}
	if a.terrainOffset != 0 {
		t.Fatalf("want offset reset to 0, got %d", a.terrainOffset)
	}
}

func TestTerrainNavigateDown(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = testTerrainRuns()

	m, _ := a.Update(pressKey("j"))
	a = m.(*App)
	if a.terrainCursor != 1 {
		t.Fatalf("after j: want cursor=1, got %d", a.terrainCursor)
	}

	m, _ = a.Update(pressKey("j"))
	a = m.(*App)
	if a.terrainCursor != 2 {
		t.Fatalf("after 2nd j: want cursor=2, got %d", a.terrainCursor)
	}

	// at end, should not go past
	m, _ = a.Update(pressKey("j"))
	a = m.(*App)
	if a.terrainCursor != 2 {
		t.Fatalf("j at end: want cursor=2, got %d", a.terrainCursor)
	}
}

func TestTerrainNavigateUp(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = testTerrainRuns()
	a.terrainCursor = 2

	m, _ := a.Update(pressKey("k"))
	a = m.(*App)
	if a.terrainCursor != 1 {
		t.Fatalf("after k: want cursor=1, got %d", a.terrainCursor)
	}

	m, _ = a.Update(pressKey("k"))
	a = m.(*App)
	if a.terrainCursor != 0 {
		t.Fatalf("after 2nd k: want cursor=0, got %d", a.terrainCursor)
	}

	// at top, should not go negative
	m, _ = a.Update(pressKey("k"))
	a = m.(*App)
	if a.terrainCursor != 0 {
		t.Fatalf("k at top: want cursor=0, got %d", a.terrainCursor)
	}
}

func TestTerrainEnterOnSuccess(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = testTerrainRuns()
	a.terrainCursor = 0 // success run

	m, cmd := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
	if a.selectedRun.GithubID != 1 {
		t.Fatalf("want selectedRun.GithubID=1, got %d", a.selectedRun.GithubID)
	}
	if a.selectedRun.RunNumber != 482 {
		t.Fatalf("want RunNumber=482, got %d", a.selectedRun.RunNumber)
	}
	if cmd == nil {
		t.Fatal("expected loadJobs cmd")
	}
}

func TestTerrainEscReturnsToBranches(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.selectedCategory = &DefaultCategories[0]
	a.terrainRuns = testTerrainRuns()

	m, cmd := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenBranches {
		t.Fatalf("want ScreenBranches, got %d", a.screen)
	}
	if cmd == nil {
		t.Fatal("expected loadBranchData cmd")
	}
}

func TestTerrainSlashFilter(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.eventFilters = []string{"", "pull_request", "push"}
	a.terrainRuns = testTerrainRuns()

	m, cmd := a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "pull_request" {
		t.Fatalf("want pull_request, got %q", a.eventFilter)
	}
	if cmd == nil {
		t.Fatal("expected loadTerrainData cmd")
	}

	m, _ = a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "push" {
		t.Fatalf("want push, got %q", a.eventFilter)
	}

	m, _ = a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "" {
		t.Fatalf("want empty, got %q", a.eventFilter)
	}
}

func TestRenderTerrainScreen_HasColumns(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = testTerrainRuns()

	output := a.render()

	if !strings.Contains(output, "#482") {
		t.Fatal("should contain run number #482")
	}
	if !strings.Contains(output, "CI") {
		t.Fatal("should contain workflow name CI")
	}
	if !strings.Contains(output, "push") {
		t.Fatal("should contain event push")
	}
	if !strings.Contains(output, "jack") {
		t.Fatal("should contain actor jack")
	}
	if !strings.Contains(output, "test") {
		t.Fatal("should contain failing step name")
	}
}

func TestRenderTerrainScreen_Empty(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenTerrainRows
	a.terrainRuns = nil

	output := a.render()
	if !strings.Contains(output, "No runs found") {
		t.Fatal("should show 'No runs found' when empty")
	}
}
