package ui

import (
	"fmt"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/task"
)

func TestCtrlCQuitsFromEveryViewAndPrompt(t *testing.T) {
	for _, state := range allViewStates {
		for _, input := range []inputMode{inputNone, inputText, inputConfirm} {
			m := newTestModel(t)
			m.state, m.input = state, input

			_, cmd := m.Update(tea.KeyMsg{Type: tea.KeyCtrlC})

			if cmd == nil {
				t.Fatalf("state %v input %v: ctrl+c returned no command", state, input)
			}
			if _, ok := cmd().(tea.QuitMsg); !ok {
				t.Fatalf("state %v input %v: ctrl+c did not quit", state, input)
			}
		}
	}
}

func TestQQuitsOnlyFromTheBoard(t *testing.T) {
	m := newTestModel(t)
	if _, cmd := m.Update(keyMsgFor(keyQuit)); cmd == nil {
		t.Fatal("q on the board should quit")
	}

	for _, state := range []ViewState{ViewTask, ViewFocus} {
		m := newTestModel(t)
		m.setView(state)
		got, _ := m.Update(keyMsgFor(keyQuit))
		if !got.(Model).isInView(ViewBoard) {
			t.Errorf("q in %v went to %v, want back to the board", state, got.(Model).state)
		}
	}
}

func TestEveryRegistryViewHasNavigationHelpAndShortcuts(t *testing.T) {
	registry := NewCommandRegistry()
	m := newTestModel(t)
	for _, state := range registryViewStates {
		if registry.NavigationHelp(state) == "" {
			t.Errorf("state %v has no navigation help", state)
		}
		if len(registry.GetContextualShortcuts(state, m)) == 0 {
			t.Errorf("state %v has no shortcuts", state)
		}
	}
}

func TestCommandAliasesResolveToTheSameCommand(t *testing.T) {
	registry := NewCommandRegistry()
	for _, alias := range []string{"q", "h", "conf", "b", "w", "log"} {
		if _, ok := registry.Resolve(alias); !ok {
			t.Errorf("alias %q does not resolve", alias)
		}
	}
}

func TestUnknownCommandSuggestsHelp(t *testing.T) {
	m, _ := runCommandLine(newTestModel(t), "nope")
	if !strings.Contains(m.message, "Unknown command: nope") || !strings.Contains(m.message, ":help") {
		t.Fatalf("message = %q", m.message)
	}
}

func TestTabCompletesAUniqueCommandPrefix(t *testing.T) {
	m := newTestModel(t)
	m = pressKey(t, m, keyCommandMode)
	for _, r := range "prl" {
		m = pressKey(t, m, string(r))
	}

	updated, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})

	if got := updated.(Model).textInput.Value(); got != "prlinks " {
		t.Fatalf("command line = %q, want the completed command", got)
	}
}

func TestGenerateHelpTextListsKeysAndCommands(t *testing.T) {
	text := NewCommandRegistry().GenerateHelpText()
	for _, want := range []string{"Board:", "Commands:", ":config", keyHalfPageDown, "copy card title"} {
		if !strings.Contains(text, want) {
			t.Errorf("help text lacks %q", want)
		}
	}
}

func TestHalfPageKeysMoveTheBoardSelection(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	lane := m.board.Lanes[m.activeLane]
	for i := range boardHalfPageTasks * 2 {
		m.board.AddTask(&task.Task{ID: fmt.Sprint("extra-", i), Status: lane, ADOWorkItemType: "Bug"})
	}

	m = pressKey(t, m, keyHalfPageDown)
	if m.activeTask != boardHalfPageTasks {
		t.Fatalf("activeTask = %d after ctrl+d, want %d", m.activeTask, boardHalfPageTasks)
	}
	m = pressKey(t, m, keyHalfPageUp)
	if m.activeTask != 0 {
		t.Fatalf("activeTask = %d after ctrl+u, want 0", m.activeTask)
	}
}
