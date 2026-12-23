package appdir

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"syscall"
)

// legacyFiles are the dotfiles older versions kept in $HOME, with their name in Dir.
var legacyFiles = []struct{ legacyName, name string }{
	{".cmdban.yaml", ConfigFile},
	{".cmdban-pats.yaml", PATsFile},
	{".cmdban-comment-reads.yaml", CommentReadsFile},
	{".cmdban-mention-users.yaml", MentionUsersFile},
	{".cmdban-checkbox-drafts.yaml", CheckboxDraftsFile},
}

// Logger receives one line per moved or skipped file; applog.Buffer is one.
type Logger interface {
	Log(format string, args ...any)
	LogError(op, path string, err error)
}

var errDestinationExists = errors.New("destination already exists; left both files alone")

// MigrateLegacyFiles moves the old $HOME dotfiles into Dir, once: a file whose new path already
// exists is skipped, never overwritten. A symlinked dotfile (say into a dotfiles repository)
// stays a symlink to the same target; the target itself is never touched.
func MigrateLegacyFiles(logger Logger) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("finding the home directory: %w", err)
	}
	for _, file := range legacyFiles {
		migrateFile(filepath.Join(home, file.legacyName), Path(file.name), logger)
	}
	return nil
}

func migrateFile(from, to string, logger Logger) {
	info, err := os.Lstat(from)
	if errors.Is(err, os.ErrNotExist) {
		return
	}
	if err != nil {
		logger.LogError("Migrate config file", from, err)
		return
	}
	if _, err := os.Lstat(to); err == nil {
		logger.LogError("Migrate config file", from, errDestinationExists)
		return
	}
	if err := os.MkdirAll(filepath.Dir(to), DirPerms); err != nil {
		logger.LogError("Migrate config file", to, err)
		return
	}

	if info.Mode()&os.ModeSymlink != 0 {
		moveSymlink(from, to, logger)
		return
	}
	if err := moveFile(from, to, info.Mode().Perm()); err != nil {
		logger.LogError("Migrate config file", from, err)
		return
	}
	logger.Log("Moved %s to %s", from, to)
}

// moveSymlink recreates the link at to pointing at the same target as from, made absolute so a
// relative target doesn't dangle from the new directory, then removes from.
func moveSymlink(from, to string, logger Logger) {
	target, err := os.Readlink(from)
	if err != nil {
		logger.LogError("Migrate config symlink", from, err)
		return
	}
	if !filepath.IsAbs(target) {
		target = filepath.Join(filepath.Dir(from), target)
	}
	if err := os.Symlink(target, to); err != nil {
		logger.LogError("Migrate config symlink", to, err)
		return
	}
	if err := os.Remove(from); err != nil {
		logger.LogError("Migrate config symlink", from, err)
		return
	}
	if _, err := os.Stat(to); err != nil {
		logger.LogError("Moved dangling config symlink", to, err)
		return
	}
	logger.Log("Moved symlink %s to %s (-> %s)", from, to, target)
}

// moveFile renames from to to, copying instead when Dir is on another filesystem.
func moveFile(from, to string, perm os.FileMode) error {
	err := os.Rename(from, to)
	if !errors.Is(err, syscall.EXDEV) {
		return err
	}
	if err := copyFile(from, to, perm); err != nil {
		return err
	}
	return os.Remove(from)
}

func copyFile(from, to string, perm os.FileMode) error {
	source, err := os.Open(from)
	if err != nil {
		return err
	}
	defer source.Close()
	destination, err := os.OpenFile(to, os.O_CREATE|os.O_EXCL|os.O_WRONLY, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(destination, source); err != nil {
		destination.Close()
		os.Remove(to)
		return err
	}
	return destination.Close()
}
