package ui

// ViewState is the screen being shown.
type ViewState int

const (
	ViewBoard ViewState = iota
	ViewTask
	ViewFocus
	ViewVisual
	ViewHelp
	ViewBoardSelector
	ViewPATManager
	ViewADOSetup
	ViewLogs
	ViewComments
	ViewMoveBoard
	ViewPRPicker
	ViewWiki
	ViewWikiPage
	ViewWikiPicker
)

// inputMode is what is typed into the prompt under the current view, if anything; while one is
// active it gets every key before the view does.
type inputMode int

const (
	inputNone inputMode = iota
	inputText
	inputCommand
	inputConfirm
	inputTag
	inputSearch
)

func (m Model) isInInputMode() bool {
	return m.input != inputNone
}

// isInView reports that view is shown and has the keys, with no prompt open over it.
func (m Model) isInView(view ViewState) bool {
	return m.state == view && !m.isInInputMode()
}

// setView shows view and closes any prompt.
func (m *Model) setView(view ViewState) {
	m.state = view
	m.input = inputNone
}

// closeInput closes the prompt, leaving the view it was opened over.
func (m *Model) closeInput() {
	m.input = inputNone
}
