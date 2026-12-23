package ui

import (
	"fmt"
	"strconv"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

// The card colour chord: C, then a digit picks that preset from the config's
// card_colors and 0 clears it. Only markdown boards store a colour; ADO
// cards show their work item type in the same place.
const (
	cardColorPrefixKey = "C"
	cardColorClearKey  = "0"
	cardColorGlyph     = "◆"

	firstCardColorNumber = 1
)

var cardColorPromptTextStyle = lipgloss.NewStyle().Foreground(TextColor)

var cardColorChord = fmt.Sprintf("%s %s-%d", cardColorPrefixKey, cardColorClearKey, config.MaxCardColors)

// cardGlyph picks the marker shown in front of a card: the work item type on
// ADO cards, the card colour diamond on markdown boards.
func (m Model) cardGlyph(t *task.Task) (typeGlyph, bool) {
	if t.ADOWorkItemType != "" {
		return glyphForType(t.ADOWorkItemType), true
	}
	if m.config.IsADOBoard() {
		return typeGlyph{}, false
	}
	return typeGlyph{cardColorGlyph, m.cardColor(t.Color)}, true
}

// cardColor falls back to the subtle colour for uncoloured cards and for
// names no longer in the config.
func (m Model) cardColor(name string) lipgloss.Color {
	if cardColor, ok := m.config.CardColorByName(name); ok {
		return lipgloss.Color(cardColor.Color)
	}
	return SubtleColor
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
	statusCmd := m.setStatus(m.cardColorPrompt())
	return m, statusCmd
}

// cardColorPrompt lists each preset with its key so the chord's second key
// doesn't have to be memorised, each diamond drawn in its preset's colour.
// Every text fragment is styled on its own because each diamond's colour
// reset would otherwise drop the text after it back to the status line's
// message colour.
func (m Model) cardColorPrompt() string {
	parts := []string{cardColorPromptTextStyle.Render(cardColorClearKey + " clear")}
	for i, cardColor := range m.config.SelectableCardColors() {
		glyph := lipgloss.NewStyle().Foreground(lipgloss.Color(cardColor.Color)).Render(cardColorGlyph)
		parts = append(parts, cardColorPromptTextStyle.Render(fmt.Sprintf("%d ", firstCardColorNumber+i))+
			glyph+cardColorPromptTextStyle.Render(" "+cardColor.Name))
	}
	return cardColorPromptTextStyle.Render("Color: ") + strings.Join(parts, cardColorPromptTextStyle.Render("  "))
}

// handleCardColorChord completes a C chord. It reports false for keys that
// aren't a preset, which then act as ordinary keys.
func (m Model) handleCardColorChord(keyName string) (tea.Model, tea.Cmd, bool) {
	m.cardColorPressed = false
	m.message = ""
	if keyName == cardColorClearKey {
		updated, cmd := m.setCardColor("")
		return updated, cmd, true
	}
	presets := m.config.SelectableCardColors()
	number, err := strconv.Atoi(keyName)
	if err != nil || number < firstCardColorNumber || number > len(presets) {
		return m, nil, false
	}
	updated, cmd := m.setCardColor(presets[number-firstCardColorNumber].Name)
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
