// Shared file: keep in sync with LGTMFaster/internal/seen/seen_test.go.

package seen

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

const (
	testKind      = "pr"
	testOtherKind = "run"
	testItem      = "org/repo#1"
)

var testSeenAt = time.Date(2026, 12, 24, 9, 30, 0, 0, time.UTC)

func TestGetUnknownItem(t *testing.T) {
	if _, ok := New("").Get(Key(testKind, testItem)); ok {
		t.Fatal("Get() found an item that was never set")
	}
}

func TestSetReportsChanges(t *testing.T) {
	store := New("")
	mark := Mark{At: testSeenAt, Count: 2}

	if !store.Set(Key(testKind, testItem), mark) {
		t.Fatal("Set() = false for a new item, want true")
	}
	if store.Set(Key(testKind, testItem), mark) {
		t.Fatal("Set() = true for an unchanged mark, want false")
	}
	if !store.Set(Key(testKind, testItem), Mark{At: testSeenAt, Count: 3}) {
		t.Fatal("Set() = false for a changed count, want true")
	}
	if got, ok := store.Get(Key(testKind, testItem)); !ok || got.Count != 3 {
		t.Fatalf("Get() = %+v, %v; want count 3", got, ok)
	}
}

func TestTimesListsOnlyTheKind(t *testing.T) {
	store := New("")
	store.Set(Key(testKind, testItem), Mark{At: testSeenAt})
	store.Set(Key(testOtherKind, testItem), Mark{At: testSeenAt.Add(time.Hour)})

	times := store.Times(testKind)
	if len(times) != 1 || !times[testItem].Equal(testSeenAt) {
		t.Fatalf("Times() = %v, want only %s at %v", times, testItem, testSeenAt)
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "missing", FileName)
	store := New(path)
	store.Set(Key(testKind, testItem), Mark{At: testSeenAt, Count: 4})
	if err := store.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	got, ok := loaded.Get(Key(testKind, testItem))
	if !ok || !got.At.Equal(testSeenAt) || got.Count != 4 {
		t.Fatalf("loaded mark = %+v, %v; want the saved one", got, ok)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != filePerms {
		t.Errorf("mode = %v, want %v", info.Mode().Perm(), os.FileMode(filePerms))
	}
}

func TestSaveWritesThroughSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target.json")
	link := filepath.Join(dir, FileName)
	if err := os.WriteFile(target, []byte("{}"), filePerms); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	store := New(link)
	store.Set(Key(testKind, testItem), Mark{Count: 1})
	if err := store.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}
	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Error("Save() replaced the symlink")
	}
	loaded, err := Load(target)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := loaded.Get(Key(testKind, testItem)); !ok {
		t.Error("Save() did not write the symlink's target")
	}
}

func TestLoadMissingFileReturnsEmptyStore(t *testing.T) {
	store, err := Load(filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(store.Times(testKind)) != 0 {
		t.Fatal("Load() of a missing file returned marks")
	}
}

func TestLoadCorruptFileReturnsError(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("{not json"), filePerms); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("Load() error = nil for a corrupt file, want an error")
	}
}
