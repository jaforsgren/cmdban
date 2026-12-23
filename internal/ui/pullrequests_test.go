package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

func testPRSummary() azuredevops.PullRequestSummary {
	return azuredevops.PullRequestSummary{
		ID: 3261, Title: "fix: login", Status: "completed", URL: "https://example/pr/3261",
		Description: "## Problem\n\nLogin was optional.", Approvals: 1, CommentCount: 2,
		Pipelines: []azuredevops.PipelineRun{{Name: "CI", Number: "0.10.6", Status: "completed", Result: "succeeded", URL: "https://example/build/1"}},
	}
}

func taskViewModel(t *testing.T) Model {
	t.Helper()
	m := adoTestModel(t, adoTestConfig())
	m.mode = ModeView
	return m
}

func TestTabLoadsLinkedPRsAndComments(t *testing.T) {
	got, cmd := taskViewModel(t).Update(tea.KeyMsg{Type: tea.KeyTab})
	m := got.(Model)

	if cmd == nil || !m.linkedPRsLoading || !m.commentsLoading {
		t.Fatalf("cmd = %v, prs loading %v, comments loading %v; want both loading", cmd, m.linkedPRsLoading, m.commentsLoading)
	}
	if m.linkedPRsWorkItemID != m.selectedTask().ADOItemID {
		t.Fatalf("linkedPRsWorkItemID = %d, want the selected task", m.linkedPRsWorkItemID)
	}
}

func TestLinkedPRsLoadedForOtherWorkItemIsIgnored(t *testing.T) {
	got, _ := taskViewModel(t).Update(tea.KeyMsg{Type: tea.KeyTab})
	m := got.(Model)

	got, _ = m.Update(linkedPRsLoadedMsg{workItemID: m.linkedPRsWorkItemID + 1, prs: []azuredevops.PullRequestSummary{testPRSummary()}})

	if m = got.(Model); !m.linkedPRsLoading || len(m.linkedPRs) != 0 {
		t.Fatalf("stale PRs applied: loading %v, %d PRs", m.linkedPRsLoading, len(m.linkedPRs))
	}
}

func TestSidePaneShowsPRSummaryAndFillsHeight(t *testing.T) {
	got, _ := taskViewModel(t).Update(tea.KeyMsg{Type: tea.KeyTab})
	m := got.(Model)
	got, _ = m.Update(linkedPRsLoadedMsg{workItemID: m.linkedPRsWorkItemID, prs: []azuredevops.PullRequestSummary{testPRSummary()}})
	m = got.(Model)

	view := m.View()
	for _, want := range []string{"#3261 fix: login", "approved ×1", "💬 2", "https://example/pr/3261", "Login was optional.", "CI 0.10.6", "succeeded", "Comments ("} {
		if !strings.Contains(view, want) {
			t.Errorf("side pane missing %q", want)
		}
	}
	if got := lipgloss.Height(view); got != testHeight {
		t.Fatalf("View() height = %d, want %d", got, testHeight)
	}
}

func TestPullRequestStatusLineShowsRejectionsAndDraft(t *testing.T) {
	line := pullRequestStatusLine(azuredevops.PullRequestSummary{Status: "active", IsDraft: true, Rejections: 1})

	for _, want := range []string{"draft", "not approved", "rejected ×1"} {
		if !strings.Contains(line, want) {
			t.Errorf("status line %q missing %q", line, want)
		}
	}
}

func TestLinkKeyOpensPickerForADOTask(t *testing.T) {
	m := pressKey(t, taskViewModel(t), "l")

	if m.mode != ModePRPicker || !m.prPicker.loading || m.prPicker.workItemID != 1 {
		t.Fatalf("mode = %v, picker = %+v; want a loading picker for #1", m.mode, m.prPicker)
	}
}

func TestLinkKeyOnLocalTaskShowsMessage(t *testing.T) {
	m := newTestModel(t, withConfig(&config.Config{CurrentBoard: "local", Boards: []config.Board{{Name: "local"}}}))
	m.board.AddTask(&task.Task{ID: "1", Title: "local", Status: task.StatusToday})
	m.mode = ModeView

	m = pressKey(t, m, "l")

	if m.mode != ModeView || m.message == "" {
		t.Fatalf("mode = %v, message = %q; want to stay in the view with an explanation", m.mode, m.message)
	}
}

func pickerWithPRs(t *testing.T) Model {
	t.Helper()
	m := pressKey(t, taskViewModel(t), "l")
	got, _ := m.Update(myPRsLoadedMsg{workItemID: m.prPicker.workItemID, prs: []azuredevops.LinkablePullRequest{
		{Ref: azuredevops.PullRequestRef{ID: 30}, Title: "newest"},
		{Ref: azuredevops.PullRequestRef{ID: 20}, Title: "older"},
	}})
	return got.(Model)
}

func TestPRPickerNavigatesAndLinksSelection(t *testing.T) {
	m := pressKey(t, pickerWithPRs(t), "k")
	if m.prPicker.index != 1 {
		t.Fatalf("index = %d after k, want wrap to 1", m.prPicker.index)
	}

	got, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	m = got.(Model)

	if cmd == nil || m.mode != ModeView || !strings.Contains(m.message, "#20") {
		t.Fatalf("cmd = %v, mode = %v, message = %q; want PR #20 being linked", cmd, m.mode, m.message)
	}
}

func TestPRPickerEscapeReturnsToTaskView(t *testing.T) {
	m := pressKey(t, pickerWithPRs(t), "q")

	if m.mode != ModeView {
		t.Fatalf("mode = %v, want ModeView", m.mode)
	}
}

func TestPRPickerEnterWhileLoadingDoesNothing(t *testing.T) {
	m := pressKey(t, taskViewModel(t), "l")

	got, cmd := m.Update(tea.KeyMsg{Type: tea.KeyEnter})

	if cmd != nil || got.(Model).mode != ModePRPicker {
		t.Fatal("enter while loading should be ignored")
	}
}

func TestPRLinkedReloadsOpenSidePane(t *testing.T) {
	got, _ := taskViewModel(t).Update(tea.KeyMsg{Type: tea.KeyTab})
	m := got.(Model)
	got, _ = m.Update(linkedPRsLoadedMsg{workItemID: m.linkedPRsWorkItemID})
	m = got.(Model)

	got, cmd := m.Update(prLinkedMsg{workItemID: m.linkedPRsWorkItemID, prID: 20})
	m = got.(Model)

	if cmd == nil || !m.linkedPRsLoading || !strings.Contains(m.message, "#20") {
		t.Fatalf("cmd = %v, loading = %v, message = %q; want PRs reloading", cmd, m.linkedPRsLoading, m.message)
	}
}

func TestFormatPRLinksListsRepositoryLinksUnderCardTitle(t *testing.T) {
	got := formatPRLinks("Fix login", []azuredevops.PullRequestLink{
		{Repository: "api", URL: "https://example/api/pullrequest/1"},
		{Repository: "web", URL: "https://example/web/pullrequest/2"},
	})

	want := "Fix login\napi: https://example/api/pullrequest/1\nweb: https://example/web/pullrequest/2"
	if got != want {
		t.Fatalf("formatPRLinks() = %q, want %q", got, want)
	}
}

func TestYRFetchesLinkedPRLinksForADOCard(t *testing.T) {
	for _, mode := range []Mode{ModeNormal, ModeFocus, ModeView} {
		m := adoTestModel(t, adoTestConfig())
		m.mode = mode

		got, _ := m.Update(keyMsgFor("y"))
		got, cmd := got.(Model).Update(keyMsgFor("r"))

		if cmd == nil || got.(Model).message != "Fetching linked PRs..." {
			t.Fatalf("mode %v: cmd = %v, message = %q; want a fetch", mode, cmd, got.(Model).message)
		}
	}
}

func TestYROnLocalTaskShowsMessage(t *testing.T) {
	m := newTestModel(t, withConfig(&config.Config{CurrentBoard: "local", Boards: []config.Board{{Name: "local"}}}))
	m.board.AddTask(&task.Task{ID: "1", Title: "local", Status: task.StatusToday})

	m = pressKey(t, m, "y")
	got, cmd := m.Update(keyMsgFor("r"))

	if !isStatusOnly(cmd) || got.(Model).message != "Only Azure DevOps work items have linked PRs" {
		t.Fatalf("cmd = %v, message = %q; want no fetch and an explanation", cmd, got.(Model).message)
	}
}

func TestPRLinksLoadedCopiesFormattedLinks(t *testing.T) {
	copied := stubClipboard(t)
	links := []azuredevops.PullRequestLink{{Repository: "api", URL: "https://example/api/pullrequest/1"}}

	got, _ := adoTestModel(t, adoTestConfig()).Update(prLinksLoadedMsg{cardTitle: "Fix login", links: links})

	if len(*copied) != 1 || (*copied)[0] != formatPRLinks("Fix login", links) {
		t.Fatalf("copied %v, want the formatted links", *copied)
	}
	if got.(Model).message != "Copied 1 linked PRs" {
		t.Fatalf("message = %q", got.(Model).message)
	}
}

func TestPRLinksLoadedWithoutPRsCopiesNothing(t *testing.T) {
	copied := stubClipboard(t)

	got, _ := adoTestModel(t, adoTestConfig()).Update(prLinksLoadedMsg{cardTitle: "Fix login"})

	if len(*copied) != 0 || got.(Model).message != "No PRs linked to this work item" {
		t.Fatalf("copied %v, message = %q; want nothing copied and an explanation", *copied, got.(Model).message)
	}
}
