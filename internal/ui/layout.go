package ui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

// The rows under the content (kit.CommandBarHeight, kit.StatusBarHeight) are shared with
// LGTMFaster and postOffice; topBarHeight is in render_topbar.go.
const (
	// minContentHeight is above kit.MinContentHeight: the lanes and detail panes subtract their
	// borders and padding from it.
	minContentHeight = 5
	truncationTail   = "…"
)

var (
	confirmPromptStyle = lipgloss.NewStyle().Foreground(ColorPopup).Bold(true)
	helpLineStyle      = MutedStyle
)

// contentHeight is the rows between the top bar and the command and status bars.
func (m Model) contentHeight() int {
	return max(kit.ContentHeight(m.height, m.visibleTopBarHeight()), minContentHeight)
}

// View stacks the top bar, the content fitted to exactly contentHeight rows, the command bar and
// the status bar, every line cut to the terminal width.
func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}
	content := m.renderContent()
	if m.input == inputTag {
		content = overlayBottom(content, m.tagAutocomplete.render())
	}
	sections := []string{
		fitBlock(content, m.width, m.contentHeight()),
		fitBlock(m.renderCommandBar(), m.width, kit.CommandBarHeight),
		fitBlock(m.renderStatusBar(), m.width, kit.StatusBarHeight),
	}
	if !m.config.TopBarHidden {
		sections = append([]string{fitBlock(m.renderTopBar(), m.width, m.topBarHeight())}, sections...)
	}
	return strings.Join(sections, "\n")
}

// fitBlock pads or cuts block to exactly height rows no wider than width.
func fitBlock(block string, width, height int) string {
	lines := strings.Split(block, "\n")
	if len(lines) > height {
		lines = lines[:height]
	}
	for len(lines) < height {
		lines = append(lines, "")
	}
	for i, line := range lines {
		lines[i] = ansi.Truncate(line, width, "")
	}
	return strings.Join(lines, "\n")
}

// overlayBottom draws overlay over the last rows of content, e.g. suggestions above the prompt.
func overlayBottom(content, overlay string) string {
	lines := strings.Split(content, "\n")
	overlayLines := strings.Split(overlay, "\n")
	start := max(len(lines)-len(overlayLines), 0)
	for i, line := range overlayLines {
		if start+i < len(lines) {
			lines[start+i] = line
		} else {
			lines = append(lines, line)
		}
	}
	return strings.Join(lines, "\n")
}

// renderCommandBar is the prompt row: what is being typed or confirmed, else empty.
func (m Model) renderCommandBar() string {
	switch m.input {
	case inputText:
		return m.renderCommandLine(textLinePrefix)
	case inputCommand:
		return m.renderCommandLine(commandLinePrefix)
	case inputSearch:
		return m.renderCommandLine(searchLinePrefix)
	case inputTag:
		return m.renderCommandLine(tagLinePrefix)
	case inputConfirm:
		return commandLineStyle.Render(confirmPromptStyle.Render(m.confirmPrompt()))
	}
	return ""
}

func (m Model) confirmPrompt() string {
	switch {
	case isBulkAction(m.inputAction):
		return m.bulkConfirmPrompt()
	case m.inputAction == inputActionClearLane:
		return "Archive all tasks in this lane? (y/n)"
	case m.inputAction == inputActionMoveLane:
		return m.moveConfirmPrompt()
	case isWikiInputAction(m.inputAction):
		return m.wikiInputPrompt()
	}
	return m.deleteConfirmPrompt()
}

// renderStatusBar is the status line over the help line.
func (m Model) renderStatusBar() string {
	return m.renderStatusLine() + "\n" + m.renderHelpLine()
}

// renderHelpLine explains a rejected prompt value, or lists the keys of whatever has input.
func (m Model) renderHelpLine() string {
	line := helpLineStyle.Render(m.helpLine())
	if m.inputError != "" {
		line = WarningStyle.Render(m.inputError)
	}
	return commandLineStyle.Render(ansi.Truncate(line, max(m.width-footerPaddingCols, 0), truncationTail))
}

func (m Model) helpLine() string {
	switch {
	case m.isInInputMode():
		return joinShortcuts(shortcutsForInput(m.input))
	case isInViews(m.state, registryViewStates):
		return m.commandRegistry.NavigationHelp(m.state)
	}
	return joinShortcuts(shortcutsForView(m.state))
}

func joinShortcuts(shortcuts []shortcut) string {
	hints := make([]string, len(shortcuts))
	for i, sc := range shortcuts {
		hints[i] = sc.key + ": " + sc.desc
	}
	return strings.Join(hints, helpSeparator)
}
