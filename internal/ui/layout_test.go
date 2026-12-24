package ui

import (
	"fmt"
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

var layoutTestSizes = []struct{ width, height int }{{testModelWidth, testModelHeight}, {100, 30}}

func assertFillsTerminal(t *testing.T, name string, m Model) {
	t.Helper()
	view := m.View()
	if got := lipgloss.Height(view); got != m.height {
		t.Errorf("%s: view is %d rows, terminal is %d", name, got, m.height)
	}
	for i, line := range strings.Split(view, "\n") {
		if got := lipgloss.Width(line); got > m.width {
			t.Errorf("%s: line %d is %d wide, terminal is %d", name, i, got, m.width)
			return
		}
	}
}

func TestViewFillsTerminalInEveryState(t *testing.T) {
	for _, size := range layoutTestSizes {
		for _, topBarHidden := range []bool{false, true} {
			for _, state := range allViewStates {
				for _, input := range []inputMode{inputNone, inputText, inputCommand, inputConfirm, inputTag, inputSearch} {
					m := adoTestModel(t, adoTestConfig())
					m.width, m.height = size.width, size.height
					m.config.TopBarHidden = topBarHidden
					m.state, m.input = state, input
					m.message = strings.Repeat("a long status message ", 20)

					assertFillsTerminal(t, fmt.Sprintf("%dx%d state %v input %v top bar hidden %v", size.width, size.height, state, input, topBarHidden), m)
				}
			}
		}
	}
}

func TestContentHeightLeavesRoomForTheFixedBars(t *testing.T) {
	m := newTestModel(t)
	if got, want := m.contentHeight(), testModelHeight-m.topBarHeight()-kit.CommandBarHeight-kit.StatusBarHeight; got != want {
		t.Fatalf("contentHeight() = %d, want %d", got, want)
	}
	m.config.TopBarHidden = true
	if got, want := m.contentHeight(), testModelHeight-kit.CommandBarHeight-kit.StatusBarHeight; got != want {
		t.Fatalf("contentHeight() with the top bar hidden = %d, want %d", got, want)
	}
}

func TestHelpLineShowsTheViewsNavigationKeys(t *testing.T) {
	m := newTestModel(t)
	if line := m.helpLine(); !strings.Contains(line, taskNavigationKeys) {
		t.Fatalf("help line = %q, want the board's navigation keys", line)
	}
	m.inputError = "name taken"
	if line := m.renderHelpLine(); !strings.Contains(line, "name taken") {
		t.Fatalf("help line = %q, want the prompt error", line)
	}
}
