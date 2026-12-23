package applog

import (
	"fmt"
	"os"
	"time"
)

const (
	logFilePerms     = 0o600
	logFileTimeFmt   = time.RFC3339
	levelNameInfo    = "INFO"
	levelNameError   = "ERROR"
	levelNameUnknown = "UNKNOWN"
)

func (l Level) String() string {
	switch l {
	case LevelInfo:
		return levelNameInfo
	case LevelError:
		return levelNameError
	}
	return levelNameUnknown
}

func NewBuffer() *Buffer {
	return &Buffer{entries: make([]LogEntry, 0, ringCapacity)}
}

// Init mirrors every later entry to the file at path, appending to it; "" keeps the buffer
// in memory only.
func (b *Buffer) Init(path string) error {
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, logFilePerms)
	if err != nil {
		return fmt.Errorf("opening log file %s: %w", path, err)
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.file = file
	return nil
}

func (b *Buffer) Close() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.file == nil {
		return nil
	}
	err := b.file.Close()
	b.file = nil
	return err
}

func (b *Buffer) Log(format string, args ...any) {
	b.add(LevelInfo, fmt.Sprintf(format, args...))
}

// LogError records a failed operation; path names what it acted on and may be empty.
func (b *Buffer) LogError(op, path string, err error) {
	if path == "" {
		b.add(LevelError, fmt.Sprintf("%s: %v", op, err))
		return
	}
	b.add(LevelError, fmt.Sprintf("%s: %s - %v", op, path, err))
}

// GetLogs returns the buffered entries oldest-first.
func (b *Buffer) GetLogs() []LogEntry {
	b.mu.Lock()
	defer b.mu.Unlock()
	out := make([]LogEntry, len(b.entries))
	copy(out, b.entries)
	return out
}

func (b *Buffer) Clear() {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = b.entries[:0]
}

// Capacity is how many entries the buffer keeps before dropping the oldest.
func Capacity() int {
	return ringCapacity
}

func (b *Buffer) add(level Level, message string) {
	entry := LogEntry{Timestamp: time.Now(), Level: level, Message: message}
	b.mu.Lock()
	defer b.mu.Unlock()
	b.entries = append(b.entries, entry)
	if len(b.entries) > ringCapacity {
		b.entries = b.entries[len(b.entries)-ringCapacity:]
	}
	if b.file != nil {
		// A failed write can't be logged anywhere better; the ring buffer still has the entry.
		_, _ = fmt.Fprintf(b.file, "%s [%s] %s\n", entry.Timestamp.Format(logFileTimeFmt), level, message)
	}
}
