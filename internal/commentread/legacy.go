package commentread

import (
	"errors"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/jaforsgren/cmdban/internal/appdir"
	"github.com/jaforsgren/cmdban/internal/seen"
)

func DefaultLegacyPath() string {
	return appdir.Path(appdir.CommentReadsFile)
}

// MigrateLegacy moves the counts of the comment-reads.yaml at legacyPath into
// the store, once: the store is saved before the file is removed, so a crash
// in between at worst repeats the move, and a count the store already has
// wins. A symlinked file loses only the link, never its target. It reports
// whether there was a file to move.
func (s *Store) MigrateLegacy(legacyPath string) (bool, error) {
	data, err := os.ReadFile(legacyPath)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("reading comment read state %s: %w", legacyPath, err)
	}
	var legacy legacyReads
	if err := yaml.Unmarshal(data, &legacy); err != nil {
		return false, fmt.Errorf("parsing comment read state %s: %w", legacyPath, err)
	}

	for id, count := range legacy.Seen {
		key := seen.Key(seenKind, id)
		if _, known := s.seen.Get(key); !known {
			s.seen.Set(key, seen.Mark{Count: count})
		}
	}
	if err := s.Save(); err != nil {
		return false, err
	}
	if err := os.Remove(legacyPath); err != nil {
		return false, fmt.Errorf("removing migrated comment read state %s: %w", legacyPath, err)
	}
	return true, nil
}
