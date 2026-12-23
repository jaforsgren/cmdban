package ui

import (
	"slices"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/muesli/termenv"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

func newCardColorTestModel(t *testing.T) (Model, *task.Task) {
	t.Helper()
	cfg := &config.Config{
		CurrentBoard: historyTestBoard,
		Boards:       []config.Board{{Name: historyTestBoard, Directory: t.TempDir()}},
		CardColors:   config.DefaultCardColors,
	}
	m := newTestModel(t, withConfig(cfg))
	m.width, m.height = testWidth, testHeight
	created, err := m.taskService().Create(historyTestTitle, "", m.board.Lanes[0])
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	m.board.AddTask(created)
	return m, created
}

func TestCardColorChordColorsAndSavesCard(t *testing.T) {
	m, created := newCardColorTestModel(t)

	m = pressKey(t, m, cardColorPrefixKey)
	if !m.cardColorPressed || !strings.Contains(m.message, "red") {
		t.Fatalf("chord not started: pressed=%v message=%q", m.cardColorPressed, m.message)
	}
	m = pressHistoryKey(t, m, keyMsgFor("2"))

	parsed, err := task.ParseMarkdownFile(created.FilePath)
	if err != nil {
		t.Fatalf("ParseMarkdownFile: %v", err)
	}
	if parsed.Color != config.DefaultCardColors[1].Name {
		t.Errorf("saved Color = %q, want %q", parsed.Color, config.DefaultCardColors[1].Name)
	}
	if m.cardColorPressed {
		t.Error("chord should end after the second key")
	}
}

func TestCardColorChordClearKeyRemovesColor(t *testing.T) {
	m, created := newCardColorTestModel(t)
	created.Color = config.DefaultCardColors[0].Name

	m = pressKey(t, m, cardColorPrefixKey)
	pressHistoryKey(t, m, keyMsgFor(cardColorClearKey))

	parsed, err := task.ParseMarkdownFile(created.FilePath)
	if err != nil {
		t.Fatalf("ParseMarkdownFile: %v", err)
	}
	if parsed.Color != "" {
		t.Errorf("saved Color = %q, want none", parsed.Color)
	}
}

func TestCardColorChordIgnoresKeyBeyondPresets(t *testing.T) {
	m, created := newCardColorTestModel(t)

	m = pressKey(t, m, cardColorPrefixKey)
	m = pressKey(t, m, "9")

	if created.Color != "" || m.cardColorPressed {
		t.Errorf("Color = %q, pressed = %v; want unchanged and chord ended", created.Color, m.cardColorPressed)
	}
}

func TestCardColorOnADOBoardShowsMessage(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), cardColorPrefixKey)

	if m.cardColorPressed || !strings.Contains(m.message, "not supported") {
		t.Errorf("pressed = %v, message = %q", m.cardColorPressed, m.message)
	}
}

func TestMarkdownCardShowsColoredDiamond(t *testing.T) {
	m, created := newCardColorTestModel(t)

	plain, ok := m.cardGlyph(created)
	if !ok || plain.symbol != cardColorGlyph || plain.color != SubtleColor {
		t.Fatalf("uncolored glyph = %+v, %v", plain, ok)
	}

	created.Color = config.DefaultCardColors[0].Name
	colored, _ := m.cardGlyph(created)
	if colored.color != lipgloss.Color(config.DefaultCardColors[0].Color) {
		t.Errorf("colored glyph color = %v, want %v", colored.color, config.DefaultCardColors[0].Color)
	}
	if !strings.Contains(m.renderTask(created, false, 40, ""), cardColorGlyph) {
		t.Error("rendered card is missing the diamond")
	}
}

func TestCardColorShortcutShownOnlyOnMarkdownBoards(t *testing.T) {
	hasCardColor := func(m Model) bool {
		return slices.ContainsFunc(m.contextualShortcuts(), func(sc shortcut) bool { return sc.key == cardColorChord })
	}

	local, _ := newCardColorTestModel(t)
	if !hasCardColor(local) {
		t.Error("markdown board shortcuts should include the card color chord")
	}
	if hasCardColor(adoTestModel(t, adoTestConfig())) {
		t.Error("ADO board shortcuts should not include the card color chord")
	}
}

func TestCardColorPromptDrawsTextWhiteAndDiamondsInPresetColors(t *testing.T) {
	previousProfile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	t.Cleanup(func() { lipgloss.SetColorProfile(previousProfile) })
	m, _ := newCardColorTestModel(t)

	prompt := m.cardColorPrompt()

	if !strings.HasPrefix(prompt, cardColorPromptTextStyle.Render("Color: ")) {
		t.Errorf("prompt text is not in the prompt text colour: %q", prompt)
	}
	if !strings.Contains(prompt, cardColorPromptTextStyle.Render(cardColorClearKey+" clear")) {
		t.Errorf("clear hint is not in the prompt text colour: %q", prompt)
	}

	for _, cardColor := range m.config.SelectableCardColors() {
		glyph := lipgloss.NewStyle().Foreground(lipgloss.Color(cardColor.Color)).Render(cardColorGlyph)
		if !strings.Contains(prompt, glyph) {
			t.Errorf("prompt has no %s diamond in %s", cardColor.Name, cardColor.Color)
		}
	}
}
