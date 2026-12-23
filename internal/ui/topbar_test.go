package ui

import (
	"slices"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

const testWidth, testHeight = 170, 40

func adoTestConfig() *config.Config {
	return &config.Config{
		CurrentBoard: "sprint",
		Boards: []config.Board{
			{Name: "local", Directory: "/tmp/local", Columns: []config.Column{{Name: "today"}}},
			{
				Name: "sprint",
				Type: config.BoardTypeAzureDevOps,
				AzureDevOps: &config.AzureDevOpsConfig{
					Org: "org", Project: "proj", Team: "team",
					BoardLevel:       "Stories",
					BoardColumnField: "WEF_X_Kanban.Column",
					BoardColumns: []config.BoardColumnMapping{
						{Lane: "todo", Column: "ToDo", States: map[string]string{"Bug": "New"}},
						{Lane: "review", Column: "Review", States: map[string]string{"Bug": "Active"}},
					},
				},
				Columns: []config.Column{{Name: "todo"}, {Name: "review"}},
			},
		},
	}
}

// savableConfig returns a config backed by a file in a temp HOME, so model
// actions that persist the config succeed.
func savableConfig(t *testing.T, cfg *config.Config) *config.Config {
	t.Helper()
	t.Setenv("HOME", t.TempDir())
	loaded, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load() error = %v", err)
	}
	loaded.CurrentBoard = cfg.CurrentBoard
	loaded.Boards = cfg.Boards
	loaded.RecentBoards = cfg.RecentBoards
	return loaded
}

func adoTestModel(t *testing.T, cfg *config.Config) Model {
	t.Helper()
	m := newTestModel(t, withConfig(cfg))
	m.width, m.height = testWidth, testHeight
	m.board.AddTask(&task.Task{ID: "1", Title: "Bug one", Status: "todo", ADOWorkItemType: "Bug", ADOItemID: 1})
	m.board.AddTask(&task.Task{ID: "2", Title: "Story one", Status: "review", ADOWorkItemType: "User Story", ADOItemID: 2})
	m.board.AddTask(&task.Task{ID: "3", Title: "Task one", Status: "review", ADOWorkItemType: "Task", ADOItemID: 3})
	m.board.AddTask(&task.Task{ID: "4", Title: "Odd one", Status: "todo", ADOWorkItemType: "Risk", ADOItemID: 4})
	return m
}

func pressKey(t *testing.T, m Model, k string) Model {
	t.Helper()
	got, _ := m.Update(keyMsgFor(k))
	return got.(Model)
}

func TestWorkItemTypesUsePreferredOrderThenAlphabetical(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	want := []string{"User Story", "Bug", "Task", "Risk"}
	if got := m.workItemTypes(); !slices.Equal(got, want) {
		t.Fatalf("workItemTypes() = %v, want %v", got, want)
	}
}

func shownTitles(m Model) []string {
	var titles []string
	for _, lane := range m.board.Lanes {
		for _, t := range m.filterTasks(m.board.Tasks[lane]) {
			titles = append(titles, t.Title)
		}
	}
	slices.Sort(titles)
	return titles
}

func TestDefaultTypeViewShowsStoriesAndBugs(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	if got, want := shownTitles(m), []string{"Bug one", "Story one"}; !slices.Equal(got, want) {
		t.Fatalf("shown = %v, want %v", got, want)
	}
	if m.hasActiveFilter() {
		t.Fatal("hasActiveFilter() = true for the default view, want false")
	}
}

func TestDefaultTypeViewShowsEverythingWithoutStoriesOrBugs(t *testing.T) {
	m := newTestModel(t, withConfig(adoTestConfig()))
	m.board.AddTask(&task.Task{ID: "1", Title: "Epic one", Status: "todo", ADOWorkItemType: "Epic", ADOItemID: 1})

	if got := shownTitles(m); !slices.Equal(got, []string{"Epic one"}) {
		t.Fatalf("shown = %v, want the epic when there are no stories or bugs", got)
	}
}

func TestTypeFilterKeysSelectSingleAllAndDefault(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "3")
	if got := shownTitles(m); !slices.Equal(got, []string{"Task one"}) {
		t.Fatalf("key 3 shown = %v, want only the Task", got)
	}

	m = pressKey(t, m, "9")
	if got := shownTitles(m); len(got) != 4 {
		t.Fatalf("key 9 shown = %v, want all 4 tasks", got)
	}

	m = pressKey(t, m, "0")
	if m.typeFilter.kind != typeFilterDefault {
		t.Fatalf("typeFilter = %+v after 0, want the default view", m.typeFilter)
	}
}

func TestTypeFilterKeyBeyondTypesShowsMessage(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "7")

	if m.typeFilter.kind != typeFilterDefault || m.message == "" {
		t.Fatalf("typeFilter = %+v, message = %q; want the default view and an explanation", m.typeFilter, m.message)
	}
}

func TestTypeFilterKeyOnLocalBoardShowsMessage(t *testing.T) {
	cfg := adoTestConfig()
	cfg.CurrentBoard = "local"
	m := pressKey(t, adoTestModel(t, cfg), "1")

	if m.typeFilter.kind != typeFilterDefault || m.message == "" {
		t.Fatalf("typeFilter = %+v, message = %q; want no filter and an explanation", m.typeFilter, m.message)
	}
}

func TestEscapeClearsTypeAndSearchFilters(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.typeFilter = typeFilter{kind: typeFilterSingle, workItemType: "Bug"}
	m.searchFilter = "one"

	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyEsc})
	m = got.(Model)

	if m.hasActiveFilter() {
		t.Fatalf("filters = (%+v, %q), want both cleared", m.typeFilter, m.searchFilter)
	}
}

func TestCardsShowTypeGlyphOnlyForADOItems(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	bug := m.renderTask(m.board.Tasks["todo"][0], false, 40, "")
	if !strings.Contains(bug, typeGlyphs["Bug"].symbol) {
		t.Fatalf("bug card missing its glyph: %q", bug)
	}
	local := m.renderTask(&task.Task{Title: "local"}, false, 40, "")
	if strings.Contains(local, fallbackTypeGlyph.symbol) {
		t.Fatalf("local card should have no type glyph: %q", local)
	}
	if lipgloss.Width(bug) != lipgloss.Width(local) {
		t.Fatalf("card widths differ: bug %d, local %d", lipgloss.Width(bug), lipgloss.Width(local))
	}
}

func TestToggleLaneModeSwitchesToStateLanes(t *testing.T) {
	m := adoTestModel(t, savableConfig(t, adoTestConfig()))

	m = pressKey(t, m, "v")

	want := []task.Status{"new", "active"}
	if !slices.Equal(m.board.Lanes, want) {
		t.Fatalf("Lanes = %v, want %v", m.board.Lanes, want)
	}
}

func TestToggleLaneModeWithoutBoardColumnsShowsMessage(t *testing.T) {
	cfg := adoTestConfig()
	cfg.Boards[1].AzureDevOps.BoardColumnField = ""
	m := pressKey(t, adoTestModel(t, cfg), "v")

	if m.message == "" {
		t.Fatal("message = empty, want a hint to run :adocolumns")
	}
}

func TestTopBarKeepsFixedHeightAndShowsSections(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	bar := m.renderTopBar()

	if got := lipgloss.Height(bar); got != topBarHeight {
		t.Fatalf("topbar height = %d, want %d", got, topBarHeight)
	}
	for _, want := range []string{"CONTEXT", "RECENT", "FILTERS", "SHORTCUTS", "<1>", "User Story", "Stories"} {
		if !strings.Contains(bar, want) {
			t.Errorf("topbar missing %q:\n%s", want, bar)
		}
	}
}

func TestTopBarOmitsFiltersOnLocalBoard(t *testing.T) {
	cfg := adoTestConfig()
	cfg.CurrentBoard = "local"
	m := adoTestModel(t, cfg)

	if bar := m.renderTopBar(); strings.Contains(bar, "FILTERS") {
		t.Fatalf("local board topbar should not show FILTERS:\n%s", bar)
	}
}

func TestViewFillsTerminalHeight(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	if got := lipgloss.Height(m.View()); got != testHeight {
		t.Fatalf("View() height = %d, want %d", got, testHeight)
	}
}

func TestContextualShortcutsIncludeADOKeysOnlyOnADOBoards(t *testing.T) {
	hasNewBug := func(shortcuts []shortcut) bool {
		return slices.ContainsFunc(shortcuts, func(s shortcut) bool { return s.key == "b" })
	}

	if !hasNewBug(adoTestModel(t, adoTestConfig()).contextualShortcuts()) {
		t.Fatal("ADO board shortcuts should include new bug")
	}
	cfg := adoTestConfig()
	cfg.CurrentBoard = "local"
	if hasNewBug(adoTestModel(t, cfg).contextualShortcuts()) {
		t.Fatal("local board shortcuts should not include new bug")
	}
}

func TestHelpListsShortcutsAndCommandsAndScrollIsClamped(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "?")
	if !m.isInView(ViewHelp) {
		t.Fatalf("mode = %v, want ViewHelp", m.state)
	}

	help := m.renderHelp()
	for _, want := range []string{"Board", "Commands", ":adocolumns", "ctrl+n"} {
		if !strings.Contains(help, want) {
			t.Errorf("help missing %q", want)
		}
	}

	m = pressKey(t, m, "G")
	if m.viewScroll != m.maxHelpScroll() {
		t.Fatalf("viewScroll = %d after G, want %d", m.viewScroll, m.maxHelpScroll())
	}
	m = pressKey(t, m, "j")
	if m.viewScroll != m.maxHelpScroll() {
		t.Fatalf("viewScroll = %d after j at bottom, want clamped to %d", m.viewScroll, m.maxHelpScroll())
	}

	m = pressKey(t, m, "?")
	if !m.isInView(ViewBoard) {
		t.Fatalf("mode = %v after ?, want ViewBoard", m.state)
	}
}

func TestCycleRecentBoardKeepsRecentOrder(t *testing.T) {
	cfg := adoTestConfig()
	cfg.RecentBoards = []string{"sprint", "local"}
	m := adoTestModel(t, savableConfig(t, cfg))

	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = got.(Model)

	if m.config.CurrentBoard != "local" {
		t.Fatalf("CurrentBoard = %q, want %q", m.config.CurrentBoard, "local")
	}
	if want := []string{"sprint", "local"}; !slices.Equal(m.config.RecentBoards, want) {
		t.Fatalf("RecentBoards = %v, want unchanged %v", m.config.RecentBoards, want)
	}
}

func TestLoadForPreviousBoardIsDroppedAfterSwitching(t *testing.T) {
	cfg := adoTestConfig()
	cfg.RecentBoards = []string{"sprint", "local"}
	m := adoTestModel(t, savableConfig(t, cfg))
	sprintTasks := allTasks(m)

	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlN})
	m = got.(Model)
	localTask := &task.Task{ID: "local", Title: "Local one", Status: "today"}
	got, _ = m.Update(tasksLoadedMsg{board: "local", tasks: []*task.Task{localTask}})
	m = got.(Model)
	got, _ = m.Update(tasksLoadedMsg{board: "sprint", tasks: sprintTasks})
	m = got.(Model)

	if tasks := m.board.Tasks["today"]; len(tasks) != 1 || tasks[0] != localTask {
		t.Fatalf("today lane = %v, want only the local board's task", tasks)
	}
}

func TestSwitchBoardMovesBoardToFrontOfRecent(t *testing.T) {
	cfg := adoTestConfig()
	cfg.RecentBoards = []string{"sprint"}
	m := adoTestModel(t, savableConfig(t, cfg))

	got, _ := m.switchBoard("local")
	m = got.(Model)

	if want := []string{"local", "sprint"}; !slices.Equal(m.config.RecentBoards, want) {
		t.Fatalf("RecentBoards = %v, want %v", m.config.RecentBoards, want)
	}
}

func TestNewTaskLaneOnADOBoardIsFirstColumn(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.activeLane = 1

	if got := m.newTaskLane(); got != "todo" {
		t.Fatalf("newTaskLane() = %q, want %q", got, "todo")
	}
}

func TestNewTaskLaneOnLocalBoardIsActiveLane(t *testing.T) {
	m := newTestModel(t)
	m.activeLane = 1

	if got := m.newTaskLane(); got != m.board.Lanes[1] {
		t.Fatalf("newTaskLane() = %q, want active lane %q", got, m.board.Lanes[1])
	}
}

func TestDoneToggleTargetOnADOBoardUsesOuterColumns(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	if got := m.doneToggleTarget(&task.Task{Status: "todo"}); got != "review" {
		t.Fatalf("doneToggleTarget(todo) = %q, want last column %q", got, "review")
	}
	if got := m.doneToggleTarget(&task.Task{Status: "review"}); got != "todo" {
		t.Fatalf("doneToggleTarget(review) = %q, want first column %q", got, "todo")
	}
}

func TestADOMoveFailureReportsAndReloads(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	got, cmd := m.Update(adoMoveFailedMsg{err: errBoom})

	if cmd == nil {
		t.Fatal("move failure returned no command, want a reload")
	}
	if msg := got.(Model).message; !strings.Contains(msg, "boom") {
		t.Fatalf("message = %q, want the failure reason", msg)
	}
}

func TestMovingADOTaskAsksForConfirmationFirst(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "L")

	if m.input != inputConfirm || m.board.Tasks["todo"][0].ID != "1" {
		t.Fatalf("mode = %v; want a confirmation prompt with the task not yet moved", m.state)
	}
	if prompt := m.renderFooter(); !strings.Contains(prompt, "#1") || !strings.Contains(prompt, "REVIEW") {
		t.Fatalf("footer = %q, want the work item and target lane", prompt)
	}

	got, cmd := m.Update(keyMsgFor("y"))
	m = got.(Model)

	if cmd == nil || !m.isInView(ViewBoard) {
		t.Fatalf("cmd = %v, mode = %v after y; want the move pushed", cmd, m.state)
	}
	if m.board.Lanes[m.activeLane] != "review" || m.selectedTask() == nil {
		t.Fatalf("active lane = %q, want the task followed into %q", m.board.Lanes[m.activeLane], "review")
	}
}

func TestDecliningADOMoveLeavesTaskAndReturnsToView(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.setView(ViewTask)

	m = pressKey(t, m, "L")
	got, cmd := m.Update(keyMsgFor("n"))
	m = got.(Model)

	if cmd != nil || !m.isInView(ViewTask) {
		t.Fatalf("cmd = %v, mode = %v after n; want nothing pushed and back in the task view", cmd, m.state)
	}
	if len(m.board.Tasks["review"]) != 2 || m.board.Tasks["todo"][0].ID != "1" {
		t.Fatal("declined move still moved the task")
	}
}

func TestToggleDoneOnADOBoardAsksForConfirmation(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "d")

	if m.input != inputConfirm || m.pendingMove.lane != "review" {
		t.Fatalf("mode = %v, pending = %+v; want confirmation for the last column", m.state, m.pendingMove)
	}
}

func TestMovingLocalTaskDoesNotAskForConfirmation(t *testing.T) {
	m := newTestModel(t)
	m.board.AddTask(&task.Task{ID: "1", Title: "local", Status: m.board.Lanes[0], FilePath: t.TempDir() + "/local.md"})

	got, cmd := m.Update(keyMsgFor("L"))
	m = got.(Model)

	if !m.isInView(ViewBoard) || cmd == nil || len(m.board.Tasks[m.board.Lanes[1]]) != 1 {
		t.Fatalf("mode = %v, cmd = %v; want the local task moved immediately", m.state, cmd)
	}
}

func TestBugKeyOnADOBoardPromptsForBugTitle(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "b")

	if m.input != inputText || m.inputAction != inputActionNewBug {
		t.Fatalf("mode = %v, inputAction = %q; want bug title input", m.state, m.inputAction)
	}
}

func TestBugKeyOnLocalBoardShowsMessage(t *testing.T) {
	cfg := adoTestConfig()
	cfg.CurrentBoard = "local"
	m := pressKey(t, adoTestModel(t, cfg), "b")

	if !m.isInView(ViewBoard) || m.message == "" {
		t.Fatalf("mode = %v, message = %q; want to stay put with an explanation", m.state, m.message)
	}
}

func TestSubmittingBugTitleCreatesBug(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "b")
	m.textInput.SetValue("Crash on save")

	got, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)

	if cmd == nil || !m.isInView(ViewBoard) {
		t.Fatalf("cmd = %v, mode = %v; want the bug created", cmd, m.state)
	}
	if !strings.Contains(m.message, "Bug") {
		t.Fatalf("message = %q, want it to mention the Bug being created", m.message)
	}
}

func TestDefaultWorkItemTypeOnADOBoard(t *testing.T) {
	cfg := adoTestConfig()
	m := adoTestModel(t, cfg)
	if got := m.defaultWorkItemType(); got != "User Story" {
		t.Fatalf("defaultWorkItemType() = %q, want %q", got, "User Story")
	}

	cfg.Boards[1].AzureDevOps.DefaultWorkItemType = "Task"
	if got := m.defaultWorkItemType(); got != "Task" {
		t.Fatalf("defaultWorkItemType() = %q, want configured %q", got, "Task")
	}
}

func TestToggleTopBarHidesAndPersists(t *testing.T) {
	m := adoTestModel(t, savableConfig(t, adoTestConfig()))

	m = pressKey(t, m, "T")
	view := m.View()
	if strings.Contains(view, "SHORTCUTS") {
		t.Fatal("topbar still rendered after T")
	}
	if got := lipgloss.Height(view); got != testHeight {
		t.Fatalf("View() height = %d with topbar hidden, want %d", got, testHeight)
	}
	reloaded, err := config.Load()
	if err != nil || !reloaded.TopBarHidden {
		t.Fatalf("TopBarHidden not persisted (err = %v)", err)
	}

	m = pressKey(t, m, "T")
	if !strings.Contains(m.View(), "SHORTCUTS") {
		t.Fatal("topbar not rendered after second T")
	}
}

func TestToggleTopBarWorksInSidePaneButNotWhileTyping(t *testing.T) {
	m := adoTestModel(t, savableConfig(t, adoTestConfig()))
	m.setView(ViewTask)
	m.viewCommentsPane = true

	m = pressKey(t, m, "T")
	if !m.config.TopBarHidden || !m.isInView(ViewTask) || !m.viewCommentsPane {
		t.Fatalf("TopBarHidden = %v, mode = %v, pane = %v; want topbar hidden and the side pane kept", m.config.TopBarHidden, m.state, m.viewCommentsPane)
	}

	m.setView(ViewBoard)
	m = pressKey(t, m, "/")
	if m.input != inputSearch {
		t.Fatalf("mode = %v after /, want the search prompt", m.state)
	}
	m = pressKey(t, m, "T")
	if !m.config.TopBarHidden {
		t.Fatal("T while typing a search toggled the topbar, want it typed instead")
	}
}

func TestUnassignedToggleOnAssignedToMeBoard(t *testing.T) {
	cfg := adoTestConfig()
	cfg.Boards[1].AzureDevOps.AssignedToMe = true
	m := adoTestModel(t, savableConfig(t, cfg))

	got, cmd := m.Update(keyMsgFor("U"))
	m = got.(Model)

	if cmd == nil || !m.config.ActiveBoard().AzureDevOps.IncludeUnassigned {
		t.Fatalf("cmd = %v, IncludeUnassigned = %v; want it on and a re-sync", cmd, m.config.ActiveBoard().AzureDevOps.IncludeUnassigned)
	}
	if filter := m.filterDescription(); !strings.Contains(filter, "+unassigned") || strings.Contains(filter, "(esc)") {
		t.Fatalf("filter line = %q, want +unassigned without an esc hint", filter)
	}
	reloaded, err := config.Load()
	if err != nil || !reloaded.BoardByName("sprint").AzureDevOps.IncludeUnassigned {
		t.Fatalf("IncludeUnassigned not persisted (err = %v)", err)
	}

	m = pressKey(t, m, "U")
	if m.config.ActiveBoard().AzureDevOps.IncludeUnassigned {
		t.Fatal("IncludeUnassigned still on after second U")
	}
}

func TestUnassignedToggleOnOtherBoardsShowsMessage(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "U")

	if m.config.ActiveBoard().AzureDevOps.IncludeUnassigned || m.message == "" {
		t.Fatalf("IncludeUnassigned = %v, message = %q; want no change and an explanation", m.config.ActiveBoard().AzureDevOps.IncludeUnassigned, m.message)
	}
}

func TestConfirmedMoveInFocusModeStaysInFocus(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.setView(ViewFocus)

	m = pressKey(t, m, "L")
	m = pressKey(t, m, "y")

	if !m.isInView(ViewFocus) {
		t.Fatalf("mode = %v after confirming a move in focus mode, want ViewFocus", m.state)
	}
}

func sidePaneViewModel(t *testing.T, cfg *config.Config) Model {
	t.Helper()
	m := adoTestModel(t, cfg)
	m.setView(ViewTask)
	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyTab})
	return got.(Model)
}

func TestMoveFromSidePaneKeepsTaskViewOpen(t *testing.T) {
	m := sidePaneViewModel(t, adoTestConfig())

	m = pressKey(t, m, "L")
	if m.input != inputConfirm {
		t.Fatalf("mode = %v after L, want the confirmation prompt", m.state)
	}
	if view := m.View(); !strings.Contains(view, "Pull requests") || !strings.Contains(view, "REVIEW in Azure DevOps?") {
		t.Fatal("the side pane should stay on screen while the move prompt is shown")
	}

	got, cmd := m.Update(keyMsgFor("y"))
	m = got.(Model)

	if cmd == nil || !m.isInView(ViewTask) || !m.viewCommentsPane {
		t.Fatalf("cmd = %v, mode = %v, pane = %v; want the move pushed and the task view with its pane kept", cmd, m.state, m.viewCommentsPane)
	}
	if selected := m.selectedTask(); selected == nil || selected.ID != "1" || selected.Status != "review" {
		t.Fatalf("selected = %+v, want the moved task still selected in review", selected)
	}
}

func TestMoveFromTaskViewIntoHiddenLaneReturnsToBoard(t *testing.T) {
	cfg := adoTestConfig()
	ado := cfg.Boards[1].AzureDevOps
	ado.BoardColumns = append(ado.BoardColumns, config.BoardColumnMapping{Lane: "closed", Column: "Closed", States: map[string]string{"Bug": "Closed"}})
	cfg.Boards[1].Columns = append(cfg.Boards[1].Columns, config.Column{Name: "closed", Hidden: true})
	m := sidePaneViewModel(t, cfg)

	m = pressKey(t, m, "d")
	m = pressKey(t, m, "y")

	if !m.isInView(ViewBoard) || m.viewCommentsPane {
		t.Fatalf("mode = %v, pane = %v; want the board once the card moved out of view", m.state, m.viewCommentsPane)
	}
}

func TestEnterInFocusModeOpensCardAndQReturnsToFocus(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.setView(ViewFocus)

	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)
	if !m.isInView(ViewTask) || m.selectedTask() == nil {
		t.Fatalf("mode = %v after enter in focus mode, want ViewTask on the selected card", m.state)
	}

	m = pressKey(t, m, "q")
	if !m.isInView(ViewFocus) {
		t.Fatalf("mode = %v after q, want back in ViewFocus", m.state)
	}
}

func TestEnterOnBoardOpensCardAndQReturnsToBoard(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)
	m = pressKey(t, m, "q")

	if !m.isInView(ViewBoard) {
		t.Fatalf("mode = %v after q, want ViewBoard", m.state)
	}
}

func TestFiltersSectionListsEveryNumberKeyType(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	for i, workItemType := range []string{"Feature", "Epic"} {
		m.board.AddTask(&task.Task{ID: workItemType, Title: workItemType, Status: "todo", ADOWorkItemType: workItemType, ADOItemID: 10 + i})
	}

	section := strings.Join(m.buildFilterSection(), "\n")
	for _, want := range []string{"<0>", "<1>", "<6>", "Risk", "<8>", "<9>"} {
		if !strings.Contains(section, want) {
			t.Errorf("FILTERS section missing %q:\n%s", want, section)
		}
	}
	if strings.Contains(section, "more") {
		t.Errorf("FILTERS section hides types reachable by a number key:\n%s", section)
	}
}

func TestFiltersSectionShowsUnassignedOnAssignedToMeBoards(t *testing.T) {
	cfg := adoTestConfig()
	m := adoTestModel(t, cfg)
	if strings.Contains(strings.Join(m.buildFilterSection(), "\n"), "<7>") {
		t.Fatal("FILTERS section lists <7> unassigned on a board without assigned-to-me")
	}

	cfg.Boards[1].AzureDevOps.AssignedToMe = true
	if !strings.Contains(strings.Join(m.buildFilterSection(), "\n"), "<7>") {
		t.Fatal("FILTERS section lacks <7> unassigned on an assigned-to-me board")
	}
}

func TestUnassignedNumberKeyTogglesUnassigned(t *testing.T) {
	cfg := adoTestConfig()
	cfg.Boards[1].AzureDevOps.AssignedToMe = true
	m := adoTestModel(t, savableConfig(t, cfg))

	m = pressKey(t, m, "7")

	if !m.config.ActiveBoard().AzureDevOps.IncludeUnassigned {
		t.Fatal("key 7 did not toggle unassigned cards on")
	}
}

func TestTopBarShortcutsOmitNavigationKeys(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	for _, sc := range m.contextualShortcuts() {
		if slices.Contains(topBarOmittedShortcutKeys, sc.key) {
			t.Errorf("topbar shortcuts include omitted key %q", sc.key)
		}
	}
}

func TestMinimizedLaneShowsFourCharacterLabel(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	lane := m.renderLane(1, "review", minimizedLaneWidth, true)

	if !strings.Contains(lane, "REVI") || strings.Contains(lane, "REVIEW") {
		t.Fatalf("minimized lane = %q, want the label cut to REVI", lane)
	}
	if got, want := lipgloss.Width(lane), minimizedLaneWidth+minimizedLaneBorderCols; got != want {
		t.Fatalf("minimized lane width = %d, want %d", got, want)
	}
}
