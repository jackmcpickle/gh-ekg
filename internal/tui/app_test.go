package tui

import (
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

	m, _ := a.Update(pressSpecial(tea.KeyEnter))
	a = m.(*App)
	if a.focusedPane != PaneRuns {
		t.Fatalf("after enter: want PaneRuns, got %d", a.focusedPane)
	}
}

func TestEscReturnsFocusToWorkflows(t *testing.T) {
	wfs := []store.Workflow{{GithubID: 1, Name: "CI"}}
	a := newTestApp(t, wfs, nil)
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

func TestWindowSizeMsgUpdatesSize(t *testing.T) {
	a := newTestApp(t, nil, nil)

	m, _ := a.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	a = m.(*App)
	if a.width != 120 || a.height != 40 {
		t.Fatalf("want 120x40, got %dx%d", a.width, a.height)
	}
}
