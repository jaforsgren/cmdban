// Shared file: keep in sync with cmdban/internal/pat/types.go.

// Package pat keeps personal access tokens in pats.yaml, apart from the app's main config so the
// config can live in dotfiles. It is shared by cmdban (PATs named per board) and LGTMFaster (PATs
// with an ID, a provider and an active/selected/primary choice), so its model is the superset.
package pat

import "os"

// Entry is one stored token. Apps that give their tokens IDs look them up by ID; the others by
// name, see Key.
type Entry struct {
	ID           string `yaml:"id,omitempty"`
	Name         string `yaml:"name"`
	Token        string `yaml:"token"`
	Provider     string `yaml:"provider,omitempty"`
	Organization string `yaml:"organization,omitempty"`
	Username     string `yaml:"username,omitempty"`
}

// Key identifies the entry in the store: its ID, or its name when it has none.
func (e Entry) Key() string {
	if e.ID != "" {
		return e.ID
	}
	return e.Name
}

// WriteFunc replaces a file; each app passes its shared atomic writer (fsutil.WriteFileAtomic),
// which this package can't import because it lives in a different module in every app.
type WriteFunc func(path string, data []byte, perm os.FileMode) error

// Store is the content of pats.yaml. Active, Selected and Primary hold entry keys.
type Store struct {
	PATs     []Entry  `yaml:"pats"`
	Active   string   `yaml:"active,omitempty"`
	Selected []string `yaml:"selected,omitempty"`
	Primary  string   `yaml:"primary,omitempty"`
	path     string
	write    WriteFunc
}
