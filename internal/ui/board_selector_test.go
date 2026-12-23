package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/config"
)

func TestBoardSelectorSpaceTogglesDisabledAndPersists(t *testing.T) {
	m := boardSelectorModel(t, config.Board{Name: "local", Directory: "tasks"}, config.Board{Name: "other", Directory: "other"})

	m = pressKey(t, m, " ")
	if !m.config.Boards[1].Disabled || !m.isInView(ViewBoardSelector) {
		t.Fatalf("disabled = %v mode = %v, want disabled and still in switcher", m.config.Boards[1].Disabled, m.state)
	}
	reloaded, err := config.Load()
	if err != nil || !reloaded.Boards[1].Disabled {
		t.Fatalf("disabled flag not persisted (err = %v)", err)
	}

	m = pressKey(t, m, " ")
	if m.config.Boards[1].Disabled {
		t.Fatalf("second space should re-enable the board")
	}
}

func TestBoardSelectorEnterRefusesDisabledBoard(t *testing.T) {
	m := boardSelectorModel(t, config.Board{Name: "local", Directory: "tasks"}, config.Board{Name: "other", Directory: "other", Disabled: true})

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = updated.(Model)

	if m.config.CurrentBoard != "local" || !m.isInView(ViewBoardSelector) {
		t.Fatalf("CurrentBoard = %q mode = %v, want local still active and switcher open", m.config.CurrentBoard, m.state)
	}
	if !strings.Contains(m.message, "disabled") {
		t.Fatalf("message = %q, want a disabled explanation", m.message)
	}
}

func TestBoardSelectorRendersEnabledCheckboxes(t *testing.T) {
	m := boardSelectorModel(t, config.Board{Name: "local", Directory: "tasks"}, config.Board{Name: "other", Directory: "other", Disabled: true})

	view := m.renderBoardSelector()
	if !strings.Contains(view, boardEnabledCheckbox+"local") || !strings.Contains(view, boardDisabledCheckbox) {
		t.Fatalf("board selector missing checkboxes:\n%s", view)
	}
}

func TestMoveBoardTargetsSkipDisabledBoards(t *testing.T) {
	m := newTestModel(t, withConfig(&config.Config{
		CurrentBoard: "local",
		Boards: []config.Board{
			{Name: "local"}, {Name: "off", Disabled: true}, {Name: "on"},
		},
	}))

	targets := m.moveBoardTargets()
	if len(targets) != 1 || targets[0].Name != "on" {
		t.Fatalf("moveBoardTargets() = %+v, want only %q", targets, "on")
	}
}
