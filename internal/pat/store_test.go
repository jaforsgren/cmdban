package pat

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSaveThroughASymlinkKeepsTheLinkAndRestrictsTheTarget(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pats.yaml")
	target := filepath.Join(t.TempDir(), "dotfiles-pats.yaml")
	if err := os.WriteFile(target, []byte("pats: []\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, path); err != nil {
		t.Fatal(err)
	}

	store := &Store{filePath: path}
	store.Set("work", "secret")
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
	data, err := os.ReadFile(target)
	if err != nil || len(data) == 0 {
		t.Fatalf("target = %q (%v)", data, err)
	}
}

func TestSaveCreatesTheStoreDirectory(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "pats.yaml")
	store := &Store{filePath: path}
	if err := store.Save(); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != StoreFilePerms {
		t.Fatalf("pats.yaml = %v (%v), want %o", info, err, StoreFilePerms)
	}
}
