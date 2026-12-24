package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

func sessionTestConfig(t *testing.T) *config.Config {
	t.Helper()
	return savableConfig(t, &config.Config{CurrentBoard: "work", Boards: []config.Board{
		{Name: "work", Directory: t.TempDir()}, {Name: "home", Directory: t.TempDir()},
	}})
}

func sessionTestTasks() []*task.Task {
	return []*task.Task{
		{ID: "a.md", Title: "A", Status: "today"},
		{ID: "b.md", Title: "B", Status: "today"},
	}
}

func loadTasks(m Model, board string, tasks []*task.Task) Model {
	updated, _ := m.Update(tasksLoadedMsg{board: board, tasks: tasks})
	return updated.(Model)
}

func TestSession_RestoresTheViewSelectionAndTopBarOnStart(t *testing.T) {
	cfg := sessionTestConfig(t)
	saved := config.Session{}
	saved.View = sessionViewNames[ViewFocus]
	saved.TopBarHidden = true
	saved.Select("work", "b.md")
	if err := config.SaveSession(saved); err != nil {
		t.Fatal(err)
	}

	m := NewModel(cfg, applog.NewBuffer())
	m = loadTasks(m, "work", sessionTestTasks())

	if m.state != ViewFocus || !m.topBarHidden {
		t.Errorf("expected focus mode with the top bar hidden, got %v, hidden %v", m.state, m.topBarHidden)
	}
	if got := m.selectedTask(); got == nil || got.ID != "b.md" {
		t.Errorf("expected b.md selected, got %+v", got)
	}
}

func TestSession_QuitSavesTheSelectedCardOfTheBoard(t *testing.T) {
	m := NewModel(sessionTestConfig(t), applog.NewBuffer())
	m = loadTasks(m, "work", sessionTestTasks())
	m.activeTask = 1

	_, cmd := m.handleKeyMsg(tea.KeyMsg{Type: tea.KeyCtrlC})

	if _, ok := cmd().(tea.QuitMsg); !ok {
		t.Fatal("expected ctrl+c to quit")
	}
	saved, err := config.LoadSession()
	if err != nil || saved.Selection("work") != "b.md" || saved.View != sessionViewNames[ViewBoard] {
		t.Errorf("expected b.md saved on the board, got %+v (%v)", saved, err)
	}
}

func TestSession_EachBoardKeepsItsOwnSelection(t *testing.T) {
	m := NewModel(sessionTestConfig(t), applog.NewBuffer())
	m = loadTasks(m, "work", sessionTestTasks())
	m.activeTask = 1

	updated, _ := m.activateBoard("home")
	m = loadTasks(updated.(Model), "home", []*task.Task{{ID: "h.md", Title: "H", Status: "today"}})
	updated, _ = m.activateBoard("work")
	m = loadTasks(updated.(Model), "work", sessionTestTasks())

	if got := m.selectedTask(); got == nil || got.ID != "b.md" {
		t.Errorf("expected b.md selected again on work, got %+v", got)
	}
	if m.savedSession.Selection("home") != "h.md" {
		t.Errorf("expected home's selection kept, got %+v", m.savedSession.Selections)
	}
}

func TestSession_AGoneCardLeavesTheSelectionAlone(t *testing.T) {
	cfg := sessionTestConfig(t)
	saved := config.Session{}
	saved.Select("work", "deleted.md")
	if err := config.SaveSession(saved); err != nil {
		t.Fatal(err)
	}

	m := loadTasks(NewModel(cfg, applog.NewBuffer()), "work", sessionTestTasks())

	if got := m.selectedTask(); got == nil || got.ID != "a.md" || m.pendingSelection != "" {
		t.Errorf("expected the first card and nothing pending, got %+v, %q", got, m.pendingSelection)
	}
}

func TestSaveSessionIfChanged_Throttles(t *testing.T) {
	m := NewModel(sessionTestConfig(t), applog.NewBuffer())
	m = loadTasks(m, "work", sessionTestTasks())
	m.saveSession()
	savedAt := m.sessionSavedAt

	m.activeTask = 1
	m.saveSessionIfChanged(savedAt)
	if m.savedSession.Selection("work") != "a.md" {
		t.Errorf("expected no save within the interval, got %+v", m.savedSession.Selections)
	}
	m.saveSessionIfChanged(savedAt.Add(sessionSaveInterval))
	if m.savedSession.Selection("work") != "b.md" {
		t.Errorf("expected the change saved after the interval, got %+v", m.savedSession.Selections)
	}
}
