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
