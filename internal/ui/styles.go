package ui

import "github.com/charmbracelet/lipgloss"

// Semantic colours share their names with LGTMFaster and postOffice; the values are cmdban's.
var (
	ColorAccent   = lipgloss.Color("#db6a39")
	ColorFocus    = lipgloss.Color("#db6a39")
	ColorWindow   = lipgloss.Color("#3C3C3C")
	ColorPopup    = lipgloss.Color("#db6a39")
	ColorSuccess  = lipgloss.Color("#38b555")
	ColorWarning  = lipgloss.Color("#ff4400")
	ColorError    = lipgloss.Color("#ff4400")
	ColorInfo     = lipgloss.Color("#c3e7e8")
	ColorMuted    = lipgloss.Color("#626262")
	ColorBorder   = lipgloss.Color("#3C3C3C")
	ColorSelected = lipgloss.Color("#db6a39")
	ColorText     = lipgloss.Color("#FFFFFF")
)

// cmdban's own colours.
var (
	// ColorSelectedMeta keeps card metadata readable on the ColorSelected highlight.
	ColorSelectedMeta = lipgloss.Color("#f5d6c6")
	// ColorSelectedDim is done or marked text on the ColorSelected highlight.
	ColorSelectedDim    = lipgloss.Color("#AAAAAA")
	ColorHelpText       = lipgloss.Color("252")
	ColorTopBarValue    = lipgloss.Color("15")
	ColorAutoRefreshOn  = lipgloss.Color("#a05a5a")
	ColorMarkdownAccent = lipgloss.Color("#aa4466")

	ColorTypeUserStory = lipgloss.Color("#6c9bd2")
	ColorTypeBug       = lipgloss.Color("#c96a6a")
	ColorTypeTask      = lipgloss.Color("#c9b46a")
	ColorTypeFeature   = lipgloss.Color("#a58bd0")
	ColorTypeEpic      = lipgloss.Color("#d09a6a")

	// tagBarPalette colours the bar grouping cards that share a tag.
	tagBarPalette = []lipgloss.Color{
		lipgloss.Color("#db6a39"),
		lipgloss.Color("#38b555"),
		lipgloss.Color("#4a9eda"),
		lipgloss.Color("#c39bd3"),
		lipgloss.Color("#e6c229"),
	}
)

var (
	ErrorStyle   = lipgloss.NewStyle().Foreground(ColorError)
	SuccessStyle = lipgloss.NewStyle().Foreground(ColorSuccess)
	WarningStyle = lipgloss.NewStyle().Foreground(ColorWarning)
	InfoStyle    = lipgloss.NewStyle().Foreground(ColorInfo)
	MutedStyle   = lipgloss.NewStyle().Foreground(ColorMuted)
)

var (
	LaneHeaderStyle = lipgloss.NewStyle().
			Bold(true).
			Padding(0, 1).
			MarginBottom(1)

	ActiveLaneHeaderStyle = LaneHeaderStyle.
				Foreground(ColorText).
				Background(ColorSelected)

	InactiveLaneHeaderStyle = LaneHeaderStyle.
				Foreground(ColorMuted)

	TaskStyle = lipgloss.NewStyle().
			Padding(0, 1).
			MarginBottom(0)

	SelectedTaskStyle = TaskStyle.
				Foreground(ColorText).
				Background(ColorSelected)

	DoneTaskStyle = TaskStyle.
			Foreground(ColorMuted)

	SelectedDoneTaskStyle = TaskStyle.
				Foreground(ColorSelectedDim).
				Background(ColorSelected)

	// SelectedRowStyle highlights the cursor row in the pickers and switchers.
	SelectedRowStyle = lipgloss.NewStyle().
				Foreground(ColorText).
				Background(ColorSelected).
				Bold(true)

	LaneStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorWindow).
			Padding(0, 1)

	ActiveLaneStyle = LaneStyle.
			BorderForeground(ColorFocus)

	StatusBarStyle = lipgloss.NewStyle().
			Foreground(ColorMuted).
			Padding(0, 1)

	InputStyle = lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(ColorPopup).
			Padding(0, 1)

	DialogStyle = lipgloss.NewStyle().
			Border(lipgloss.DoubleBorder()).
			BorderForeground(ColorPopup).
			Padding(1, 2)
)

func GetLaneWidth(termWidth, numLanes int) int {
	padding := 4
	totalPadding := padding * numLanes
	return (termWidth - totalPadding) / numLanes
}
