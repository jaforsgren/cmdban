package pat

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/jaforsgren/cmdban/internal/appdir"
)

// StoreFilePerms keeps the tokens readable by the owner only.
const StoreFilePerms = 0o600

func DefaultStorePath() string {
	return appdir.Path(appdir.PATsFile)
}

func Load() (*Store, error) {
	path := DefaultStorePath()
	store := &Store{filePath: path}

	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return store, nil
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(data, store); err != nil {
		return nil, err
	}
	store.filePath = path
	return store, nil
}

// Save writes the tokens and forces StoreFilePerms on the file, or on the file a symlinked
// store points to, even when it was created more permissive.
func (s *Store) Save() error {
	data, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Errorf("encoding PATs: %w", err)
	}
	if err := appdir.WriteFile(s.filePath, data, StoreFilePerms); err != nil {
		return fmt.Errorf("writing PATs %s: %w", s.filePath, err)
	}
	if err := os.Chmod(s.filePath, StoreFilePerms); err != nil {
		return fmt.Errorf("restricting PATs %s: %w", s.filePath, err)
	}
	return nil
}

func (s *Store) Get(name string) (string, bool) {
	for _, p := range s.PATs {
		if p.Name == name {
			return p.Token, true
		}
	}
	return "", false
}

func (s *Store) Set(name, token string) {
	for i, p := range s.PATs {
		if p.Name == name {
			s.PATs[i].Token = token
			return
		}
	}
	s.PATs = append(s.PATs, Entry{Name: name, Token: token})
}

func (s *Store) Delete(name string) {
	for i, p := range s.PATs {
		if p.Name == name {
			s.PATs = append(s.PATs[:i], s.PATs[i+1:]...)
			return
		}
	}
}

func (s *Store) Names() []string {
	names := make([]string, len(s.PATs))
	for i, p := range s.PATs {
		names[i] = p.Name
	}
	return names
}
