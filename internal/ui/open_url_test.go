package ui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

func stubBrowser(t *testing.T) *[]string {
	t.Helper()
	var opened []string
	original := openInBrowser
	openInBrowser = func(url string) error {
		opened = append(opened, url)
		return nil
	}
	t.Cleanup(func() { openInBrowser = original })
	return &opened
}

func TestShiftOOnADOBoardOpensBoardPage(t *testing.T) {
	opened := stubBrowser(t)
	cfg := adoTestConfig()
	cfg.Boards[1].AzureDevOps.AssignedToMe = true
	m := adoTestModel(cfg)

	m.Update(keyMsgFor(keyOpenLocation))

	want := "https://dev.azure.com/org/proj/_boards/board/t/team/Stories?System.AssignedTo=%40me"
	if len(*opened) != 1 || (*opened)[0] != want {
		t.Fatalf("opened %v, want [%s]", *opened, want)
	}
}

func TestCtrlOOnLocalBoardOpensTaskURL(t *testing.T) {
	opened := stubBrowser(t)
	m := NewModel(&config.Config{})
	m.board.AddTask(&task.Task{ID: "1", Title: "local", Status: m.board.Lanes[0], Description: "see https://example.com/doc"})

	m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})

	if len(*opened) != 1 || (*opened)[0] != "https://example.com/doc" {
		t.Fatalf("opened %v, want the task's URL", *opened)
	}
}

func TestShiftOOnLocalBoardShowsMessage(t *testing.T) {
	opened := stubBrowser(t)
	m := NewModel(&config.Config{})

	got, _ := m.Update(keyMsgFor(keyOpenLocation))

	if len(*opened) != 0 || got.(Model).message == "" {
		t.Fatalf("opened %v, message = %q; want nothing opened and an explanation", *opened, got.(Model).message)
	}
}

func TestCtrlOOpensSelectedADOCard(t *testing.T) {
	for _, mode := range []Mode{ModeNormal, ModeFocus, ModeView} {
		opened := stubBrowser(t)
		m := adoTestModel(adoTestConfig())
		m.mode = mode

		got, _ := m.Update(tea.KeyMsg{Type: tea.KeyCtrlO})

		want := "https://dev.azure.com/org/proj/_workitems/edit/1"
		if len(*opened) != 1 || (*opened)[0] != want {
			t.Fatalf("mode %v: opened %v, want [%s]", mode, *opened, want)
		}
		if got.(Model).message != "Opened "+want {
			t.Fatalf("mode %v: message = %q", mode, got.(Model).message)
		}
	}
}

func stubClipboard(t *testing.T) *[]string {
	t.Helper()
	var copied []string
	original := writeClipboard
	writeClipboard = func(text string) error {
		copied = append(copied, text)
		return nil
	}
	t.Cleanup(func() { writeClipboard = original })
	return &copied
}

func TestYPCopiesSelectedADOCardURL(t *testing.T) {
	for _, mode := range []Mode{ModeNormal, ModeFocus, ModeView} {
		copied := stubClipboard(t)
		m := adoTestModel(adoTestConfig())
		m.mode = mode

		got, _ := m.Update(keyMsgFor("y"))
		got, _ = got.(Model).Update(keyMsgFor("p"))

		want := "https://dev.azure.com/org/proj/_workitems/edit/1"
		if len(*copied) != 1 || (*copied)[0] != want {
			t.Fatalf("mode %v: copied %v, want [%s]", mode, *copied, want)
		}
		if got.(Model).message != "Copied "+want {
			t.Fatalf("mode %v: message = %q", mode, got.(Model).message)
		}
	}
}

func TestYFollowedByOtherKeyDoesNotCopy(t *testing.T) {
	copied := stubClipboard(t)
	m := adoTestModel(adoTestConfig())

	got, _ := m.Update(keyMsgFor("y"))
	got, _ = got.(Model).Update(keyMsgFor("j"))
	got.(Model).Update(keyMsgFor("p"))

	if len(*copied) != 0 {
		t.Fatalf("copied %v, want nothing", *copied)
	}
}
