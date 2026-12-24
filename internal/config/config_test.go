package config

import (
	"errors"
	"github.com/jaforsgren/cmdban/internal/appdir"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLoadDefaultConfig(t *testing.T) {
	tmpDir := t.TempDir()
	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.TaskDirectory() != DefaultTaskDir {
		t.Errorf("Expected default task directory '%s', got '%s'", DefaultTaskDir, cfg.TaskDirectory())
	}

	if cfg.CurrentBoard != "default" {
		t.Errorf("Expected current board 'default', got '%s'", cfg.CurrentBoard)
	}

	if len(cfg.Boards) != 1 {
		t.Errorf("Expected 1 board, got %d", len(cfg.Boards))
	}

	if len(cfg.IgnoreFiles) != 1 || cfg.IgnoreFiles[0] != "CLAUDE.md" {
		t.Errorf("Expected default ignore_files [CLAUDE.md], got %v", cfg.IgnoreFiles)
	}
}

func TestLoadExistingConfigWithoutIgnoreFilesDefaultsToClaudeMd(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	content := `current_board: myboard
boards:
  - name: myboard
    directory: /my/tasks/folder
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(cfg.IgnoreFiles) != 1 || cfg.IgnoreFiles[0] != "CLAUDE.md" {
		t.Errorf("Expected ignore_files to default to [CLAUDE.md], got %v", cfg.IgnoreFiles)
	}
}

func TestLoadExistingConfigRespectsExplicitEmptyIgnoreFiles(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	content := `current_board: myboard
boards:
  - name: myboard
    directory: /my/tasks/folder
ignore_files: []
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if len(cfg.IgnoreFiles) != 0 {
		t.Errorf("Expected an explicit empty ignore_files to stay empty, got %v", cfg.IgnoreFiles)
	}
}

func TestSaveAndLoadConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	cfg := &Config{
		CurrentBoard: "test",
		Boards: []Board{
			{
				Name:      "test",
				Directory: "/custom/path/to/tasks",
				Columns: []Column{
					{Name: "today", Hidden: false},
					{Name: "done", Hidden: false},
				},
			},
		},
		configPath: configPath,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	if !strings.Contains(string(content), "directory: /custom/path/to/tasks") {
		t.Error("Config file should contain directory setting")
	}
}

func TestLoadExistingConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	content := `current_board: myboard
boards:
  - name: myboard
    directory: /my/tasks/folder
    columns:
      - name: todo
        hidden: false
      - name: done
        hidden: false
`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}

	if cfg.TaskDirectory() != "/my/tasks/folder" {
		t.Errorf("Expected task directory '/my/tasks/folder', got '%s'", cfg.TaskDirectory())
	}
}

func TestEnsureTaskDirectory(t *testing.T) {
	tmpDir := t.TempDir()
	taskDir := filepath.Join(tmpDir, "nested", "task", "dir")

	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: taskDir,
				Columns:   []Column{{Name: "backlog", Hidden: false}},
			},
		},
	}

	if err := cfg.EnsureTaskDirectory(); err != nil {
		t.Fatalf("EnsureTaskDirectory failed: %v", err)
	}

	info, err := os.Stat(taskDir)
	if err != nil {
		t.Fatalf("Task directory should exist: %v", err)
	}

	if !info.IsDir() {
		t.Error("Task directory should be a directory")
	}
}

func TestDefaultConfigPath(t *testing.T) {
	path := DefaultConfigPath()

	if path == "" {
		t.Error("DefaultConfigPath should not be empty")
	}

	if !strings.HasSuffix(path, appdir.ConfigFile) {
		t.Errorf("DefaultConfigPath should end with %s", appdir.ConfigFile)
	}
}

func TestHiddenColumns(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: DefaultTaskDir,
				Columns: []Column{
					{Name: "today", Hidden: false},
					{Name: "backlog", Hidden: true},
					{Name: "done", Hidden: true},
				},
			},
		},
	}

	if !cfg.IsColumnHidden("backlog") {
		t.Error("backlog should be hidden")
	}

	if !cfg.IsColumnHidden("done") {
		t.Error("done should be hidden")
	}

	if cfg.IsColumnHidden("today") {
		t.Error("today should not be hidden")
	}

	if cfg.IsColumnHidden("tomorrow") {
		t.Error("tomorrow should not be hidden (not in config)")
	}

	hidden := cfg.HiddenColumns()
	if len(hidden) != 2 {
		t.Errorf("Expected 2 hidden columns, got %d", len(hidden))
	}
}

func TestSaveAndLoadHiddenColumns(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: "/custom/path",
				Columns: []Column{
					{Name: "today", Hidden: false},
					{Name: "backlog", Hidden: true},
					{Name: "done", Hidden: true},
				},
			},
		},
		configPath: configPath,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	content, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("Failed to read config file: %v", err)
	}

	contentStr := string(content)
	if !strings.Contains(contentStr, "hidden: true") {
		t.Errorf("Config file should contain hidden columns, got: %s", contentStr)
	}
}

func TestVisibleColumns(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: DefaultTaskDir,
				Columns: []Column{
					{Name: "today", Hidden: false},
					{Name: "tomorrow", Hidden: false},
					{Name: "backlog", Hidden: true},
					{Name: "done", Hidden: false},
				},
			},
		},
	}

	visible := cfg.VisibleColumns()
	if len(visible) != 3 {
		t.Errorf("Expected 3 visible columns, got %d", len(visible))
	}

	expected := []string{"today", "tomorrow", "done"}
	for i, col := range visible {
		if col != expected[i] {
			t.Errorf("Expected column %d to be '%s', got '%s'", i, expected[i], col)
		}
	}
}

func TestAllColumns(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "default",
		Boards: []Board{
			{
				Name:      "default",
				Directory: DefaultTaskDir,
				Columns: []Column{
					{Name: "custom1", Hidden: false},
					{Name: "custom2", Hidden: true},
					{Name: "custom3", Hidden: false},
				},
			},
		},
	}

	all := cfg.AllColumns()
	if len(all) != 3 {
		t.Errorf("Expected 3 columns, got %d", len(all))
	}

	expected := []string{"custom1", "custom2", "custom3"}
	for i, col := range all {
		if col != expected[i] {
			t.Errorf("Expected column %d to be '%s', got '%s'", i, expected[i], col)
		}
	}
}

func TestMigrateFromLegacy(t *testing.T) {
	tmpDir := t.TempDir()

	legacyContent := `# Kanban TUI Configuration

task_directory: /legacy/tasks
hidden_columns: backlog, done
`

	legacyPath := filepath.Join(tmpDir, LegacyConfigFileName)
	if err := os.WriteFile(legacyPath, []byte(legacyContent), 0644); err != nil {
		t.Fatalf("Failed to create legacy config: %v", err)
	}

	oldHome := os.Getenv("HOME")
	os.Setenv("HOME", tmpDir)
	defer os.Setenv("HOME", oldHome)

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	if cfg.TaskDirectory() != "/legacy/tasks" {
		t.Errorf("Expected migrated task directory '/legacy/tasks', got '%s'", cfg.TaskDirectory())
	}

	if !cfg.IsColumnHidden("backlog") {
		t.Error("backlog should be hidden after migration")
	}

	if !cfg.IsColumnHidden("done") {
		t.Error("done should be hidden after migration")
	}

	if cfg.IsColumnHidden("today") {
		t.Error("today should not be hidden after migration")
	}

	newConfigPath := configPathIn(t, tmpDir)
	if _, err := os.Stat(newConfigPath); os.IsNotExist(err) {
		t.Error("New YAML config should have been created")
	}
}

func TestActiveBoard(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "second",
		Boards: []Board{
			{Name: "first", Directory: "/first"},
			{Name: "second", Directory: "/second"},
		},
	}

	board := cfg.ActiveBoard()
	if board == nil {
		t.Fatal("ActiveBoard should not be nil")
	}

	if board.Name != "second" {
		t.Errorf("Expected active board 'second', got '%s'", board.Name)
	}

	if board.Directory != "/second" {
		t.Errorf("Expected directory '/second', got '%s'", board.Directory)
	}
}

func TestMultipleBoards(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := configPathIn(t, tmpDir)

	cfg := &Config{
		CurrentBoard: "work",
		Boards: []Board{
			{
				Name:      "personal",
				Directory: "/personal/tasks",
				Columns: []Column{
					{Name: "today", Hidden: false},
					{Name: "done", Hidden: false},
				},
			},
			{
				Name:      "work",
				Directory: "/work/tasks",
				Columns: []Column{
					{Name: "urgent", Hidden: false},
					{Name: "normal", Hidden: false},
					{Name: "done", Hidden: true},
				},
			},
		},
		configPath: configPath,
	}

	if err := cfg.Save(); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if cfg.TaskDirectory() != "/work/tasks" {
		t.Errorf("Expected task directory '/work/tasks', got '%s'", cfg.TaskDirectory())
	}

	cfg.CurrentBoard = "personal"
	if cfg.TaskDirectory() != "/personal/tasks" {
		t.Errorf("Expected task directory '/personal/tasks', got '%s'", cfg.TaskDirectory())
	}
}

func TestBoardByName(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "first"}, {Name: "second"}}}

	if got := cfg.BoardByName("second"); got == nil || got != &cfg.Boards[1] {
		t.Fatalf("BoardByName(%q) = %v, want pointer to Boards[1]", "second", got)
	}
	if got := cfg.BoardByName("missing"); got != nil {
		t.Fatalf("BoardByName(%q) = %v, want nil", "missing", got)
	}
}

func TestUsesBoardColumnsRequiresFieldAndMappings(t *testing.T) {
	mappings := []BoardColumnMapping{{Lane: "todo", Column: "ToDo"}}
	tests := []struct {
		name string
		cfg  AzureDevOpsConfig
		want bool
	}{
		{"legacy state map", AzureDevOpsConfig{ColumnMap: map[string]string{"todo": "New"}}, false},
		{"field without mappings", AzureDevOpsConfig{BoardColumnField: "WEF_X_Kanban.Column"}, false},
		{"field with mappings", AzureDevOpsConfig{BoardColumnField: "WEF_X_Kanban.Column", BoardColumns: mappings}, true},
	}
	for _, tt := range tests {
		if got := tt.cfg.UsesBoardColumns(); got != tt.want {
			t.Errorf("%s: UsesBoardColumns() = %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestTouchRecentBoardMovesToFrontAndCaps(t *testing.T) {
	cfg := &Config{RecentBoards: []string{"a", "b", "c", "d"}}

	cfg.TouchRecentBoard("c")
	cfg.TouchRecentBoard("e")

	want := []string{"e", "c", "a", "b"}
	if !slices.Equal(cfg.RecentBoards, want) {
		t.Fatalf("RecentBoards = %v, want %v", cfg.RecentBoards, want)
	}
}

func TestRecentBoardNamesSkipsDeletedAndIncludesCurrent(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "new",
		RecentBoards: []string{"gone", "old"},
		Boards:       []Board{{Name: "old"}, {Name: "new"}},
	}

	want := []string{"new", "old"}
	if got := cfg.RecentBoardNames(); !slices.Equal(got, want) {
		t.Fatalf("RecentBoardNames() = %v, want %v", got, want)
	}
}

func TestNextRecentBoardWrapsAround(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "c",
		RecentBoards: []string{"a", "b", "c"},
		Boards:       []Board{{Name: "a"}, {Name: "b"}, {Name: "c"}},
	}

	if got := cfg.NextRecentBoard(); got != "a" {
		t.Fatalf("NextRecentBoard() = %q, want %q", got, "a")
	}
}

func TestNextRecentBoardEmptyWithSingleBoard(t *testing.T) {
	cfg := &Config{CurrentBoard: "a", Boards: []Board{{Name: "a"}}}

	if got := cfg.NextRecentBoard(); got != "" {
		t.Fatalf("NextRecentBoard() = %q, want empty", got)
	}
}

func TestRecentBoardNamesSkipsDisabledBoards(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "current",
		RecentBoards: []string{"off", "on"},
		Boards:       []Board{{Name: "current"}, {Name: "off", Disabled: true}, {Name: "on"}},
	}

	want := []string{"current", "on"}
	if got := cfg.RecentBoardNames(); !slices.Equal(got, want) {
		t.Fatalf("RecentBoardNames() = %v, want %v", got, want)
	}
}

func TestNextRecentBoardSkipsDisabledBoards(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "a",
		RecentBoards: []string{"a", "b", "c"},
		Boards:       []Board{{Name: "a"}, {Name: "b", Disabled: true}, {Name: "c"}},
	}

	if got := cfg.NextRecentBoard(); got != "c" {
		t.Fatalf("NextRecentBoard() = %q, want %q", got, "c")
	}
}

func TestNextRecentBoardFromDisabledCurrentPicksMostRecentEnabled(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "a",
		RecentBoards: []string{"a", "b"},
		Boards:       []Board{{Name: "a", Disabled: true}, {Name: "b"}},
	}

	if got := cfg.NextRecentBoard(); got != "b" {
		t.Fatalf("NextRecentBoard() = %q, want %q", got, "b")
	}
}

func TestNextRecentBoardEmptyWhenOthersDisabled(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "a",
		RecentBoards: []string{"a", "b"},
		Boards:       []Board{{Name: "a"}, {Name: "b", Disabled: true}},
	}

	if got := cfg.NextRecentBoard(); got != "" {
		t.Fatalf("NextRecentBoard() = %q, want empty", got)
	}
}

func TestToggleBoardDisabledAtFlipsState(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "a"}}}

	if disabled, err := cfg.ToggleBoardDisabledAt(0); err != nil || !disabled || !cfg.Boards[0].Disabled {
		t.Fatalf("first toggle = %v, %v; want disabled", disabled, err)
	}
	if disabled, err := cfg.ToggleBoardDisabledAt(0); err != nil || disabled || cfg.Boards[0].Disabled {
		t.Fatalf("second toggle = %v, %v; want enabled", disabled, err)
	}
}

func TestToggleBoardDisabledAtRejectsOutOfRangeIndex(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "a"}}}

	if _, err := cfg.ToggleBoardDisabledAt(1); !errors.Is(err, ErrBoardNotFound) {
		t.Fatalf("ToggleBoardDisabledAt(1) error = %v, want ErrBoardNotFound", err)
	}
}

func stateLaneTestBoard() *Board {
	return &Board{
		Type: BoardTypeAzureDevOps,
		AzureDevOps: &AzureDevOpsConfig{
			BoardColumnField: "WEF_X_Kanban.Column",
			BoardColumns: []BoardColumnMapping{
				{Lane: "todo", Column: "ToDo", States: map[string]string{"User Story": "New", "Bug": "New"}},
				{Lane: "in-progress", Column: "In progress", States: map[string]string{"User Story": "Active", "Bug": "Active"}},
				{Lane: "review", Column: "Review", States: map[string]string{"User Story": "Active", "Bug": "Active"}},
				{Lane: "closed", Column: "Closed", States: map[string]string{"User Story": "Closed", "Bug": "Closed"}},
			},
		},
		Columns: []Column{{Name: "todo"}, {Name: "in-progress"}, {Name: "review", Hidden: true}, {Name: "closed", Hidden: true}},
	}
}

func TestStateLanesFollowColumnOrderWithoutDuplicates(t *testing.T) {
	got := stateLaneTestBoard().AzureDevOps.StateLanes()

	want := []StateLane{{"new", "New"}, {"active", "Active"}, {"closed", "Closed"}}
	if !slices.Equal(got, want) {
		t.Fatalf("StateLanes() = %v, want %v", got, want)
	}
}

func TestLaneColumnsInStateModeHidesOnlyFullyHiddenStates(t *testing.T) {
	board := stateLaneTestBoard()
	board.AzureDevOps.LaneMode = LaneModeStates

	want := []Column{{Name: "new"}, {Name: "active"}, {Name: "closed", Hidden: true}}
	if got := board.LaneColumns(); !slices.Equal(got, want) {
		t.Fatalf("LaneColumns() = %v, want %v", got, want)
	}
}

func TestLaneColumnsInColumnModeReturnsBoardColumns(t *testing.T) {
	board := stateLaneTestBoard()

	if got := board.LaneColumns(); !slices.Equal(got, board.Columns) {
		t.Fatalf("LaneColumns() = %v, want board columns %v", got, board.Columns)
	}
}

func TestToggleLaneModeFlipsBetweenColumnsAndStates(t *testing.T) {
	ado := stateLaneTestBoard().AzureDevOps

	ado.ToggleLaneMode()
	if !ado.ShowsStateLanes() {
		t.Fatal("after first toggle ShowsStateLanes() = false, want true")
	}
	ado.ToggleLaneMode()
	if ado.ShowsStateLanes() {
		t.Fatal("after second toggle ShowsStateLanes() = true, want false")
	}
}

func TestLaneSlug(t *testing.T) {
	tests := map[string]string{
		"Waiting for build": "waiting-for-build",
		"In  Progress!":     "in-progress",
		"--ToDo--":          "todo",
		"QA / Test 2":       "qa-test-2",
	}
	for in, want := range tests {
		if got := LaneSlug(in); got != want {
			t.Errorf("LaneSlug(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAutoRefreshIntervalDefaultsAndConfigures(t *testing.T) {
	if got := (&Config{}).AutoRefreshInterval(); got != DefaultAutoRefreshInterval {
		t.Fatalf("default AutoRefreshInterval() = %v, want %v", got, DefaultAutoRefreshInterval)
	}
	if got := (&Config{AutoRefreshSeconds: 10}).AutoRefreshInterval(); got != 10*time.Second {
		t.Fatalf("AutoRefreshInterval() = %v, want 10s", got)
	}
}

func TestReplaceBoardAtKeepsPositionAndRenamesReferences(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "old",
		Boards:       []Board{{Name: "first"}, {Name: "old"}, {Name: "last"}},
		RecentBoards: []string{"old", "first"},
	}

	if err := cfg.ReplaceBoardAt(1, Board{Name: "new", Directory: "/tasks"}); err != nil {
		t.Fatalf("ReplaceBoardAt() error = %v", err)
	}

	if got := cfg.Boards[1]; got.Name != "new" || got.Directory != "/tasks" {
		t.Errorf("Boards[1] = %+v, want renamed board in place", got)
	}
	if cfg.CurrentBoard != "new" {
		t.Errorf("CurrentBoard = %q, want %q", cfg.CurrentBoard, "new")
	}
	if !slices.Equal(cfg.RecentBoards, []string{"new", "first"}) {
		t.Errorf("RecentBoards = %v, want [new first]", cfg.RecentBoards)
	}
}

func TestReplaceBoardAtEditsOnlyTheIndexedBoardAmongDuplicateNames(t *testing.T) {
	cfg := &Config{
		CurrentBoard: "sprint",
		Boards:       []Board{{Name: "sprint", Directory: "/a"}, {Name: "sprint", Directory: "/b"}},
		RecentBoards: []string{"sprint"},
	}

	if err := cfg.ReplaceBoardAt(1, Board{Name: "sprint-b", Directory: "/b2"}); err != nil {
		t.Fatalf("ReplaceBoardAt() error = %v", err)
	}

	if got := cfg.Boards[0]; got.Name != "sprint" || got.Directory != "/a" {
		t.Errorf("Boards[0] = %+v, want untouched", got)
	}
	if got := cfg.Boards[1]; got.Name != "sprint-b" || got.Directory != "/b2" {
		t.Errorf("Boards[1] = %+v, want edited", got)
	}
	if cfg.CurrentBoard != "sprint" || !slices.Equal(cfg.RecentBoards, []string{"sprint"}) {
		t.Errorf("references = %q / %v, want still pointing at the remaining sprint board", cfg.CurrentBoard, cfg.RecentBoards)
	}
}

func TestReplaceBoardAtLeavesOtherCurrentBoardAlone(t *testing.T) {
	cfg := &Config{CurrentBoard: "first", Boards: []Board{{Name: "first"}, {Name: "old"}}}

	if err := cfg.ReplaceBoardAt(1, Board{Name: "new"}); err != nil {
		t.Fatalf("ReplaceBoardAt() error = %v", err)
	}
	if cfg.CurrentBoard != "first" {
		t.Errorf("CurrentBoard = %q, want %q", cfg.CurrentBoard, "first")
	}
}

func TestReplaceBoardAtRejectsIndexOutOfRange(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "first"}}}

	for _, index := range []int{-1, 1} {
		if err := cfg.ReplaceBoardAt(index, Board{Name: "x"}); !errors.Is(err, ErrBoardNotFound) {
			t.Errorf("ReplaceBoardAt(%d) error = %v, want ErrBoardNotFound", index, err)
		}
	}
}

func TestReplaceBoardAtRejectsNameOfAnotherBoard(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "first"}, {Name: "second"}}}

	if err := cfg.ReplaceBoardAt(1, Board{Name: "first"}); !errors.Is(err, ErrBoardExists) {
		t.Fatalf("ReplaceBoardAt() error = %v, want ErrBoardExists", err)
	}
	if cfg.Boards[1].Name != "second" {
		t.Errorf("Boards[1].Name = %q, want unchanged %q", cfg.Boards[1].Name, "second")
	}
}

func TestAppendBoardRejectsDuplicateName(t *testing.T) {
	cfg := &Config{Boards: []Board{{Name: "common-sprint"}}}

	if err := cfg.AppendBoard(Board{Name: "common-sprint"}); !errors.Is(err, ErrBoardExists) {
		t.Fatalf("AppendBoard() error = %v, want ErrBoardExists", err)
	}
	if len(cfg.Boards) != 1 {
		t.Fatalf("len(Boards) = %d, want 1", len(cfg.Boards))
	}
	if err := cfg.AddBoard("common-sprint", "/tasks"); !errors.Is(err, ErrBoardExists) {
		t.Fatalf("AddBoard() error = %v, want ErrBoardExists", err)
	}
}

func testWiki(pageID int) Wiki {
	return Wiki{Name: "Krav", Org: "org", Project: "proj", Wiki: "Docs", PageID: pageID, PAT: "work"}
}

func TestAddWikiRefusesTheSamePageTwice(t *testing.T) {
	cfg := &Config{}
	if err := cfg.AddWiki(testWiki(93)); err != nil {
		t.Fatalf("AddWiki() error = %v", err)
	}
	duplicate := testWiki(93)
	duplicate.Org = "ORG"
	if err := cfg.AddWiki(duplicate); !errors.Is(err, ErrWikiExists) {
		t.Fatalf("AddWiki() error = %v, want ErrWikiExists for the same page in another letter case", err)
	}
	if err := cfg.AddWiki(testWiki(94)); err != nil {
		t.Fatalf("AddWiki() error = %v, want another page of the same wiki accepted", err)
	}
}

func TestRemoveWikiAtDropsOnlyThatWiki(t *testing.T) {
	cfg := &Config{Wikis: []Wiki{testWiki(1), testWiki(2), testWiki(3)}}
	if err := cfg.RemoveWikiAt(1); err != nil {
		t.Fatalf("RemoveWikiAt() error = %v", err)
	}
	if len(cfg.Wikis) != 2 || cfg.Wikis[0].PageID != 1 || cfg.Wikis[1].PageID != 3 {
		t.Fatalf("Wikis = %+v, want pages 1 and 3", cfg.Wikis)
	}
	if err := cfg.RemoveWikiAt(5); !errors.Is(err, ErrWikiNotFound) {
		t.Fatalf("RemoveWikiAt(5) error = %v, want ErrWikiNotFound", err)
	}
}

func TestPATForOrgPrefersABoardInTheSameOrg(t *testing.T) {
	cfg := &Config{Boards: []Board{
		{Name: "other", AzureDevOps: &AzureDevOpsConfig{Org: "elsewhere", PAT: "other-pat"}},
		{Name: "sprint", AzureDevOps: &AzureDevOpsConfig{Org: "Org", PAT: "org-pat"}},
	}}
	if got := cfg.PATForOrg("org", []string{"first"}); got != "org-pat" {
		t.Fatalf("PATForOrg() = %q, want the org's board PAT", got)
	}
	if got := cfg.PATForOrg("unknown", []string{"first"}); got != "first" {
		t.Fatalf("PATForOrg() = %q, want the first stored PAT", got)
	}
	if got := cfg.PATForOrg("unknown", nil); got != "" {
		t.Fatalf("PATForOrg() = %q, want none without stored PATs", got)
	}
}

func TestWikisSurviveSaveAndLoadApartFromBoards(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	boardCount := len(cfg.Boards)
	if err := cfg.AddWiki(testWiki(93)); err != nil {
		t.Fatalf("AddWiki() error = %v", err)
	}
	if err := cfg.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(loaded.Wikis) != 1 || !reflect.DeepEqual(loaded.Wikis[0], testWiki(93)) {
		t.Fatalf("Wikis = %+v, want the saved wiki", loaded.Wikis)
	}
	if len(loaded.Boards) != boardCount {
		t.Fatalf("Boards = %d, want the wiki kept out of the boards (%d)", len(loaded.Boards), boardCount)
	}
}

func TestToggleWikiFavoriteAtMarksThenUnmarksThePage(t *testing.T) {
	cfg := &Config{Wikis: []Wiki{testWiki(1), testWiki(2)}}

	favorite, err := cfg.ToggleWikiFavoriteAt(1, "/Krav/SIE")
	if err != nil || !favorite {
		t.Fatalf("ToggleWikiFavoriteAt() = %v, %v; want marked", favorite, err)
	}
	if !cfg.Wikis[1].IsFavorite("/Krav/SIE") || cfg.Wikis[0].IsFavorite("/Krav/SIE") {
		t.Fatalf("Wikis = %+v, want only the second wiki's page marked", cfg.Wikis)
	}

	favorite, err = cfg.ToggleWikiFavoriteAt(1, "/Krav/SIE")
	if err != nil || favorite {
		t.Fatalf("ToggleWikiFavoriteAt() = %v, %v; want unmarked", favorite, err)
	}
	if len(cfg.Wikis[1].Favorites) != 0 {
		t.Fatalf("Favorites = %v, want none", cfg.Wikis[1].Favorites)
	}
}

func TestToggleWikiFavoriteAtRejectsAMissingWiki(t *testing.T) {
	cfg := &Config{Wikis: []Wiki{testWiki(1)}}
	if _, err := cfg.ToggleWikiFavoriteAt(3, "/Krav"); !errors.Is(err, ErrWikiNotFound) {
		t.Fatalf("ToggleWikiFavoriteAt(3) error = %v, want ErrWikiNotFound", err)
	}
}

func TestLoadExistingConfigWithoutCardColorsUsesDefaults(t *testing.T) {
	content := "current_board: myboard\nboards:\n  - name: myboard\n    directory: /my/tasks\n"
	if err := os.WriteFile(configPathIn(t, t.TempDir()), []byte(content), 0644); err != nil {
		t.Fatalf("Failed to create config file: %v", err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	if len(cfg.CardColors) != len(DefaultCardColors) {
		t.Errorf("CardColors = %v, want defaults", cfg.CardColors)
	}
}

func TestCardColorByName(t *testing.T) {
	cfg := &Config{CardColors: DefaultCardColors}

	if got, ok := cfg.CardColorByName("red"); !ok || got.Color != "#c96a6a" {
		t.Errorf("CardColorByName(red) = %v, %v", got, ok)
	}
	if _, ok := cfg.CardColorByName("removed"); ok {
		t.Error("CardColorByName should not find a name missing from the config")
	}
}

// configPathIn points the config directory at dir/.cmdban and returns the config file path there.
func configPathIn(t *testing.T, dir string) string {
	t.Helper()
	configDir := filepath.Join(dir, ".cmdban")
	if err := os.MkdirAll(configDir, appdir.DirPerms); err != nil {
		t.Fatal(err)
	}
	t.Setenv(appdir.EnvConfigDir, configDir)
	return filepath.Join(configDir, appdir.ConfigFile)
}

// TestMain keeps a CMDBAN_CONFIG_DIR from the developer's shell away from the tests, which pick
// their own directories.
func TestMain(m *testing.M) {
	os.Unsetenv(appdir.EnvConfigDir)
	os.Exit(m.Run())
}

func TestSaveThroughASymlinkUpdatesTheTargetAndKeepsTheLink(t *testing.T) {
	path := configPathIn(t, t.TempDir())
	target := filepath.Join(t.TempDir(), "dotfiles-config.yaml")
	if err := os.WriteFile(target, []byte("current_board: old\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	cfg.CurrentBoard = "renamed"
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("config is no longer a symlink (%v, %v)", info, err)
	}
	data, err := os.ReadFile(target)
	if err != nil || !strings.Contains(string(data), "current_board: renamed") {
		t.Fatalf("target = %q (%v), want the saved config", data, err)
	}
}

func TestLoadMovesLegacyKeysToTheirNewNamesOnce(t *testing.T) {
	path := configPathIn(t, t.TempDir())
	content := "current_board: b\nboards:\n  - name: b\n    directory: /tasks\nlive_reload_seconds: 12\nhide_topbar: true\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}

	if cfg.AutoRefreshSeconds != 12 {
		t.Fatalf("AutoRefreshSeconds = %d; want the legacy value", cfg.AutoRefreshSeconds)
	}
	if saved, err := LoadSession(); err != nil || !saved.TopBarHidden {
		t.Fatalf("TopBarHidden = %v (%v); want the legacy value moved to the session", saved.TopBarHidden, err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if strings.Contains(saved, "live_reload_seconds") || strings.Contains(saved, "hide_topbar") {
		t.Fatalf("saved config still has legacy keys:\n%s", saved)
	}
	if !strings.Contains(saved, "auto_refresh_seconds: 12") || strings.Contains(saved, "top_bar_hidden") {
		t.Fatalf("saved config lacks the new keys or keeps the top bar:\n%s", saved)
	}
}

func TestLoadMovesTheTopBarToTheSessionAndKeepsTheConfigALink(t *testing.T) {
	path := configPathIn(t, t.TempDir())
	target := filepath.Join(t.TempDir(), "dotfiles-config.yaml")
	if err := os.WriteFile(target, []byte("current_board: b\nboards:\n  - name: b\n    directory: /tasks\ntop_bar_hidden: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	if _, err := Load(); err != nil {
		t.Fatal(err)
	}

	if saved, err := LoadSession(); err != nil || !saved.TopBarHidden {
		t.Fatalf("TopBarHidden = %v (%v); want it moved to the session", saved.TopBarHidden, err)
	}
	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("config is no longer a symlink (%v, %v)", info, err)
	}
	data, err := os.ReadFile(target)
	if err != nil || strings.Contains(string(data), "top_bar_hidden") {
		t.Fatalf("target = %q (%v), want the top bar gone from it", data, err)
	}
	if info, err := os.Stat(SessionPath()); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("session.json = %v (%v), want it owner-only", info, err)
	}
}

func TestSaveSessionRoundTripsTheSelectionPerBoard(t *testing.T) {
	configPathIn(t, t.TempDir())
	want := Session{}
	want.View = "board"
	want.Select("work", "ado-42")

	if err := SaveSession(want); err != nil {
		t.Fatal(err)
	}

	got, err := LoadSession()
	if err != nil || got.View != "board" || got.Selection("work") != "ado-42" {
		t.Fatalf("got %+v (%v), want %+v", got, err, want)
	}
}

const legacyCardColorsConfig = "current_board: b\nboards:\n  - name: b\n    directory: /tasks\ncard_colors:\n  - name: pink\n    color: \"#ff00ff\"\n"

func TestLoadMovesCardColorsToColorsThroughASymlink(t *testing.T) {
	path := configPathIn(t, t.TempDir())
	target := filepath.Join(t.TempDir(), "dotfiles-config.yaml")
	if err := os.WriteFile(target, []byte(legacyCardColorsConfig), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.CardColors) != 1 || cfg.CardColors[0].Name != "pink" {
		t.Fatalf("CardColors = %v, want the legacy pink preset", cfg.CardColors)
	}

	if info, err := os.Lstat(path); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("config is no longer a symlink (%v, %v)", info, err)
	}
	data, err := os.ReadFile(target)
	if err != nil {
		t.Fatal(err)
	}
	saved := string(data)
	if strings.Contains(saved, "card_colors") || !strings.Contains(saved, "colors:\n    - name: pink") {
		t.Fatalf("saved config did not move card_colors to colors:\n%s", saved)
	}
}

func TestLoadKeepsColorsOverLegacyCardColors(t *testing.T) {
	path := configPathIn(t, t.TempDir())
	content := legacyCardColorsConfig + "colors:\n  - name: teal\n    color: \"#008080\"\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(cfg.CardColors) != 1 || cfg.CardColors[0].Name != "teal" {
		t.Fatalf("CardColors = %v, want colors to win over card_colors", cfg.CardColors)
	}
}
