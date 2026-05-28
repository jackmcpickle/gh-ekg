package tui

import (
	"github.com/jackmcpickle/gh-ekg/internal/poller"
	"github.com/jackmcpickle/gh-ekg/internal/store"
)

type PollCompleteMsg struct {
	Result poller.PollResult
}

type WorkflowsLoadedMsg struct {
	Workflows []store.Workflow
}

type RunsLoadedMsg struct {
	Runs []store.Run
}

type JobsLoadedMsg struct {
	Jobs []store.Job
}

type StepsLoadedMsg struct {
	Steps []store.Step
}

type LogLoadedMsg struct {
	Content string
	Error   error
}

type ActuationResultMsg struct {
	Action string
	Error  error
}

type DispatchFormMsg struct {
	Inputs []DispatchInput
	Error  error
}

type CullResultMsg struct {
	Count int
	Error error
}

type DBSizeMsg struct {
	Size int64
}

type DashboardDataMsg struct {
	Health   map[string][]store.CategoryHealth
	Failures map[string]*store.FailureInfo
	HasActive bool
}

type AnimTickMsg struct{}

type TerrainDataMsg struct {
	Runs []store.TerrainRun
}

type BranchDataMsg struct {
	Branches []store.BranchSummary
	Health   map[string][]store.CategoryHealth
	Failures map[string][]store.FailureInfo
	WfStatus map[string][]store.WorkflowStatus
}

type JumpToFailureMsg struct {
	Info store.FailureInfo
}
