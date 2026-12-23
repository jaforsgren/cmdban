package ui

import (
	"fmt"
	"hash/fnv"
	"os"
	"os/exec"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jaforsgren/cmdban/internal/app"
	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/checkboxdraft"
	"github.com/jaforsgren/cmdban/internal/commentread"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/markdown"
	"github.com/jaforsgren/cmdban/internal/mentioncache"
	"github.com/jaforsgren/cmdban/internal/pat"
	"github.com/jaforsgren/cmdban/internal/task"
)

const (
	minBodyHeight       = 5
	moveConfirmTitleMax = 50
	// A minimized lane shows only the first letters of its name; its width
	// adds LaneStyle's horizontal padding around that label.
	minimizedLaneLabelWidth = 4
	minimizedLaneWidth      = minimizedLaneLabelWidth + 2
	minimizedLaneBorderCols = 2
	laneBorderRows          = 2
	detailPaneChromeRows    = 4 // border and vertical padding
	localDetailFooterRows   = 2 // status rule and footer under the markdown
	// detailPaneContentInsetCols is the border plus horizontal padding of a
	// detail pane, i.e. how much narrower its text is than the pane.
	detailPaneContentInsetCols = 8
	footerPaddingCols          = 2
)

const (
	inputActionNewTask  = "new"
	inputActionNewBug   = "new-bug"
	inputActionMoveLane = "move-lane"
	// A local board edit asks for the name, then the directory.
	inputActionEditBoardName = "edit-board-name"
	inputActionEditBoardDir  = "edit-board-dir"
	inputActionRenameBoard   = "rename-board"
)

// boardEdit identifies the board being edited by its position, since board
// names aren't guaranteed unique in hand-edited configs.
type boardEdit struct {
	index int
	name  string
}

// pendingMove is a lane move waiting for confirmation.
type pendingMove struct {
	task       *task.Task
	lane       task.Status
	returnMode Mode
}

var urlRegex = regexp.MustCompile(`https?://[^\s)\]]+`)

type Mode int

const (
	ModeNormal Mode = iota
	ModeInput
	ModeCommand
	ModeConfirm
	ModeHelp
	ModeSettings
	ModeView
	ModeTag
	ModeSearch
	ModeBoardSelector
	ModePATManager
	ModeADOSetup
	ModeLogs
	ModeComments
	ModeFocus
	ModeMoveBoard
	ModePRPicker
	ModeWiki
	ModeWikiView
	ModeWikiPicker
	ModeVisual
)

type Model struct {
	board              *task.Board
	config             *config.Config
	patStore           *pat.Store
	commentReads       *commentread.Store
	mentionUsers       *mentioncache.Store
	checkboxDrafts     *checkboxdraft.Store
	histories          *app.HistoryRegistry
	keys               KeyMap
	textInput          textinput.Model
	mdRenderer         *markdown.Renderer
	width              int
	height             int
	activeLane         int
	activeTask         int
	viewScroll         int
	mode               Mode
	inputAction        string
	message            string
	statusGeneration   int
	gPressed           bool
	yPressed           bool
	cardColorPressed   bool
	err                error
	tagAutocomplete    tagAutocomplete
	searchFilter       string
	typeFilter         typeFilter
	boardSelectorIndex int
	moveBoardIndex     int
	pendingBoardName   string
	promptedBoard      boardEdit
	// inputError explains why the open prompt rejected its value.
	inputError         string
	patSelectorIndex   int
	pendingPATName     string
	revealedPATIndex   int
	lastSyncTime       time.Time
	adoSetup           adoSetupState
	minimizedLanes     map[task.Status]bool
	logs               *applog.Buffer
	logScroll          int
	comments           []azuredevops.Comment
	commentsScroll     int
	commentsLoading    bool
	commentsTaskTitle  string
	commentsWorkItemID int
	commentsReturnMode Mode
	viewCommentsPane   bool
	viewReturnMode     Mode

	linkedPRs           []azuredevops.PullRequestSummary
	linkedPRsLoading    bool
	linkedPRsWorkItemID int
	prPicker            prPickerState

	pendingMove pendingMove
	visual      visualState
	pendingBulk pendingBulk
	// deleteReturnMode is the screen the delete prompt was opened from.
	deleteReturnMode Mode

	wiki wikiState
	// helpReturnMode is the screen closing help goes back to.
	helpReturnMode Mode

	autoRefreshGeneration int
}

type tasksLoadedMsg struct {
	// board is the board the tasks were loaded for; a load that finishes
	// after switching boards would otherwise replace the new board's tasks.
	board string
	tasks []*task.Task
	// background marks an auto-refresh sync, which leaves the footer message
	// alone.
	background bool
}

type taskSavedMsg struct {
	task *task.Task
}

type adoStateUpdatedMsg struct{}

// adoMoveFailedMsg reports a rejected lane move; the board is reloaded so the
// card snaps back to where ADO actually has it.
type adoMoveFailedMsg struct {
	err error
}

type errMsg struct {
	err error
}

type taskOrderSavedMsg struct{}

type taskMovedMsg struct {
	message string
	reload  bool
}

type editorFinishedMsg struct {
	filePath string
	// contentBefore is nil when the file couldn't be read before editing,
	// which leaves the edit out of undo history.
	contentBefore []byte
}

type adoEditorFinishedMsg struct {
	tempPath string
	task     *task.Task
	execErr  error
}

type configEditorFinishedMsg struct{}

type commentsLoadedMsg struct {
	workItemID int
	comments   []azuredevops.Comment
}

func NewModel(cfg *config.Config, logs *applog.Buffer) Model {
	ti := textinput.New()
	ti.Placeholder = "Enter text..."
	ti.CharLimit = 256
	ti.Width = 50

	mdStyles := markdown.DefaultStyles()
	mdRenderer := markdown.NewRenderer(mdStyles)

	patStore, err := pat.Load()
	if err != nil {
		patStore = &pat.Store{}
	}

	commentReads, err := loadCommentReads()
	if err != nil {
		logs.LogError("Error loading comment read state", "", err)
	}
	mentionUsers, err := loadMentionCache()
	if err != nil {
		logs.LogError("Error loading mention users", "", err)
	}
	checkboxDrafts, err := loadCheckboxDrafts()
	if err != nil {
		logs.LogError("Error loading checkbox drafts", "", err)
	}

	return Model{
		board:            task.NewBoardWithColumns(cfg.AllColumns(), cfg.HiddenColumns()),
		config:           cfg,
		patStore:         patStore,
		commentReads:     commentReads,
		mentionUsers:     mentionUsers,
		checkboxDrafts:   checkboxDrafts,
		histories:        app.NewHistoryRegistry(),
		keys:             DefaultKeyMap,
		textInput:        ti,
		mdRenderer:       mdRenderer,
		activeLane:       0,
		activeTask:       0,
		mode:             ModeNormal,
		revealedPATIndex: -1,
		minimizedLanes:   make(map[task.Status]bool),
		logs:             logs,
		wiki:             newWikiState(),
	}
}

func (m Model) Init() tea.Cmd {
	cmds := []tea.Cmd{m.loadTasks(), scheduleStatusClock()}
	if m.config.AutoRefreshEnabled {
		cmds = append(cmds, m.scheduleAutoRefresh())
	}
	return tea.Batch(cmds...)
}

// loadTasks fixes the board when the load is dispatched rather than when it
// runs, so its result can be recognised as stale once the board changes.
func (m Model) loadTasks() tea.Cmd {
	board := m.config.CurrentBoard
	service := m.taskService()
	return func() tea.Msg {
		tasks, err := service.Load()
		if err != nil {
			return errMsg{err}
		}
		return tasksLoadedMsg{board: board, tasks: tasks}
	}
}

func (m Model) taskService() *app.TaskService {
	var remote app.RemoteProvider
	if m.config.IsADOBoard() {
		remote = m.adoProvider()
	}
	return app.NewTaskService(m.config.TaskDirectory(), m.config.IgnoreFiles, remote, m.histories.For(m.config.CurrentBoard))
}

func (m Model) adoProvider() *azuredevops.Provider {
	return azuredevops.NewProvider(m.config.ActiveBoard().AzureDevOps, m.patStore.Get, m.logs.Log)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeyMsg(msg)

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tasksLoadedMsg:
		if msg.board != m.config.CurrentBoard {
			return m, nil
		}
		if m.config.IsADOBoard() {
			m.applyCheckboxDrafts(msg.tasks)
		}
		m.board = task.NewBoardWithColumns(m.config.AllColumns(), m.config.HiddenColumns())
		for _, t := range msg.tasks {
			m.board.AddTask(t)
		}
		m.clampSelection()
		m.lastSyncTime = time.Now()
		if m.config.IsADOBoard() {
			m.observeCommentCounts(msg.tasks)
		}
		if m.config.IsADOBoard() && !msg.background {
			m.message = ""
		}
		return m, nil

	case autoRefreshTickMsg:
		return m.handleAutoRefreshTick(msg)

	case statusClockMsg:
		return m, scheduleStatusClock()

	case statusClearMsg:
		return m.handleStatusClear(msg)

	case taskSavedMsg:
		return m, m.loadTasks()

	case adoStateUpdatedMsg:
		return m, nil

	case adoMoveFailedMsg:
		statusCmd := m.setError("Move failed", msg.err)
		return m, tea.Batch(statusCmd, m.loadTasks())

	case adoOrgsDiscoveredMsg:
		return m.handleADOOrgsDiscovered(msg.orgs)

	case adoOrgsDiscoveryFailedMsg:
		return m.handleADOOrgsDiscoveryFailed(msg.err)

	case adoProjectsDiscoveredMsg:
		m.adoSetup.loading = false
		m.adoSetup.projects = msg.projects
		m.adoSetup.selectorIndex = bestMatchIndex(msg.projects, m.adoSetup.project)
		return m, nil

	case adoTeamsDiscoveredMsg:
		m.adoSetup.loading = false
		m.adoSetup.teams = msg.teams
		m.adoSetup.selectorIndex = bestMatchIndex(msg.teams, m.adoSetup.team)
		return m, nil

	case adoBoardDiscoveredMsg:
		return m.handleADOBoardDiscovered(msg.board)

	case adoBoardLayoutFetchedMsg:
		return m.handleADOBoardLayoutFetched(msg)

	case adoIterationsDiscoveredMsg:
		return m.handleADOIterationsDiscovered(msg.iterations)

	case commentsLoadedMsg:
		return m.handleCommentsLoaded(msg)

	case linkedPRsLoadedMsg:
		return m.handleLinkedPRsLoaded(msg)

	case myPRsLoadedMsg:
		return m.handleMyPRsLoaded(msg)

	case prLinkedMsg:
		return m.handlePRLinked(msg)

	case prLinksLoadedMsg:
		return m.handlePRLinksLoaded(msg)

	case checkboxesSavedMsg:
		return m.handleCheckboxesSaved(msg)

	case errMsg:
		m.err = msg.err
		m.commentsLoading = false
		m.linkedPRsLoading = false
		m.prPicker.loading = false
		statusCmd := m.setError("Error", msg.err)
		return m, statusCmd

	case taskOrderSavedMsg:
		return m, nil

	case taskMovedMsg:
		statusCmd := m.setStatus(msg.message)
		if msg.reload {
			return m, tea.Batch(statusCmd, m.loadTasks())
		}
		return m, statusCmd

	case editorFinishedMsg:
		return m.handleEditorFinished(msg)

	case historyAppliedMsg:
		return m.handleHistoryApplied(msg)

	case bulkAppliedMsg:
		return m.handleBulkApplied(msg)

	case adoMarkdownReadyMsg:
		return m.handleADOMarkdownReady(msg)

	case adoMarkdownClosedMsg:
		return m.handleADOMarkdownClosed(msg)

	case mentionUsersLoadedMsg:
		return m.handleMentionUsersLoaded(msg)

	case commentEditorFinishedMsg:
		return m.handleCommentEditorFinished(msg)

	case commentAddedMsg:
		return m.handleCommentAdded(msg)

	case adoEditorFinishedMsg:
		return m.handleADOEditorFinished(msg)

	case configEditorFinishedMsg:
		return m.reloadConfig()

	case wikiTreeLoadedMsg:
		return m.handleWikiTreeLoaded(msg)

	case wikiPageLoadedMsg:
		return m.handleWikiPageLoaded(msg)

	case wikiAddedMsg:
		return m.handleWikiAdded(msg)

	case wikiEditReadyMsg:
		return m.handleWikiEditReady(msg)

	case wikiEditorFinishedMsg:
		return m.handleWikiEditorFinished(msg)

	case wikiPagePublishedMsg:
		return m.handleWikiPagePublished(msg)

	case wikiWatchTickMsg:
		return m.handleWikiWatchTick(msg)
	}

	return m, nil
}

func (m Model) handleKeyMsg(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.mode == ModeInput || m.mode == ModeCommand {
		return m.handleInputMode(msg)
	}

	if m.mode == ModeConfirm {
		return m.handleConfirmMode(msg)
	}

	if m.yPressed {
		m.yPressed = false
		switch msg.String() {
		case yankURLKey:
			return m.copyTaskURL()
		case yankPRLinksKey:
			return m.copyLinkedPRLinks()
		}
	}

	if m.cardColorPressed {
		updated, cmd, handled := m.handleCardColorChord(msg.String())
		if handled {
			return updated, cmd
		}
		m = updated.(Model)
	}

	if m.handlesCheckboxShortcuts() && key.Matches(msg, m.keys.SaveCheckboxes) {
		m.gPressed = false
		return m.saveCheckboxDraft()
	}

	if m.handlesHistoryKeys() {
		switch {
		case key.Matches(msg, m.keys.Undo):
			m.gPressed = false
			return m.undoLastChange()
		case key.Matches(msg, m.keys.Redo):
			m.gPressed = false
			return m.redoLastChange()
		}
	}

	if !m.isTextEntryMode() && key.Matches(msg, m.keys.ToggleTopBar) {
		m.gPressed = false
		return m.toggleTopBar()
	}

	if m.mode == ModeVisual {
		return m.handleVisualMode(msg)
	}

	if m.mode == ModeNormal && key.Matches(msg, m.keys.VisualMode) {
		return m.enterVisualMode()
	}

	if m.mode == ModeHelp {
		return m.handleHelpMode(msg)
	}

	if m.mode == ModeView {
		return m.handleViewMode(msg)
	}

	if m.mode == ModeTag {
		return m.handleTagMode(msg)
	}

	if m.mode == ModeSearch {
		return m.handleSearchMode(msg)
	}

	if m.mode == ModeBoardSelector {
		return m.handleBoardSelectorMode(msg)
	}

	if m.mode == ModePATManager {
		return m.handlePATManagerMode(msg)
	}

	if m.mode == ModeADOSetup {
		return m.handleADOSetupMode(msg)
	}

	if m.mode == ModeLogs {
		return m.handleLogsMode(msg)
	}

	if m.mode == ModeComments {
		return m.handleCommentsMode(msg)
	}

	if m.mode == ModeFocus {
		return m.handleFocusMode(msg)
	}

	if m.mode == ModeMoveBoard {
		return m.handleMoveBoardMode(msg)
	}

	if m.mode == ModePRPicker {
		return m.handlePRPickerMode(msg)
	}

	if m.mode == ModeWiki {
		return m.handleWikiMode(msg)
	}

	if m.mode == ModeWikiView {
		return m.handleWikiViewMode(msg)
	}

	if m.mode == ModeWikiPicker {
		return m.handleWikiPickerMode(msg)
	}

	return m.handleNormalMode(msg)
}

// isTextEntryMode reports modes where keys are typed into an input rather
// than treated as shortcuts.
func (m Model) isTextEntryMode() bool {
	return m.mode == ModeInput || m.mode == ModeCommand || m.mode == ModeTag || m.mode == ModeSearch || m.mode == ModeWikiPicker
}

func (m Model) handleNormalMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Quit):
		return m, tea.Quit

	case key.Matches(msg, m.keys.Escape):
		if m.hasActiveFilter() {
			m.searchFilter = ""
			m.typeFilter = typeFilter{}
			m.clampSelection()
			return m, nil
		}

	case key.Matches(msg, m.keys.Help):
		return m.openHelp()

	case key.Matches(msg, m.keys.Up):
		m.activeTask--
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.Down):
		m.activeTask++
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.Left):
		m.activeLane--
		if m.activeLane < 0 {
			m.activeLane = len(m.board.Lanes) - 1
		}
		m.activeTask = 0
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.Right):
		m.activeLane++
		if m.activeLane >= len(m.board.Lanes) {
			m.activeLane = 0
		}
		m.activeTask = 0
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.Top):
		if m.gPressed {
			m.activeTask = 0
			m.gPressed = false
		} else {
			m.gPressed = true
		}

	case key.Matches(msg, m.keys.Bottom):
		lane := m.board.Lanes[m.activeLane]
		m.activeTask = len(m.board.Tasks[lane]) - 1
		if m.activeTask < 0 {
			m.activeTask = 0
		}
		m.gPressed = false

	case key.Matches(msg, m.keys.HalfUp):
		m.activeTask -= 5
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.HalfDown):
		m.activeTask += 5
		m.clampSelection()
		m.gPressed = false

	case key.Matches(msg, m.keys.MoveLeft):
		return m.moveTaskLeft()

	case key.Matches(msg, m.keys.MoveRight):
		return m.moveTaskRight()

	case key.Matches(msg, m.keys.OrderUp):
		return m.reorderTask(-1)

	case key.Matches(msg, m.keys.OrderDown):
		return m.reorderTask(1)

	case key.Matches(msg, m.keys.New):
		m.gPressed = false
		return m.startNewTaskInput(inputActionNewTask, "Task title...")

	case key.Matches(msg, m.keys.NewBug):
		m.gPressed = false
		if !m.config.IsADOBoard() {
			statusCmd := m.setStatus("Bugs can only be created on Azure DevOps boards")
			return m, statusCmd
		}
		return m.startNewTaskInput(inputActionNewBug, "Bug title...")

	case key.Matches(msg, m.keys.Edit):
		t := m.selectedTask()
		if t != nil {
			m.mode = ModeInput
			m.inputAction = "edit"
			m.textInput.SetValue(t.Title)
			m.textInput.EchoMode = textinput.EchoNormal
			m.textInput.Focus()
			m.gPressed = false
			return m, textinput.Blink
		}

	case key.Matches(msg, m.keys.Delete):
		if m.selectedTask() != nil {
			m.openDeleteConfirm()
		}

	case key.Matches(msg, m.keys.ToggleDone):
		return m.toggleTaskDone()

	case key.Matches(msg, m.keys.Tag):
		if t := m.selectedTask(); t != nil {
			return m.enterTagMode(t)
		}

	case key.Matches(msg, m.keys.Mark):
		if m.config.IsADOBoard() {
			statusCmd := m.setStatus("Marking is not supported for Azure DevOps boards")
			return m, statusCmd
		}
		return m.toggleMark()

	case key.Matches(msg, m.keys.CardColor):
		return m.startCardColorChord()

	case key.Matches(msg, m.keys.NewSeparator):
		return m.createSeparator()

	case key.Matches(msg, m.keys.Settings):
		m.mode = ModeCommand
		m.inputAction = ""
		m.textInput.Reset()
		m.textInput.Placeholder = "command..."
		m.textInput.EchoMode = textinput.EchoNormal
		m.textInput.Focus()
		m.gPressed = false
		return m, textinput.Blink

	case key.Matches(msg, m.keys.Search):
		m.mode = ModeSearch
		m.textInput.Reset()
		m.textInput.Placeholder = "search..."
		m.textInput.EchoMode = textinput.EchoNormal
		m.textInput.Focus()
		m.gPressed = false
		return m, textinput.Blink

	case key.Matches(msg, m.keys.Refresh):
		m.gPressed = false
		return m.refresh()

	case key.Matches(msg, m.keys.Boards):
		m.boardSelectorIndex = m.activeBoardIndex()
		m.mode = ModeBoardSelector
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Unassigned):
		m.gPressed = false
		return m.toggleUnassigned()

	case key.Matches(msg, m.keys.AutoRefresh):
		m.gPressed = false
		return m.toggleAutoRefresh()

	case key.Matches(msg, m.keys.NextRecentBoard):
		m.gPressed = false
		return m.cycleRecentBoard()

	case key.Matches(msg, m.keys.MoveToBoard):
		m.gPressed = false
		return m.startMoveBoard()

	case key.Matches(msg, m.keys.Enter):
		m.gPressed = false
		return m.openTaskView()

	case key.Matches(msg, m.keys.CollapseColumn):
		lane := m.board.Lanes[m.activeLane]
		m.minimizedLanes[lane] = !m.minimizedLanes[lane]
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Focus):
		m.mode = ModeFocus
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.OpenURL):
		m.gPressed = false
		return m.openTaskURL()

	case key.Matches(msg, m.keys.Yank):
		m.gPressed = false
		m.yPressed = true

	case key.Matches(msg, m.keys.OpenBoardURL):
		m.gPressed = false
		return m.openBoardURL()

	case key.Matches(msg, m.keys.MarkdownView):
		m.gPressed = false
		return m.openADOMarkdown()

	case key.Matches(msg, m.keys.Comments):
		m.gPressed = false
		return m.openComments()

	case key.Matches(msg, m.keys.TypeFilter):
		m.gPressed = false
		return m.selectTypeFilter(msg.String())

	case key.Matches(msg, m.keys.ToggleLanes):
		m.gPressed = false
		return m.toggleLaneMode()

	default:
		m.gPressed = false
	}

	return m, nil
}

func (m Model) handleInputMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if key.Matches(msg, m.keys.Escape) || key.Matches(msg, m.keys.Enter) {
		m.inputError = ""
	}
	switch {
	case key.Matches(msg, m.keys.Escape):
		m.mode = m.inputReturnMode()
		m.textInput.Reset()
		m.textInput.EchoMode = textinput.EchoNormal
		return m, nil

	case key.Matches(msg, m.keys.Enter):
		value := strings.TrimSpace(m.textInput.Value())
		if value == "" && m.isEditingSeparator() {
			return m.editTask(value)
		}
		if value == "" {
			m.mode = m.inputReturnMode()
			m.textInput.EchoMode = textinput.EchoNormal
			return m, nil
		}

		if isBulkAction(m.inputAction) {
			return m.submitBulkInput(value)
		}

		switch m.inputAction {
		case inputActionNewTask:
			return m.createTask(value, m.defaultWorkItemType())
		case inputActionNewBug:
			return m.createTask(value, azuredevops.WorkItemTypeBug)
		case "edit":
			return m.editTask(value)
		case "settings":
			return m.handleSettingsCommand(value)
		case "new-board-name":
			if m.rejectTakenBoardName(value, config.NoBoardIndex) {
				return m, nil
			}
			m.pendingBoardName = value
			m.inputAction = "new-board-dir"
			m.textInput.Reset()
			m.textInput.Placeholder = "Directory path..."
			return m, textinput.Blink
		case "new-board-dir":
			return m.createBoard(m.pendingBoardName, value)
		case inputActionEditBoardName:
			if m.rejectTakenBoardName(value, m.promptedBoard.index) {
				return m, nil
			}
			m.pendingBoardName = value
			m.inputAction = inputActionEditBoardDir
			m.textInput.Reset()
			m.textInput.SetValue(m.config.Boards[m.promptedBoard.index].Directory)
			m.textInput.Placeholder = "Directory path..."
			return m, textinput.Blink
		case inputActionEditBoardDir:
			return m.saveLocalBoardEdit(m.pendingBoardName, value)
		case inputActionRenameBoard:
			if m.rejectTakenBoardName(value, m.promptedBoard.index) {
				return m, nil
			}
			return m.renameBoard(value)
		case "pat-name":
			m.pendingPATName = value
			m.inputAction = "pat-token"
			m.textInput.Reset()
			m.textInput.Placeholder = "PAT token..."
			m.textInput.EchoMode = textinput.EchoPassword
			return m, textinput.Blink
		case "pat-token":
			m.patStore.Set(m.pendingPATName, value)
			m.mode = ModePATManager
			m.textInput.Reset()
			m.textInput.EchoMode = textinput.EchoNormal
			if err := m.patStore.Save(); err != nil {
				statusCmd := m.setError("Error saving PAT", err)
				return m, statusCmd
			}
			statusCmd := m.setStatus(fmt.Sprintf("PAT %q saved", m.pendingPATName))
			return m, statusCmd
		case "ado-url":
			if value == "" {
				m.mode = ModeADOSetup
				return m, nil
			}
			org, project, team, boardLevel, isBacklog, err := parseADOBoardURL(value)
			if err != nil {
				m.mode = ModeNormal
				statusCmd := m.setStatus("Invalid ADO URL: " + err.Error())
				return m, statusCmd
			}
			m.adoSetup.org = org
			m.adoSetup.project = project
			m.adoSetup.team = team
			m.adoSetup.boardLevel = boardLevel
			m.adoSetup.isBacklog = isBacklog
			m.adoSetup.boardName = defaultADOBoardName(project)
			m.adoSetup.fromURL = true
			m.mode = ModeADOSetup
			return m, nil
		case "ado-org-name":
			m.adoSetup.org = value
			m.adoSetup.loadError = ""
			m.adoSetup.loading = true
			m.adoSetup.step = adoSetupStepSelectProject
			m.adoSetup.selectorIndex = 0
			m.mode = ModeADOSetup
			m.textInput.Reset()
			m.textInput.EchoMode = textinput.EchoNormal
			return m, m.discoverProjects
		case "ado-board-name":
			return m.saveADOBoard(value)
		case inputActionAddWiki:
			return m.addWiki(value)
		}

		if m.mode == ModeCommand {
			return m.handleCommand(value)
		}

		m.mode = ModeNormal
		return m, nil
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	return m, cmd
}

func (m *Model) openDeleteConfirm() {
	m.deleteReturnMode = m.mode
	m.mode = ModeConfirm
	m.inputAction = inputActionDelete
	m.gPressed = false
}

func (m Model) handleConfirmMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	if m.inputAction == inputActionDelete {
		if updated, cmd, handled := m.handleCheckboxChord(msg.String()); handled {
			return updated, cmd
		}
	}
	var statusCmd tea.Cmd
	switch msg.String() {
	case "y", "Y":
		if isBulkAction(m.inputAction) {
			return m.applyBulk()
		}
		if m.inputAction == inputActionDelete {
			return m.deleteTask()
		}
		if m.inputAction == "clear-lane" {
			return m.clearLane()
		}
		if m.inputAction == inputActionMoveLane {
			move := m.pendingMove
			m.pendingMove = pendingMove{}
			return m.applyMove(move.task, move.lane, move.returnMode)
		}
		if m.inputAction == inputActionRemoveWiki {
			return m.removeSelectedWiki()
		}
		if m.inputAction == inputActionPublishWikiPage {
			return m.publishWikiEdit()
		}
		m.mode = ModeNormal
	case "n", "N", "esc":
		m.mode = m.inputReturnMode()
		if m.inputAction == inputActionMoveLane {
			m.mode = m.pendingMove.returnMode
		}
		if m.inputAction == inputActionPublishWikiPage {
			statusCmd = m.discardWikiEdit()
		}
		m.pendingMove = pendingMove{}
	}
	return m, statusCmd
}

// openTaskView shows the selected card full screen, remembering whether it
// was opened from the board or focus mode so closing it returns there.
func (m Model) openTaskView() (tea.Model, tea.Cmd) {
	if m.selectedTask() == nil {
		return m, nil
	}
	m.viewReturnMode = m.mode
	m.mode = ModeView
	m.viewScroll = 0
	return m, nil
}

func (m *Model) closeTaskView() {
	m.mode = m.viewReturnMode
	m.viewScroll = 0
	m.viewCommentsPane = false
}

func (m Model) handleViewMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape), msg.String() == "q":
		m.closeTaskView()
		return m, nil

	case key.Matches(msg, m.keys.CommentsPane):
		return m.toggleCommentsPane()

	case key.Matches(msg, m.keys.CommentsDown):
		return m.scrollCommentsPane(1)

	case key.Matches(msg, m.keys.CommentsUp):
		return m.scrollCommentsPane(-1)

	case key.Matches(msg, m.keys.LinkPR):
		return m.openPRPicker()

	case key.Matches(msg, m.keys.Up):
		if m.viewScroll > 0 {
			m.viewScroll--
		}
		return m, nil

	case key.Matches(msg, m.keys.Down):
		m.viewScroll++
		return m, nil

	case key.Matches(msg, m.keys.Top):
		if m.gPressed {
			m.viewScroll = 0
			m.gPressed = false
		} else {
			m.gPressed = true
		}
		return m, nil

	case key.Matches(msg, m.keys.HalfUp):
		m.viewScroll -= 10
		if m.viewScroll < 0 {
			m.viewScroll = 0
		}
		return m, nil

	case key.Matches(msg, m.keys.HalfDown):
		m.viewScroll += 10
		return m, nil

	case key.Matches(msg, m.keys.MoveLeft):
		return m.moveTaskLeft()

	case key.Matches(msg, m.keys.MoveRight):
		return m.moveTaskRight()

	case key.Matches(msg, m.keys.OrderUp):
		return m.reorderTask(-1)

	case key.Matches(msg, m.keys.OrderDown):
		return m.reorderTask(1)

	case key.Matches(msg, m.keys.Edit):
		t := m.selectedTask()
		if t != nil {
			m.mode = ModeInput
			m.inputAction = "edit"
			m.textInput.SetValue(t.Title)
			m.textInput.EchoMode = textinput.EchoNormal
			m.textInput.Focus()
			return m, textinput.Blink
		}

	case key.Matches(msg, m.keys.Delete):
		if m.selectedTask() != nil {
			m.openDeleteConfirm()
		}
		return m, nil

	case key.Matches(msg, m.keys.ToggleDone):
		return m.toggleTaskDone()

	case key.Matches(msg, m.keys.MoveToBoard):
		return m.startMoveBoard()

	case key.Matches(msg, m.keys.OpenEditor):
		t := m.selectedTask()
		if t != nil {
			if m.config.IsADOBoard() {
				return m.openADOEditor(t)
			}
			return m, m.openInEditor(t.FilePath)
		}
		return m, nil

	case key.Matches(msg, m.keys.MarkdownView):
		return m.openADOMarkdown()

	case key.Matches(msg, m.keys.OpenURL):
		return m.openTaskURL()

	case key.Matches(msg, m.keys.Yank):
		m.gPressed = false
		m.yPressed = true
		return m, nil

	case key.Matches(msg, m.keys.Comments):
		return m.openComments()

	case key.Matches(msg, m.keys.Refresh):
		return m.refresh()

	default:
		m.gPressed = false
	}

	return m, nil
}

// handleFocusMode drives the fullscreen focus layout: a wide read pane on
// the left showing the selected task, and the active lane's list on the
// right. Navigation moves the selection within the active lane (or switches
// lanes), while every task action available in normal mode still works.
func (m Model) handleFocusMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape), key.Matches(msg, m.keys.Focus), msg.String() == "q":
		m.mode = ModeNormal
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Enter):
		m.gPressed = false
		return m.openTaskView()

	case key.Matches(msg, m.keys.Up):
		m.activeTask--
		m.clampSelection()
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Down):
		m.activeTask++
		m.clampSelection()
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Left):
		m.activeLane--
		if m.activeLane < 0 {
			m.activeLane = len(m.board.Lanes) - 1
		}
		m.activeTask = 0
		m.clampSelection()
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Right):
		m.activeLane++
		if m.activeLane >= len(m.board.Lanes) {
			m.activeLane = 0
		}
		m.activeTask = 0
		m.clampSelection()
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.Top):
		if m.gPressed {
			m.activeTask = 0
			m.clampSelection()
			m.viewScroll = 0
			m.gPressed = false
		} else {
			m.gPressed = true
		}
		return m, nil

	case key.Matches(msg, m.keys.Bottom):
		lane := m.board.Lanes[m.activeLane]
		tasks := m.filterTasks(m.board.Tasks[lane])
		m.activeTask = len(tasks) - 1
		if m.activeTask < 0 {
			m.activeTask = 0
		}
		m.viewScroll = 0
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.HalfUp):
		m.viewScroll -= 10
		if m.viewScroll < 0 {
			m.viewScroll = 0
		}
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.HalfDown):
		m.viewScroll += 10
		m.gPressed = false
		return m, nil

	case key.Matches(msg, m.keys.MoveLeft):
		m.gPressed = false
		return m.moveTaskLeft()

	case key.Matches(msg, m.keys.MoveRight):
		m.gPressed = false
		return m.moveTaskRight()

	case key.Matches(msg, m.keys.OrderUp):
		m.gPressed = false
		return m.reorderTask(-1)

	case key.Matches(msg, m.keys.OrderDown):
		m.gPressed = false
		return m.reorderTask(1)

	case key.Matches(msg, m.keys.New):
		m.gPressed = false
		return m.startNewTaskInput(inputActionNewTask, "Task title...")

	case key.Matches(msg, m.keys.NewBug):
		m.gPressed = false
		if !m.config.IsADOBoard() {
			statusCmd := m.setStatus("Bugs can only be created on Azure DevOps boards")
			return m, statusCmd
		}
		return m.startNewTaskInput(inputActionNewBug, "Bug title...")

	case key.Matches(msg, m.keys.Edit):
		t := m.selectedTask()
		if t != nil {
			m.mode = ModeInput
			m.inputAction = "edit"
			m.textInput.SetValue(t.Title)
			m.textInput.EchoMode = textinput.EchoNormal
			m.textInput.Focus()
			m.gPressed = false
			return m, textinput.Blink
		}

	case key.Matches(msg, m.keys.Delete):
		if m.selectedTask() != nil {
			m.openDeleteConfirm()
		}
		return m, nil

	case key.Matches(msg, m.keys.ToggleDone):
		m.gPressed = false
		return m.toggleTaskDone()

	case key.Matches(msg, m.keys.Tag):
		if t := m.selectedTask(); t != nil {
			return m.enterTagMode(t)
		}

	case key.Matches(msg, m.keys.Mark):
		if m.config.IsADOBoard() {
			statusCmd := m.setStatus("Marking is not supported for Azure DevOps boards")
			return m, statusCmd
		}
		m.gPressed = false
		return m.toggleMark()

	case key.Matches(msg, m.keys.CardColor):
		return m.startCardColorChord()

	case key.Matches(msg, m.keys.NewSeparator):
		return m.createSeparator()

	case key.Matches(msg, m.keys.OpenEditor):
		t := m.selectedTask()
		if t != nil {
			m.gPressed = false
			if m.config.IsADOBoard() {
				return m.openADOEditor(t)
			}
			return m, m.openInEditor(t.FilePath)
		}
		return m, nil

	case key.Matches(msg, m.keys.MarkdownView):
		return m.openADOMarkdown()

	case key.Matches(msg, m.keys.OpenURL):
		m.gPressed = false
		return m.openTaskURL()

	case key.Matches(msg, m.keys.Yank):
		m.gPressed = false
		m.yPressed = true
		return m, nil

	case key.Matches(msg, m.keys.Comments):
		m.gPressed = false
		return m.openComments()

	case key.Matches(msg, m.keys.Refresh):
		m.gPressed = false
		return m.refresh()

	default:
		m.gPressed = false
	}

	return m, nil
}

func (m Model) enterTagMode(t *task.Task) (tea.Model, tea.Cmd) {
	m.mode = ModeTag
	m.gPressed = false
	m.textInput.Reset()
	m.textInput.Placeholder = "tag name..."
	m.textInput.EchoMode = textinput.EchoNormal
	m.textInput.Focus()
	m.tagAutocomplete = newTagAutocomplete(m.tagCandidates(t))
	return m, textinput.Blink
}

// handleTagMode leaves j/k to the text input, since they are valid tag
// characters; the suggestion list is walked with the arrow keys or ctrl+n/p.
func (m Model) handleTagMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.mode = ModeNormal
		m.textInput.Reset()
		return m, nil

	case "down", "ctrl+n":
		m.tagAutocomplete.moveSelection(1)
		return m, nil

	case "up", "ctrl+p":
		m.tagAutocomplete.moveSelection(-1)
		return m, nil

	case "tab":
		if tag, ok := m.tagAutocomplete.completion(); ok {
			m.textInput.SetValue(tag)
			m.textInput.CursorEnd()
			m.tagAutocomplete.filter(tag)
		}
		return m, nil

	case "enter":
		tag, ok := m.tagAutocomplete.selection()
		if !ok {
			tag = strings.TrimSpace(m.textInput.Value())
		}
		if tag == "" {
			m.mode = ModeNormal
			return m, nil
		}
		return m.addTagToTask(tag)
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	m.tagAutocomplete.filter(m.textInput.Value())
	return m, cmd
}

func (m Model) handleSearchMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch {
	case key.Matches(msg, m.keys.Escape):
		m.mode = ModeNormal
		m.searchFilter = ""
		m.textInput.Reset()
		m.clampSelection()
		return m, nil

	case key.Matches(msg, m.keys.Enter):
		m.mode = ModeNormal
		m.searchFilter = strings.TrimSpace(m.textInput.Value())
		m.activeTask = 0
		m.clampSelection()
		return m, nil
	}

	var cmd tea.Cmd
	m.textInput, cmd = m.textInput.Update(msg)
	m.searchFilter = m.textInput.Value()
	m.activeTask = 0
	m.clampSelection()
	return m, cmd
}

func (m Model) handlePATManagerMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	pats := m.patStore.PATs
	switch msg.String() {
	case "j", "down":
		m.patSelectorIndex++
		if m.patSelectorIndex >= len(pats) {
			m.patSelectorIndex = 0
		}
		m.revealedPATIndex = -1

	case "k", "up":
		m.patSelectorIndex--
		if m.patSelectorIndex < 0 {
			m.patSelectorIndex = max(0, len(pats)-1)
		}
		m.revealedPATIndex = -1

	case " ":
		if m.revealedPATIndex == m.patSelectorIndex {
			m.revealedPATIndex = -1
		} else {
			m.revealedPATIndex = m.patSelectorIndex
		}

	case "a":
		m.mode = ModeInput
		m.inputAction = "pat-name"
		m.textInput.Reset()
		m.textInput.Placeholder = "PAT name (e.g. myorg)..."
		m.textInput.EchoMode = textinput.EchoNormal
		m.textInput.Focus()
		return m, textinput.Blink

	case "x", "ctrl+d":
		if m.patSelectorIndex < len(pats) {
			name := pats[m.patSelectorIndex].Name
			m.patStore.Delete(name)
			if m.patSelectorIndex >= len(m.patStore.PATs) {
				m.patSelectorIndex = max(0, len(m.patStore.PATs)-1)
			}
			m.revealedPATIndex = -1
			if err := m.patStore.Save(); err != nil {
				statusCmd := m.setError("Error saving", err)
				return m, statusCmd
			}
			statusCmd := m.setStatus(fmt.Sprintf("PAT %q deleted", name))
			return m, statusCmd
		}

	case "esc", "q":
		m.mode = ModeNormal
		m.revealedPATIndex = -1
	}
	return m, nil
}

func (m Model) filterTasks(tasks []*task.Task) []*task.Task {
	filter := strings.ToLower(m.searchFilter)
	matchesType := m.typeFilterMatcher()
	var filtered []*task.Task
	for _, t := range tasks {
		if !matchesType(t) {
			continue
		}
		if strings.Contains(strings.ToLower(t.Title), filter) {
			filtered = append(filtered, t)
			continue
		}
		for _, tag := range t.Tags {
			if strings.Contains(strings.ToLower(tag), filter) {
				filtered = append(filtered, t)
				break
			}
		}
	}
	return filtered
}

// assignableTags are the tags t carries that the user can set: on ADO boards
// only System.Tags, not the work item type and assignee shown beside them.
func (m Model) assignableTags(t *task.Task) []string {
	if m.config.IsADOBoard() {
		return t.ADOTags
	}
	return t.Tags
}

// tagCandidates are the assignable tags used anywhere on the board that t
// doesn't carry yet.
func (m Model) tagCandidates(t *task.Task) []string {
	current := m.assignableTags(t)
	seen := make(map[string]bool)
	var candidates []string
	for _, lane := range m.board.AllColumns {
		for _, other := range m.board.Tasks[lane] {
			for _, tag := range m.assignableTags(other) {
				key := strings.ToLower(tag)
				if seen[key] || azuredevops.HasTag(current, tag) {
					continue
				}
				seen[key] = true
				candidates = append(candidates, tag)
			}
		}
	}
	return candidates
}

func (m Model) addTagToTask(tag string) (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	if azuredevops.HasTag(m.assignableTags(t), tag) {
		statusCmd := m.setStatus("Tag already exists")
		return m, statusCmd
	}

	var statusCmd tea.Cmd
	if m.config.IsADOBoard() {
		statusCmd = m.setStatus(fmt.Sprintf("Adding tag %q in Azure DevOps...", tag))
	}
	service := m.taskService()
	service.ApplyTag(t, tag)
	return m, tea.Batch(statusCmd, func() tea.Msg {
		if err := service.PersistTag(t, tag); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	})
}

func (m Model) handleCommand(cmd string) (tea.Model, tea.Cmd) {
	parts := strings.Fields(cmd)
	if len(parts) == 0 {
		m.mode = ModeNormal
		return m, nil
	}

	switch parts[0] {
	case "settings", "set", "s":
		if len(parts) > 1 && parts[1] == "dir" && len(parts) > 2 {
			if board := m.config.ActiveBoard(); board != nil {
				board.Directory = parts[2]
			}
			m.mode = ModeNormal
			if err := m.config.Save(); err != nil {
				statusCmd := m.setError("Error saving config", err)
				return m, tea.Batch(statusCmd, m.loadTasks())
			}
			if err := m.config.EnsureTaskDirectory(); err != nil {
				statusCmd := m.setError("Error creating directory", err)
				return m, tea.Batch(statusCmd, m.loadTasks())
			}
			statusCmd := m.setStatus("Task directory set to: " + parts[2])
			return m, tea.Batch(statusCmd, m.loadTasks())
		}
		m.mode = ModeNormal
		statusCmd := m.setStatus("Usage: settings dir <path>")
		return m, statusCmd

	case "pats", "p":
		m.patSelectorIndex = 0
		m.revealedPATIndex = -1
		m.mode = ModePATManager
		m.message = ""
		m.mode = ModePATManager
		return m, nil

	case "q", "quit":
		return m, tea.Quit

	case "wiki", "w":
		return m.handleWikiCommand(parts[1:])

	case "help", "h":
		return m.openHelp()

	case "config", "conf", "c":
		m.mode = ModeNormal
		return m, m.openConfigInEditor()

	case "boards", "board", "b":
		m.boardSelectorIndex = m.activeBoardIndex()
		m.mode = ModeBoardSelector
		return m, nil

	case "move", "m":
		return m.startMoveBoard()

	case "logs", "log", "l":
		m.logScroll = 0
		m.mode = ModeLogs
		return m, nil

	case "adocolumns":
		m.mode = ModeNormal
		return m.refreshADOBoardLayout(strings.Join(parts[1:], " "))

	case "clear":
		if lane := m.board.Lanes[m.activeLane]; len(m.board.Tasks[lane]) > 0 {
			m.mode = ModeConfirm
			m.inputAction = "clear-lane"
			return m, nil
		}
		m.mode = ModeNormal
		statusCmd := m.setStatus("Lane is already empty")
		return m, statusCmd

	default:
		m.mode = ModeNormal
		statusCmd := m.setStatus("Unknown command: " + parts[0])
		return m, statusCmd
	}
}

// refresh reloads the board, announcing the sync on Azure DevOps boards where it takes a while.
func (m Model) refresh() (tea.Model, tea.Cmd) {
	if !m.config.IsADOBoard() {
		return m, m.loadTasks()
	}
	statusCmd := m.setStatus("Syncing with Azure DevOps...")
	return m, tea.Batch(statusCmd, m.loadTasks())
}

func (m Model) handleSettingsCommand(value string) (tea.Model, tea.Cmd) {
	if board := m.config.ActiveBoard(); board != nil {
		board.Directory = value
	}
	m.mode = ModeNormal
	var statusCmd tea.Cmd
	if err := m.config.Save(); err != nil {
		statusCmd = m.setError("Error saving config", err)
	} else {
		statusCmd = m.setStatus("Task directory set to: " + value)
	}
	return m, tea.Batch(statusCmd, m.loadTasks())
}

func (m Model) startNewTaskInput(action, placeholder string) (tea.Model, tea.Cmd) {
	m.mode = ModeInput
	m.inputAction = action
	m.textInput.Reset()
	m.textInput.Placeholder = placeholder
	m.textInput.EchoMode = textinput.EchoNormal
	m.textInput.Focus()
	return m, textinput.Blink
}

// defaultWorkItemType is the type `a` creates on an ADO board; it is unused
// on local boards.
func (m Model) defaultWorkItemType() string {
	if !m.config.IsADOBoard() {
		return ""
	}
	return azuredevops.DefaultWorkItemType(m.config.ActiveBoard().AzureDevOps)
}

// createTask adds a task to the new-task lane; on ADO boards it creates a
// work item of workItemType.
func (m Model) createTask(title, workItemType string) (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	lane := m.newTaskLane()

	var statusCmd tea.Cmd
	if m.config.IsADOBoard() {
		statusCmd = m.setStatus(fmt.Sprintf("Creating %s (can't be undone)...", workItemType))
	}
	service := m.taskService()
	return m, tea.Batch(statusCmd, func() tea.Msg {
		t, err := service.Create(title, workItemType, lane)
		if err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	})
}

// newTaskLane is where a new task lands: the active lane on local boards, and
// always the board's first (incoming) column on ADO boards, mirroring how
// new work items start in New / ToDo.
func (m Model) newTaskLane() task.Status {
	if m.config.IsADOBoard() {
		return m.board.AllColumns[0]
	}
	return m.board.Lanes[m.activeLane]
}

// isEditingSeparator reports an edit of a separator, whose title may be
// cleared to turn it back into a plain rule.
func (m Model) isEditingSeparator() bool {
	t := m.selectedTask()
	return m.inputAction == "edit" && t != nil && t.Separator
}

func (m Model) editTask(title string) (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.UpdateTitle(t, title); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}

func (m Model) deleteTask() (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Use Azure DevOps to delete work items")
		return m, statusCmd
	}
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.Archive(t); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{}
	}
}

func (m Model) clearLane() (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Use Azure DevOps to delete work items")
		return m, statusCmd
	}
	lane := m.board.Lanes[m.activeLane]
	tasks := slices.Clone(m.board.Tasks[lane])

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.Archive(tasks...); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{}
	}
}

const defaultEditor = "nvim"

func editorCommand(filePath string) *exec.Cmd {
	return exec.Command(editorName(), filePath)
}

func editorName() string {
	if editor := os.Getenv("EDITOR"); editor != "" {
		return editor
	}
	return defaultEditor
}

func (m Model) openInEditor(filePath string) tea.Cmd {
	contentBefore, readErr := os.ReadFile(filePath)
	if readErr != nil {
		contentBefore = nil
	}
	c := editorCommand(filePath)
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return editorFinishedMsg{filePath: filePath, contentBefore: contentBefore}
	})
}

// openADOEditor writes a work item's title and description to a temp
// markdown file and opens it in $EDITOR, mirroring the local-board editor
// flow. There is no local file to edit in place, so the result is read back
// and pushed to Azure DevOps once the editor exits.
func (m Model) openADOEditor(t *task.Task) (tea.Model, tea.Cmd) {
	tmpPath, err := writeADOEditTempFile(t)
	if err != nil {
		statusCmd := m.setError("Error creating temp file", err)
		return m, statusCmd
	}

	c := editorCommand(tmpPath)
	return m, tea.ExecProcess(c, func(err error) tea.Msg {
		return adoEditorFinishedMsg{tempPath: tmpPath, task: t, execErr: err}
	})
}

func writeADOEditTempFile(t *task.Task) (string, error) {
	f, err := os.CreateTemp("", fmt.Sprintf("cmdban-ado-%d-*.md", t.ADOItemID))
	if err != nil {
		return "", err
	}
	defer f.Close()

	content := "# " + t.Title + "\n\n" + t.Description + "\n"
	if _, err := f.WriteString(content); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

func readADOEditTempFile(path string) (title, description string, err error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", "", err
	}

	lines := strings.Split(string(data), "\n")
	if len(lines) > 0 && strings.HasPrefix(lines[0], "# ") {
		title = strings.TrimPrefix(lines[0], "# ")
		lines = lines[1:]
	}
	description = strings.TrimSpace(strings.Join(lines, "\n"))
	return title, description, nil
}

func (m Model) handleADOEditorFinished(msg adoEditorFinishedMsg) (tea.Model, tea.Cmd) {
	defer os.Remove(msg.tempPath)

	if msg.execErr != nil {
		statusCmd := m.setError("Editor error", msg.execErr)
		return m, statusCmd
	}

	title, description, err := readADOEditTempFile(msg.tempPath)
	if err != nil {
		statusCmd := m.setError("Error reading temp file", err)
		return m, statusCmd
	}

	title = strings.TrimSpace(title)
	if title == "" {
		statusCmd := m.setStatus("Title cannot be empty; edit discarded")
		return m, statusCmd
	}

	if title == msg.task.Title && description == msg.task.Description {
		return m, nil
	}

	return m, m.pushADOWorkItemEdit(msg.task, title, description)
}

func (m Model) pushADOWorkItemEdit(t *task.Task, title, description string) tea.Cmd {
	service := m.taskService()
	return func() tea.Msg {
		if err := service.UpdateTitleAndDescription(t, title, description); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}

func (m Model) openTaskURL() (tea.Model, tea.Cmd) {
	return m.withSelectedTaskURL(Model.openURL)
}

func (m Model) copyTaskURL() (tea.Model, tea.Cmd) {
	return m.withSelectedTaskURL(Model.copyURL)
}

func (m Model) withSelectedTaskURL(action func(Model, string) (tea.Model, tea.Cmd)) (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	url, ok := m.taskURL(t)
	if !ok {
		statusCmd := m.setStatus("No URL found for this task")
		return m, statusCmd
	}
	return action(m, url)
}

func (m Model) copyURL(url string) (tea.Model, tea.Cmd) {
	return m.copyToClipboard(url, "Copied "+url)
}

func (m Model) copyToClipboard(text, successMessage string) (tea.Model, tea.Cmd) {
	if err := writeClipboard(text); err != nil {
		statusCmd := m.setError("Failed to copy to clipboard", err)
		return m, statusCmd
	}
	statusCmd := m.setStatus(successMessage)
	return m, statusCmd
}

// openBoardURL opens the ADO board's web page; local boards have none.
func (m Model) openBoardURL() (tea.Model, tea.Cmd) {
	if !m.config.IsADOBoard() {
		statusCmd := m.setStatus("Only Azure DevOps boards have a web page")
		return m, statusCmd
	}
	return m.openURL(azuredevops.BoardWebURL(m.config.ActiveBoard().AzureDevOps))
}

func (m Model) openURL(url string) (tea.Model, tea.Cmd) {
	if err := openInBrowser(url); err != nil {
		statusCmd := m.setError("Failed to open URL", err)
		return m, statusCmd
	}
	statusCmd := m.setStatus("Opened " + url)
	return m, statusCmd
}

// taskURL resolves the URL to open for a task: for Azure DevOps boards it is
// the constructed work item link, otherwise it is the first http(s) URL
// found in the task description.
func (m Model) taskURL(t *task.Task) (string, bool) {
	if m.config.IsADOBoard() {
		board := m.config.ActiveBoard()
		if board == nil || board.AzureDevOps == nil || t.ADOItemID == 0 {
			return "", false
		}
		return fmt.Sprintf("https://dev.azure.com/%s/%s/_workitems/edit/%d",
			board.AzureDevOps.Org, board.AzureDevOps.Project, t.ADOItemID), true
	}

	match := urlRegex.FindString(t.Description)
	if match == "" {
		return "", false
	}
	return match, true
}

// openInBrowser is swapped out in tests so they don't launch a browser.
var openInBrowser = openURLInBrowser

// writeClipboard is swapped out in tests so they don't touch the clipboard.
var writeClipboard = clipboard.WriteAll

func openURLInBrowser(url string) error {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = exec.Command("open", url)
	case "windows":
		c = exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	default:
		c = exec.Command("xdg-open", url)
	}
	return c.Start()
}

func (m Model) openConfigInEditor() tea.Cmd {
	c := editorCommand(m.config.ConfigPath())
	return tea.ExecProcess(c, func(err error) tea.Msg {
		return configEditorFinishedMsg{}
	})
}

func (m Model) reloadConfig() (tea.Model, tea.Cmd) {
	newConfig, err := config.Load()
	if err != nil {
		statusCmd := m.setError("Error reloading config", err)
		return m, statusCmd
	}
	m.config = newConfig
	m.board = task.NewBoardWithColumns(m.config.AllColumns(), m.config.HiddenColumns())
	m.activeLane = 0
	m.activeTask = 0

	statusCmd := m.setStatus("Config reloaded")
	return m, tea.Batch(statusCmd, m.loadTasks())
}

func (m Model) moveTaskLeft() (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil || m.activeLane == 0 {
		return m, nil
	}
	return m.requestMove(t, m.board.Lanes[m.activeLane-1])
}

func (m Model) moveTaskRight() (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil || m.activeLane >= len(m.board.Lanes)-1 {
		return m, nil
	}
	return m.requestMove(t, m.board.Lanes[m.activeLane+1])
}

// requestMove moves t to lane, first asking for confirmation on ADO boards
// since the move changes the work item for everyone.
func (m Model) requestMove(t *task.Task, lane task.Status) (tea.Model, tea.Cmd) {
	if !m.config.IsADOBoard() {
		return m.applyMove(t, lane, m.mode)
	}
	m.pendingMove = pendingMove{task: t, lane: lane, returnMode: m.mode}
	m.mode = ModeConfirm
	m.inputAction = inputActionMoveLane
	return m, nil
}

// applyMove moves t to lane locally, keeps it selected, and persists the
// move, staying in the mode it was started from (board, focus, or the task
// view with its side pane). When the card can't stay selected — moved into a
// hidden lane or filtered out — a task view falls back to the board rather
// than showing a different card.
func (m Model) applyMove(t *task.Task, lane task.Status, fromMode Mode) (tea.Model, tea.Cmd) {
	m.mode = fromMode
	m.board.MoveTask(t, lane)
	if !m.selectTask(t) {
		m.clampSelection()
		if fromMode == ModeView {
			m.closeTaskView()
		}
	}

	if m.config.IsADOBoard() {
		return m, m.pushADOStateChange(t, lane)
	}
	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.PersistMove(t, lane); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}

// moveBoardTargets returns every enabled board except the currently active
// one, in configured order.
func (m Model) moveBoardTargets() []config.Board {
	var targets []config.Board
	for _, b := range m.config.Boards {
		if b.Name != m.config.CurrentBoard && !b.Disabled {
			targets = append(targets, b)
		}
	}
	return targets
}

func (m Model) startMoveBoard() (tea.Model, tea.Cmd) {
	if m.selectedTask() == nil {
		m.mode = ModeNormal
		statusCmd := m.setStatus("No task selected")
		return m, statusCmd
	}
	if len(m.moveBoardTargets()) == 0 {
		m.mode = ModeNormal
		statusCmd := m.setStatus("No other boards to move this task to")
		return m, statusCmd
	}
	m.moveBoardIndex = 0
	m.mode = ModeMoveBoard
	return m, nil
}

func (m Model) handleMoveBoardMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	targets := m.moveBoardTargets()
	switch msg.String() {
	case "j", "down":
		m.moveBoardIndex++
		if m.moveBoardIndex >= len(targets) {
			m.moveBoardIndex = 0
		}
	case "k", "up":
		m.moveBoardIndex--
		if m.moveBoardIndex < 0 {
			m.moveBoardIndex = len(targets) - 1
		}
	case "enter":
		if m.moveBoardIndex < len(targets) {
			return m.moveTaskToBoard(&targets[m.moveBoardIndex])
		}
	case "esc", "q":
		m.mode = ModeNormal
	}
	return m, nil
}

// resolveTargetStatus maps a task's current status onto a matching column
// name on the target board, falling back to the target's own backlog column
// (or the target's first column, or the default backlog status) when the
// task's lane doesn't exist there.
func resolveTargetStatus(target *config.Board, status task.Status) task.Status {
	for _, col := range target.Columns {
		if strings.EqualFold(col.Name, string(status)) {
			return task.Status(col.Name)
		}
	}
	for _, col := range target.Columns {
		if strings.EqualFold(col.Name, string(task.StatusBacklog)) {
			return task.Status(col.Name)
		}
	}
	if len(target.Columns) > 0 {
		return task.Status(target.Columns[0].Name)
	}
	return task.StatusBacklog
}

// moveTaskToBoard copies the selected task into target's directory as a
// plain markdown file and removes it from the current board. Moving into an
// Azure DevOps board is not supported since that requires creating a remote
// work item. Moving an Azure DevOps task out detaches it from ADO (no
// remote item is deleted), so it reappears on the source board on next sync
// unless it no longer matches that board's query.
func (m Model) moveTaskToBoard(target *config.Board) (tea.Model, tea.Cmd) {
	m.mode = ModeNormal
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	if target.Type == config.BoardTypeAzureDevOps {
		statusCmd := m.setStatus("Moving tasks into Azure DevOps boards isn't supported")
		return m, statusCmd
	}

	sourceBoard := m.config.ActiveBoard()
	sourceIsADO := sourceBoard != nil && sourceBoard.Type == config.BoardTypeAzureDevOps
	newStatus := resolveTargetStatus(target, t.Status)
	targetName := target.Name
	targetDir := target.Directory

	var sourceURL string
	if sourceIsADO {
		sourceURL, _ = m.taskURL(t)
	}

	m.board.RemoveTask(t)
	m.clampSelection()

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.TransferToDirectory(t, targetDir, newStatus, sourceURL); err != nil {
			return errMsg{err}
		}

		if sourceIsADO {
			return taskMovedMsg{
				message: fmt.Sprintf("Copied to board %q; unlink or move it in Azure DevOps to keep it off this board", targetName),
			}
		}

		return taskMovedMsg{
			message: fmt.Sprintf("Moved task to board %q", targetName),
			reload:  true,
		}
	}
}

func (m Model) pushADOStateChange(t *task.Task, newLane task.Status) tea.Cmd {
	service := m.taskService()
	return func() tea.Msg {
		if err := service.PersistMove(t, newLane); err != nil {
			return adoMoveFailedMsg{err}
		}
		return adoStateUpdatedMsg{}
	}
}

// doneToggleTarget returns the lane toggling done moves t to. ADO boards use
// their last (outgoing) and first (incoming) columns, since they don't have
// the local today/done lanes.
func (m Model) doneToggleTarget(t *task.Task) task.Status {
	doneLane, openLane := task.StatusDone, task.StatusToday
	if m.config.IsADOBoard() {
		doneLane, openLane = m.board.AllColumns[len(m.board.AllColumns)-1], m.board.AllColumns[0]
	}
	if t.Status == doneLane {
		return openLane
	}
	return doneLane
}

func (m Model) moveConfirmPrompt() string {
	t := m.pendingMove.task
	return fmt.Sprintf("Move #%d %q to %s in Azure DevOps? (y/n)",
		t.ADOItemID, truncateLine(t.Title, moveConfirmTitleMax), strings.ToUpper(string(m.pendingMove.lane)))
}

func (m Model) toggleTaskDone() (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}
	return m.requestMove(t, m.doneToggleTarget(t))
}

func (m Model) reorderTask(delta int) (tea.Model, tea.Cmd) {
	if m.config.IsADOBoard() {
		statusCmd := m.setStatus("Reordering is not supported for Azure DevOps boards")
		return m, statusCmd
	}

	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	lane := t.Status
	tasks := m.board.Tasks[lane]

	idx := -1
	for i, task := range tasks {
		if task.ID == t.ID {
			idx = i
			break
		}
	}

	newIdx := idx + delta
	if newIdx < 0 || newIdx >= len(tasks) {
		return m, nil
	}

	tasks[idx], tasks[newIdx] = tasks[newIdx], tasks[idx]
	m.board.Tasks[lane] = tasks

	if len(m.filterTasks(tasks)) == len(tasks) {
		m.activeTask = newIdx
	}

	return m, m.saveLaneOrder(lane)
}

func (m Model) saveLaneOrder(lane task.Status) tea.Cmd {
	snapshot := slices.Clone(m.board.Tasks[lane])
	service := m.taskService()
	return func() tea.Msg {
		if err := service.SaveOrder(snapshot); err != nil {
			return errMsg{err}
		}
		return taskOrderSavedMsg{}
	}
}

func (m Model) toggleMark() (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}

	t.Marked = !t.Marked

	service := m.taskService()
	return m, func() tea.Msg {
		if err := service.SaveMetadata(t); err != nil {
			return errMsg{err}
		}
		return taskSavedMsg{t}
	}
}

// selectTask points the selection at t, reporting false when t isn't in a
// visible lane or is hidden by the active filters.
func (m *Model) selectTask(t *task.Task) bool {
	laneIndex := slices.Index(m.board.Lanes, t.Status)
	if laneIndex < 0 {
		return false
	}
	taskIndex := slices.Index(m.filterTasks(m.board.Tasks[t.Status]), t)
	if taskIndex < 0 {
		return false
	}
	m.activeLane, m.activeTask = laneIndex, taskIndex
	return true
}

func (m Model) selectedTask() *task.Task {
	if m.activeLane < 0 || m.activeLane >= len(m.board.Lanes) {
		return nil
	}
	lane := m.board.Lanes[m.activeLane]
	tasks := m.filterTasks(m.board.Tasks[lane])
	if m.activeTask < 0 || m.activeTask >= len(tasks) {
		return nil
	}
	return tasks[m.activeTask]
}

func (m *Model) clampSelection() {
	if m.activeLane < 0 {
		m.activeLane = 0
	}
	if m.activeLane >= len(m.board.Lanes) {
		m.activeLane = len(m.board.Lanes) - 1
	}

	lane := m.board.Lanes[m.activeLane]
	tasks := m.filterTasks(m.board.Tasks[lane])

	if m.activeTask < 0 {
		m.activeTask = 0
	}
	if len(tasks) > 0 && m.activeTask >= len(tasks) {
		m.activeTask = len(tasks) - 1
	}
	if len(tasks) == 0 {
		m.activeTask = 0
	}
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	if m.config.TopBarHidden {
		return lipgloss.JoinVertical(lipgloss.Left, m.renderBoard(), m.renderFooter())
	}
	return lipgloss.JoinVertical(lipgloss.Left, m.renderTopBar(), m.renderBoard(), m.renderFooter())
}

// bodyHeight is the number of rows left between the top bar and the footer.
func (m Model) bodyHeight() int {
	return max(m.height-m.visibleTopBarHeight()-lipgloss.Height(m.renderFooter()), minBodyHeight)
}

// displayMode is the mode whose screen is drawn: a lane move awaiting
// confirmation keeps showing the screen it was started from (task view with
// its side pane, focus) while the prompt sits in the footer.
func (m Model) displayMode() Mode {
	if m.mode == ModeConfirm && m.inputAction == inputActionMoveLane {
		return m.pendingMove.returnMode
	}
	if m.mode == ModeConfirm && m.inputAction == inputActionDelete {
		return m.deleteReturnMode
	}
	if (m.mode == ModeConfirm || m.mode == ModeInput) && isWikiInputAction(m.inputAction) {
		return m.wiki.returnMode
	}
	return m.mode
}

func (m Model) renderBoard() string {
	mode := m.displayMode()

	if mode == ModeHelp {
		return m.renderHelp()
	}

	if mode == ModeView {
		return m.renderTaskDetail()
	}

	if mode == ModeBoardSelector {
		return m.renderBoardSelector()
	}

	if mode == ModeMoveBoard {
		return m.renderMoveBoardSelector()
	}

	if mode == ModePATManager {
		return m.renderPATManager()
	}

	if mode == ModeADOSetup {
		return m.renderADOSetup()
	}

	if mode == ModeLogs {
		return m.renderLogs()
	}

	if mode == ModePRPicker {
		return m.renderPRPicker()
	}

	if mode == ModeComments {
		return m.renderComments()
	}

	if mode == ModeFocus {
		return m.renderFocusView()
	}

	if mode == ModeWiki {
		return m.renderWiki()
	}

	if mode == ModeWikiView {
		return m.renderWikiView()
	}

	if mode == ModeWikiPicker {
		return m.renderWikiPicker()
	}

	laneWidths := m.computeLaneWidths()

	var lanes []string
	for i, status := range m.board.Lanes {
		minimized := m.minimizedLanes[status]
		lanes = append(lanes, m.renderLane(i, status, laneWidths[i], minimized))
	}

	board := lipgloss.JoinHorizontal(lipgloss.Top, lanes...)
	return board
}

func (m Model) computeLaneWidths() []int {
	const laneOverhead = 4 // border(2) + padding(2) per lane
	widths := make([]int, len(m.board.Lanes))

	minimizedOuterTotal := 0
	for i, status := range m.board.Lanes {
		if m.minimizedLanes[status] {
			widths[i] = minimizedLaneWidth
			minimizedOuterTotal += minimizedLaneWidth + minimizedLaneBorderCols
		}
	}

	nonMinimizedCount := 0
	for _, status := range m.board.Lanes {
		if !m.minimizedLanes[status] {
			nonMinimizedCount++
		}
	}

	if nonMinimizedCount == 0 {
		return widths
	}

	remainingWidth := m.width - minimizedOuterTotal
	normalWidth := GetLaneWidth(remainingWidth, nonMinimizedCount)
	if normalWidth < 20 {
		normalWidth = 20
	}

	for i, status := range m.board.Lanes {
		if !m.minimizedLanes[status] {
			widths[i] = normalWidth
		}
	}

	return widths
}

// minimizedLaneLabel cuts the lane name to fit a minimized lane, e.g.
// "BACKLOG" becomes "BACK".
func minimizedLaneLabel(statusName string) string {
	return ansi.Truncate(statusName, minimizedLaneLabelWidth, "")
}

func (m Model) renderLane(index int, status task.Status, width int, minimized bool) string {
	isActive := index == m.activeLane
	allTasks := m.board.Tasks[status]
	tasks := m.filterTasks(allTasks)

	headerStyle := InactiveLaneHeaderStyle
	laneStyle := LaneStyle
	if isActive {
		headerStyle = ActiveLaneHeaderStyle
		laneStyle = ActiveLaneStyle
	}

	statusName := strings.ToUpper(string(status))
	count := cardCount(tasks)

	availableHeight := max(m.bodyHeight()-laneBorderRows, minBodyHeight)

	if minimized {
		header := headerStyle.Padding(0).Width(minimizedLaneLabelWidth).Render(minimizedLaneLabel(statusName))
		return laneStyle.Width(width).Height(availableHeight).Render(header)
	}

	header := headerStyle.Width(width - 4).Render(
		lipgloss.JoinHorizontal(lipgloss.Left,
			statusName,
			lipgloss.NewStyle().Foreground(SubtleColor).Render(
				" ("+strings.Repeat("●", min(count, 10))+")"),
		),
	)

	headerHeight := lipgloss.Height(header)
	// Reserve 2 lines for the ▲/▼ scroll indicators so they never push content over budget.
	contentHeight := availableHeight - headerHeight - 2
	if contentHeight < 1 {
		contentHeight = 1
	}

	var taskViews []string
	taskViews = append(taskViews, header)

	if len(tasks) == 0 {
		empty := lipgloss.NewStyle().
			Foreground(SubtleColor).
			Italic(true).
			Width(width - 4).
			Render("(empty)")
		taskViews = append(taskViews, empty)
	} else {
		groupColors := tagGroupColors(tasks)
		rendered := make([]string, len(tasks))
		for i, t := range tasks {
			isSelected := isActive && i == m.activeTask
			rendered[i] = m.renderTask(t, isSelected, width-4, groupColors[i])
		}

		activeIdx := 0
		if isActive {
			activeIdx = m.activeTask
		}
		visible, above, below := laneScrollWindow(rendered, activeIdx, contentHeight)
		if above > 0 {
			taskViews = append(taskViews, lipgloss.NewStyle().
				Foreground(SubtleColor).
				Width(width-4).
				Render(fmt.Sprintf("  ▲ %d more", above)))
		}
		taskViews = append(taskViews, visible...)
		if below > 0 {
			taskViews = append(taskViews, lipgloss.NewStyle().
				Foreground(SubtleColor).
				Width(width-4).
				Render(fmt.Sprintf("  ▼ %d more", below)))
		}
	}

	content := lipgloss.JoinVertical(lipgloss.Left, taskViews...)
	// Hard-clamp: lipgloss .Height() pads but never clips, so truncate here.
	if lines := strings.Split(content, "\n"); len(lines) > availableHeight {
		content = strings.Join(lines[:availableHeight], "\n")
	}
	return laneStyle.Width(width).Height(availableHeight).Render(content)
}

// laneScrollWindow returns the slice of rendered task strings that fit within
// availableHeight lines, centred around activeIdx. It also returns the number
// of items hidden above and below the window.
func laneScrollWindow(rendered []string, activeIdx, availableHeight int) (visible []string, above, below int) {
	if availableHeight <= 0 {
		return rendered, 0, 0
	}

	heights := make([]int, len(rendered))
	for i, s := range rendered {
		h := lipgloss.Height(s)
		if h < 1 {
			h = 1
		}
		heights[i] = h
	}

	// Seed window with the active item.
	start := activeIdx
	end := activeIdx + 1
	used := heights[activeIdx]

	// Expand backward then forward greedily.
	for start > 0 && used+heights[start-1] <= availableHeight {
		start--
		used += heights[start]
	}
	for end < len(rendered) && used+heights[end] <= availableHeight {
		used += heights[end]
		end++
	}

	return rendered[start:end], start, len(rendered) - end
}

// tagGroupColors returns, for each task in order, the color of the vertical
// group bar to render beside it. Adjacent tasks sharing an ADO parent (or,
// absent that, a tag) are considered one group and get a matching bar color;
// a task with no adjacent match gets an empty color (no bar). Grouping is
// purely visual and does not affect ordering or selection.
func tagGroupColors(tasks []*task.Task) []lipgloss.Color {
	colors := make([]lipgloss.Color, len(tasks))
	for i := range tasks {
		var key string
		if i > 0 {
			key = sharedGroupKey(tasks[i-1], tasks[i])
		}
		if key == "" && i < len(tasks)-1 {
			key = sharedGroupKey(tasks[i], tasks[i+1])
		}
		if key != "" {
			colors[i] = tagBarColor(key)
		}
	}
	return colors
}

// ungroupableTags are work-item-type tags that are too common to signal a
// meaningful visual grouping (most tasks in a lane may share one).
var ungroupableTags = map[string]bool{
	"user-story": true,
	"feature":    true,
	"epic":       true,
}

// sharedGroupKey returns a key identifying the group both tasks belong to,
// or "" if none. ADO work items sharing a parent take priority over tasks
// merely sharing a tag, since the parent link is an explicit relationship
// rather than an incidental match.
func sharedGroupKey(a, b *task.Task) string {
	if a.ADOParentID != 0 && a.ADOParentID == b.ADOParentID {
		return fmt.Sprintf("parent-%d", a.ADOParentID)
	}
	return sharedTag(a, b)
}

// sharedTag returns a tag common to both tasks, or "" if none.
func sharedTag(a, b *task.Task) string {
	for _, ta := range a.Tags {
		if ungroupableTags[ta] {
			continue
		}
		for _, tb := range b.Tags {
			if ta == tb {
				return ta
			}
		}
	}
	return ""
}

var tagBarPalette = []lipgloss.Color{
	lipgloss.Color("#db6a39"),
	lipgloss.Color("#38b555"),
	lipgloss.Color("#4a9eda"),
	lipgloss.Color("#c39bd3"),
	lipgloss.Color("#e6c229"),
}

// tagBarColor deterministically maps a tag name to a palette color so the
// same tag always renders with the same group bar color.
func tagBarColor(tag string) lipgloss.Color {
	h := fnv.New32a()
	h.Write([]byte(tag))
	return tagBarPalette[h.Sum32()%uint32(len(tagBarPalette))]
}

func (m Model) renderTask(t *task.Task, selected bool, width int, groupColor lipgloss.Color) string {
	isDone := t.Status == task.StatusDone
	visuallySelected := m.isVisuallySelected(t)
	selected = selected || visuallySelected
	if t.Separator {
		return renderSeparator(t, selected, width)
	}

	var style lipgloss.Style
	switch {
	case selected && isDone:
		style = SelectedDoneTaskStyle
	case selected && t.Marked:
		style = SelectedTaskStyle.Foreground(lipgloss.Color("#AAAAAA"))
	case selected:
		style = SelectedTaskStyle
	case isDone:
		style = DoneTaskStyle
	case t.Marked:
		style = TaskStyle.Foreground(SubtleColor)
	default:
		style = TaskStyle
	}

	// Reserve the last column for the tag-group bar so all rows in a lane
	// stay aligned whether or not they carry a bar.
	contentWidth := width - 1
	glyph, hasGlyph := m.cardGlyph(t)
	if hasGlyph {
		contentWidth -= typeGlyphCellWidth
	}

	prefix := ""
	if visuallySelected {
		prefix = visualSelectionMarker
	}
	if t.Marked {
		prefix += "✓ "
	}
	if m.hasUnreadComments(t) {
		prefix += unreadCommentsMarker
	}

	// Inline segments must carry the card's background: their trailing ANSI
	// reset would otherwise clear the selection highlight behind them.
	metaColor := SubtleColor
	if selected {
		metaColor = SelectedMetaColor
	}
	metaStyle := lipgloss.NewStyle().Foreground(metaColor).Background(style.GetBackground())

	adoBadge := ""
	if t.ADOItemID > 0 {
		adoBadge = metaStyle.Render(fmt.Sprintf(" #%d", t.ADOItemID))
	}

	title := prefix + t.Title
	if len(title) > contentWidth-2 {
		title = title[:contentWidth-5] + "..."
	}

	var tags string
	if len(t.Tags) > 0 {
		tagStrs := make([]string, len(t.Tags))
		for i, tag := range t.Tags {
			tagStrs[i] = "@" + tag
		}
		tags = metaStyle.Render(" " + strings.Join(tagStrs, " "))
	}

	var checkboxCounter string
	if t.CheckboxTotal > 0 {
		unsaved := ""
		if m.unsavedCheckboxCount(t) > 0 {
			unsaved = unsavedCheckboxMarker
		}
		checkboxCounter = metaStyle.Render(fmt.Sprintf(" %d/%d%s", t.CheckboxDone, t.CheckboxTotal, unsaved))
	}

	box := style.Width(contentWidth).Render(title + adoBadge + tags + checkboxCounter)
	if hasGlyph {
		box = lipgloss.JoinHorizontal(lipgloss.Top, renderGlyphCell(glyph, style.GetBackground(), lipgloss.Height(box)), box)
	}

	barChar := " "
	barStyle := lipgloss.NewStyle()
	if groupColor != "" {
		barChar = "│"
		barStyle = barStyle.Foreground(groupColor)
	}

	// Span the bar across every line of the box, since tags can wrap a task
	// onto multiple lines.
	height := lipgloss.Height(box)
	barLines := make([]string, height)
	for i := range barLines {
		barLines[i] = barStyle.Render(barChar)
	}
	bar := strings.Join(barLines, "\n")

	return lipgloss.JoinHorizontal(lipgloss.Top, box, bar)
}

func (m Model) renderFooter() string {
	if m.mode == ModeInput || m.mode == ModeCommand {
		input := InputStyle.Render("> " + m.textInput.View())
		if m.mode == ModeCommand {
			input = m.renderCommandLine(commandLinePrefix)
		}
		if m.inputError == "" {
			return input
		}
		inputError := lipgloss.NewStyle().Foreground(WarningColor).Render("  " + m.inputError)
		return lipgloss.JoinVertical(lipgloss.Left, inputError, input)
	}

	if m.mode == ModeTag {
		input := InputStyle.Render("@" + m.textInput.View())
		return lipgloss.JoinVertical(lipgloss.Left, m.tagAutocomplete.render(), input)
	}

	if m.mode == ModeSearch {
		return m.renderCommandLine(searchLinePrefix)
	}

	if m.mode == ModeConfirm {
		if isBulkAction(m.inputAction) {
			return DialogStyle.Render(m.bulkConfirmPrompt())
		}
		if m.inputAction == "clear-lane" {
			return DialogStyle.Render("Archive all tasks in this lane? (y/n)")
		}
		if m.inputAction == inputActionMoveLane {
			return DialogStyle.Render(m.moveConfirmPrompt())
		}
		if isWikiInputAction(m.inputAction) {
			return DialogStyle.Render(m.wikiInputPrompt())
		}
		return DialogStyle.Render(m.deleteConfirmPrompt())
	}

	return m.renderStatusLine()
}

const defaultDetailFooterHint = "[q: back, j/k: scroll, ctrl+g: edit in nvim, ctrl+o: open url, ctrl+c: comments]"
const defaultADODetailFooterHint = "[q: back  H/L: move lane  e: edit title  j/k: scroll  tab: PRs & comments  l: link PR]"

// renderTaskDetail shows the selected card, with its comments beside it
// when the comments pane is toggled on.
func (m Model) renderTaskDetail() string {
	if !m.viewCommentsPane {
		return m.renderTaskDetailPane(m.width, defaultDetailFooterHint, defaultADODetailFooterHint)
	}
	commentsWidth := m.commentsSidePaneWidth()
	detail := m.renderTaskDetailPane(m.width-commentsWidth, defaultDetailFooterHint, defaultADODetailFooterHint)
	side := m.renderSidePane(commentsWidth, lipgloss.Height(detail))
	return lipgloss.JoinHorizontal(lipgloss.Top, detail, side)
}

// renderTaskDetailPane renders the selected task's detail — description or
// ADO summary — inside a bordered box sized to width. footerHint and
// adoFooterHint let callers (normal ModeView vs. the narrower ModeFocus read
// pane) show keybinding hints that match their own navigation semantics.
func (m Model) renderTaskDetailPane(width int, footerHint, adoFooterHint string) string {
	t := m.selectedTask()
	if t == nil {
		return "No task selected"
	}

	if t.ADOItemID > 0 {
		return m.renderADOTaskDetailPane(t, width, adoFooterHint)
	}

	m.mdRenderer.SetWidth(width - detailPaneContentInsetCols)

	content, err := os.ReadFile(t.FilePath)
	if err != nil {
		return DialogStyle.Render("Error reading task: " + err.Error())
	}

	rendered := m.mdRenderer.Render(task.NumberCheckboxes(string(content), firstCheckboxNumber))

	lines := strings.Split(rendered, "\n")
	availableHeight := m.bodyHeight() - detailPaneChromeRows

	if m.viewScroll >= len(lines) {
		m.viewScroll = len(lines) - 1
	}
	if m.viewScroll < 0 {
		m.viewScroll = 0
	}

	endLine := m.viewScroll + availableHeight - localDetailFooterRows
	if endLine > len(lines) {
		endLine = len(lines)
	}

	visibleLines := lines[m.viewScroll:endLine]
	visibleContent := strings.Join(visibleLines, "\n")

	statusLine := lipgloss.NewStyle().
		Foreground(SubtleColor).
		Render(strings.Repeat("─", width-detailPaneContentInsetCols))

	tags := ""
	if len(t.Tags) > 0 {
		tagStrs := make([]string, len(t.Tags))
		for i, tag := range t.Tags {
			tagStrs[i] = "@" + tag
		}
		tags = lipgloss.NewStyle().
			Foreground(HighlightColor).
			Render(strings.Join(tagStrs, " "))
	}

	footer := lipgloss.NewStyle().
		Foreground(SubtleColor).
		Render("Status: " + string(t.Status) + "  " + tags + "  " + footerHint)

	detailStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ActiveColor).
		Padding(1, 2).
		Width(width - 4).
		Height(availableHeight + 2)

	return detailStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			visibleContent,
			statusLine,
			footer,
		),
	)
}

// adoDetailBodyLines renders the work item's description and repro steps
// as markdown, wrapped to width so scrolling counts the lines actually shown.
func (m Model) adoDetailBodyLines(t *task.Task, width int) []string {
	body, reproSteps := numberedADOFields(t)
	if body == "" {
		body = "*(no description)*"
	}
	if reproSteps != "" {
		body += "\n\n## Repro Steps\n\n" + reproSteps
	}
	return m.markdownLines(body, width)
}

// markdownLines renders markdown wrapped to width, so scrolling counts the
// lines actually shown.
func (m Model) markdownLines(body string, width int) []string {
	m.mdRenderer.SetWidth(width)
	wrapped := lipgloss.NewStyle().Width(width).Render(m.mdRenderer.Render(body))
	return strings.Split(wrapped, "\n")
}

func (m Model) renderADOTaskDetailPane(t *task.Task, width int, footerHint string) string {
	var metaParts []string
	metaParts = append(metaParts, "Status: "+string(t.Status))
	if t.ADOAuthor != "" {
		metaParts = append(metaParts, "Author: "+t.ADOAuthor)
	}
	if len(t.Tags) > 0 {
		metaParts = append(metaParts, "Tags: "+strings.Join(t.Tags, ", "))
	}
	if unsaved := m.unsavedCheckboxCount(t); unsaved > 0 {
		metaParts = append(metaParts, fmt.Sprintf("%d unsaved checkbox change(s), %s saves", unsaved, checkboxSaveKey))
	}
	return m.renderReadPane(width, m.viewScroll,
		fmt.Sprintf("#%d  %s", t.ADOItemID, t.Title),
		strings.Join(metaParts, "  ·  "),
		m.adoDetailBodyLines(t, width-detailPaneContentInsetCols),
		footerHint,
	)
}

// readPaneFixedRows are the rows of a read pane's text area not given to
// the body: heading, meta line, the two separators, the footer and a spare.
const readPaneFixedRows = 6

// renderReadPane draws a bordered pane sized to width: heading, meta line,
// the body lines from scroll on, and a footer hint.
func (m Model) renderReadPane(width, scroll int, heading, meta string, lines []string, footerHint string) string {
	availableHeight := m.bodyHeight() - detailPaneChromeRows

	separator := lipgloss.NewStyle().Foreground(SubtleColor).
		Render(strings.Repeat("─", width-detailPaneContentInsetCols))

	scroll = max(min(scroll, len(lines)-1), 0)
	end := min(scroll+availableHeight-readPaneFixedRows, len(lines))
	visibleBody := strings.Join(lines[scroll:max(end, scroll)], "\n")

	detailStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(ActiveColor).
		Padding(1, 2).
		Width(width - 4).
		Height(availableHeight + 2)

	return detailStyle.Render(
		lipgloss.JoinVertical(lipgloss.Left,
			lipgloss.NewStyle().Bold(true).Foreground(HighlightColor).Render(heading),
			lipgloss.NewStyle().Foreground(SubtleColor).Render(meta),
			separator,
			visibleBody,
			separator,
			lipgloss.NewStyle().Foreground(SubtleColor).Render(footerHint),
		),
	)
}

// focusReadFooterHint and focusReadADOFooterHint mirror the ModeView
// footers but describe ModeFocus's own navigation: j/k and h/l move the
// selection instead of scrolling, so ctrl+u/ctrl+f take over scrolling.
const focusReadFooterHint = "[tab: back, ctrl+u/ctrl+f: scroll, ctrl+g: edit in nvim, ctrl+o: open url, ctrl+c: comments]"
const focusReadADOFooterHint = "[tab: back  H/L: move lane  e: edit title  ctrl+u/ctrl+f: scroll]"

// renderFocusView lays out the fullscreen focus mode: a wide read pane on
// the left showing the selected task, and the active lane's list on the
// right so the two stay in sync as the selection moves.
func (m Model) renderFocusView() string {
	listWidth := m.width / 3
	if listWidth < 24 {
		listWidth = 24
	}
	if listWidth > m.width-20 {
		listWidth = m.width - 20
	}
	if listWidth < 1 {
		listWidth = 1
	}
	readWidth := m.width - listWidth

	readPane := m.renderTaskDetailPane(readWidth, focusReadFooterHint, focusReadADOFooterHint)

	status := m.board.Lanes[m.activeLane]
	listPane := m.renderLane(m.activeLane, status, listWidth, false)

	return lipgloss.JoinHorizontal(lipgloss.Top, readPane, listPane)
}

func (m Model) activeBoardIndex() int {
	for i, b := range m.config.Boards {
		if b.Name == m.config.CurrentBoard {
			return i
		}
	}
	return 0
}

func (m Model) handleBoardSelectorMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	boards := m.config.Boards
	switch msg.String() {
	case "j", "down":
		m.boardSelectorIndex++
		if m.boardSelectorIndex >= len(boards) {
			m.boardSelectorIndex = 0
		}
	case "k", "up":
		m.boardSelectorIndex--
		if m.boardSelectorIndex < 0 {
			m.boardSelectorIndex = len(boards) - 1
		}
	case "enter":
		if m.boardSelectorIndex < len(boards) {
			board := boards[m.boardSelectorIndex]
			if board.Disabled {
				statusCmd := m.setStatus(fmt.Sprintf("Board %q is disabled — press space to enable it", board.Name))
				return m, statusCmd
			}
			return m.switchBoard(board.Name)
		}
	case " ":
		if m.boardSelectorIndex < len(boards) {
			return m.toggleBoardDisabled(m.boardSelectorIndex)
		}
	case "a":
		m.mode = ModeInput
		m.inputAction = "new-board-name"
		m.textInput.Reset()
		m.textInput.Placeholder = "Board name..."
		m.textInput.EchoMode = textinput.EchoNormal
		m.textInput.Focus()
		return m, textinput.Blink
	case "A":
		return m.startADOSetup()
	case "e":
		if m.boardSelectorIndex < len(boards) {
			return m.editBoard(m.boardSelectorIndex)
		}
	case "r":
		if m.boardSelectorIndex < len(boards) {
			return m.promptBoardName(m.boardSelectorIndex, inputActionRenameBoard)
		}
	case "esc", "q":
		m.mode = ModeNormal
	}
	return m, nil
}

// editBoard reruns the ADO setup wizard for an ADO board, or asks for a new
// name and directory for a local one.
func (m Model) editBoard(index int) (tea.Model, tea.Cmd) {
	board := m.config.Boards[index]
	edit := boardEdit{index: index, name: board.Name}
	if board.Type == config.BoardTypeAzureDevOps && board.AzureDevOps != nil {
		return m.editADOBoard(board, edit)
	}
	return m.promptBoardName(index, inputActionEditBoardName)
}

// promptBoardName asks for a new name for the board at index, prefilled with
// its current one; action decides what happens with the answer.
func (m Model) promptBoardName(index int, action string) (tea.Model, tea.Cmd) {
	m.promptedBoard = boardEdit{index: index, name: m.config.Boards[index].Name}
	m.mode = ModeInput
	m.inputAction = action
	m.textInput.Reset()
	m.textInput.SetValue(m.promptedBoard.name)
	m.textInput.Placeholder = "Board name..."
	m.textInput.EchoMode = textinput.EchoNormal
	m.textInput.Focus()
	return m, textinput.Blink
}

// renameBoard renames the prompted board without switching to it, returning
// to the board switcher.
func (m Model) renameBoard(name string) (tea.Model, tea.Cmd) {
	board := m.config.Boards[m.promptedBoard.index]
	board.Name = name
	m.mode = ModeBoardSelector
	if err := m.config.ReplaceBoardAt(m.promptedBoard.index, board); err != nil {
		statusCmd := m.setError("Error renaming board", err)
		return m, statusCmd
	}
	if err := m.config.Save(); err != nil {
		statusCmd := m.setError("Error saving config", err)
		return m, statusCmd
	}
	statusCmd := m.setStatus(fmt.Sprintf("Renamed board %q to %q", m.promptedBoard.name, name))
	return m, statusCmd
}

// toggleBoardDisabled disables or re-enables the board at index, staying in
// the board switcher.
func (m Model) toggleBoardDisabled(index int) (tea.Model, tea.Cmd) {
	disabled, err := m.config.ToggleBoardDisabledAt(index)
	if err != nil {
		statusCmd := m.setError("Error toggling board", err)
		return m, statusCmd
	}
	if err := m.config.Save(); err != nil {
		statusCmd := m.setError("Error saving config", err)
		return m, statusCmd
	}
	state := "Enabled"
	if disabled {
		state = "Disabled"
	}
	statusCmd := m.setStatus(fmt.Sprintf("%s board %q", state, m.config.Boards[index].Name))
	return m, statusCmd
}

// rejectTakenBoardName keeps the prompt open with an explanation when another
// board than the one at exceptIndex already uses name.
func (m *Model) rejectTakenBoardName(name string, exceptIndex int) bool {
	if !m.config.BoardNameTaken(name, exceptIndex) {
		return false
	}
	m.inputError = fmt.Sprintf("Another board is already named %q — pick a different name", name)
	return true
}

func (m Model) saveLocalBoardEdit(name, directory string) (tea.Model, tea.Cmd) {
	board := m.config.Boards[m.promptedBoard.index]
	board.Name = name
	board.Directory = directory
	if err := m.config.ReplaceBoardAt(m.promptedBoard.index, board); err != nil {
		m.mode = ModeNormal
		statusCmd := m.setError("Error updating board", err)
		return m, statusCmd
	}
	return m.saveAndOpenLocalBoard(name)
}

func (m Model) createBoard(name, directory string) (tea.Model, tea.Cmd) {
	if err := m.config.AddBoard(name, directory); err != nil {
		m.mode = ModeNormal
		statusCmd := m.setError("Error adding board", err)
		return m, statusCmd
	}
	return m.saveAndOpenLocalBoard(name)
}

func (m Model) saveAndOpenLocalBoard(name string) (tea.Model, tea.Cmd) {
	if err := m.config.Save(); err != nil {
		m.mode = ModeNormal
		statusCmd := m.setError("Error saving config", err)
		return m, statusCmd
	}
	updated, cmd := m.switchBoard(name)
	// The directory is created after switching, since it belongs to the
	// active board.
	if err := m.config.EnsureTaskDirectory(); err != nil {
		switched := updated.(Model)
		statusCmd := switched.setError("Error creating directory", err)
		return switched, tea.Batch(cmd, statusCmd)
	}
	return updated, cmd
}

// switchBoard activates name and moves it to the front of the recent list.
func (m Model) switchBoard(name string) (tea.Model, tea.Cmd) {
	m.config.TouchRecentBoard(name)
	return m.activateBoard(name)
}

// cycleRecentBoard activates the next board in the recent list without
// reordering it, so repeated ctrl+n walks the whole list.
func (m Model) cycleRecentBoard() (tea.Model, tea.Cmd) {
	next := m.config.NextRecentBoard()
	if next == "" {
		statusCmd := m.setStatus("No other recent boards")
		return m, statusCmd
	}
	return m.activateBoard(next)
}

func (m Model) activateBoard(name string) (tea.Model, tea.Cmd) {
	m.config.CurrentBoard = name
	if err := m.config.Save(); err != nil {
		m.mode = ModeNormal
		statusCmd := m.setError("Error saving config", err)
		return m, statusCmd
	}
	m.board = task.NewBoardWithColumns(m.config.AllColumns(), m.config.HiddenColumns())
	m.activeLane = 0
	m.activeTask = 0
	m.mode = ModeNormal
	m.lastSyncTime = time.Time{}
	m.minimizedLanes = make(map[task.Status]bool)
	m.typeFilter = typeFilter{}
	status := "Switched to board: " + name
	if m.config.IsADOBoard() {
		status += " — syncing..."
	}
	statusCmd := m.setStatus(status)
	return m, tea.Batch(statusCmd, m.loadTasks())
}

func (m Model) renderMoveBoardSelector() string {
	targets := m.moveBoardTargets()

	t := m.selectedTask()
	title := "  Move Task To Board  "
	if t != nil {
		title = fmt.Sprintf("  Move %q To Board  ", t.Title)
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Foreground(HighlightColor).Render(title))
	rows = append(rows, lipgloss.NewStyle().Foreground(SubtleColor).Render("  j/k: navigate  enter: move  esc: cancel"))
	rows = append(rows, "")

	if len(targets) == 0 {
		rows = append(rows, "  No other boards configured.")
	}

	for i, b := range targets {
		cursor := "  "
		if i == m.moveBoardIndex {
			cursor = "▶ "
		}

		nameStyle := lipgloss.NewStyle()
		if i == m.moveBoardIndex {
			nameStyle = nameStyle.Foreground(lipgloss.Color("#FFFFFF")).Background(ActiveColor).Bold(true)
		}

		adoBadge := ""
		dir := ""
		if b.Type == config.BoardTypeAzureDevOps {
			adoBadge = lipgloss.NewStyle().Foreground(HighlightColor).Render(" [ADO]")
			dir = lipgloss.NewStyle().Foreground(SubtleColor).Render("  not supported as a move target")
		} else if b.Directory != "" {
			dir = lipgloss.NewStyle().Foreground(SubtleColor).Render("  " + b.Directory)
		}

		row := cursor + nameStyle.Render(b.Name) + adoBadge + "\n" + dir
		rows = append(rows, row)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return DialogStyle.Width(60).Render(content)
}

const (
	boardEnabledCheckbox  = "[✔] "
	boardDisabledCheckbox = "[ ] "
)

func (m Model) renderBoardSelector() string {
	boards := m.config.Boards
	if len(boards) == 0 {
		return DialogStyle.Render("No boards configured.\nAdd boards to " + m.config.ConfigPath())
	}

	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Foreground(HighlightColor).Render("  Select Board  "))
	rows = append(rows, lipgloss.NewStyle().Foreground(SubtleColor).Render("  j/k: navigate  enter: select  space: enable/disable  a: new local  A: new ADO  e: edit  r: rename  esc: cancel"))
	rows = append(rows, "")

	for i, b := range boards {
		active := b.Name == m.config.CurrentBoard
		cursor := "  "
		if i == m.boardSelectorIndex {
			cursor = "▶ "
		}

		checkbox := lipgloss.NewStyle().Foreground(SuccessColor).Render(boardEnabledCheckbox)
		if b.Disabled {
			checkbox = lipgloss.NewStyle().Foreground(SubtleColor).Render(boardDisabledCheckbox)
		}

		nameStyle := lipgloss.NewStyle()
		if i == m.boardSelectorIndex {
			nameStyle = nameStyle.Foreground(lipgloss.Color("#FFFFFF")).Background(ActiveColor).Bold(true)
		} else if b.Disabled {
			nameStyle = nameStyle.Foreground(SubtleColor)
		} else if active {
			nameStyle = nameStyle.Foreground(HighlightColor).Bold(true)
		}

		activeMark := ""
		if active {
			activeMark = lipgloss.NewStyle().Foreground(SuccessColor).Render(" ✓")
		}

		adoBadge := ""
		if b.Type == config.BoardTypeAzureDevOps {
			adoBadge = lipgloss.NewStyle().Foreground(HighlightColor).Render(" [ADO]")
		}

		dir := ""
		if b.Type != config.BoardTypeAzureDevOps && b.Directory != "" {
			dir = lipgloss.NewStyle().Foreground(SubtleColor).Render("  " + b.Directory)
		} else if b.Type == config.BoardTypeAzureDevOps && b.AzureDevOps != nil {
			dir = lipgloss.NewStyle().Foreground(SubtleColor).Render(
				fmt.Sprintf("  %s / %s / %s", b.AzureDevOps.Org, b.AzureDevOps.Project, b.AzureDevOps.Team),
			)
		}

		row := cursor + checkbox + nameStyle.Render(b.Name) + adoBadge + activeMark + "\n" + dir
		rows = append(rows, row)
	}

	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return DialogStyle.Width(60).Render(content)
}

func (m Model) renderPATManager() string {
	pats := m.patStore.PATs

	var rows []string
	rows = append(rows, lipgloss.NewStyle().Bold(true).Foreground(HighlightColor).Render("  PAT Manager  "))
	rows = append(rows, lipgloss.NewStyle().Foreground(SubtleColor).Render(
		"  j/k: navigate  a: add  x: delete  space: reveal  esc: close",
	))
	rows = append(rows, "")

	if len(pats) == 0 {
		rows = append(rows, lipgloss.NewStyle().Foreground(SubtleColor).Italic(true).Render("  No PATs stored yet. Press 'a' to add one."))
	}

	for i, p := range pats {
		cursor := "  "
		if i == m.patSelectorIndex {
			cursor = "▶ "
		}

		nameStyle := lipgloss.NewStyle()
		if i == m.patSelectorIndex {
			nameStyle = nameStyle.Foreground(lipgloss.Color("#FFFFFF")).Background(ActiveColor).Bold(true)
		}

		var tokenDisplay string
		if i == m.revealedPATIndex {
			tokenDisplay = lipgloss.NewStyle().Foreground(WarningColor).Render(p.Token)
		} else {
			masked := maskToken(p.Token)
			tokenDisplay = lipgloss.NewStyle().Foreground(SubtleColor).Render(masked)
		}

		row := cursor + nameStyle.Render(fmt.Sprintf("%-20s", p.Name)) + "  " + tokenDisplay
		rows = append(rows, row)
	}

	rows = append(rows, "")
	rows = append(rows, lipgloss.NewStyle().Foreground(SubtleColor).Render(
		fmt.Sprintf("  Stored in %s (0600)", pat.DefaultStorePath()),
	))

	if m.message != "" {
		rows = append(rows, lipgloss.NewStyle().Foreground(SuccessColor).Render("  "+m.message))
	}

	content := lipgloss.JoinVertical(lipgloss.Left, rows...)
	return DialogStyle.Width(70).Render(content)
}

func maskToken(token string) string {
	if len(token) <= 8 {
		return strings.Repeat("•", len(token))
	}
	return token[:4] + strings.Repeat("•", 12) + token[len(token)-4:]
}

// bestMatchIndex returns the index of the first case-insensitive match for hint
// in items, falling back to 0 if nothing matches.
func bestMatchIndex(items []string, hint string) int {
	hint = strings.ToLower(hint)
	for i, item := range items {
		if strings.ToLower(item) == hint {
			return i
		}
	}
	// partial match fallback
	for i, item := range items {
		if strings.Contains(strings.ToLower(item), hint) {
			return i
		}
	}
	return 0
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
