package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

const statusClearDelay = 4 * time.Second

// statusClearTick is swapped in tests so a status command resolves without waiting.
var statusClearTick = tea.Tick

// statusClearMsg clears the status message it was scheduled for; a newer message bumps
// statusGeneration so an older tick leaves it alone.
type statusClearMsg struct {
	generation int
}

// setStatus shows msg in the status line until statusClearDelay passes or another message
// replaces it.
func (m *Model) setStatus(msg string) tea.Cmd {
	m.message = msg
	m.statusGeneration++
	generation := m.statusGeneration
	return statusClearTick(statusClearDelay, func(time.Time) tea.Msg {
		return statusClearMsg{generation: generation}
	})
}

// setError logs the failed operation and shows it as "op: err".
func (m *Model) setError(op string, err error) tea.Cmd {
	m.logs.LogError(op, "", err)
	return m.setStatus(op + ": " + err.Error())
}

func (m Model) handleStatusClear(msg statusClearMsg) (tea.Model, tea.Cmd) {
	if msg.generation == m.statusGeneration {
		m.message = ""
	}
	return m, nil
}
