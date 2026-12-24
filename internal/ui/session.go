package ui

import (
	"maps"
	"reflect"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/session"
	"github.com/jaforsgren/cmdban/internal/task"
)

// sessionSaveInterval is the least time between two saves of a changing session.
const sessionSaveInterval = 500 * time.Millisecond

// sessionViewNames names the views a session reopens; every other view is saved as the board
// beneath it.
var sessionViewNames = map[ViewState]string{
	ViewBoard: "board",
	ViewFocus: "focus",
}

func sessionViewName(view ViewState) string {
	if name, ok := sessionViewNames[view]; ok {
		return name
	}
	return sessionViewNames[ViewBoard]
}

func sessionViewState(name string) ViewState {
	for view, viewName := range sessionViewNames {
		if viewName == name {
			return view
		}
	}
	return ViewBoard
}

// restoreSession applies the session in the shared order: the view, then the board's selection
// (once its cards have loaded), then the top bar.
func (m Model) restoreSession(saved config.Session) Model {
	m.setView(sessionViewState(saved.View))
	m.pendingSelection = saved.Selection(m.config.CurrentBoard)
	m.topBarHidden = saved.TopBarHidden
	m.savedSession = saved
	return m
}

// captureSession is the session to save: the view, the selected card per board and the top bar.
// Boards other than the current one keep the selection they were saved with.
func (m Model) captureSession() config.Session {
	captured := config.Session{Common: session.Common{
		View:         sessionViewName(m.state),
		Selections:   maps.Clone(m.savedSession.Selections),
		TopBarHidden: m.topBarHidden,
	}}
	if t := m.selectedTask(); t != nil {
		captured.Select(m.config.CurrentBoard, t.ID)
	}
	return captured
}

// saveSession writes the session, remembering it so an unchanged one is not written again.
func (m *Model) saveSession() {
	captured := m.captureSession()
	if err := config.SaveSession(captured); err != nil {
		m.logs.LogError("Save session", config.SessionPath(), err)
		return
	}
	m.savedSession = captured
	m.sessionSavedAt = time.Now()
}

// saveSessionIfChanged saves a changed view or selection, at most once per sessionSaveInterval so
// holding j does not write the file on every card. Quitting always saves the final state.
func (m *Model) saveSessionIfChanged(now time.Time) {
	if now.Sub(m.sessionSavedAt) < sessionSaveInterval {
		return
	}
	if reflect.DeepEqual(m.captureSession(), m.savedSession) {
		return
	}
	m.saveSession()
}

// applyPendingSelection selects the card the session saved for this board, once it has loaded.
func (m *Model) applyPendingSelection(tasks []*task.Task) {
	if m.pendingSelection == "" {
		return
	}
	for _, t := range tasks {
		if t.ID == m.pendingSelection {
			m.selectTask(t)
			break
		}
	}
	m.pendingSelection = ""
}

// quit saves where the user is, so the next start resumes there.
func (m Model) quit() (tea.Model, tea.Cmd) {
	m.saveSession()
	return m, tea.Quit
}
