package tui

type Category struct {
	Name   string
	Label  string
	Events []string
}

var DefaultCategories = []Category{
	{Name: "pr_checks", Label: "PR Checks", Events: []string{"pull_request", "pull_request_target"}},
	{Name: "recurring", Label: "Recurring", Events: []string{"schedule"}},
	{Name: "deployments", Label: "Deployments", Events: []string{"push", "release"}},
	{Name: "manual", Label: "Manual", Events: []string{"workflow_dispatch"}},
}
