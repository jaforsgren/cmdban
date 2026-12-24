package ui

import (
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

// The card colour chord: C, then a digit picks that preset from the config's
// colors and 0 clears it. Only markdown boards store a colour; ADO cards show
// their work item type in the same place.
var cardColorChord = kit.ColorChordShortHelp(keyColorPrefix)

// cardGlyph picks the marker shown in front of a card: the work item type on
// ADO cards, the card colour diamond on markdown boards.
func (m Model) cardGlyph(t *task.Task) (typeGlyph, bool) {
	if t.ADOWorkItemType != "" {
		return glyphForType(t.ADOWorkItemType), true
	}
	if m.config.IsADOBoard() {
		return typeGlyph{}, false
	}
	return typeGlyph{kit.ColorChordGlyph, m.cardColor(t.Color)}, true
}

// cardColor falls back to the subtle colour for uncoloured cards and for
// names no longer in the config.
func (m Model) cardColor(name string) lipgloss.Color {
	if cardColor, ok := m.config.CardColorByName(name); ok {
		return lipgloss.Color(cardColor.Color)
	}
	return ColorMuted
}

func (m Model) startCardColorChord() (tea.Model, tea.Cmd) {
	m.gPressed = false
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Card colors are not supported for Azure DevOps boards")
		return m, statusCmd
	}
	if m.selectedTask() == nil {
		return m, nil
	}
	m.cardColorPressed = true
	statusCmd := m.setStatus(kit.ColorChordPrompt(cardColorPresets(m.config.CardColors), ColorText))
	return m, statusCmd
}

func cardColorPresets(cardColors []config.CardColor) []kit.ColorPreset {
	presets := make([]kit.ColorPreset, len(cardColors))
	for i, cardColor := range cardColors {
		presets[i] = kit.ColorPreset(cardColor)
	}
	return presets
}

// handleCardColorChord completes a C chord. It reports false for keys that
// aren't a preset, which then act as ordinary keys.
func (m Model) handleCardColorChord(keyName string) (tea.Model, tea.Cmd, bool) {
	m.cardColorPressed = false
	m.message = ""
	name, picked := kit.ParseColorChord(keyName, cardColorPresets(m.config.CardColors))
	if !picked {
		return m, nil, false
	}
	updated, cmd := m.setCardColor(name)
	return updated, cmd, true
}

func (m Model) setCardColor(name string) (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil || t.Color == name {
		return m, nil
	}

	t.Color = name

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.SaveMetadata(t); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}
