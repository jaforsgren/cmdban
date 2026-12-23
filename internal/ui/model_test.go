package ui

import (
	"errors"
	"os"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

var errBoom = errors.New("boom")

func keyMsgFor(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}

func TestTaskURLLocalBoardFindsFirstLink(t *testing.T) {
	m := newTestModel(t)
	tk := &task.Task{
		Description: "see notes\nmore info at https://example.com/doc and http://other.example/page",
	}

	got, ok := m.taskURL(tk)
	if !ok {
		t.Fatalf("taskURL() ok = false, want true")
	}
	if want := "https://example.com/doc"; got != want {
		t.Fatalf("taskURL() = %q, want %q", got, want)
	}
}

func TestTaskURLLocalBoardNoLink(t *testing.T) {
	m := newTestModel(t)
	tk := &task.Task{Description: "no links here"}

	if _, ok := m.taskURL(tk); ok {
		t.Fatalf("taskURL() ok = true, want false")
	}
}

func TestTaskURLADOBoardConstructsWorkItemLink(t *testing.T) {
	cfg := &config.Config{
		CurrentBoard: "ado",
		Boards: []config.Board{
			{
				Name: "ado",
				Type: config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{
					Org:     "lfantdevelophub",
					Project: "common",
				},
			},
		},
	}
	m := newTestModel(t, withConfig(cfg))
	tk := &task.Task{ADOItemID: 1237}

	got, ok := m.taskURL(tk)
	if !ok {
		t.Fatalf("taskURL() ok = false, want true")
	}
	if want := "https://dev.azure.com/lfantdevelophub/common/_workitems/edit/1237"; got != want {
		t.Fatalf("taskURL() = %q, want %q", got, want)
	}
}

func TestTaskURLADOBoardNoItemID(t *testing.T) {
	cfg := &config.Config{
		CurrentBoard: "ado",
		Boards: []config.Board{
			{
				Name:        "ado",
				Type:        config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{Org: "org", Project: "proj"},
			},
		},
	}
	m := newTestModel(t, withConfig(cfg))
	tk := &task.Task{}

	if _, ok := m.taskURL(tk); ok {
		t.Fatalf("taskURL() ok = true, want false")
	}
}

func TestOpenCommentsLocalBoardShowsMessage(t *testing.T) {
	m := newTestModel(t)
	m.board.AddTask(&task.Task{ID: "1", Title: "local task", Status: task.StatusToday})

	got, cmd := m.openComments()
	updated := got.(Model)

	if updated.isInView(ViewComments) {
		t.Fatalf("mode = ViewComments, want unchanged for a local board")
	}
	if !isStatusOnly(cmd) {
		t.Fatalf("cmd = %v, want nil for a local board", cmd)
	}
	if updated.message == "" {
		t.Fatalf("message = %q, want a explanation for a local board", updated.message)
	}
}

func TestOpenCommentsADOBoardStartsLoading(t *testing.T) {
	cfg := &config.Config{
		CurrentBoard: "ado",
		Boards: []config.Board{
			{
				Name:        "ado",
				Type:        config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{Org: "org", Project: "proj", PAT: "missing"},
			},
		},
	}
	m := newTestModel(t, withConfig(cfg))
	m.board.AddTask(&task.Task{ID: "1", Title: "ado task", Status: task.StatusToday, ADOItemID: 42})

	got, cmd := m.openComments()
	updated := got.(Model)

	if !updated.isInView(ViewComments) {
		t.Fatalf("mode = %v, want ViewComments", updated.state)
	}
	if !updated.commentsLoading {
		t.Fatalf("commentsLoading = false, want true")
	}
	if cmd == nil {
		t.Fatalf("cmd = nil, want a fetch command")
	}

	// The configured PAT isn't stored, so the fetch command should resolve
	// to an error message rather than panic or hang.
	msg := cmd()
	if _, ok := msg.(errMsg); !ok {
		t.Fatalf("cmd() = %T, want errMsg", msg)
	}
}

func TestADOEditTempFileRoundTrip(t *testing.T) {
	orig := &task.Task{Title: "Fix login bug", Description: "Steps:\n1. do a\n2. do b", ADOItemID: 99}

	path, err := writeADOEditTempFile(orig)
	if err != nil {
		t.Fatalf("writeADOEditTempFile() error = %v", err)
	}
	defer os.Remove(path)

	title, description, err := readADOEditTempFile(path)
	if err != nil {
		t.Fatalf("readADOEditTempFile() error = %v", err)
	}
	if title != orig.Title {
		t.Fatalf("title = %q, want %q", title, orig.Title)
	}
	if description != orig.Description {
		t.Fatalf("description = %q, want %q", description, orig.Description)
	}
}

func TestHandleADOEditorFinishedNoChangeIsNoop(t *testing.T) {
	m := newTestModel(t)
	orig := &task.Task{Title: "Same", Description: "unchanged", ADOItemID: 1}

	path, err := writeADOEditTempFile(orig)
	if err != nil {
		t.Fatalf("writeADOEditTempFile() error = %v", err)
	}
	defer os.Remove(path)

	_, cmd := m.handleADOEditorFinished(adoEditorFinishedMsg{tempPath: path, task: orig})
	if cmd != nil {
		t.Fatalf("cmd = %v, want nil when nothing changed", cmd)
	}
}

func TestHandleADOEditorFinishedEmptyTitleDiscardsEdit(t *testing.T) {
	m := newTestModel(t)
	orig := &task.Task{Title: "Original", Description: "body", ADOItemID: 1}

	tmp, err := os.CreateTemp("", "cmdban-ado-test-*.md")
	if err != nil {
		t.Fatalf("CreateTemp() error = %v", err)
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.WriteString("\n\nbody\n"); err != nil {
		t.Fatalf("WriteString() error = %v", err)
	}
	tmp.Close()

	got, cmd := m.handleADOEditorFinished(adoEditorFinishedMsg{tempPath: tmp.Name(), task: orig})
	updated := got.(Model)

	if !isStatusOnly(cmd) {
		t.Fatalf("cmd = %v, want nil for an empty title", cmd)
	}
	if updated.message == "" {
		t.Fatalf("message = %q, want an explanation for the discarded edit", updated.message)
	}
}

func TestHandleADOEditorFinishedChangedTitlePushesEdit(t *testing.T) {
	cfg := &config.Config{
		CurrentBoard: "ado",
		Boards: []config.Board{
			{
				Name:        "ado",
				Type:        config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{Org: "org", Project: "proj", PAT: "missing"},
			},
		},
	}
	m := newTestModel(t, withConfig(cfg))
	orig := &task.Task{Title: "Original", Description: "body", ADOItemID: 1}

	path, err := writeADOEditTempFile(&task.Task{Title: "Updated", Description: "body", ADOItemID: 1})
	if err != nil {
		t.Fatalf("writeADOEditTempFile() error = %v", err)
	}
	defer os.Remove(path)

	_, cmd := m.handleADOEditorFinished(adoEditorFinishedMsg{tempPath: path, task: orig})
	if cmd == nil {
		t.Fatalf("cmd = nil, want a push command for a changed title")
	}

	// The configured PAT isn't stored, so the push command should resolve
	// to an error message rather than panic or hang.
	msg := cmd()
	if _, ok := msg.(errMsg); !ok {
		t.Fatalf("cmd() = %T, want errMsg", msg)
	}
}

func TestSharedGroupKeyPrefersADOParent(t *testing.T) {
	a := &task.Task{Title: "a", ADOParentID: 42, Tags: []string{"backend"}}
	b := &task.Task{Title: "b", ADOParentID: 42, Tags: []string{"frontend"}}

	if got := sharedGroupKey(a, b); got != "parent-42" {
		t.Fatalf("sharedGroupKey() = %q, want %q", got, "parent-42")
	}
}

func TestSharedGroupKeyFallsBackToTag(t *testing.T) {
	a := &task.Task{Title: "a", Tags: []string{"backend"}}
	b := &task.Task{Title: "b", Tags: []string{"backend"}}

	if got := sharedGroupKey(a, b); got != "backend" {
		t.Fatalf("sharedGroupKey() = %q, want %q", got, "backend")
	}
}

func TestSharedGroupKeyNoMatch(t *testing.T) {
	a := &task.Task{Title: "a", ADOParentID: 1, Tags: []string{"backend"}}
	b := &task.Task{Title: "b", ADOParentID: 2, Tags: []string{"frontend"}}

	if got := sharedGroupKey(a, b); got != "" {
		t.Fatalf("sharedGroupKey() = %q, want empty", got)
	}
}

func TestTagGroupColorsGroupsByParent(t *testing.T) {
	tasks := []*task.Task{
		{Title: "a", ADOParentID: 42},
		{Title: "b", ADOParentID: 42},
		{Title: "c", ADOParentID: 7},
	}

	colors := tagGroupColors(tasks)

	if colors[0] == "" || colors[0] != colors[1] {
		t.Fatalf("expected tasks sharing a parent to get the same non-empty bar color, got %v", colors)
	}
	if colors[2] != "" {
		t.Fatalf("expected task with no adjacent parent match to have no bar color, got %q", colors[2])
	}
}

func TestHandleCommandLogsOpensLogsMode(t *testing.T) {
	m := newTestModel(t)

	updated, _ := runCommandLine(m, "logs")

	if !updated.isInView(ViewLogs) {
		t.Fatalf("mode = %v, want ViewLogs", updated.state)
	}
}

func TestErrMsgIsRecordedInLogs(t *testing.T) {
	m := newTestModel(t)

	got, _ := m.Update(errMsg{err: errBoom})
	updated := got.(Model)

	entries := updated.logs.GetLogs()
	if len(entries) != 1 {
		t.Fatalf("len(entries) = %d, want 1", len(entries))
	}
	if entries[0].Level != applog.LevelError {
		t.Fatalf("entries[0].Level = %v, want error", entries[0].Level)
	}
	if !strings.Contains(entries[0].Message, errBoom.Error()) {
		t.Fatalf("entries[0].Message = %q, want it to contain %q", entries[0].Message, errBoom.Error())
	}
}

func TestLogsClearEmptiesBuffer(t *testing.T) {
	m := newTestModel(t)
	m.logs.LogError("op", "", errBoom)
	m.setView(ViewLogs)

	got, _ := m.handleLogsMode(keyMsgFor("x"))
	updated := got.(Model)

	if len(updated.logs.GetLogs()) != 0 {
		t.Fatalf("expected logs to be cleared")
	}
}

func twoLocalBoardConfig(t *testing.T) (*config.Config, string, string) {
	t.Helper()
	sourceDir := t.TempDir()
	destDir := t.TempDir()

	cfg := &config.Config{
		CurrentBoard: "source",
		Boards: []config.Board{
			{Name: "source", Directory: sourceDir, Columns: []config.Column{{Name: "today"}, {Name: "backlog"}}},
			{Name: "dest", Directory: destDir, Columns: []config.Column{{Name: "today"}, {Name: "backlog"}}},
		},
	}
	return cfg, sourceDir, destDir
}

func TestStartMoveBoardNoTaskSelectedShowsMessage(t *testing.T) {
	cfg, _, _ := twoLocalBoardConfig(t)
	m := newTestModel(t, withConfig(cfg))

	got, cmd := m.startMoveBoard()
	updated := got.(Model)

	if !updated.isInView(ViewBoard) {
		t.Fatalf("mode = %v, want ViewBoard", updated.state)
	}
	if updated.message == "" {
		t.Fatalf("message = %q, want an explanation", updated.message)
	}
	if !isStatusOnly(cmd) {
		t.Fatalf("cmd = %v, want nil", cmd)
	}
}

func TestStartMoveBoardNoOtherBoardsShowsMessage(t *testing.T) {
	m := newTestModel(t, withConfig(&config.Config{
		CurrentBoard: "only",
		Boards:       []config.Board{{Name: "only", Directory: t.TempDir()}},
	}))
	m.board.AddTask(&task.Task{ID: "1", Title: "task", Status: task.StatusToday})

	got, _ := m.startMoveBoard()
	updated := got.(Model)

	if !updated.isInView(ViewBoard) {
		t.Fatalf("mode = %v, want ViewBoard", updated.state)
	}
	if updated.message == "" {
		t.Fatalf("message = %q, want an explanation", updated.message)
	}
}

func TestStartMoveBoardEntersMoveBoardMode(t *testing.T) {
	cfg, _, _ := twoLocalBoardConfig(t)
	m := newTestModel(t, withConfig(cfg))
	m.board.AddTask(&task.Task{ID: "1", Title: "task", Status: task.StatusToday})

	got, _ := m.startMoveBoard()
	updated := got.(Model)

	if !updated.isInView(ViewMoveBoard) {
		t.Fatalf("mode = %v, want ViewMoveBoard", updated.state)
	}
}

func TestResolveTargetStatusMatchesByName(t *testing.T) {
	target := &config.Board{Columns: []config.Column{{Name: "today"}, {Name: "backlog"}}}

	got := resolveTargetStatus(target, task.StatusToday)
	if got != task.StatusToday {
		t.Fatalf("resolveTargetStatus() = %q, want %q", got, task.StatusToday)
	}
}

func TestResolveTargetStatusFallsBackToBacklog(t *testing.T) {
	target := &config.Board{Columns: []config.Column{{Name: "doing"}, {Name: "backlog"}, {Name: "done"}}}

	got := resolveTargetStatus(target, task.StatusTomorrow)
	if got != task.StatusBacklog {
		t.Fatalf("resolveTargetStatus() = %q, want %q", got, task.StatusBacklog)
	}
}

func TestResolveTargetStatusFallsBackToFirstColumnWithoutBacklog(t *testing.T) {
	target := &config.Board{Columns: []config.Column{{Name: "doing"}, {Name: "done"}}}

	got := resolveTargetStatus(target, task.StatusTomorrow)
	if got != task.Status("doing") {
		t.Fatalf("resolveTargetStatus() = %q, want %q", got, "doing")
	}
}

func TestMoveTaskToBoardMovesFileToDestination(t *testing.T) {
	cfg, sourceDir, destDir := twoLocalBoardConfig(t)
	m := newTestModel(t, withConfig(cfg))

	created, err := task.CreateNewTask(sourceDir, "Move Me")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}
	created.Status = task.StatusToday
	m.board.AddTask(created)

	got, cmd := m.moveTaskToBoard(&cfg.Boards[1])
	updated := got.(Model)

	if !updated.isInView(ViewBoard) {
		t.Fatalf("mode = %v, want ViewBoard", updated.state)
	}
	if cmd == nil {
		t.Fatalf("cmd = nil, want a move command")
	}

	msg := cmd()
	moved, ok := msg.(taskMovedMsg)
	if !ok {
		t.Fatalf("cmd() = %T, want taskMovedMsg", msg)
	}
	if !moved.reload {
		t.Fatalf("reload = false, want true for a local-to-local move")
	}

	if _, err := os.Stat(created.FilePath); !os.IsNotExist(err) {
		t.Fatalf("expected source file to be removed after move")
	}

	entries, err := os.ReadDir(destDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected exactly one file in destination directory, got %v (err=%v)", entries, err)
	}
}

func TestMoveTaskToADOBoardIsUnsupported(t *testing.T) {
	cfg, sourceDir, _ := twoLocalBoardConfig(t)
	cfg.Boards = append(cfg.Boards, config.Board{
		Name:        "ado",
		Type:        config.BoardTypeAzureDevOps,
		AzureDevOps: &config.AzureDevOpsConfig{Org: "org", Project: "proj"},
	})
	m := newTestModel(t, withConfig(cfg))

	created, err := task.CreateNewTask(sourceDir, "Stays Put")
	if err != nil {
		t.Fatalf("CreateNewTask failed: %v", err)
	}
	created.Status = task.StatusToday
	m.board.AddTask(created)

	adoTarget := &cfg.Boards[2]
	got, cmd := m.moveTaskToBoard(adoTarget)
	updated := got.(Model)

	if !isStatusOnly(cmd) {
		t.Fatalf("cmd = %v, want nil for an unsupported target", cmd)
	}
	if updated.message == "" {
		t.Fatalf("message = %q, want an explanation", updated.message)
	}
	if _, err := os.Stat(created.FilePath); err != nil {
		t.Fatalf("expected source file to remain untouched: %v", err)
	}
}

func TestMoveTaskFromADOBoardAddsSourceLinkToDescription(t *testing.T) {
	destDir := t.TempDir()
	cfg := &config.Config{
		CurrentBoard: "ado",
		Boards: []config.Board{
			{
				Name: "ado",
				Type: config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{
					Org:     "lfantdevelophub",
					Project: "common",
				},
			},
			{Name: "dest", Directory: destDir, Columns: []config.Column{{Name: "backlog"}}},
		},
	}
	m := newTestModel(t, withConfig(cfg))

	adoTask := &task.Task{ID: "ado-42", Title: "Bug", Description: "steps to reproduce", Status: task.StatusToday, ADOItemID: 42}
	m.board.AddTask(adoTask)

	got, cmd := m.moveTaskToBoard(&cfg.Boards[1])
	if _, ok := got.(Model); !ok {
		t.Fatalf("moveTaskToBoard() model = %T, want Model", got)
	}
	if cmd == nil {
		t.Fatalf("cmd = nil, want a move command")
	}

	if _, ok := cmd().(taskMovedMsg); !ok {
		t.Fatalf("cmd() did not return taskMovedMsg")
	}

	entries, err := os.ReadDir(destDir)
	if err != nil || len(entries) != 1 {
		t.Fatalf("expected exactly one file in destination directory, got %v (err=%v)", entries, err)
	}

	copied, err := task.ParseMarkdownFile(destDir + "/" + entries[0].Name())
	if err != nil {
		t.Fatalf("ParseMarkdownFile failed: %v", err)
	}
	wantURL := "https://dev.azure.com/lfantdevelophub/common/_workitems/edit/42"
	if !strings.Contains(copied.Description, wantURL) {
		t.Errorf("copied description = %q, want it to contain %q", copied.Description, wantURL)
	}
	if wantTitle := "#42 Bug"; copied.Title != wantTitle {
		t.Errorf("copied.Title = %q, want %q", copied.Title, wantTitle)
	}
}
