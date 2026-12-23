package ui

import (
	"testing"

	"github.com/jaforsgren/cmdban/internal/applog"
)

func TestStatusClearOnlyClearsTheLatestMessage(t *testing.T) {
	m := newTestModel(t)
	m.setStatus("first")
	stale := statusClearMsg{generation: m.statusGeneration}
	m.setStatus("second")

	updated, _ := m.Update(stale)
	m = updated.(Model)
	if m.message != "second" {
		t.Fatalf("message = %q, want the newer message kept", m.message)
	}

	updated, _ = m.Update(statusClearMsg{generation: m.statusGeneration})
	if got := updated.(Model).message; got != "" {
		t.Fatalf("message = %q, want it cleared", got)
	}
}

func TestSetErrorShowsAndLogsTheError(t *testing.T) {
	m := newTestModel(t)
	if cmd := m.setError("Error saving config", errBoom); cmd == nil {
		t.Fatal("expected a clear command")
	}

	if m.message != "Error saving config: "+errBoom.Error() {
		t.Fatalf("message = %q", m.message)
	}
	entries := m.logs.GetLogs()
	if len(entries) != 1 || entries[0].Level != applog.LevelError {
		t.Fatalf("logs = %+v, want one error entry", entries)
	}
}
