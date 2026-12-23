package applog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var errBoom = errors.New("boom")

func TestBufferKeepsEntriesOldestFirstWithLevels(t *testing.T) {
	b := NewBuffer()
	b.Log("first %d", 1)
	b.LogError("save", "config.yaml", errBoom)

	entries := b.GetLogs()
	if len(entries) != 2 {
		t.Fatalf("len(entries) = %d, want 2", len(entries))
	}
	if entries[0].Message != "first 1" || entries[0].Level != LevelInfo {
		t.Fatalf("entries[0] = %+v", entries[0])
	}
	if entries[1].Message != "save: config.yaml - boom" || entries[1].Level != LevelError {
		t.Fatalf("entries[1] = %+v", entries[1])
	}
}

func TestLogErrorWithoutPathOmitsIt(t *testing.T) {
	b := NewBuffer()
	b.LogError("sync", "", errBoom)

	if got := b.GetLogs()[0].Message; got != "sync: boom" {
		t.Fatalf("message = %q, want %q", got, "sync: boom")
	}
}

func TestBufferDropsOldestBeyondCapacity(t *testing.T) {
	b := NewBuffer()
	for i := 0; i < ringCapacity+10; i++ {
		b.Log("entry %d", i)
	}

	entries := b.GetLogs()
	if len(entries) != ringCapacity {
		t.Fatalf("len(entries) = %d, want %d", len(entries), ringCapacity)
	}
	if entries[0].Message != "entry 10" {
		t.Fatalf("oldest entry = %q, want entry 10", entries[0].Message)
	}
}

func TestBufferClear(t *testing.T) {
	b := NewBuffer()
	b.LogError("op", "", errBoom)
	b.Clear()

	if got := len(b.GetLogs()); got != 0 {
		t.Fatalf("len(entries) after clear = %d, want 0", got)
	}
}

func TestInitMirrorsEntriesToTheFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cmdban.log")
	b := NewBuffer()
	if err := b.Init(path); err != nil {
		t.Fatalf("Init: %v", err)
	}
	b.Log("hello")
	b.LogError("save", "", errBoom)
	if err := b.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	content := string(data)
	if !strings.Contains(content, "[INFO] hello") || !strings.Contains(content, "[ERROR] save: boom") {
		t.Fatalf("log file = %q", content)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != logFilePerms {
		t.Errorf("log file perms = %o, want %o", perm, logFilePerms)
	}
}

func TestInitWithEmptyPathKeepsMemoryOnly(t *testing.T) {
	b := NewBuffer()
	if err := b.Init(""); err != nil {
		t.Fatalf("Init: %v", err)
	}
	b.Log("kept")
	if len(b.GetLogs()) != 1 {
		t.Fatal("expected the entry in memory")
	}
}
