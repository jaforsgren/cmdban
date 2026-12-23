package ui

import "github.com/charmbracelet/bubbles/key"

// Yank starts a two key chord: y, then the second key picks what to copy.
const (
	yankPrefixKey    = "y"
	yankURLKey       = "p"
	yankPRLinksKey   = "r"
	copyURLChord     = yankPrefixKey + yankURLKey
	copyPRLinksChord = yankPrefixKey + yankPRLinksKey
)

// The open keys mean the same in cmdban, postOffice and LGTMFaster.
const (
	keyOpenEditor   = "ctrl+g"
	keyOpenReadOnly = "o"
	keyOpenBrowser  = "ctrl+o"
	keyOpenLocation = "O"
)

type KeyMap struct {
	Up              key.Binding
	Down            key.Binding
	Left            key.Binding
	Right           key.Binding
	Top             key.Binding
	Bottom          key.Binding
	HalfUp          key.Binding
	HalfDown        key.Binding
	MoveLeft        key.Binding
	MoveRight       key.Binding
	OrderUp         key.Binding
	OrderDown       key.Binding
	New             key.Binding
	Edit            key.Binding
	Delete          key.Binding
	ToggleDone      key.Binding
	Mark            key.Binding
	CardColor       key.Binding
	NewSeparator    key.Binding
	Enter           key.Binding
	Escape          key.Binding
	Settings        key.Binding
	Help            key.Binding
	Quit            key.Binding
	Search          key.Binding
	Filter          key.Binding
	Refresh         key.Binding
	OpenEditor      key.Binding
	OpenURL         key.Binding
	Yank            key.Binding
	OpenBoardURL    key.Binding
	MarkdownView    key.Binding
	Comments        key.Binding
	Tag             key.Binding
	Boards          key.Binding
	CollapseColumn  key.Binding
	Focus           key.Binding
	MoveToBoard     key.Binding
	TypeFilter      key.Binding
	ToggleLanes     key.Binding
	NextRecentBoard key.Binding
	NewBug          key.Binding
	LinkPR          key.Binding
	AutoRefresh     key.Binding
	ToggleTopBar    key.Binding
	Unassigned      key.Binding
	CommentsPane    key.Binding
	CommentsDown    key.Binding
	CommentsUp      key.Binding
	Fold            key.Binding
	FoldAll         key.Binding
	SaveCheckboxes  key.Binding
	Undo            key.Binding
	Redo            key.Binding
	VisualMode      key.Binding
	WikiFavorite    key.Binding
	WikiFavorites   key.Binding
}

var DefaultKeyMap = KeyMap{
	Up: key.NewBinding(
		key.WithKeys("k", "up"),
		key.WithHelp("k/↑", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("j", "down"),
		key.WithHelp("j/↓", "down"),
	),
	Left: key.NewBinding(
		key.WithKeys("h", "left"),
		key.WithHelp("h/←", "left lane"),
	),
	Right: key.NewBinding(
		key.WithKeys("l", "right"),
		key.WithHelp("l/→", "right lane"),
	),
	Top: key.NewBinding(
		key.WithKeys("g"),
		key.WithHelp("gg", "top"),
	),
	Bottom: key.NewBinding(
		key.WithKeys("G"),
		key.WithHelp("G", "bottom"),
	),
	HalfUp: key.NewBinding(
		key.WithKeys("ctrl+u"),
		key.WithHelp("ctrl+u", "half page up"),
	),
	HalfDown: key.NewBinding(
		key.WithKeys("ctrl+f"),
		key.WithHelp("ctrl+f", "half page down"),
	),
	MoveLeft: key.NewBinding(
		key.WithKeys("H", "shift+left"),
		key.WithHelp("H/shift+←", "move task left"),
	),
	MoveRight: key.NewBinding(
		key.WithKeys("L", "shift+right"),
		key.WithHelp("L/shift+→", "move task right"),
	),
	OrderUp: key.NewBinding(
		key.WithKeys("ctrl+k", "shift+up"),
		key.WithHelp("ctrl+k/shift+↑", "move task up"),
	),
	OrderDown: key.NewBinding(
		key.WithKeys("ctrl+j", "shift+down"),
		key.WithHelp("ctrl+j/shift+↓", "move task down"),
	),
	New: key.NewBinding(
		key.WithKeys("a"),
		key.WithHelp("a", "new task"),
	),
	Edit: key.NewBinding(
		key.WithKeys("e", "i"),
		key.WithHelp("e/i", "edit task"),
	),
	Delete: key.NewBinding(
		key.WithKeys("ctrl+d", "x"),
		key.WithHelp("ctrl+d/x", "delete task"),
	),
	ToggleDone: key.NewBinding(
		key.WithKeys("d"),
		key.WithHelp("d", "toggle done"),
	),
	Mark: key.NewBinding(
		key.WithKeys("m"),
		key.WithHelp("m", "mark task"),
	),
	CardColor: key.NewBinding(
		key.WithKeys(cardColorPrefixKey),
		key.WithHelp(cardColorChord, "color card"),
	),
	NewSeparator: key.NewBinding(
		key.WithKeys(newSeparatorKey),
		key.WithHelp(newSeparatorKey, "new separator"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "confirm"),
	),
	Escape: key.NewBinding(
		key.WithKeys("esc"),
		key.WithHelp("esc", "cancel"),
	),
	Settings: key.NewBinding(
		key.WithKeys(":"),
		key.WithHelp(":", "command mode"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q"),
		key.WithHelp("q", "quit"),
	),
	Search: key.NewBinding(
		key.WithKeys("/"),
		key.WithHelp("/", "search"),
	),
	Filter: key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "filter by tag"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	OpenEditor: key.NewBinding(
		key.WithKeys(keyOpenEditor),
		key.WithHelp(keyOpenEditor, "open in editor"),
	),
	OpenURL: key.NewBinding(
		key.WithKeys(keyOpenBrowser),
		key.WithHelp(keyOpenBrowser, "open url in browser"),
	),
	Yank: key.NewBinding(
		key.WithKeys(yankPrefixKey),
		key.WithHelp(copyURLChord+"/"+copyPRLinksChord, "copy url / linked PRs to clipboard"),
	),
	MarkdownView: key.NewBinding(
		key.WithKeys(keyOpenReadOnly),
		key.WithHelp(keyOpenReadOnly, "open work item read-only in editor"),
	),
	OpenBoardURL: key.NewBinding(
		key.WithKeys(keyOpenLocation),
		key.WithHelp(keyOpenLocation, "open board in browser"),
	),
	Comments: key.NewBinding(
		key.WithKeys("c", "ctrl+c"),
		key.WithHelp("c", "view comments"),
	),
	Tag: key.NewBinding(
		key.WithKeys("t"),
		key.WithHelp("t", "add tag"),
	),
	Boards: key.NewBinding(
		key.WithKeys("ctrl+b"),
		key.WithHelp("ctrl+b", "board switcher"),
	),
	CollapseColumn: key.NewBinding(
		key.WithKeys("."),
		key.WithHelp(".", "minimize column"),
	),
	Focus: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "focus mode"),
	),
	MoveToBoard: key.NewBinding(
		key.WithKeys("ctrl+m"),
		key.WithHelp("ctrl+m", "move task to board"),
	),
	TypeFilter: key.NewBinding(
		key.WithKeys("0", "1", "2", "3", "4", "5", "6", "7", "8", "9"),
		key.WithHelp("0-9", "filter type (8 unread comments)"),
	),
	ToggleLanes: key.NewBinding(
		key.WithKeys("v"),
		key.WithHelp("v", "toggle column/state lanes"),
	),
	NextRecentBoard: key.NewBinding(
		key.WithKeys("ctrl+n"),
		key.WithHelp("ctrl+n", "next recent board"),
	),
	NewBug: key.NewBinding(
		key.WithKeys("b"),
		key.WithHelp("b", "new bug (ADO)"),
	),
	Unassigned: key.NewBinding(
		key.WithKeys("U"),
		key.WithHelp("U", "toggle unassigned cards"),
	),
	ToggleTopBar: key.NewBinding(
		key.WithKeys("T"),
		key.WithHelp("T", "toggle topbar"),
	),
	AutoRefresh: key.NewBinding(
		key.WithKeys("R"),
		key.WithHelp("R", "toggle auto-refresh"),
	),
	LinkPR: key.NewBinding(
		key.WithKeys("l"),
		key.WithHelp("l", "link one of my PRs"),
	),
	CommentsPane: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "toggle comments pane"),
	),
	CommentsDown: key.NewBinding(
		key.WithKeys("J"),
		key.WithHelp("J", "scroll comments down"),
	),
	CommentsUp: key.NewBinding(
		key.WithKeys("K"),
		key.WithHelp("K", "scroll comments up"),
	),
	Fold: key.NewBinding(
		key.WithKeys("z"),
		key.WithHelp("z", "expand / fold"),
	),
	FoldAll: key.NewBinding(
		key.WithKeys("Z"),
		key.WithHelp("Z", "expand / fold everything beneath"),
	),
	SaveCheckboxes: key.NewBinding(
		key.WithKeys(checkboxSaveKey),
		key.WithHelp(checkboxSaveKey, "save checkboxes to ADO"),
	),
	Undo: key.NewBinding(
		key.WithKeys(undoKey),
		key.WithHelp(undoKey, "undo"),
	),
	Redo: key.NewBinding(
		key.WithKeys(redoKey),
		key.WithHelp(redoKey, "redo"),
	),
	VisualMode: key.NewBinding(
		key.WithKeys(visualModeKey),
		key.WithHelp(visualModeKey, "select multiple"),
	),
	WikiFavorite: key.NewBinding(
		key.WithKeys("f"),
		key.WithHelp("f", "toggle favorite page"),
	),
	WikiFavorites: key.NewBinding(
		key.WithKeys("F"),
		key.WithHelp("F", "favorite pages"),
	),
}
