package ui

import (
	"os"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/appdir"
	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

// TestMain points HOME at a temp dir so models never read or write the
// user's real cmdban state files (such as comment read state).
func TestMain(m *testing.M) {
	home, err := os.MkdirTemp("", "cmdban-ui-test-home-*")
	if err != nil {
		panic(err)
	}
	os.Setenv("HOME", home)
	os.Unsetenv(appdir.EnvConfigDir)
	kit.CopyToClipboard = func(string) error { return nil }
	statusClearTick = func(_ time.Duration, fn func(time.Time) tea.Msg) tea.Cmd {
		return func() tea.Msg { return fn(time.Time{}) }
	}
	code := m.Run()
	os.RemoveAll(home)
	os.Exit(code)
}

// isStatusOnly reports whether cmd does nothing but clear the status message later, i.e. the
// action only explained itself and started no work.
func isStatusOnly(cmd tea.Cmd) bool {
	if cmd == nil {
		return true
	}
	_, ok := cmd().(statusClearMsg)
	return ok
}

// runCmd executes cmd, including every command of a batch, and feeds the messages back into m.
func runCmd(t *testing.T, m Model, cmd tea.Cmd) Model {
	t.Helper()
	if cmd == nil {
		return m
	}
	msg := cmd()
	if batch, ok := msg.(tea.BatchMsg); ok {
		for _, inner := range batch {
			m = runCmd(t, m, inner)
		}
		return m
	}
	updated, _ := m.Update(msg)
	return updated.(Model)
}

// runCommandLine runs line as if typed after ":".
func runCommandLine(m Model, line string) (Model, tea.Cmd) {
	name, args, _ := strings.Cut(line, " ")
	updated, cmd := m.commandRegistry.ExecuteCommand(m, name, strings.Fields(args))
	return updated.(Model), cmd
}
