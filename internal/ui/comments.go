package ui

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"

	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/task"
)

const (
	commentsPaneBorderRows  = 2
	commentsPaneBorderCols  = 2
	commentsPanePaddingCols = 2
	commentsHeadingRows     = 2 // heading and the blank line under it
	commentBodyIndent       = "  "
	// commentsSidePaneShare is the fraction of the terminal width the
	// comments pane takes beside a card's details.
	commentsSidePaneShare = 0.4
)

var (
	commentsPaneStyle = lipgloss.NewStyle().
				Border(lipgloss.RoundedBorder()).
				BorderForeground(BorderColor).
				Padding(0, 1)
	commentsHeadingStyle = lipgloss.NewStyle().Bold(true).Foreground(HighlightColor)
	commentsDimStyle     = lipgloss.NewStyle().Foreground(SubtleColor).Italic(true)
	commentAuthorStyle   = lipgloss.NewStyle().Foreground(HighlightColor).Bold(true)
	commentDateStyle     = lipgloss.NewStyle().Foreground(SubtleColor)
)

// openComments shows the selected work item's comments in their own view;
// closing it returns to the mode it was opened from.
func (m Model) openComments() (tea.Model, tea.Cmd) {
	t := m.selectedTask()
	if t == nil {
		return m, nil
	}
	if !m.config.IsADOBoard() {
		statusCmd := m.setStatus("Comments are only available on Azure DevOps boards")
		return m, statusCmd
	}
	m.commentsReturnMode = m.mode
	m.mode = ModeComments
	return m.startLoadingComments(t)
}

// toggleCommentsPane shows or hides the comments beside a card's details.
func (m Model) toggleCommentsPane() (tea.Model, tea.Cmd) {
	if m.viewCommentsPane {
		m.viewCommentsPane = false
		return m, nil
	}
	t := m.selectedTask()
	if t == nil || t.ADOItemID == 0 {
		statusCmd := m.setStatus("Comments are only available on Azure DevOps boards")
		return m, statusCmd
	}
	m.viewCommentsPane = true
	m, loadComments := m.startLoadingComments(t)
	m, loadPRs := m.startLoadingLinkedPRs(t.ADOItemID)
	return m, tea.Batch(loadComments, loadPRs)
}

func (m Model) startLoadingComments(t *task.Task) (Model, tea.Cmd) {
	m.comments = nil
	m.commentsScroll = 0
	m.commentsLoading = true
	m.commentsTaskTitle = t.Title
	m.commentsWorkItemID = t.ADOItemID
	return m, m.fetchComments(t.ADOItemID)
}

func (m Model) fetchComments(workItemID int) tea.Cmd {
	provider := m.adoProvider()
	return func() tea.Msg {
		comments, err := provider.FetchComments(workItemID)
		if err != nil {
			return errMsg{err}
		}
		return commentsLoadedMsg{workItemID: workItemID, comments: comments}
	}
}

// handleCommentsLoaded drops responses for a work item the user has since
// navigated away from.
func (m Model) handleCommentsLoaded(msg commentsLoadedMsg) (tea.Model, tea.Cmd) {
	if msg.workItemID != m.commentsWorkItemID {
		return m, nil
	}
	m.commentsLoading = false
	m.comments = m.withDisplayedMentions(msg.comments)
	if t := m.findTaskByADOItemID(msg.workItemID); t != nil {
		t.ADOCommentCount = len(msg.comments)
	}
	m.markCommentsRead(msg.workItemID, len(msg.comments))
	return m, nil
}

// withDisplayedMentions names mentioned people instead of showing their ids,
// knowing the organization's users and everyone who commented.
func (m Model) withDisplayedMentions(comments []azuredevops.Comment) []azuredevops.Comment {
	known := slices.Clone(m.mentionUsers.Users(m.adoOrg()))
	for _, c := range comments {
		known = append(known, c.CreatedBy)
	}
	for i := range comments {
		comments[i].Text = azuredevops.DisplayMentions(comments[i].Text, known)
	}
	return comments
}

func (m Model) handleCommentsMode(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	maxScroll := m.maxCommentsScroll(m.width, m.bodyHeight())
	switch msg.String() {
	case "j", "down":
		m.commentsScroll = min(m.commentsScroll+1, maxScroll)
	case "k", "up":
		m.commentsScroll = max(m.commentsScroll-1, 0)
	case "g":
		m.commentsScroll = 0
	case "G":
		m.commentsScroll = maxScroll
	case "a":
		return m.openCommentEditor()
	case "esc", "q":
		m.mode = m.commentsReturnMode
	}
	return m, nil
}

type commentEditorFinishedMsg struct {
	tempDir      string
	commentPath  string
	workItemID   int
	mentionUsers []azuredevops.IdentityRef
	execErr      error
}

type commentAddedMsg struct {
	workItemID int
}

// openCommentEditor loads the people the comment can mention, then opens the
// comment editor.
func (m Model) openCommentEditor() (tea.Model, tea.Cmd) {
	return m.loadMentionUsers(m.commentsWorkItemID)
}

// launchCommentEditor opens an empty markdown file in $EDITOR, with @mention
// completion in Neovim; saving it with content posts the comment, leaving it
// empty discards it.
func (m Model) launchCommentEditor(workItemID int, users []azuredevops.IdentityRef) (tea.Model, tea.Cmd) {
	session, err := newCommentEditorSession(workItemID, users)
	if err != nil {
		statusCmd := m.setError("Error preparing comment editor", err)
		return m, statusCmd
	}

	return m, tea.ExecProcess(session.command(editorName()), func(err error) tea.Msg {
		return commentEditorFinishedMsg{
			tempDir:      session.dir,
			commentPath:  session.commentPath,
			workItemID:   workItemID,
			mentionUsers: users,
			execErr:      err,
		}
	})
}

func (m Model) handleCommentEditorFinished(msg commentEditorFinishedMsg) (tea.Model, tea.Cmd) {
	defer os.RemoveAll(msg.tempDir)

	if msg.execErr != nil {
		statusCmd := m.setError("Editor error", msg.execErr)
		return m, statusCmd
	}
	content, err := os.ReadFile(msg.commentPath)
	if err != nil {
		statusCmd := m.setError("Error reading comment", err)
		return m, statusCmd
	}
	text := strings.TrimSpace(string(content))
	if text == "" {
		statusCmd := m.setStatus("Empty comment; nothing posted")
		return m, statusCmd
	}

	statusCmd := m.setStatus("Posting comment...")
	return m, tea.Batch(statusCmd, m.postComment(msg.workItemID, azuredevops.ResolveMentions(text, msg.mentionUsers)))
}

func (m Model) postComment(workItemID int, text string) tea.Cmd {
	provider := m.adoProvider()
	return func() tea.Msg {
		if err := provider.AddComment(workItemID, text); err != nil {
			return errMsg{err}
		}
		return commentAddedMsg{workItemID: workItemID}
	}
}

// handleCommentAdded reloads the comments so the new one shows up; the
// card's count is refreshed from that reload. If the user has moved on to
// another work item, its count is bumped instead, and the user's own comment
// is marked read.
func (m Model) handleCommentAdded(msg commentAddedMsg) (tea.Model, tea.Cmd) {
	statusCmd := m.setStatus("Comment posted")
	if msg.workItemID != m.commentsWorkItemID {
		if t := m.findTaskByADOItemID(msg.workItemID); t != nil {
			t.ADOCommentCount++
			m.markCommentsRead(t.ADOItemID, t.ADOCommentCount)
		}
		return m, statusCmd
	}
	m.commentsLoading = true
	return m, tea.Batch(statusCmd, m.fetchComments(msg.workItemID))
}

func (m Model) findTaskByADOItemID(workItemID int) *task.Task {
	for _, lane := range m.board.Lanes {
		for _, t := range m.board.Tasks[lane] {
			if t.ADOItemID == workItemID {
				return t
			}
		}
	}
	return nil
}

// scrollCommentsPane scrolls the side pane in the task view by delta lines.
func (m Model) scrollCommentsPane(delta int) (tea.Model, tea.Cmd) {
	if !m.viewCommentsPane {
		return m, nil
	}
	maxScroll := m.maxCommentsScroll(m.commentsSidePaneWidth(), m.sidePaneCommentsHeight())
	m.commentsScroll = min(max(m.commentsScroll+delta, 0), maxScroll)
	return m, nil
}

func (m Model) renderComments() string {
	return m.renderCommentsPane(m.width, m.bodyHeight())
}

// renderCommentsPane renders the loaded comments in a bordered box of the
// given outer size, scrolled by commentsScroll lines.
func (m Model) renderCommentsPane(width, height int) string {
	visibleRows := commentsVisibleRows(height)
	lines := m.commentLines(commentsTextWidth(width))
	start := min(m.commentsScroll, max(len(lines)-visibleRows, 0))
	end := min(start+visibleRows, len(lines))

	heading := commentsHeadingStyle.Render(fmt.Sprintf("Comments (%d) — %s", len(m.comments), m.commentsTaskTitle))
	body := strings.Join(lines[start:end], "\n")
	return commentsPaneStyle.
		Width(width - commentsPaneBorderCols).
		Height(height - commentsPaneBorderRows).
		Render(truncateLine(heading, commentsTextWidth(width)) + "\n\n" + body)
}

func commentsVisibleRows(height int) int {
	return max(height-commentsPaneBorderRows-commentsHeadingRows, 1)
}

func commentsTextWidth(width int) int {
	return max(width-commentsPaneBorderCols-commentsPanePaddingCols, 1)
}

func (m Model) maxCommentsScroll(width, height int) int {
	return max(len(m.commentLines(commentsTextWidth(width)))-commentsVisibleRows(height), 0)
}

// commentLines renders every comment oldest-first, wrapped to width, with a
// blank line between comments.
func (m Model) commentLines(width int) []string {
	switch {
	case m.commentsLoading:
		return []string{commentsDimStyle.Render("Loading comments...")}
	case len(m.comments) == 0:
		return []string{commentsDimStyle.Render("No comments yet.")}
	}

	var lines []string
	bodyStyle := lipgloss.NewStyle().Width(max(width-len(commentBodyIndent), 1))
	for i, c := range m.comments {
		if i > 0 {
			lines = append(lines, "")
		}
		header := commentAuthorStyle.Render(c.CreatedBy.DisplayName) + "  " + commentDateStyle.Render(formatCommentDate(c.CreatedDate))
		lines = append(lines, truncateLine(header, width))
		for line := range strings.SplitSeq(bodyStyle.Render(strings.TrimSpace(c.Text)), "\n") {
			lines = append(lines, commentBodyIndent+line)
		}
	}
	return lines
}

func (m Model) commentsSidePaneWidth() int {
	return int(float64(m.width) * commentsSidePaneShare)
}

func truncateLine(s string, width int) string {
	return ansi.Truncate(s, width, "…")
}

func formatCommentDate(raw string) string {
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return raw
	}
	return t.Local().Format("2006-01-02 15:04")
}
