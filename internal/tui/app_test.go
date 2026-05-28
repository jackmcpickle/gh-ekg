package tui

import (
	"fmt"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jackmcpickle/gh-ekg/internal/store"
)

func newTestApp(t *testing.T, workflows []store.Workflow, runs []store.Run) *App {
	t.Helper()
	a := &App{
		owner: "owner", repo: "repo",
		width: 80, height: 24,
		focusedPane: PaneWorkflows,
		workflows:   workflows, runs: runs,
		header:    NewHeader("owner", "repo", 80),
		statusBar: NewStatusBar("owner", "repo", 80),
	}
	if len(workflows) > 0 {
		a.selectedWfID = workflows[0].GithubID
	}
	return a
}

func pressKey(text string) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: rune(text[0]), Text: text}
}

func pressSpecial(code rune) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code}
}

func TestInitialFocusPaneWorkflows(t *testing.T) {
	a := newTestApp(t, nil, nil)
	if a.focusedPane != PaneWorkflows {
		t.Fatalf("want PaneWorkflows, got %d", a.focusedPane)
	}
}

func TestJKNavigateWorkflowCursor(t *testing.T) {
	wfs := []store.Workflow{
		{GithubID: 1, Name: "CI"},
		{GithubID: 2, Name: "Deploy"},
		{GithubID: 3, Name: "Lint"},
	}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns

	// j moves down
	m, _ := a.Update(pressKey("j"))
	a = m.(*App)
	if a.workflowCursor != 1 {
		t.Fatalf("after j: want cursor=1, got %d", a.workflowCursor)
	}

	// j again
	m, _ = a.Update(pressKey("j"))
	a = m.(*App)
	if a.workflowCursor != 2 {
		t.Fatalf("after 2nd j: want cursor=2, got %d", a.workflowCursor)
	}

	// j at end - should not go past last
	m, _ = a.Update(pressKey("j"))
	a = m.(*App)
	if a.workflowCursor != 2 {
		t.Fatalf("j at end: want cursor=2, got %d", a.workflowCursor)
	}

	// k moves up
	m, _ = a.Update(pressKey("k"))
	a = m.(*App)
	if a.workflowCursor != 1 {
		t.Fatalf("after k: want cursor=1, got %d", a.workflowCursor)
	}

	// k to 0
	m, _ = a.Update(pressKey("k"))
	a = m.(*App)
	if a.workflowCursor != 0 {
		t.Fatalf("after 2nd k: want cursor=0, got %d", a.workflowCursor)
	}

	// k at top - should not go negative
	m, _ = a.Update(pressKey("k"))
	a = m.(*App)
	if a.workflowCursor != 0 {
		t.Fatalf("k at top: want cursor=0, got %d", a.workflowCursor)
	}
}

func TestDownUpNavigateWorkflowCursor(t *testing.T) {
	wfs := []store.Workflow{
		{GithubID: 1, Name: "CI"},
		{GithubID: 2, Name: "Deploy"},
	}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns

	m, _ := a.Update(pressSpecial(tea.KeyDown))
	a = m.(*App)
	if a.workflowCursor != 1 {
		t.Fatalf("after down: want cursor=1, got %d", a.workflowCursor)
	}

	m, _ = a.Update(pressSpecial(tea.KeyUp))
	a = m.(*App)
	if a.workflowCursor != 0 {
		t.Fatalf("after up: want cursor=0, got %d", a.workflowCursor)
	}
}

func TestEnterMovesFocusToRuns(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI"}}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns

	m, _ := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.focusedPane != PaneRuns {
		t.Fatalf("after enter: want PaneRuns, got %d", a.focusedPane)
	}
}

func TestEscReturnsFocusToWorkflows(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI"}}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns
	a.focusedPane = PaneRuns

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.focusedPane != PaneWorkflows {
		t.Fatalf("after esc: want PaneWorkflows, got %d", a.focusedPane)
	}
}

func TestQTriggersQuit(t *testing.T) {
	a := newTestApp(t, nil, nil)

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
	a := newTestApp(t, nil, nil)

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

func TestViewRendersNonEmpty(t *testing.T) {
	wfs := []store.Workflow{
		{GithubID: 1, Name: "CI"},
		{GithubID: 2, Name: "Deploy"},
	}
	runs := []store.Run{
		{GithubID: 100, WorkflowID: 1, Status: "completed", Conclusion: "success", RunNumber: 42},
	}
	a := newTestApp(t, wfs, runs)
	a.screen = ScreenWorkflowRuns

	v := a.View()
	if v.Content == "" {
		t.Fatal("View: content should not be empty")
	}
	if !strings.Contains(v.Content, "CI") {
		t.Fatal("View: should contain workflow name 'CI'")
	}
	if !strings.Contains(v.Content, "owner/repo") {
		t.Fatal("View: should contain owner/repo")
	}
}

func TestWorkflowsLoadedMsgUpdatesState(t *testing.T) {
	a := newTestApp(t, nil, nil)

	wfs := []store.Workflow{
		{GithubID: 10, Name: "Build"},
		{GithubID: 20, Name: "Test"},
	}
	m, _ := a.Update(WorkflowsLoadedMsg{Workflows: wfs})
	a = m.(*App)
	if len(a.workflows) != 2 {
		t.Fatalf("want 2 workflows, got %d", len(a.workflows))
	}
	if a.selectedWfID != 10 {
		t.Fatalf("want selectedWfID=10, got %d", a.selectedWfID)
	}
}

func TestRunsLoadedMsgUpdatesState(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.runCursor = 5

	runs := []store.Run{
		{GithubID: 1, Status: "completed", Conclusion: "success"},
		{GithubID: 2, Status: "in_progress"},
	}
	m, _ := a.Update(RunsLoadedMsg{Runs: runs})
	a = m.(*App)
	if len(a.runs) != 2 {
		t.Fatalf("want 2 runs, got %d", len(a.runs))
	}
	if a.runCursor != 0 {
		t.Fatalf("runCursor should reset to 0, got %d", a.runCursor)
	}
}

func TestWorkflowsLoadedPreservesCursor(t *testing.T) {
	wfs := []store.Workflow{
		{GithubID: 10, Name: "Build"},
		{GithubID: 20, Name: "Test"},
	}
	a := newTestApp(t, wfs, nil)
	a.selectedWfID = 20
	a.workflowCursor = 1

	m, _ := a.Update(WorkflowsLoadedMsg{Workflows: wfs})
	a = m.(*App)
	if a.workflowCursor != 1 {
		t.Fatalf("want cursor=1, got %d", a.workflowCursor)
	}
	if a.selectedWfID != 20 {
		t.Fatalf("want selectedWfID=20, got %d", a.selectedWfID)
	}
}

func TestRunsLoadedPreservesCursor(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.runCursor = 1

	runs := []store.Run{
		{GithubID: 1, Status: "completed"},
		{GithubID: 2, Status: "completed"},
		{GithubID: 3, Status: "completed"},
	}
	m, _ := a.Update(RunsLoadedMsg{Runs: runs})
	a = m.(*App)
	if a.runCursor != 1 {
		t.Fatalf("want cursor=1 (preserved), got %d", a.runCursor)
	}
}

func TestWindowSizeMsgUpdatesSize(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, _ := a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a = m.(*App)
	if a.width != 120 || a.height != 40 {
		t.Fatalf("want 120x40, got %dx%d", a.width, a.height)
	}
}

func TestLKeyOnCompletedRunTransitionsToLogs(t *testing.T) {
	a := newTestApp(t, nil, nil)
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
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "in_progress", RunNumber: 42}

	m, _ := a.Update(pressKey("l"))
	a = m.(*App)
	if a.screen != ScreenRunDetail {
		t.Fatalf("want ScreenRunDetail, got %d", a.screen)
	}
}

func TestEscFromLogsReturnsToDetail(t *testing.T) {
	a := newTestApp(t, nil, nil)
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
	a := newTestApp(t, nil, nil)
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

func TestSlashKeyCyclesEventFilter(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI"}}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns
	a.focusedPane = PaneRuns
	a.eventFilters = []string{"", "pull_request", "push"}

	m, _ := a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "pull_request" {
		t.Fatalf("want pull_request, got %q", a.eventFilter)
	}

	m, _ = a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "push" {
		t.Fatalf("want push, got %q", a.eventFilter)
	}

	m, _ = a.Update(pressKey("/"))
	a = m.(*App)
	if a.eventFilter != "" {
		t.Fatalf("want empty (all), got %q", a.eventFilter)
	}
}

func TestLogLoadedMsgWithError(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenLogs
	a.logFetching = true

	m, _ := a.Update(LogLoadedMsg{Error: fmt.Errorf("fetch failed")})
	a = m.(*App)
	if !strings.Contains(a.logContent, "fetch failed") {
		t.Fatalf("want error in logContent, got %q", a.logContent)
	}
}

func TestRKeyShowsRerunPrompt(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "completed", RunNumber: 42}

	m, _ := a.Update(tea.KeyPressMsg{Code: 'R', Text: "R"})
	a = m.(*App)
	if !a.rerunPrompt {
		t.Fatal("rerunPrompt should be true")
	}
}

func TestRerunPrompt_AKeyDispatches(t *testing.T) {
	a := newTestApp(t, nil, nil)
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
	a := newTestApp(t, nil, nil)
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
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.rerunPrompt = true

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.rerunPrompt {
		t.Fatal("rerunPrompt should be false after esc")
	}
}

func TestCKeyOnInProgressRun(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "in_progress", RunNumber: 42}

	_, cmd := a.Update(pressKey("c"))
	if cmd == nil {
		t.Fatal("expected cancelRun cmd")
	}
}

func TestCKeyOnCompletedRunDoesNothing(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenRunDetail
	a.selectedRun = store.Run{GithubID: 100, Status: "completed", RunNumber: 42}

	_, cmd := a.Update(pressKey("c"))
	if cmd != nil {
		t.Fatal("expected no cmd for completed run")
	}
}

func TestActuationResultMsg_Success(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.boostCh = make(chan<- int64, 1)
	a.selectedRun = store.Run{GithubID: 100}

	m, _ := a.Update(ActuationResultMsg{Action: "rerun"})
	a = m.(*App)
	// status bar should show success - just verify no crash
}

func TestActuationResultMsg_Error403(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, _ := a.Update(ActuationResultMsg{Action: "rerun", Error: fmt.Errorf("403 Forbidden")})
	a = m.(*App)
	// verify no crash - status bar shows scope message
	_ = a
}

func TestDKeyOnWorkflowWithPath(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI", Path: ".github/workflows/ci.yml"}}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns
	a.focusedPane = PaneWorkflows

	_, cmd := a.Update(pressKey("d"))
	if cmd == nil {
		t.Fatal("expected loadWorkflowInputs cmd")
	}
}

func TestDispatchFormMsg_PopulatesState(t *testing.T) {
	a := newTestApp(t, nil, nil)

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
	a := newTestApp(t, nil, nil)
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

func TestDispatchFormEscCancels(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenDispatch
	a.dispatchInputs = []DispatchInput{{Name: "env"}}
	a.dispatchValues = []string{""}

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.screen != ScreenWorkflowRuns {
		t.Fatalf("want ScreenWorkflowRuns, got %d", a.screen)
	}
}

func TestXKeyShowsCullPrompt(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI"}}
	a := newTestApp(t, wfs, nil)
	a.screen = ScreenWorkflowRuns
	a.focusedPane = PaneRuns

	m, _ := a.Update(tea.KeyPressMsg{Code: 'X', Text: "X"})
	a = m.(*App)
	if !a.cullPrompt {
		t.Fatal("cullPrompt should be true")
	}
}

func TestCullPromptEscCancels(t *testing.T) {
	a := newTestApp(t, nil, nil)
	a.screen = ScreenWorkflowRuns
	a.cullPrompt = true

	m, _ := a.Update(pressSpecial(tea.KeyEscape))
	a = m.(*App)
	if a.cullPrompt {
		t.Fatal("cullPrompt should be false after esc")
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
