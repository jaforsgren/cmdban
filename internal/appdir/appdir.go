// Package appdir locates cmdban's config and state files, all kept in one directory
// (~/.cmdban unless CMDBAN_CONFIG_DIR says otherwise), and moves the files older versions kept
// directly in $HOME into it.
package appdir

import (
	"os"
	"path/filepath"

	"github.com/jaforsgren/cmdban/internal/fsutil"
	"github.com/jaforsgren/cmdban/internal/pat"
	"github.com/jaforsgren/cmdban/internal/seen"
)

// EnvConfigDir overrides the directory, like LGTMFASTER_CONFIG_DIR and POSTOFFICE_CONFIG_DIR.
const EnvConfigDir = "CMDBAN_CONFIG_DIR"

const (
	dirName  = ".cmdban"
	DirPerms = 0o700
)

const (
	ConfigFile         = "config.yaml"
	PATsFile           = pat.FileName
	SeenFile           = seen.FileName
	CommentReadsFile   = "comment-reads.yaml" // only read to move its counts into SeenFile
	MentionUsersFile   = "mention-users.yaml"
	CheckboxDraftsFile = "checkbox-drafts.yaml"
)

// Dir is the directory holding cmdban's files. Without a home directory it falls back to a
// relative ".cmdban", next to wherever cmdban was started.
func Dir() string {
	if dir := os.Getenv(EnvConfigDir); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return dirName
	}
	return filepath.Join(home, dirName)
}

// Path is where the file called name lives.
func Path(name string) string {
	return filepath.Join(Dir(), name)
}

// WriteFile atomically replaces path with data, creating Dir on first use. Writing through a
// symlink updates the file it points to and keeps the link.
func WriteFile(path string, data []byte, perm os.FileMode) error {
	if err := ensureParentDir(path); err != nil {
		return err
	}
	return fsutil.WriteFileAtomic(path, data, perm)
}

// WritePrivateFile is WriteFile for secret-bearing and state files, which always end up owner-only.
func WritePrivateFile(path string, data []byte) error {
	if err := ensureParentDir(path); err != nil {
		return err
	}
	return fsutil.WriteFilePrivate(path, data)
}

func ensureParentDir(path string) error {
	return os.MkdirAll(filepath.Dir(path), DirPerms)
}
