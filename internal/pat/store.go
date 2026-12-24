// Shared file: keep in sync with cmdban/internal/pat/store.go.

package pat

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

// FileName is the store's file in the app's config directory.
const FileName = "pats.yaml"

// StoreFilePerms keeps the tokens readable by the owner only.
const StoreFilePerms = 0o600

// DirPerms is used when Save has to create the config directory.
const DirPerms = 0o700

// NotFoundError is a key no entry has.
type NotFoundError struct {
	Key string
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("PAT %q not found", e.Key)
}

// New is an empty store that saves to path.
func New(path string, write WriteFunc) *Store {
	return &Store{path: path, write: write}
}

// Load reads the store at path; a missing file is an empty store.
func Load(path string, write WriteFunc) (*Store, error) {
	store := New(path, write)
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading PATs %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, store); err != nil {
		return nil, fmt.Errorf("decoding PATs %s: %w", path, err)
	}
	return store, nil
}

func (s *Store) Path() string {
	return s.path
}

// Save writes the tokens and forces StoreFilePerms on the file, or on the file a symlinked
// store points to, even when it was created more permissive.
func (s *Store) Save() error {
	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("encoding PATs: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(s.path), DirPerms); err != nil {
		return fmt.Errorf("creating PATs directory for %s: %w", s.path, err)
	}
	if err := s.write(s.path, data, StoreFilePerms); err != nil {
		return fmt.Errorf("writing PATs %s: %w", s.path, err)
	}
	if err := os.Chmod(s.path, StoreFilePerms); err != nil {
		return fmt.Errorf("restricting PATs %s: %w", s.path, err)
	}
	return nil
}

func (s *Store) index(key string) int {
	for i, entry := range s.PATs {
		if entry.Key() == key {
			return i
		}
	}
	return -1
}

func (s *Store) Entry(key string) (Entry, bool) {
	if i := s.index(key); i >= 0 {
		return s.PATs[i], true
	}
	return Entry{}, false
}

// Token looks a token up by key; its signature fits a lookup function such as cmdban's
// azuredevops.TokenLookup.
func (s *Store) Token(key string) (string, bool) {
	entry, ok := s.Entry(key)
	return entry.Token, ok
}

// Upsert replaces the entry with the same key, or adds it at the end.
func (s *Store) Upsert(entry Entry) {
	if i := s.index(entry.Key()); i >= 0 {
		s.PATs[i] = entry
		return
	}
	s.PATs = append(s.PATs, entry)
}

// Delete removes the entry and its place in the active, selected and primary choice; a deleted
// primary passes to the first remaining selected entry.
func (s *Store) Delete(key string) error {
	i := s.index(key)
	if i < 0 {
		return &NotFoundError{Key: key}
	}
	s.PATs = append(s.PATs[:i], s.PATs[i+1:]...)
	if s.Active == key {
		s.Active = ""
	}
	s.Selected = removeKey(s.Selected, key)
	if s.Primary == key {
		s.Primary = ""
		if len(s.Selected) > 0 {
			s.Primary = s.Selected[0]
		}
	}
	return nil
}

func (s *Store) Names() []string {
	names := make([]string, len(s.PATs))
	for i, entry := range s.PATs {
		names[i] = entry.Name
	}
	return names
}
