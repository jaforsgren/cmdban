package applog

import (
	"io"
	"sync"
	"time"
)

// Level, LogEntry and the capacity match LGTMFaster's and postOffice's internal/logger, so the
// :logs view reads the same in every app.
type Level int

const (
	LevelInfo Level = iota
	LevelError
)

const ringCapacity = 1000

type LogEntry struct {
	Timestamp time.Time
	Level     Level
	Message   string
}

// Buffer is a fixed-size, thread-safe ring buffer of log entries, optionally mirrored to a file.
// Entries are added from bubbletea commands, which may run on goroutines other than the Update
// loop, so all access is mutex-guarded.
type Buffer struct {
	mu      sync.Mutex
	entries []LogEntry
	file    io.WriteCloser
}
