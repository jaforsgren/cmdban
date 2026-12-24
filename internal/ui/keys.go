package ui

import "github.com/charmbracelet/bubbles/key"

// Shared keys: the same key means the same thing in every app (cmdban, LGTMFaster, postOffice).
const (
	keyQuit           = "q" // back; quits only from the board
	keyInterrupt      = "ctrl+c"
	keyBack           = "esc"
	keyHelp           = "?"
	keyOpenBrowser    = "ctrl+o"
	keyOpenEditor     = "ctrl+g"
	keyToggleTopBar   = "T"
	keyRefresh        = "r"
	keyAutoRefresh    = "R"
	keyToggleSidePane = "tab"
	keyFilter         = "/"
	keyYank           = "y"
	keyTop            = "g"
	keyBottom         = "G"
	keyHalfPageUp     = "ctrl+u"
	keyHalfPageDown   = "ctrl+d"
	keyCommandMode    = ":"
	keyColorPrefix    = "C"
)

// cmdban's own keys.
const (
	keyOpenReadOnly  = "o"
	keyComplete      = "tab"
	keyOpenLocation  = "O"
	keyEnter         = "enter"
	keyUp            = "up"
	keyUpVim         = "k"
	keyDown          = "down"
	keyDownVim       = "j"
	keyLeft          = "left"
	keyLeftVim       = "h"
	keyRight         = "right"
	keyRightVim      = "l"
	keyMoveLeft      = "H"
	keyMoveLeftAlt   = "shift+left"
	keyMoveRight     = "L"
	keyMoveRightAlt  = "shift+right"
	keyOrderUp       = "ctrl+k"
	keyOrderUpAlt    = "shift+up"
	keyOrderDown     = "ctrl+j"
	keyOrderDownAlt  = "shift+down"
	keyNew           = "a"
	keyNewBug        = "b"
	keyEdit          = "e"
	keyEditAlt       = "i"
	keyDelete        = "x"
	keyToggleDone    = "d"
	keyMark          = "m"
	keyTag           = "t"
	keyYankTitle     = "Y"
	keyComments      = "c"
	keyBoards        = "ctrl+b"
	keyNextBoard     = "ctrl+n"
	keyMoveToBoard   = "ctrl+m"
	keyMinimizeLane  = "."
	keyToggleLanes   = "v"
	keyUnassigned    = "U"
	keyLinkPR        = "l"
	keyCommentsDown  = "J"
	keyCommentsUp    = "K"
	keyFold          = "z"
	keyFoldAll       = "Z"
	keyWikiFavorite  = "f"
	keyWikiFavorites = "F"
)

// KeyMap holds the keys of the views that still match keys themselves (help, wiki, prompts);
// the board, focus and task view go through the CommandRegistry.
type KeyMap struct {
	Up            key.Binding
	Down          key.Binding
	Left          key.Binding
	Right         key.Binding
	Top           key.Binding
	Bottom        key.Binding
	HalfUp        key.Binding
	HalfDown      key.Binding
	Enter         key.Binding
	Escape        key.Binding
	Help          key.Binding
	Quit          key.Binding
	Refresh       key.Binding
	AutoRefresh   key.Binding
	OpenEditor    key.Binding
	OpenURL       key.Binding
	MarkdownView  key.Binding
	Focus         key.Binding
	ToggleTopBar  key.Binding
	New           key.Binding
	Delete        key.Binding
	Fold          key.Binding
	FoldAll       key.Binding
	WikiFavorite  key.Binding
	WikiFavorites key.Binding
}

var DefaultKeyMap = KeyMap{
	Up:            key.NewBinding(key.WithKeys(keyUpVim, keyUp)),
	Down:          key.NewBinding(key.WithKeys(keyDownVim, keyDown)),
	Left:          key.NewBinding(key.WithKeys(keyLeftVim, keyLeft)),
	Right:         key.NewBinding(key.WithKeys(keyRightVim, keyRight)),
	Top:           key.NewBinding(key.WithKeys(keyTop)),
	Bottom:        key.NewBinding(key.WithKeys(keyBottom)),
	HalfUp:        key.NewBinding(key.WithKeys(keyHalfPageUp)),
	HalfDown:      key.NewBinding(key.WithKeys(keyHalfPageDown)),
	Enter:         key.NewBinding(key.WithKeys(keyEnter)),
	Escape:        key.NewBinding(key.WithKeys(keyBack)),
	Help:          key.NewBinding(key.WithKeys(keyHelp)),
	Quit:          key.NewBinding(key.WithKeys(keyQuit)),
	Refresh:       key.NewBinding(key.WithKeys(keyRefresh)),
	AutoRefresh:   key.NewBinding(key.WithKeys(keyAutoRefresh)),
	OpenEditor:    key.NewBinding(key.WithKeys(keyOpenEditor)),
	OpenURL:       key.NewBinding(key.WithKeys(keyOpenBrowser)),
	MarkdownView:  key.NewBinding(key.WithKeys(keyOpenReadOnly)),
	Focus:         key.NewBinding(key.WithKeys(keyToggleSidePane)),
	ToggleTopBar:  key.NewBinding(key.WithKeys(keyToggleTopBar)),
	New:           key.NewBinding(key.WithKeys(keyNew)),
	Delete:        key.NewBinding(key.WithKeys(keyDelete)),
	Fold:          key.NewBinding(key.WithKeys(keyFold)),
	FoldAll:       key.NewBinding(key.WithKeys(keyFoldAll)),
	WikiFavorite:  key.NewBinding(key.WithKeys(keyWikiFavorite)),
	WikiFavorites: key.NewBinding(key.WithKeys(keyWikiFavorites)),
}
