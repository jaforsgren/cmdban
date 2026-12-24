// Shared file: keep in sync with LGTMFaster/internal/seen/seen.go.

// Package seen remembers what the user last saw of an item (when they opened it, how many
// comments it had), so an app can flag what changed since. Every app keeps it as seen.json in its
// config directory.
package seen

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// FileName is the store's file in the app's config directory.
const FileName = "seen.json"

const (
	filePerms    = 0o600
	dirPerms     = 0o700
	keySeparator = "/"
)

// Mark is what the user last saw of an item; an app fills in the fields it tracks.
type Mark struct {
	At    time.Time `json:"at"`
	Count int       `json:"count"`
}

// Store maps item keys (see Key) to their Mark. It is safe for concurrent use.
type Store struct {
	path  string
	mu    sync.RWMutex
	marks map[string]Mark
}

// Key namespaces an item's own key by its kind, so items of different kinds never share a Mark.
func Key(kind, item string) string {
	return kind + keySeparator + item
}

// New returns an empty store that saves to path.
func New(path string) *Store {
	return &Store{path: path, marks: map[string]Mark{}}
}

// Load reads the store at path; a missing file yields an empty store.
func Load(path string) (*Store, error) {
	store := New(path)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading seen state %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &store.marks); err != nil {
		return nil, fmt.Errorf("parsing seen state %s: %w", path, err)
	}
	if store.marks == nil {
		store.marks = map[string]Mark{}
	}
	return store, nil
}

// Get returns the item's Mark and whether the item was ever seen.
func (s *Store) Get(key string) (Mark, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	mark, ok := s.marks[key]
	return mark, ok
}

// Set records the item's Mark and reports whether that changed the store.
func (s *Store) Set(key string, mark Mark) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	if current, ok := s.marks[key]; ok && current.At.Equal(mark.At) && current.Count == mark.Count {
		return false
	}
	s.marks[key] = mark
	return true
}

// Times maps the item key of every seen item of kind to when it was seen.
func (s *Store) Times(kind string) map[string]time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()

	prefix := Key(kind, "")
	times := map[string]time.Time{}
	for key, mark := range s.marks {
		if item, ok := strings.CutPrefix(key, prefix); ok {
			times[item] = mark.At
		}
	}
	return times
}

// Save writes the store atomically, creating its directory on first use.
func (s *Store) Save() error {
	s.mu.RLock()
	marks := maps.Clone(s.marks)
	s.mu.RUnlock()

	data, err := json.MarshalIndent(marks, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding seen state: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), dirPerms); err != nil {
		return fmt.Errorf("creating the directory of %s: %w", s.path, err)
	}
	return writeFile(s.path, data, filePerms)
}
