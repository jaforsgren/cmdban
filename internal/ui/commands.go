package ui

import (
	"fmt"
	"slices"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type CommandHandler func(Model, []string) (tea.Model, tea.Cmd)

type KeyHandler func(Model) (tea.Model, tea.Cmd)

type Command struct {
	Name        string
	Aliases     []string
	Description string
	ShortHelp   string
	Handler     CommandHandler
	AvailableIn []ViewState
}

// KeyBinding is the shape shared with LGTMFaster's and postOffice's registries.
type KeyBinding struct {
	Keys        []string
	Description string
	ShortHelp   string
	Handler     KeyHandler
	AvailableIn []ViewState
	Navigation  bool // status-bar help line, not top-bar shortcuts
	// Repeatable keeps the shared shape; cmdban has no repeat key ("." minimizes a lane).
	Repeatable bool
	// Available hides the shortcut from the top bar where it does nothing; the handler still
	// runs there and explains why.
	Available func(Model) bool
}

const (
	helpSeparator      = " | "
	unknownCommandHint = " (try :help)"
	// boardHalfPageTasks is how far ctrl+u/ctrl+d move the board selection.
	boardHalfPageTasks = 5
	// detailHalfPageRows is how far ctrl+u/ctrl+d scroll a card's text.
	detailHalfPageRows = 10
	typeFilterKeys     = "0-9"
	typeFilterDigits   = 10
)

// registryViewStates are the views whose keys go through the registry; the others still
// match keys in their own handlers.
var registryViewStates = []ViewState{ViewBoard, ViewFocus, ViewTask}

var (
	boardOnly      = []ViewState{ViewBoard}
	selectionViews = []ViewState{ViewBoard, ViewFocus}
	cardViews      = []ViewState{ViewFocus, ViewTask}
	allViewStates  = []ViewState{ViewBoard, ViewTask, ViewFocus, ViewVisual, ViewHelp, ViewBoardSelector, ViewPATManager, ViewADOSetup, ViewLogs, ViewComments, ViewMoveBoard, ViewPRPicker, ViewWiki, ViewWikiPage, ViewWikiPicker}
)

type CommandRegistry struct {
	commands    map[string]*Command
	keyBindings []*KeyBinding
}

func NewCommandRegistry() *CommandRegistry {
	registry := &CommandRegistry{commands: make(map[string]*Command)}
	registry.registerCommands()
	registry.registerKeyBindings()
	registry.registerTypeFilterBindings()
	return registry
}

func (cr *CommandRegistry) registerCommands() {
	commands := []*Command{
		{Name: "adocolumns", Description: "sync lanes from an ADO board ([board])", ShortHelp: ":adocolumns", Handler: handleADOColumnsCommand},
		{Name: "boards", Aliases: []string{"board", "b"}, Description: "board switcher", ShortHelp: ":b", Handler: handleBoardsCommand},
		{Name: "clear", Description: "archive all tasks in the lane", ShortHelp: ":clear", Handler: handleClearCommand},
		{Name: "config", Aliases: []string{"conf", "c"}, Description: "open config in $EDITOR, reload on exit", ShortHelp: ":config", Handler: handleConfigCommand},
		{Name: "help", Aliases: []string{"h"}, Description: "keys and commands", ShortHelp: ":help", Handler: handleHelpCommand},
		{Name: "logs", Aliases: []string{"log", "l"}, Description: "log viewer", ShortHelp: ":logs", Handler: handleLogsCommand},
		{Name: "move", Aliases: []string{"m"}, Description: "move task to another board", ShortHelp: ":move", Handler: handleMoveCommand},
		{Name: "pats", Aliases: []string{"p"}, Description: "PAT manager", ShortHelp: ":pats", Handler: handlePATsCommand},
		{Name: "prlinks", Description: "copy the card's linked PRs (ADO)", ShortHelp: ":prlinks", Handler: handlePRLinksCommand},
		{Name: "quit", Aliases: []string{"q"}, Description: "quit", ShortHelp: ":q", Handler: handleQuitCommand},
		{Name: "settings", Aliases: []string{"set", "s"}, Description: "set the board's task directory (dir <path>)", ShortHelp: ":settings", Handler: handleSettingsDirCommand},
		{Name: "wiki", Aliases: []string{"w"}, Description: "wiki mode; with a URL, add that wiki page", ShortHelp: ":wiki", Handler: handleWikiCommand},
	}
	for _, command := range commands {
		command.AvailableIn = allViewStates
		cr.commands[command.Name] = command
		for _, alias := range command.Aliases {
			cr.commands[alias] = command
		}
	}
}

func (cr *CommandRegistry) registerKeyBindings() {
	cr.keyBindings = []*KeyBinding{
		{Keys: []string{checkboxSaveKey}, ShortHelp: checkboxSaveKey, Description: "save checkboxes", Handler: handleSaveCheckboxesKey, AvailableIn: registryViewStates, Available: hasADOCard},
		{Keys: []string{keyLeftVim, keyLeft}, ShortHelp: laneNavigationKeys, Description: "lane", AvailableIn: selectionViews, Navigation: true, Handler: laneHandler(-1)},
		{Keys: []string{keyRightVim, keyRight}, ShortHelp: laneNavigationKeys, Description: "lane", AvailableIn: selectionViews, Navigation: true, Handler: laneHandler(1)},
		{Keys: []string{keyDownVim, keyDown}, ShortHelp: taskNavigationKeys, Description: "task", AvailableIn: selectionViews, Navigation: true, Handler: verticalHandler(1)},
		{Keys: []string{keyUpVim, keyUp}, ShortHelp: taskNavigationKeys, Description: "task", AvailableIn: selectionViews, Navigation: true, Handler: verticalHandler(-1)},
		{Keys: []string{keyDownVim, keyDown}, ShortHelp: taskNavigationKeys, Description: "scroll", AvailableIn: []ViewState{ViewTask}, Navigation: true, Handler: verticalHandler(1)},
		{Keys: []string{keyUpVim, keyUp}, ShortHelp: taskNavigationKeys, Description: "scroll", AvailableIn: []ViewState{ViewTask}, Navigation: true, Handler: verticalHandler(-1)},
		{Keys: []string{keyTop}, ShortHelp: topBottomKeys, Description: "top / bottom", AvailableIn: registryViewStates, Navigation: true, Handler: handleTopKey},
		{Keys: []string{keyBottom}, ShortHelp: topBottomKeys, Description: "top / bottom", AvailableIn: registryViewStates, Navigation: true, Handler: handleBottomKey},
		{Keys: []string{keyHalfPageUp}, ShortHelp: keyHalfPageUp + "/" + keyHalfPageDown, Description: "half page", AvailableIn: registryViewStates, Navigation: true, Handler: halfPageHandler(-1)},
		{Keys: []string{keyHalfPageDown}, ShortHelp: keyHalfPageUp + "/" + keyHalfPageDown, Description: "half page", AvailableIn: registryViewStates, Navigation: true, Handler: halfPageHandler(1)},
		{Keys: []string{keyEnter}, ShortHelp: keyEnter, Description: "open card", AvailableIn: selectionViews, Navigation: true, Handler: Model.openTaskView},
		{Keys: []string{keyToggleSidePane}, ShortHelp: keyToggleSidePane, Description: "focus mode", AvailableIn: boardOnly, Navigation: true, Handler: handleEnterFocusKey},
		{Keys: []string{keyToggleSidePane}, ShortHelp: keyToggleSidePane, Description: "exit focus", AvailableIn: []ViewState{ViewFocus}, Navigation: true, Handler: handleBackKey},
		{Keys: []string{keyToggleSidePane}, ShortHelp: keyToggleSidePane, Description: "PRs & comments pane", AvailableIn: []ViewState{ViewTask}, Handler: Model.toggleCommentsPane},
		{Keys: []string{keyBack}, ShortHelp: keyBack, Description: "clear filters", AvailableIn: boardOnly, Navigation: true, Handler: handleClearFiltersKey},
		{Keys: []string{keyBack, keyQuit}, ShortHelp: closeKey, Description: "back", AvailableIn: cardViews, Navigation: true, Handler: handleBackKey},
		{Keys: []string{keyQuit}, ShortHelp: closeKey, Description: "quit", AvailableIn: boardOnly, Navigation: true, Handler: handleQuitKey},
		{Keys: []string{keyMoveLeft, keyMoveLeftAlt}, ShortHelp: keyMoveLeft + "/" + keyMoveRight, Description: "move lane", AvailableIn: registryViewStates, Handler: Model.moveTaskLeft},
		{Keys: []string{keyMoveRight, keyMoveRightAlt}, ShortHelp: keyMoveLeft + "/" + keyMoveRight, Description: "move lane", AvailableIn: registryViewStates, Handler: Model.moveTaskRight},
		{Keys: []string{keyNew}, ShortHelp: keyNew, Description: "new", AvailableIn: selectionViews, Handler: handleNewTaskKey},
		{Keys: []string{keyNewBug}, ShortHelp: keyNewBug, Description: "new bug", AvailableIn: selectionViews, Handler: handleNewBugKey, Available: isADOBoard},
		{Keys: []string{keyEdit, keyEditAlt}, ShortHelp: keyEdit, Description: "edit title", AvailableIn: registryViewStates, Handler: handleEditTitleKey},
		{Keys: []string{keyToggleDone}, ShortHelp: keyToggleDone, Description: "toggle done", AvailableIn: registryViewStates, Handler: Model.toggleTaskDone},
		{Keys: []string{keyDelete}, ShortHelp: keyDelete, Description: "delete", AvailableIn: registryViewStates, Handler: handleDeleteKey},
		{Keys: []string{undoKey}, ShortHelp: undoKey, Description: "undo", AvailableIn: registryViewStates, Handler: Model.undoLastChange},
		{Keys: []string{redoKey}, ShortHelp: redoKey, Description: "redo", AvailableIn: registryViewStates, Handler: Model.redoLastChange},
		// The checkbox chords start in the delete prompt that x opens, so these only document them.
		{ShortHelp: checkboxToggleChord, Description: "toggle checkbox", AvailableIn: registryViewStates},
		{ShortHelp: checkboxUndoChord, Description: "discard checkboxes", AvailableIn: registryViewStates, Available: hasADOCard},
		{Keys: []string{keyTag}, ShortHelp: keyTag, Description: "tag", AvailableIn: selectionViews, Handler: handleTagKey},
		{Keys: []string{keyFavorite}, ShortHelp: keyFavorite, Description: "favorite (@marked)", AvailableIn: selectionViews, Handler: handleFavoriteKey, Available: isMarkdownBoard},
		{Keys: []string{keyFavoritesOnly}, ShortHelp: keyFavoritesOnly, Description: "favorites only", AvailableIn: boardOnly, Handler: Model.toggleFavoritesOnly, Available: isMarkdownBoard},
		{Keys: []string{keyColorPrefix}, ShortHelp: cardColorChord, Description: "color card", AvailableIn: selectionViews, Handler: Model.startCardColorChord, Available: isMarkdownBoard},
		{Keys: []string{newSeparatorKey}, ShortHelp: newSeparatorKey, Description: "new separator", AvailableIn: selectionViews, Handler: Model.createSeparator, Available: isMarkdownBoard},
		{Keys: []string{keyOrderUp, keyOrderUpAlt}, ShortHelp: keyOrderUp + "/" + keyOrderDown, Description: "move task up / down", AvailableIn: registryViewStates, Handler: reorderHandler(-1), Available: isMarkdownBoard},
		{Keys: []string{keyOrderDown, keyOrderDownAlt}, ShortHelp: keyOrderUp + "/" + keyOrderDown, Description: "move task up / down", AvailableIn: registryViewStates, Handler: reorderHandler(1), Available: isMarkdownBoard},
		{Keys: []string{visualModeKey}, ShortHelp: visualModeKey, Description: "select multiple", AvailableIn: boardOnly, Handler: Model.enterVisualMode},
		{Keys: []string{keyFilter}, ShortHelp: keyFilter, Description: "filter", AvailableIn: boardOnly, Handler: handleFilterKey},
		{Keys: []string{keyComments}, ShortHelp: keyComments, Description: "comments", AvailableIn: registryViewStates, Handler: Model.openComments, Available: isADOBoard},
		{Keys: []string{keyCommentsDown}, ShortHelp: keyCommentsDown + "/" + keyCommentsUp, Description: "scroll comments", AvailableIn: []ViewState{ViewTask}, Handler: scrollCommentsHandler(1)},
		{Keys: []string{keyCommentsUp}, ShortHelp: keyCommentsDown + "/" + keyCommentsUp, Description: "scroll comments", AvailableIn: []ViewState{ViewTask}, Handler: scrollCommentsHandler(-1)},
		{Keys: []string{keyLinkPR}, ShortHelp: keyLinkPR, Description: "link my PR", AvailableIn: []ViewState{ViewTask}, Handler: Model.openPRPicker, Available: isADOBoard},
		{Keys: []string{keyOpenEditor}, ShortHelp: keyOpenEditor, Description: "edit in $EDITOR", AvailableIn: cardViews, Handler: handleOpenEditorKey},
		{Keys: []string{keyOpenReadOnly}, ShortHelp: keyOpenReadOnly, Description: "card as markdown", AvailableIn: registryViewStates, Handler: Model.openADOMarkdown, Available: isADOBoard},
		{Keys: []string{keyOpenBrowser}, ShortHelp: keyOpenBrowser, Description: "open card in browser", AvailableIn: registryViewStates, Handler: Model.openTaskURL},
		{Keys: []string{keyYank}, ShortHelp: keyYank, Description: "copy card link", AvailableIn: registryViewStates, Handler: Model.copyTaskURL},
		{Keys: []string{keyYankTitle}, ShortHelp: keyYankTitle, Description: "copy card title", AvailableIn: registryViewStates, Handler: Model.copyTaskTitle},
		{Keys: []string{keyOpenLocation}, ShortHelp: keyOpenLocation, Description: "open board in browser", AvailableIn: boardOnly, Handler: Model.openBoardURL, Available: isADOBoard},
		{Keys: []string{keyUnassigned}, ShortHelp: keyUnassigned, Description: "unassigned", AvailableIn: boardOnly, Handler: Model.toggleUnassigned, Available: isADOBoard},
		{Keys: []string{keyToggleLanes}, ShortHelp: keyToggleLanes, Description: "column/state lanes", AvailableIn: boardOnly, Handler: Model.toggleLaneMode, Available: isADOBoard},
		{Keys: []string{keyRefresh}, ShortHelp: keyRefresh, Description: "refresh", AvailableIn: registryViewStates, Handler: Model.refresh},
		{Keys: []string{keyAutoRefresh}, ShortHelp: keyAutoRefresh, Description: "auto-refresh", AvailableIn: boardOnly, Handler: Model.toggleAutoRefresh},
		{Keys: []string{keyToggleTopBar}, ShortHelp: keyToggleTopBar, Description: "toggle topbar", AvailableIn: registryViewStates, Handler: Model.toggleTopBar},
		{Keys: []string{keyMinimizeLane}, ShortHelp: keyMinimizeLane, Description: "minimize lane", AvailableIn: boardOnly, Handler: handleMinimizeLaneKey},
		{Keys: []string{keyBoards}, ShortHelp: keyBoards, Description: "boards", AvailableIn: boardOnly, Handler: handleBoardsKey},
		{Keys: []string{keyNextBoard}, ShortHelp: keyNextBoard, Description: "next recent board", AvailableIn: boardOnly, Handler: Model.cycleRecentBoard},
		{Keys: []string{keyMoveToBoard}, ShortHelp: keyMoveToBoard, Description: "move to board", AvailableIn: registryViewStates, Handler: Model.startMoveBoard},
		{Keys: []string{keyCommandMode}, ShortHelp: keyCommandMode, Description: "command", AvailableIn: registryViewStates, Handler: handleCommandModeKey},
		{Keys: []string{keyHelp}, ShortHelp: keyHelp, Description: "help", AvailableIn: registryViewStates, Handler: Model.openHelp},
	}
}

// registerTypeFilterBindings binds each digit to its ADO type filter; they share one hint.
func (cr *CommandRegistry) registerTypeFilterBindings() {
	for digit := range typeFilterDigits {
		keyName := fmt.Sprint(digit)
		cr.keyBindings = append(cr.keyBindings, &KeyBinding{
			Keys:        []string{keyName},
			ShortHelp:   typeFilterKeys,
			Description: "filters (listed in the topbar)",
			AvailableIn: boardOnly,
			Available:   isADOBoard,
			Handler: func(m Model) (tea.Model, tea.Cmd) {
				return m.selectTypeFilter(keyName)
			},
		})
	}
}

func (cr *CommandRegistry) ExecuteCommand(m Model, name string, args []string) (tea.Model, tea.Cmd) {
	command, ok := cr.Resolve(name)
	if !ok || !isInViews(m.state, command.AvailableIn) {
		m.closeInput()
		statusCmd := m.setStatus("Unknown command: " + name + unknownCommandHint)
		return m, statusCmd
	}
	return command.Handler(m, args)
}

// Resolve finds a command by its name or one of its aliases.
func (cr *CommandRegistry) Resolve(name string) (*Command, bool) {
	command, ok := cr.commands[name]
	return command, ok
}

// HandleKey runs the binding for key in the current view, reporting false when there is none.
// Any key but the g of a pending gg ends that chord.
func (cr *CommandRegistry) HandleKey(m Model, key string) (tea.Model, tea.Cmd, bool) {
	if key != keyTop {
		m.gPressed = false
	}
	for _, kb := range cr.keyBindings {
		if kb.Handler == nil || !isInViews(m.state, kb.AvailableIn) || !slices.Contains(kb.Keys, key) {
			continue
		}
		updated, cmd := kb.Handler(m)
		return updated, cmd, true
	}
	return m, nil, false
}

// GenerateHelpText is the plain-text reference of every command and key, printed by --help.
func (cr *CommandRegistry) GenerateHelpText() string {
	var lines []string
	for _, section := range cr.helpSections() {
		lines = append(lines, section.title+":")
		for _, sc := range section.shortcuts {
			lines = append(lines, fmt.Sprintf("  %-22s %s", sc.key, sc.desc))
		}
		lines = append(lines, "")
	}
	return strings.Join(lines, "\n")
}

func (cr *CommandRegistry) commandShortcuts() []shortcut {
	var shortcuts []shortcut
	for name, command := range cr.commands {
		if name != command.Name {
			continue
		}
		names := ":" + command.Name
		if len(command.Aliases) > 0 {
			names += " / :" + strings.Join(command.Aliases, " / :")
		}
		shortcuts = append(shortcuts, shortcut{names, command.Description})
	}
	slices.SortFunc(shortcuts, func(a, b shortcut) int { return strings.Compare(a.key, b.key) })
	return shortcuts
}

// GetContextualShortcuts lists the view's actions for the top bar, leaving out those m's board
// has no use for.
func (cr *CommandRegistry) GetContextualShortcuts(state ViewState, m Model) []shortcut {
	var shortcuts []shortcut
	for _, kb := range cr.visibleBindings(state, false) {
		if kb.Available == nil || kb.Available(m) {
			shortcuts = append(shortcuts, shortcut{kb.ShortHelp, kb.Description})
		}
	}
	return shortcuts
}

// NavigationHelp lists the view's navigation keys for the status bar help line.
func (cr *CommandRegistry) NavigationHelp(state ViewState) string {
	var hints []string
	for _, kb := range cr.visibleBindings(state, true) {
		hints = append(hints, kb.ShortHelp+": "+kb.Description)
	}
	return strings.Join(hints, helpSeparator)
}

// shortcutsIn lists every binding of state once, navigation first, for the help.
func (cr *CommandRegistry) shortcutsIn(state ViewState) []shortcut {
	var shortcuts []shortcut
	for _, navigation := range []bool{true, false} {
		for _, kb := range cr.visibleBindings(state, navigation) {
			shortcuts = append(shortcuts, shortcut{kb.ShortHelp, kb.Description})
		}
	}
	return shortcuts
}

// visibleBindings returns one binding per hint, in registration order, that is either a
// navigation binding or an action binding as navigation asks.
func (cr *CommandRegistry) visibleBindings(state ViewState, navigation bool) []*KeyBinding {
	var bindings []*KeyBinding
	seen := make(map[string]bool)
	for _, kb := range cr.keyBindings {
		if kb.Navigation != navigation || !isInViews(state, kb.AvailableIn) {
			continue
		}
		if kb.Description == "" || kb.ShortHelp == "" || seen[kb.ShortHelp] {
			continue
		}
		seen[kb.ShortHelp] = true
		bindings = append(bindings, kb)
	}
	return bindings
}

// GetAutocompleteSuggestion completes input to the one command name it starts, or "" when it
// starts none or several.
func (cr *CommandRegistry) GetAutocompleteSuggestion(input string, state ViewState) string {
	input = strings.ToLower(input)
	var matches []string
	for name, command := range cr.commands {
		if name != command.Name || !isInViews(state, command.AvailableIn) {
			continue
		}
		if strings.HasPrefix(command.Name, input) {
			matches = append(matches, command.Name)
		}
	}
	if len(matches) == 1 {
		return matches[0]
	}
	return ""
}

func isInViews(state ViewState, states []ViewState) bool {
	return slices.Contains(states, state)
}

func isADOBoard(m Model) bool {
	return m.config.IsADOBoard()
}

func isMarkdownBoard(m Model) bool {
	return !m.config.IsADOBoard()
}

func hasADOCard(m Model) bool {
	return m.handlesCheckboxShortcuts()
}

func handleQuitKey(m Model) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}

// handleBackKey leaves focus mode or the task view for where it was opened from.
func handleBackKey(m Model) (tea.Model, tea.Cmd) {
	if m.state == ViewTask {
		m.closeTaskView()
		return m, nil
	}
	m.setView(ViewBoard)
	m.viewScroll = 0
	return m, nil
}

func handleEnterFocusKey(m Model) (tea.Model, tea.Cmd) {
	m.setView(ViewFocus)
	m.viewScroll = 0
	return m, nil
}

func handleClearFiltersKey(m Model) (tea.Model, tea.Cmd) {
	if m.hasActiveFilter() {
		m.searchFilter = ""
		m.typeFilter = typeFilter{}
		m.favoritesOnly = false
		m.clampSelection()
	}
	return m, nil
}

func laneHandler(delta int) KeyHandler {
	return func(m Model) (tea.Model, tea.Cmd) {
		laneCount := len(m.board.Lanes)
		if laneCount == 0 {
			return m, nil
		}
		m.activeLane = (m.activeLane + delta + laneCount) % laneCount
		m.activeTask = 0
		m.clampSelection()
		m.viewScroll = 0
		return m, nil
	}
}

// verticalHandler moves the selection, or scrolls the card in the task view.
func verticalHandler(delta int) KeyHandler {
	return func(m Model) (tea.Model, tea.Cmd) {
		if m.state == ViewTask {
			m.viewScroll = max(m.viewScroll+delta, 0)
			return m, nil
		}
		return m.moveSelection(delta), nil
	}
}

// handleTopKey jumps to the first card, or the top of the card in the task view, on gg.
func handleTopKey(m Model) (tea.Model, tea.Cmd) {
	if !m.gPressed {
		m.gPressed = true
		return m, nil
	}
	m.gPressed = false
	m.viewScroll = 0
	if m.state != ViewTask {
		m.activeTask = 0
		m.clampSelection()
	}
	return m, nil
}

// handleBottomKey jumps to the last card, or the end of the card in the task view.
func handleBottomKey(m Model) (tea.Model, tea.Cmd) {
	if m.state == ViewTask {
		m.viewScroll = m.taskViewBottomScroll()
		return m, nil
	}
	m.activeTask = len(m.filterTasks(m.board.Tasks[m.board.Lanes[m.activeLane]])) - 1
	m.clampSelection()
	m.viewScroll = 0
	return m, nil
}

// halfPageHandler moves the board selection by half a page, or scrolls the card text in focus
// mode and the task view.
func halfPageHandler(sign int) KeyHandler {
	return func(m Model) (tea.Model, tea.Cmd) {
		if m.state == ViewBoard {
			return m.moveSelection(sign * boardHalfPageTasks), nil
		}
		m.viewScroll = max(m.viewScroll+sign*detailHalfPageRows, 0)
		return m, nil
	}
}

func (m Model) moveSelection(delta int) Model {
	m.activeTask += delta
	m.clampSelection()
	m.viewScroll = 0
	return m
}

func reorderHandler(delta int) KeyHandler {
	return func(m Model) (tea.Model, tea.Cmd) {
		return m.reorderTask(delta)
	}
}

func scrollCommentsHandler(delta int) KeyHandler {
	return func(m Model) (tea.Model, tea.Cmd) {
		return m.scrollCommentsPane(delta)
	}
}

func handleNewTaskKey(m Model) (tea.Model, tea.Cmd) {
	return m.startNewTaskInput(inputActionNewTask, "Task title...")
}

func handleNewBugKey(m Model) (tea.Model, tea.Cmd) {
	if !m.config.IsADOBoard() {
		statusCmd := m.setStatus("Bugs can only be created on Azure DevOps boards")
		return m, statusCmd
	}
	return m.startNewTaskInput(inputActionNewBug, "Bug title...")
}

func handleEditTitleKey(m Model) (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}
	m.input = inputText
	m.inputAction = inputActionEditTitle
	m.textInput.SetValue(t.Title)
	m.textInput.EchoMode = textinput.EchoNormal
	m.textInput.Focus()
	return m, textinput.Blink
}

func handleDeleteKey(m Model) (tea.Model, tea.Cmd) {
	if m.selectedTask() != nil {
		m.openDeleteConfirm()
	}
	return m, nil
}

func handleTagKey(m Model) (tea.Model, tea.Cmd) {
	if t := m.selectedTask(); t != nil {
		return m.enterTagMode(t)
	}
	return m, nil
}

func handleFavoriteKey(m Model) (tea.Model, tea.Cmd) {
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Favorites are not supported for Azure DevOps boards")
		return m, statusCmd
	}
	return m.toggleMark()
}

func handleSaveCheckboxesKey(m Model) (tea.Model, tea.Cmd) {
	if !m.handlesCheckboxShortcuts() {
		return m, nil
	}
	return m.saveCheckboxDraft()
}

func handleFilterKey(m Model) (tea.Model, tea.Cmd) {
	return m.openPrompt(inputSearch, "search...")
}

func handleCommandModeKey(m Model) (tea.Model, tea.Cmd) {
	m.inputAction = ""
	return m.openPrompt(inputCommand, "command...")
}

func handleOpenEditorKey(m Model) (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}
	if m.config.IsADOBoard() {
		return m.openADOEditor(t)
	}
	return m, m.openInEditor(t.FilePath)
}

func handleMinimizeLaneKey(m Model) (tea.Model, tea.Cmd) {
	lane := m.board.Lanes[m.activeLane]
	m.minimizedLanes[lane] = !m.minimizedLanes[lane]
	return m, nil
}

func handleBoardsKey(m Model) (tea.Model, tea.Cmd) {
	return handleBoardsCommand(m, nil)
}

func handleBoardsCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.boardSelectorIndex = m.activeBoardIndex()
	m.setView(ViewBoardSelector)
	return m, nil
}

func handleADOColumnsCommand(m Model, args []string) (tea.Model, tea.Cmd) {
	m.setView(ViewBoard)
	return m.refreshADOBoardLayout(strings.Join(args, " "))
}

func handleClearCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	if lane := m.board.Lanes[m.activeLane]; len(m.board.Tasks[lane]) > 0 {
		m.setView(ViewBoard)
		m.input = inputConfirm
		m.inputAction = inputActionClearLane
		return m, nil
	}
	m.setView(ViewBoard)
	statusCmd := m.setStatus("Lane is already empty")
	return m, statusCmd
}

func handleConfigCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.setView(ViewBoard)
	return m, m.openConfigInEditor()
}

func handleHelpCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.closeInput()
	return m.openHelp()
}

func handleLogsCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.logScroll = 0
	m.setView(ViewLogs)
	return m, nil
}

func handleMoveCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.closeInput()
	return m.startMoveBoard()
}

func handlePATsCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.patSelectorIndex = 0
	m.revealedPATIndex = -1
	m.message = ""
	m.setView(ViewPATManager)
	return m, nil
}

func handlePRLinksCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	m.closeInput()
	return m.copyLinkedPRLinks()
}

func handleQuitCommand(m Model, _ []string) (tea.Model, tea.Cmd) {
	return m, tea.Quit
}
