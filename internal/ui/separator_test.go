package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/task"
	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

const separatorTestWidth = 30

func TestNewSeparatorKeyCreatesDividerInActiveLane(t *testing.T) {
	m, _ := newCardColorTestModel(t)

	m = pressHistoryKey(t, m, keyMsgFor(newSeparatorKey))

	saved, err := m.taskService().Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	lane := m.board.Lanes[m.activeLane]
	var separators int
	for _, tk := range saved {
		if tk.Separator && tk.Status == lane {
			separators++
		}
	}
	if separators != 1 {
		t.Fatalf("lane %q has %d separators, want 1", lane, separators)
	}
}

func TestNewSeparatorOnADOBoardShowsMessage(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), newSeparatorKey)

	if !strings.Contains(m.message, "not supported") {
		t.Errorf("message = %q", m.message)
	}
}

func TestSeparatorRendersPlainRuleOrLabelledRule(t *testing.T) {
	m, _ := newCardColorTestModel(t)

	plain := m.renderTask(&task.Task{Separator: true}, false, separatorTestWidth, "")
	if !strings.Contains(plain, strings.Repeat(separatorRule, separatorTestWidth-1)) {
		t.Errorf("untitled separator = %q, want a full rule", plain)
	}
	labelled := m.renderTask(&task.Task{Separator: true, Title: "later"}, false, separatorTestWidth, "")
	if !strings.Contains(labelled, " later ") || strings.Contains(labelled, kit.ColorChordGlyph) {
		t.Errorf("titled separator = %q, want the label and no card glyph", labelled)
	}
	card := m.renderTask(&task.Task{Title: "card"}, false, separatorTestWidth, "")
	if lipgloss.Width(plain) != lipgloss.Width(card) || lipgloss.Width(labelled) != lipgloss.Width(card) {
		t.Errorf("widths: plain %d, labelled %d, card %d", lipgloss.Width(plain), lipgloss.Width(labelled), lipgloss.Width(card))
	}
}

func TestEditingSeparatorToEmptyClearsItsTitle(t *testing.T) {
	m, created := newCardColorTestModel(t)
	created.Separator = true
	created.Title = "later"

	m = pressKey(t, m, "e")
	m.textInput.SetValue("")
	m = pressHistoryKey(t, m, tea.KeyMsg{Type: tea.KeyEnter})

	parsed, err := task.ParseMarkdownFile(created.FilePath)
	if err != nil {
		t.Fatalf("ParseMarkdownFile: %v", err)
	}
	if parsed.Title != "" {
		t.Errorf("Title = %q, want cleared", parsed.Title)
	}
}

func TestCardCountLeavesOutSeparators(t *testing.T) {
	tasks := []*task.Task{{Title: "a"}, {Separator: true}, {Title: "b"}}

	if got := cardCount(tasks); got != 2 {
		t.Errorf("cardCount = %d, want 2", got)
	}
}
