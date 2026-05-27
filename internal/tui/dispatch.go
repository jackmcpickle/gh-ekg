package tui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"gopkg.in/yaml.v3"
)

type DispatchInput struct {
	Name        string
	Description string
	Default     string
	Required    bool
	Type        string   // "string", "boolean", "choice"
	Options     []string // for choice type
}

type workflowYAML struct {
	On struct {
		WorkflowDispatch *struct {
			Inputs map[string]struct {
				Description string   `yaml:"description"`
				Required    bool     `yaml:"required"`
				Default     string   `yaml:"default"`
				Type        string   `yaml:"type"`
				Options     []string `yaml:"options"`
			} `yaml:"inputs"`
		} `yaml:"workflow_dispatch"`
	} `yaml:"on"`
}

func parseWorkflowInputs(content []byte) ([]DispatchInput, error) {
	var wf workflowYAML
	if err := yaml.Unmarshal(content, &wf); err != nil {
		return nil, fmt.Errorf("parse workflow YAML: %w", err)
	}
	if wf.On.WorkflowDispatch == nil {
		return nil, nil
	}
	var inputs []DispatchInput
	for name, inp := range wf.On.WorkflowDispatch.Inputs {
		typ := inp.Type
		if typ == "" {
			typ = "string"
		}
		inputs = append(inputs, DispatchInput{
			Name:        name,
			Description: inp.Description,
			Default:     inp.Default,
			Required:    inp.Required,
			Type:        typ,
			Options:     inp.Options,
		})
	}
	return inputs, nil
}

func (a *App) loadWorkflowInputs() tea.Msg {
	if a.client == nil || len(a.workflows) == 0 {
		return DispatchFormMsg{Error: fmt.Errorf("no client or workflow")}
	}
	wf := a.workflows[a.workflowCursor]
	if wf.Path == "" {
		return DispatchFormMsg{Error: fmt.Errorf("workflow has no path")}
	}
	content, err := a.client.GetWorkflowFile(a.owner, a.repo, wf.Path)
	if err != nil {
		return DispatchFormMsg{Error: err}
	}
	inputs, err := parseWorkflowInputs(content)
	if err != nil {
		return DispatchFormMsg{Error: err}
	}
	return DispatchFormMsg{Inputs: inputs}
}

func (a *App) updateDispatch(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	totalFields := len(a.dispatchInputs) + 1 // +1 for ref field

	switch msg.String() {
	case "tab", "down", "j":
		if a.dispatchCursor < totalFields-1 {
			a.dispatchCursor++
		}
	case "shift+tab", "up", "k":
		if a.dispatchCursor > 0 {
			a.dispatchCursor--
		}
	case "enter", "ctrl+d":
		return a, a.submitDispatch
	case "esc":
		a.screen = ScreenWorkflowRuns
		return a, nil
	case "backspace":
		if a.dispatchCursor == 0 && len(a.dispatchRef) > 0 {
			a.dispatchRef = a.dispatchRef[:len(a.dispatchRef)-1]
		} else if a.dispatchCursor > 0 {
			idx := a.dispatchCursor - 1
			inp := a.dispatchInputs[idx]
			if inp.Type == "string" && len(a.dispatchValues[idx]) > 0 {
				a.dispatchValues[idx] = a.dispatchValues[idx][:len(a.dispatchValues[idx])-1]
			}
		}
	case " ":
		if a.dispatchCursor > 0 {
			idx := a.dispatchCursor - 1
			inp := a.dispatchInputs[idx]
			if inp.Type == "boolean" {
				if a.dispatchValues[idx] == "true" {
					a.dispatchValues[idx] = "false"
				} else {
					a.dispatchValues[idx] = "true"
				}
				return a, nil
			}
			if inp.Type == "choice" && len(inp.Options) > 0 {
				cur := a.dispatchValues[idx]
				nextIdx := 0
				for i, o := range inp.Options {
					if o == cur {
						nextIdx = (i + 1) % len(inp.Options)
						break
					}
				}
				a.dispatchValues[idx] = inp.Options[nextIdx]
				return a, nil
			}
		}
		// For string type, fall through to text input below
		if a.dispatchCursor == 0 {
			a.dispatchRef += " "
		} else {
			idx := a.dispatchCursor - 1
			if a.dispatchInputs[idx].Type == "string" {
				a.dispatchValues[idx] += " "
			}
		}
	default:
		text := msg.Text
		if text != "" && len(text) == 1 {
			if a.dispatchCursor == 0 {
				a.dispatchRef += text
			} else {
				idx := a.dispatchCursor - 1
				inp := a.dispatchInputs[idx]
				if inp.Type == "string" {
					a.dispatchValues[idx] += text
				}
			}
		}
	}
	return a, nil
}

func (a *App) renderDispatchScreen() string {
	headerStr := a.header.View()
	contentHeight := a.contentHeight()

	titleStyle := lipgloss.NewStyle().Foreground(ColorPrimary).Bold(true)
	labelStyle := lipgloss.NewStyle().Foreground(ColorSecondary)
	activeStyle := lipgloss.NewStyle().Foreground(ColorSelected).Bold(true)
	dimStyle := lipgloss.NewStyle().Foreground(ColorSecondary)

	wfName := ""
	if len(a.workflows) > 0 {
		wfName = a.workflows[a.workflowCursor].Name
	}

	var lines []string
	lines = append(lines, titleStyle.Render(fmt.Sprintf(" Dispatch: %s", wfName)))
	lines = append(lines, "")

	// Ref field
	cursor := "  "
	style := labelStyle
	if a.dispatchCursor == 0 {
		cursor = "> "
		style = activeStyle
	}
	lines = append(lines, style.Render(fmt.Sprintf("%sRef: %s", cursor, a.dispatchRef)))

	// Input fields
	for i, inp := range a.dispatchInputs {
		cursor = "  "
		style = labelStyle
		if a.dispatchCursor == i+1 {
			cursor = "> "
			style = activeStyle
		}

		val := a.dispatchValues[i]
		var fieldStr string
		switch inp.Type {
		case "boolean":
			fieldStr = fmt.Sprintf("%s%s: [%s]", cursor, inp.Name, val)
			if inp.Description != "" {
				fieldStr += dimStyle.Render("  (space to toggle)")
			}
		case "choice":
			fieldStr = fmt.Sprintf("%s%s: %s", cursor, inp.Name, val)
			if inp.Description != "" {
				fieldStr += dimStyle.Render("  (space to cycle)")
			}
		default:
			fieldStr = fmt.Sprintf("%s%s: %s", cursor, inp.Name, val)
		}

		if inp.Required {
			fieldStr += lipgloss.NewStyle().Foreground(ColorFailure).Render(" *")
		}

		lines = append(lines, style.Render(fieldStr))
		if inp.Description != "" {
			lines = append(lines, dimStyle.Render("    "+inp.Description))
		}
	}

	lines = append(lines, "")
	lines = append(lines, dimStyle.Render(" [enter] submit  [esc] cancel"))

	content := strings.Join(lines, "\n")
	contentStyle := lipgloss.NewStyle().Height(contentHeight).Width(a.width)
	statusStr := a.statusBar.View()
	return lipgloss.JoinVertical(lipgloss.Left, headerStr, contentStyle.Render(content), statusStr)
}

func (a *App) submitDispatch() tea.Msg {
	if a.client == nil || len(a.workflows) == 0 {
		return ActuationResultMsg{Action: "dispatch", Error: fmt.Errorf("no client or workflow")}
	}
	wf := a.workflows[a.workflowCursor]

	inputs := make(map[string]string)
	for i, inp := range a.dispatchInputs {
		if a.dispatchValues[i] != "" {
			inputs[inp.Name] = a.dispatchValues[i]
		}
	}

	err := a.client.DispatchWorkflow(a.owner, a.repo, wf.GithubID, a.dispatchRef, inputs)
	if err == nil {
		a.screen = ScreenWorkflowRuns
	}
	return ActuationResultMsg{Action: "dispatch", Error: err}
}
