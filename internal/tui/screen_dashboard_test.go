package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func TestDashboardIsInitialScreen(t *testing.T) {
	a := newTestApp(t, nil, nil)
	if a.screen != ScreenDashboard {
		t.Fatalf("want ScreenDashboard (0), got %d", a.screen)
	}
}

func TestDashboardDataMsgUpdatesHealth(t *testing.T) {
	a := newTestApp(t, nil, nil)

	health := map[string][]store.CategoryHealth{
		"pr_checks": {{Conclusion: "success"}, {Conclusion: "failure"}},
	}
	failures := map[string]*store.FailureInfo{
		"pr_checks": {RunNumber: 42, StepName: "lint"},
	}
	m, _ := a.Update(DashboardDataMsg{Health: health, Failures: failures})
	a = m.(*App)

	if len(a.dashboardHealth["pr_checks"]) != 2 {
		t.Fatalf("want 2 health entries, got %d", len(a.dashboardHealth["pr_checks"]))
	}
	if a.dashboardFailures["pr_checks"].RunNumber != 42 {
		t.Fatalf("want RunNumber 42, got %d", a.dashboardFailures["pr_checks"].RunNumber)
	}
}

func TestDashboardNavigateDown(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.width = 60 // 2 columns

	// cursor starts at 0, down should move by cols (2)
	m, _ := a.Update(pressKey("j"))
	a = m.(*App)
	if a.dashboardCursor != 2 {
		t.Fatalf("after j: want cursor=2, got %d", a.dashboardCursor)
	}

	// at 2 with 4 categories, j shouldn't go past 3
	m, _ = a.Update(pressKey("j"))
	a = m.(*App)
	if a.dashboardCursor != 2 {
		t.Fatalf("j at bottom: want cursor=2, got %d", a.dashboardCursor)
	}
}

func TestDashboardNavigateRight(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, _ := a.Update(pressKey("l"))
	a = m.(*App)
	if a.dashboardCursor != 1 {
		t.Fatalf("after l: want cursor=1, got %d", a.dashboardCursor)
	}

	m, _ = a.Update(pressKey("l"))
	a = m.(*App)
	if a.dashboardCursor != 2 {
		t.Fatalf("after 2nd l: want cursor=2, got %d", a.dashboardCursor)
	}
}

func TestDashboardEnterTransitions(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, cmd := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.screen != ScreenWorkflowRuns {
		t.Fatalf("want ScreenWorkflowRuns, got %d", a.screen)
	}
	if a.selectedCategory == nil {
		t.Fatal("selectedCategory should be set")
	}
	if a.selectedCategory.Name != DefaultCategories[0].Name {
		t.Fatalf("want category %q, got %q", DefaultCategories[0].Name, a.selectedCategory.Name)
	}
	if cmd == nil {
		t.Fatal("expected loadWorkflows cmd")
	}
}

func TestRenderCategoryTile_Healthy(t *testing.T) {
	a := newTestApp(t, nil, nil)
	health := []store.CategoryHealth{
		{Conclusion: "success"},
		{Conclusion: "success"},
	}
	cat := Category{Name: "test", Label: "Test"}
	tile := a.renderCategoryTile(cat, health, nil, 30, false)

	if !strings.Contains(tile, "Test") {
		t.Fatal("tile should contain category label")
	}
	if !strings.Contains(tile, "healthy") {
		t.Fatal("tile should contain healthy text")
	}
}

func TestRenderCategoryTile_Failed(t *testing.T) {
	a := newTestApp(t, nil, nil)
	health := []store.CategoryHealth{
		{Conclusion: "failure"},
	}
	failure := &store.FailureInfo{RunNumber: 99, StepName: "build"}
	cat := Category{Name: "test", Label: "Test"}
	tile := a.renderCategoryTile(cat, health, failure, 30, false)

	if !strings.Contains(tile, "#99") {
		t.Fatal("tile should contain run number")
	}
	if !strings.Contains(tile, "build") {
		t.Fatal("tile should contain step name")
	}
}

func TestRenderCategoryTile_NoData(t *testing.T) {
	a := newTestApp(t, nil, nil)
	cat := Category{Name: "test", Label: "Test"}
	tile := a.renderCategoryTile(cat, nil, nil, 30, false)

	if !strings.Contains(tile, "No recent") {
		t.Fatal("tile should contain 'No recent' text")
	}
}

func TestRenderDashboardScreen_HasGrid(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.dashboardHealth = map[string][]store.CategoryHealth{
		"pr_checks":   {{Conclusion: "success"}},
		"recurring":   {},
		"deployments": {},
		"manual":      {},
	}
	a.dashboardFailures = map[string]*store.FailureInfo{}

	out := a.renderDashboardScreen()
	if !strings.Contains(out, "PR Checks") {
		t.Fatal("dashboard should contain 'PR Checks' label")
	}
	if !strings.Contains(out, "Recurring") {
		t.Fatal("dashboard should contain 'Recurring' label")
	}
}

func TestAnimTickMsg_IncreasesFrame(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.dashboardHealth = map[string][]store.CategoryHealth{
		"pr_checks": {{Conclusion: ""}}, // active
	}
	before := a.animFrame

	m, cmd := a.Update(AnimTickMsg{})
	a = m.(*App)
	if a.animFrame != before+1 {
		t.Fatalf("want animFrame %d, got %d", before+1, a.animFrame)
	}
	if cmd == nil {
		t.Fatal("expected another tick cmd when active runs exist")
	}
}
