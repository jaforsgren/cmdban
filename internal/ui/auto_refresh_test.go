package ui

import (
	"strings"
	"testing"

	"github.com/jaforsgren/cmdban/internal/ui/kit"
)

func TestAutoRefreshIsOffByDefaultAndRToggles(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	if m.config.AutoRefreshEnabled {
		t.Fatal("autoRefresh = true by default, want false")
	}

	got, cmd := m.Update(keyMsgFor("R"))
	m = got.(Model)
	if !m.config.AutoRefreshEnabled || cmd == nil {
		t.Fatalf("autoRefresh = %v, cmd = %v after R; want on with a tick scheduled", m.config.AutoRefreshEnabled, cmd)
	}

	m = pressKey(t, m, "R")
	if m.config.AutoRefreshEnabled {
		t.Fatal("autoRefresh = true after second R, want off")
	}
}

func TestAutoRefreshTickSyncsOnlyForCurrentLoop(t *testing.T) {
	m := pressKey(t, adoTestModel(t, adoTestConfig()), "R")

	if _, cmd := m.Update(kit.AutoRefreshTickMsg{Generation: m.autoRefreshGeneration}); cmd == nil {
		t.Fatal("current tick returned no command, want a sync and the next tick")
	}
	if _, cmd := m.Update(kit.AutoRefreshTickMsg{Generation: m.autoRefreshGeneration - 1}); cmd != nil {
		t.Fatal("stale tick returned a command, want it dropped")
	}

	m = pressKey(t, m, "R")
	if _, cmd := m.Update(kit.AutoRefreshTickMsg{Generation: m.autoRefreshGeneration}); cmd != nil {
		t.Fatal("tick after turning auto-refresh off returned a command, want none")
	}
}

func TestSyncedLineMarksAutoRefresh(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	if strings.Contains(m.syncedLine(), kit.AutoRefreshLabel) {
		t.Fatal("synced line mentions auto-refresh while off")
	}

	m.config.AutoRefreshEnabled = true
	line := m.syncedLine()
	want := kit.AutoRefreshLabel + ": " + kit.AutoRefreshState(true, m.config.AutoRefreshInterval())
	if !strings.Contains(line, "Synced:") || !strings.Contains(line, want) {
		t.Fatalf("synced line = %q, want it marked %q", line, want)
	}
	if !strings.Contains(m.renderTopBar(), want) {
		t.Fatal("topbar does not show the auto-refresh marker")
	}
}

func TestBackgroundSyncKeepsFooterMessage(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())
	m.message = "Linked PR #20"

	got, _ := m.Update(tasksLoadedMsg{board: m.config.CurrentBoard, background: true})
	if got.(Model).message != "Linked PR #20" {
		t.Fatalf("message = %q after background sync, want it kept", got.(Model).message)
	}

	got, _ = m.Update(tasksLoadedMsg{board: m.config.CurrentBoard})
	if got.(Model).message != "" {
		t.Fatalf("message = %q after a manual sync, want it cleared", got.(Model).message)
	}
}
