package ui

import (
	"errors"
	"fmt"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/app"
)

const (
	undoKey = "u"
	redoKey = "ctrl+r"

	undoVerb = "Undo"
	redoVerb = "Redo"

	nothingToUndoMessage = "Nothing to undo"
	nothingToRedoMessage = "Nothing to redo"
)

type historyAppliedMsg struct {
	verb  string
	label string
	err   error
}

func (m Model) handlesHistoryKeys() bool {
	return m.mode == ModeNormal || m.mode == ModeFocus || m.mode == ModeView
}

func (m Model) undoLastChange() (tea.Model, tea.Cmd) {
	return m.applyHistory(undoVerb, m.taskService().History().Undo)
}

func (m Model) redoLastChange() (tea.Model, tea.Cmd) {
	return m.applyHistory(redoVerb, m.taskService().History().Redo)
}

func (m Model) applyHistory(verb string, apply func() (string, error)) (tea.Model, tea.Cmd) {
	return m, func() tea.Msg {
		label, err := apply()
		return historyAppliedMsg{verb: verb, label: label, err: err}
	}
}

func (m Model) handleHistoryApplied(msg historyAppliedMsg) (tea.Model, tea.Cmd) {
	switch {
	case errors.Is(msg.err, app.ErrNothingToUndo):
		statusCmd := m.setStatus(nothingToUndoMessage)
		return m, statusCmd
	case errors.Is(msg.err, app.ErrNothingToRedo):
		statusCmd := m.setStatus(nothingToRedoMessage)
		return m, statusCmd
	case msg.err != nil:
		statusCmd := m.setError(fmt.Sprintf("%s failed for %s", msg.verb, msg.label), msg.err)
		return m, tea.Batch(statusCmd, m.loadTasks())
	default:
		statusCmd := m.setStatus(fmt.Sprintf("%s: %s", msg.verb, msg.label))
		return m, tea.Batch(statusCmd, m.loadTasks())
	}
}

func (m Model) handleEditorFinished(msg editorFinishedMsg) (tea.Model, tea.Cmd) {
	if msg.contentBefore != nil {
		if err := m.taskService().RecordFileEdit(msg.filePath, msg.contentBefore); err != nil {
			m.logs.LogError("Error recording edit for undo", msg.filePath, err)
		}
	}
	return m, m.loadTasks()
}
