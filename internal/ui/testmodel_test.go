package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/config"
)

const (
	testModelWidth  = 160
	testModelHeight = 45
)

type testModelOptions struct {
	cfg    *config.Config
	width  int
	height int
}

type testModelOption func(*testModelOptions)

func withConfig(cfg *config.Config) testModelOption {
	return func(o *testModelOptions) { o.cfg = cfg }
}

func withSize(width, height int) testModelOption {
	return func(o *testModelOptions) { o.width, o.height = width, height }
}

// newTestModel builds a model sized like a terminal, with an empty config unless withConfig
// gives one. It runs on a temp HOME, except that a config loaded from disk keeps the HOME it
// was loaded from so saving and reloading it still agree.
func newTestModel(t *testing.T, opts ...testModelOption) Model {
	t.Helper()
	options := testModelOptions{cfg: &config.Config{}, width: testModelWidth, height: testModelHeight}
	for _, opt := range opts {
		opt(&options)
	}
	if options.cfg.ConfigPath() == "" {
		t.Setenv("HOME", t.TempDir())
	}
	updated, _ := NewModel(options.cfg, applog.NewBuffer()).Update(tea.WindowSizeMsg{Width: options.width, Height: options.height})
	return updated.(Model)
}
