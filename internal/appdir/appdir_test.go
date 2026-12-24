package appdir

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/jaforsgren/cmdban/internal/fsutil"
)

func TestWritePrivateFileCreatesTheDirectoryOwnerOnly(t *testing.T) {
	path := filepath.Join(t.TempDir(), dirName, MentionUsersFile)

	if err := WritePrivateFile(path, []byte("users: []")); err != nil {
		t.Fatalf("WritePrivateFile failed: %v", err)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != fsutil.PrivateFileMode {
		t.Errorf("expected mode %v, got %v", fsutil.PrivateFileMode, info.Mode().Perm())
	}
}

func TestWriteFileKeepsASymlinkedConfigALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "dotfiles", ConfigFile)
	if err := os.MkdirAll(filepath.Dir(target), DirPerms); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, dirName, ConfigFile)
	if err := os.MkdirAll(filepath.Dir(link), DirPerms); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Skipf("symlinks unsupported: %v", err)
	}

	if err := WriteFile(link, []byte("new"), 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	if info, err := os.Lstat(link); err != nil || info.Mode()&os.ModeSymlink == 0 {
		t.Errorf("expected %s to remain a symlink", link)
	}
	if content, _ := os.ReadFile(target); string(content) != "new" {
		t.Errorf("expected the dotfiles target to hold %q, got %q", "new", content)
	}
}
