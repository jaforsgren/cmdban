package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/task"
)

// A separator is a divider card on a markdown board: a plain rule until it's
// given a title with e, after which the title labels the rule.
const (
	newSeparatorKey      = "-"
	separatorRule        = "─"
	separatorLabelLead   = 2 // rule characters before a label
	separatorLabelMargin = " "
)

var (
	separatorStyle         = lipgloss.NewStyle().Foreground(SubtleColor)
	selectedSeparatorStyle = lipgloss.NewStyle().Foreground(HighlightColor).Bold(true)
)

func (m Model) createSeparator() (tea.Model, tea.Cmd) {
	m.gPressed = false
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Separators are not supported for Azure DevOps boards")
		return m, statusCmd
	}
	lane := m.newTaskLane()
	service := m.taskService()
	return m, func() tea.Msg {
		t, err := service.CreateSeparator(lane)
		if err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}

// renderSeparator draws the divider across the card's width, keeping the
// last column free like other cards so the tag-group bars stay aligned.
func renderSeparator(t *task.Task, selected bool, width int) string {
	style := separatorStyle
	if selected {
		style = selectedSeparatorStyle
	}
	ruleWidth := max(width-1, 0)
	return style.Render(separatorLine(t.Title, ruleWidth)) + " "
}

func separatorLine(title string, width int) string {
	if title == "" {
		return strings.Repeat(separatorRule, width)
	}
	lead := strings.Repeat(separatorRule, separatorLabelLead)
	label := truncateLine(separatorLabelMargin+title+separatorLabelMargin, width-separatorLabelLead)
	line := lead + label
	return line + strings.Repeat(separatorRule, max(width-lipgloss.Width(line), 0))
}

// cardCount leaves separators out, since they divide a lane rather than
// being work in it.
func cardCount(tasks []*task.Task) int {
	count := 0
	for _, t := range tasks {
		if !t.Separator {
			count++
		}
	}
	return count
}
