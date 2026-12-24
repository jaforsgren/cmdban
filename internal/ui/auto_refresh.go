package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

// toggleAutoRefresh turns auto-refresh on or off and saves the choice for the next start; a
// failed save is reported but the toggle still applies to this session.
func (m Model) toggleAutoRefresh() (tea.Model, tea.Cmd) {
	m.config.AutoRefreshEnabled = !m.config.AutoRefreshEnabled
	m.autoRefreshGeneration++

	status := "Auto-refresh off"
	var refreshCmd tea.Cmd
	if m.config.AutoRefreshEnabled {
		status = fmt.Sprintf("Auto-refresh on — syncing every %s", m.config.AutoRefreshInterval())
		refreshCmd = m.scheduleAutoRefresh()
	}
	var statusCmd tea.Cmd
	if err := m.config.Save(); err != nil {
		statusCmd = m.setError("Error saving config", err)
	} else {
		statusCmd = m.setStatus(status)
	}
	return m, tea.Batch(statusCmd, refreshCmd)
}

func (m Model) scheduleAutoRefresh() tea.Cmd {
	return kit.AutoRefreshTick(m.autoRefreshGeneration, m.config.AutoRefreshInterval())
}

func (m Model) handleAutoRefreshTick(msg kit.AutoRefreshTickMsg) (tea.Model, tea.Cmd) {
	if !m.config.AutoRefreshEnabled || msg.Generation != m.autoRefreshGeneration {
		return m, nil
	}
	return m, tea.Batch(m.loadTasksInBackground(), m.scheduleAutoRefresh())
}

func (m Model) loadTasksInBackground() tea.Cmd {
	load := m.loadTasks()
	return func() tea.Msg {
		msg := load()
		if loaded, ok := msg.(tasksLoadedMsg); ok {
			loaded.background = true
			return loaded
		}
		return msg
	}
}
