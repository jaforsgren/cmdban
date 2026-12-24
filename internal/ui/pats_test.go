package ui

import (
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/pat"
)

func patManagerModel(t *testing.T, entries ...pat.Entry) Model {
	t.Helper()
	m := newTestModel(t)
	for _, entry := range entries {
		m.patStore.Upsert(entry)
	}
	got, _ := handlePATsCommand(m, nil)
	return got.(Model)
}

func submitText(t *testing.T, m Model, value string) Model {
	t.Helper()
	m.textInput.SetValue(value)
	got, _ := m.Update(tea.KeyMsg{Type: tea.KeyEnter})
	return got.(Model)
}

func TestPATManagerAddsAPATAndSavesIt(t *testing.T) {
	m := patManagerModel(t)

	m = pressKey(t, m, pat.KeyAdd)
	m = submitText(t, m, "work")
	m = submitText(t, m, "secret")

	if token, ok := m.patStore.Token("work"); !ok || token != "secret" {
		t.Fatalf("Token(work) = %q, %v", token, ok)
	}
	if m.message != pat.AddedMessage("work") || m.state != ViewPATManager {
		t.Errorf("message = %q, state = %v", m.message, m.state)
	}
	saved, err := pat.Load(m.patStore.Path(), nil)
	if err != nil || len(saved.PATs) != 1 {
		t.Errorf("saved = %+v, err = %v", saved, err)
	}
}

func TestPATManagerEditReplacesTheSelectedToken(t *testing.T) {
	m := patManagerModel(t, pat.Entry{Name: "work", Token: "old"})

	m = pressKey(t, m, pat.KeyEdit)
	m = submitText(t, m, "new")

	if token, _ := m.patStore.Token("work"); token != "new" || len(m.patStore.PATs) != 1 {
		t.Fatalf("PATs = %+v, want the token replaced", m.patStore.PATs)
	}
	if m.message != pat.UpdatedMessage("work") {
		t.Errorf("message = %q", m.message)
	}
}

func TestPATManagerRevealsAndDeletes(t *testing.T) {
	m := patManagerModel(t, pat.Entry{Name: "work", Token: "abcdefghijklmnop"})
	if strings.Contains(m.renderPATManager(), "abcdefghijklmnop") {
		t.Fatal("token shown before reveal")
	}

	m = pressKey(t, m, pat.KeyReveal)
	if !strings.Contains(m.renderPATManager(), "abcdefghijklmnop") {
		t.Fatal("token hidden after reveal")
	}

	m = pressKey(t, m, pat.KeyDelete)
	if len(m.patStore.PATs) != 0 || m.message != pat.DeletedMessage("work") {
		t.Errorf("PATs = %+v, message = %q", m.patStore.PATs, m.message)
	}
	if !strings.Contains(m.renderPATManager(), pat.EmptyMessage) {
		t.Error("empty manager lacks the empty message")
	}
}
