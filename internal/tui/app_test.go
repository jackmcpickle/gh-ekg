package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func newTestApp(t *testing.T) *App {
	t.Helper()
	return &App{
		owner: "owner", repo: "repo",
		width: 80, height: 24,
		header:       NewHeader("owner", "repo", 80),
		statusBar:    NewStatusBar("owner", "repo", 80),
		eventFilters: []string{"", "pull_request", "schedule", "workflow_dispatch", "push"},
	}
}

func pressKey(text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: rune(text[0]), Text: text}
}

func pressSpecial(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

func TestQTriggersQuit(t *testing.T) {
	a := newTestApp(t)

	_, cmd := a.Update(pressKey("q"))
	if cmd == nil {
		t.Fatal("q: want a quit cmd, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("q: want QuitMsg, got %T", msg)
	}
}

func TestCtrlCTriggersQuit(t *testing.T) {
	a := newTestApp(t)

	ctrlC := tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	_, cmd := a.Update(ctrlC)
	if cmd == nil {
		t.Fatal("ctrl+c: want a quit cmd, got nil")
	}
	msg := cmd()
	if _, ok := msg.(tea.QuitMsg); !ok {
		t.Fatalf("ctrl+c: want QuitMsg, got %T", msg)
	}
}

func TestWindowSizeMsgUpdatesSize(t *testing.T) {
	a := newTestApp(t)

	m, _ := a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a = m.(*App)
	if a.width != 120 || a.height != 40 {
		t.Fatalf("want 120x40, got %dx%d", a.width, a.height)
	}
}

func TestLKeyOnCompletedRunTransitionsToLogs(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "completed", Conclusion: "success", RunNumber: 42}

	m, cmd := a.Update(pressKey("l"))
	a = m.(*App)
	if a.screen != ScreenLogs {
		t.Fatalf("want ScreenLogs, got %d", a.screen)
	}
	if !a.logFetching {
		t.Fatal("logFetching should be true")
	}
	if cmd == nil {
		t.Fatal("expected fetchLog cmd")
	}
}

func TestLKeyOnInProgressRunStaysOnDetail(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "in_progress", RunNumber: 42}

	m, _ := a.Update(pressKey("l"))
	a = m.(*App)
	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
}

func TestEscFromLogsReturnsToDetail(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenLogs
	a.logContent = "some logs"

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
	if a.logContent != "" {
		t.Fatal("logContent should be cleared")
	}
}

func TestLogLoadedMsgUpdatesContent(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenLogs
	a.logFetching = true

	m, _ := a.Update(LogLoadedMsg{Content: "log text here"})
	a = m.(*App)
	if a.logFetching {
		t.Fatal("logFetching should be false")
	}
	if a.logContent != "log text here" {
		t.Fatalf("want 'log text here', got %q", a.logContent)
	}
}

func TestLogLoadedMsgWithError(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenLogs
	a.logFetching = true

	m, _ := a.Update(LogLoadedMsg{Error: fmt.Errorf("fetch failed")})
	a = m.(*App)
	if !strings.Contains(a.logContent, "fetch failed") {
		t.Fatalf("want error in logContent, got %q", a.logContent)
	}
}

func TestRKeyShowsRerunPrompt(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "completed", RunNumber: 42}

	m, _ := a.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	a = m.(*App)
	if !a.rerunPrompt {
		t.Fatal("rerunPrompt should be true")
	}
}

func TestRerunPrompt_AKeyDispatches(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.rerunPrompt = true

	_, cmd := a.Update(pressKey("a"))
	if a.rerunPrompt {
		t.Fatal("rerunPrompt should be false after a")
	}
	if cmd == nil {
		t.Fatal("expected rerunAll cmd")
	}
}

func TestRerunPrompt_FKeyDispatches(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.rerunPrompt = true

	_, cmd := a.Update(pressKey("f"))
	if a.rerunPrompt {
		t.Fatal("rerunPrompt should be false after f")
	}
	if cmd == nil {
		t.Fatal("expected rerunFailed cmd")
	}
}

func TestRerunPrompt_EscCancels(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.rerunPrompt = true

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.rerunPrompt {
		t.Fatal("rerunPrompt should be false after esc")
	}
}

func TestCKeyOnInProgressRun(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "in_progress", RunNumber: 42}

	_, cmd := a.Update(pressKey("c"))
	if cmd == nil {
		t.Fatal("expected cancelRun cmd")
	}
}

func TestCKeyOnCompletedRunDoesNothing(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "completed", RunNumber: 42}

	_, cmd := a.Update(pressKey("c"))
	if cmd != nil {
		t.Fatal("expected no cmd for completed run")
	}
}

func TestActuationResultMsg_Success(t *testing.T) {
	a := newTestApp(t)
	a.boostCh = make(chan<- int64, 1)
	a.selectedRun = store.Run{GithubID: 100}

	m, _ := a.Update(ActuationResultMsg{Action: "rerun"})
	a = m.(*App)
	// status bar should show success - just verify no crash
}

func TestActuationResultMsg_Error403(t *testing.T) {
	a := newTestApp(t)

	m, _ := a.Update(ActuationResultMsg{Action: "rerun", Error: fmt.Errorf("403 Forbidden")})
	a = m.(*App)
	// verify no crash - status bar shows scope message
	_ = a
}

func TestDispatchFormMsg_PopulatesState(t *testing.T) {
	a := newTestApp(t)

	inputs := []DispatchInput{
		{Name: "env", Type: "string", Default: "staging"},
		{Name: "debug", Type: "boolean", Default: "false"},
	}
	m, _ := a.Update(DispatchFormMsg{Inputs: inputs})
	a = m.(*App)
	if a.screen != ScreenDispatch {
		t.Fatalf("want ScreenDispatch, got %d", a.screen)
	}
	if len(a.dispatchInputs) != 2 {
		t.Fatalf("want 2 inputs, got %d", len(a.dispatchInputs))
	}
	if a.dispatchValues[0] != "staging" {
		t.Fatalf("want staging, got %q", a.dispatchValues[0])
	}
}

func TestDispatchFormNavigation(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenDispatch
	a.dispatchInputs = []DispatchInput{{Name: "env"}, {Name: "debug"}}
	a.dispatchValues = []string{"", ""}

	m, _ := a.Update(pressSpecial(tea.KeyTab))
	a = m.(*App)
	if a.dispatchCursor != 1 {
		t.Fatalf("want cursor 1, got %d", a.dispatchCursor)
	}

	m, _ = a.Update(pressSpecial(tea.KeyTab))
	a = m.(*App)
	if a.dispatchCursor != 2 {
		t.Fatalf("want cursor 2, got %d", a.dispatchCursor)
	}
}

func TestDispatchFormEscGoesToDashboard(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenDispatch
	a.dispatchInputs = []DispatchInput{{Name: "env"}}
	a.dispatchValues = []string{""}

	m, cmd := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenDashboard {
		t.Fatalf("want ScreenDashboard, got %d", a.screen)
	}
	if cmd == nil {
		t.Fatal("expected loadDashboardData cmd")
	}
}

func TestCullFromDashboard(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenDashboard

	m, _ := a.Update(tea.KeyPressMsg{Code: 'X', Text: "X"})
	a = m.(*App)
	if !a.cullPrompt {
		t.Fatal("cullPrompt should be true")
	}
	if a.cullDayIdx != 0 {
		t.Fatalf("want cullDayIdx=0, got %d", a.cullDayIdx)
	}
}

func TestCullPromptEscCancels(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenDashboard
	a.cullPrompt = true

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.cullPrompt {
		t.Fatal("cullPrompt should be false after esc")
	}
}

func TestCullPromptSelectDay(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenDashboard
	a.cullPrompt = true

	m, _ := a.Update(pressKey("3"))
	a = m.(*App)
	if a.cullDayIdx != 2 {
		t.Fatalf("want cullDayIdx=2, got %d", a.cullDayIdx)
	}
}

func TestDispatchFromTerrain(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenTerrainRows
	a.terrainRuns = []store.TerrainRun{
		{
			Run:          store.Run{GithubID: 1, WorkflowID: 42, RunNumber: 100},
			WorkflowName: "CI",
		},
	}

	_, cmd := a.Update(pressKey("d"))
	if cmd == nil {
		t.Fatal("expected loadWorkflowInputs cmd")
	}
	if a.selectedWfID != 42 {
		t.Fatalf("want selectedWfID=42, got %d", a.selectedWfID)
	}
}

func TestTrendFromTerrain(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenTerrainRows
	a.terrainRuns = []store.TerrainRun{
		{
			Run:          store.Run{GithubID: 1, WorkflowID: 42, RunNumber: 100},
			WorkflowName: "CI",
		},
	}

	_, cmd := a.Update(pressKey("t"))
	if cmd == nil {
		t.Fatal("expected loadTrendData cmd")
	}
	if a.selectedWfID != 42 {
		t.Fatalf("want selectedWfID=42, got %d", a.selectedWfID)
	}
	if a.prevScreen != ScreenTerrainRows {
		t.Fatalf("want prevScreen=ScreenTerrainRows, got %d", a.prevScreen)
	}
}

func TestEscFromDetailGoesToDashboard(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenRunDetail

	m, cmd := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenDashboard {
		t.Fatalf("want ScreenDashboard, got %d", a.screen)
	}
	if cmd == nil {
		t.Fatal("expected loadDashboardData cmd")
	}
}

func TestParseWorkflowInputs(t *testing.T) {
	yml := []byte(`name: CI
on:
  workflow_dispatch:
    inputs:
      env:
        description: Deploy environment
        required: true
        default: staging
        type: choice
        options:
          - staging
          - production
      debug:
        description: Enable debug
        type: boolean
        default: "false"
`)
	inputs, err := parseWorkflowInputs(yml)
	if err != nil {
		t.Fatal(err)
	}
	if len(inputs) != 2 {
		t.Fatalf("got %d inputs, want 2", len(inputs))
	}
	found := map[string]DispatchInput{}
	for _, inp := range inputs {
		found[inp.Name] = inp
	}
	env := found["env"]
	if env.Type != "choice" {
		t.Errorf("env type = %q, want choice", env.Type)
	}
	if len(env.Options) != 2 {
		t.Errorf("env options = %d, want 2", len(env.Options))
	}
	debug := found["debug"]
	if debug.Type != "boolean" {
		t.Errorf("debug type = %q, want boolean", debug.Type)
	}
}

func TestParseWorkflowInputs_NoDispatch(t *testing.T) {
	yml := []byte(`name: CI
on:
  push:
    branches: [main]
`)
	inputs, err := parseWorkflowInputs(yml)
	if err != nil {
		t.Fatal(err)
	}
	if inputs != nil {
		t.Fatalf("expected nil inputs, got %d", len(inputs))
	}
}

func TestViewRendersNonEmpty(t *testing.T) {
	a := newTestApp(t)
	a.dashboardHealth = map[string][]store.CategoryHealth{
		"pr_checks": {{Conclusion: "success"}},
	}
	a.dashboardFailures = map[string]*store.FailureInfo{}

	v := a.View()
	if v.Content == "" {
		t.Fatal("View: content should not be empty")
	}
	if !strings.Contains(v.Content, "owner/repo") {
		t.Fatal("View: should contain owner/repo")
	}
}

func TestHeaderBreadcrumbOnBranches(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenBranches
	a.selectedCategory = &Category{Name: "pr_checks", Label: "PR Checks"}

	output := a.render()
	if !strings.Contains(output, "PR Checks") {
		t.Fatal("branches header should show category in breadcrumb")
	}
}

func TestHeaderBreadcrumbOnTerrain(t *testing.T) {
	a := newTestApp(t)
	a.screen = ScreenTerrainRows
	a.selectedCategory = &Category{Name: "pr_checks", Label: "PR Checks"}
	a.selectedBranch = "main"

	output := a.render()
	if !strings.Contains(output, "PR Checks") {
		t.Fatal("terrain header should show category")
	}
	if !strings.Contains(output, "main") {
		t.Fatal("terrain header should show branch")
	}
}
