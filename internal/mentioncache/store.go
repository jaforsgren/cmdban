package mentioncache

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/jaforsgren/cmdban/internal/azuredevops"
	"github.com/jaforsgren/cmdban/internal/fsutil"
)

const (
	storeFileName  = ".cmdban-mention-users.yaml"
	storeFilePerms = 0600
	// TTL is how long an organization's users are trusted before being
	// fetched again, so people joining it show up within a day.
	TTL = 24 * time.Hour
)

func DefaultStorePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return storeFileName
	}
	return filepath.Join(home, storeFileName)
}

func New(path string) *Store {
	return &Store{Orgs: map[string]Entry{}, filePath: path}
}

// Load reads the store at path; a missing file yields an empty store.
func Load(path string) (*Store, error) {
	store := New(path)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return nil, fmt.Errorf("reading mention users %s: %w", path, err)
	}
	if err := yaml.Unmarshal(data, store); err != nil {
		return nil, fmt.Errorf("parsing mention users %s: %w", path, err)
	}
	if store.Orgs == nil {
		store.Orgs = map[string]Entry{}
	}
	return store, nil
}

func (s *Store) Save() error {
	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("encoding mention users: %w", err)
	}
	return fsutil.WriteFileAtomic(s.filePath, data, storeFilePerms)
}

// Fresh returns the organization's cached users unless they are older than
// TTL.
func (s *Store) Fresh(org string, now time.Time) ([]azuredevops.IdentityRef, bool) {
	entry, ok := s.Orgs[org]
	if !ok || now.Sub(entry.FetchedAt) > TTL {
		return nil, false
	}
	return entry.Users, true
}

// Users returns the organization's cached users however old they are,
// enough to name the people already mentioned in comments.
func (s *Store) Users(org string) []azuredevops.IdentityRef {
	return s.Orgs[org].Users
}

func (s *Store) Put(org string, users []azuredevops.IdentityRef, now time.Time) {
	s.Orgs[org] = Entry{FetchedAt: now, Users: users}
}
