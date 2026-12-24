package commentread

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/jaforsgren/cmdban/internal/appdir"
)

const legacyReadsYAML = "seen:\n  org/1: 3\n  org/2: 5\n"

func writeLegacyReads(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, appdir.CommentReadsFile)
	if err := os.WriteFile(path, []byte(legacyReadsYAML), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMigrateLegacyMovesCountsIntoSeenAndRemovesTheFile(t *testing.T) {
	dir := t.TempDir()
	legacyPath := writeLegacyReads(t, dir)
	seenPath := filepath.Join(dir, appdir.SeenFile)
	s := New(seenPath)

	moved, err := s.MigrateLegacy(legacyPath)
	if err != nil || !moved {
		t.Fatalf("MigrateLegacy() = %v, %v; want moved", moved, err)
	}
	if _, err := os.Stat(legacyPath); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("comment-reads.yaml still exists (%v)", err)
	}

	loaded, err := Load(seenPath)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.HasUnread(testOrg, 1, 3) || !loaded.HasUnread(testOrg, 1, 4) || !loaded.HasUnread(testOrg, 2, 6) {
		t.Fatal("seen.json lacks the legacy counts")
	}
}

func TestMigrateLegacyKeepsCountsSeenAlreadyHas(t *testing.T) {
	dir := t.TempDir()
	legacyPath := writeLegacyReads(t, dir)
	s := New(filepath.Join(dir, appdir.SeenFile))
	s.MarkRead(testOrg, 1, 7)

	if _, err := s.MigrateLegacy(legacyPath); err != nil {
		t.Fatal(err)
	}
	if s.HasUnread(testOrg, 1, 7) || !s.HasUnread(testOrg, 2, 6) {
		t.Fatal("the legacy count overwrote seen.json's, or the other count was lost")
	}
}

func TestMigrateLegacyWithoutAFileDoesNothing(t *testing.T) {
	dir := t.TempDir()
	seenPath := filepath.Join(dir, appdir.SeenFile)

	moved, err := New(seenPath).MigrateLegacy(filepath.Join(dir, appdir.CommentReadsFile))
	if err != nil || moved {
		t.Fatalf("MigrateLegacy() = %v, %v; want nothing moved", moved, err)
	}
	if _, err := os.Stat(seenPath); !errors.Is(err, os.ErrNotExist) {
		t.Error("seen.json written with nothing to migrate")
	}
}

func TestMigrateLegacyRemovesOnlyTheLinkOfASymlinkedFile(t *testing.T) {
	dir := t.TempDir()
	target := writeLegacyReads(t, t.TempDir())
	link := filepath.Join(dir, appdir.CommentReadsFile)
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if _, err := New(filepath.Join(dir, appdir.SeenFile)).MigrateLegacy(link); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Lstat(link); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the link still exists (%v)", err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Errorf("the link's target was touched: %v", err)
	}
}

func TestMigrateLegacyCorruptFileReturnsErrorAndKeepsIt(t *testing.T) {
	dir := t.TempDir()
	legacyPath := filepath.Join(dir, appdir.CommentReadsFile)
	if err := os.WriteFile(legacyPath, []byte("seen: [not a map"), 0600); err != nil {
		t.Fatal(err)
	}

	if _, err := New(filepath.Join(dir, appdir.SeenFile)).MigrateLegacy(legacyPath); err == nil {
		t.Fatal("MigrateLegacy() error = nil for a corrupt file")
	}
	if _, err := os.Stat(legacyPath); err != nil {
		t.Errorf("the corrupt file was removed: %v", err)
	}
}
