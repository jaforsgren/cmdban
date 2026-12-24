// Shared file: keep in sync with cmdban/internal/pat/store_test.go.

package pat

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// writeFile stands in for the app's atomic writer; it writes through symlinks like it does.
func writeFile(path string, data []byte, perm os.FileMode) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	return os.WriteFile(path, data, perm)
}

func TestLoadOfAMissingFileIsAnEmptyStore(t *testing.T) {
	store, err := Load(filepath.Join(t.TempDir(), FileName), writeFile)
	if err != nil || len(store.PATs) != 0 {
		t.Fatalf("store = %+v, err = %v", store, err)
	}
}

func TestLoadRejectsInvalidYAML(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte("pats: [unclosed"), StoreFilePerms); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path, writeFile); err == nil {
		t.Fatal("want a decoding error")
	}
}

func TestSaveAndLoadRoundTripTheSupersetModel(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	store := New(path, writeFile)
	store.Upsert(Entry{ID: "1", Name: "work", Token: "t1", Provider: "azuredevops", Organization: "org", Username: "me"})
	store.Upsert(Entry{Name: "board", Token: "t2"})
	store.Active, store.Selected, store.Primary = "1", []string{"1"}, "1"
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(path, writeFile)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(loaded.PATs, store.PATs) || loaded.Active != "1" || loaded.Primary != "1" || !loaded.IsSelected("1") {
		t.Errorf("loaded = %+v, want %+v", loaded, store)
	}
}

func TestSaveThroughASymlinkKeepsTheLinkAndRestrictsTheTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), FileName)
	target := filepath.Join(t.TempDir(), "dotfiles-pats.yaml")
	if err := os.WriteFile(target, []byte("pats: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	store := New(path, writeFile)
	store.Upsert(Entry{Name: "work", Token: "secret"})
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}

	info, err := os.Lstat(path)
	if err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("store is no longer a symlink (%v, %v)", info, err)
	}
	targetInfo, err := os.Stat(target)
	if err != nil || targetInfo.Mode().Perm() != StoreFilePerms {
		t.Fatalf("target perms = %v (%v), want %o", targetInfo.Mode().Perm(), err, StoreFilePerms)
	}
}

func TestSaveCreatesTheStoreDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", FileName)
	if err := New(path, writeFile).Save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != StoreFilePerms {
		t.Fatalf("pats.yaml = %v (%v), want %o", info, err, StoreFilePerms)
	}
}

func TestEntriesAreKeyedByIDElseName(t *testing.T) {
	store := New("", writeFile)
	store.Upsert(Entry{Name: "board", Token: "old"})
	store.Upsert(Entry{Name: "board", Token: "new"})
	store.Upsert(Entry{ID: "id-1", Name: "board", Token: "other"})

	if len(store.PATs) != 2 {
		t.Fatalf("PATs = %+v, want the named one replaced and the ID one added", store.PATs)
	}
	if token, ok := store.Token("board"); !ok || token != "new" {
		t.Errorf("Token(board) = %q, %v", token, ok)
	}
	if token, ok := store.Token("id-1"); !ok || token != "other" {
		t.Errorf("Token(id-1) = %q, %v", token, ok)
	}
	if !reflect.DeepEqual(store.Names(), []string{"board", "board"}) {
		t.Errorf("Names = %v", store.Names())
	}
}

func TestDeleteClearsTheChoiceAndHandsPrimaryOn(t *testing.T) {
	store := New("", writeFile)
	for _, id := range []string{"a", "b", "c"} {
		store.Upsert(Entry{ID: id, Name: id})
	}
	store.Active, store.Selected, store.Primary = "a", []string{"a", "b"}, "a"

	if err := store.Delete("a"); err != nil {
		t.Fatal(err)
	}
	if store.Active != "" || !reflect.DeepEqual(store.Selected, []string{"b"}) || store.Primary != "b" {
		t.Errorf("store = %+v, want a gone from the choice and b primary", store)
	}
	var notFound *NotFoundError
	if err := store.Delete("a"); !errors.As(err, &notFound) || notFound.Key != "a" {
		t.Errorf("err = %v, want NotFoundError", err)
	}
}
