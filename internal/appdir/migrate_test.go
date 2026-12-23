package appdir

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type recordingLogger struct {
	infos  []string
	errors []string
}

func (l *recordingLogger) Log(format string, args ...any) {
	l.infos = append(l.infos, fmt.Sprintf(format, args...))
}

func (l *recordingLogger) LogError(op, path string, err error) {
	l.errors = append(l.errors, fmt.Sprintf("%s: %s - %v", op, path, err))
}

func tempHome(t *testing.T) string {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv(EnvConfigDir, "")
	return home
}

func writeFile(t *testing.T, path, content string, perm os.FileMode) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), perm); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func assertSymlinkTo(t *testing.T, path, wantTarget string) {
	t.Helper()
	info, err := os.Lstat(path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("%s is not a symlink", path)
	}
	if target, _ := os.Readlink(path); target != wantTarget {
		t.Fatalf("%s points at %q, want %q", path, target, wantTarget)
	}
}

func TestDirHonoursTheEnvOverride(t *testing.T) {
	home := tempHome(t)
	if got := Dir(); got != filepath.Join(home, dirName) {
		t.Fatalf("Dir() = %q", got)
	}
	override := t.TempDir()
	t.Setenv(EnvConfigDir, override)
	if got := Path(ConfigFile); got != filepath.Join(override, ConfigFile) {
		t.Fatalf("Path() = %q", got)
	}
}

func TestMigrateMovesRegularFilesKeepingPermissions(t *testing.T) {
	home := tempHome(t)
	writeFile(t, filepath.Join(home, ".cmdban.yaml"), "boards: []\n", 0o644)
	writeFile(t, filepath.Join(home, ".cmdban-pats.yaml"), "pats: []\n", 0o600)
	writeFile(t, filepath.Join(home, ".cmdban.yaml.bak-1"), "backup\n", 0o644)
	logger := &recordingLogger{}

	if err := MigrateLegacyFiles(logger); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, Path(ConfigFile)); got != "boards: []\n" {
		t.Fatalf("config.yaml = %q", got)
	}
	info, err := os.Stat(Path(PATsFile))
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("pats.yaml = %v, %v; want 0600", info, err)
	}
	if _, err := os.Lstat(filepath.Join(home, ".cmdban.yaml")); !os.IsNotExist(err) {
		t.Fatal("expected the old config to be gone")
	}
	if _, err := os.Stat(filepath.Join(home, ".cmdban.yaml.bak-1")); err != nil {
		t.Fatal("expected backups to stay where they are")
	}
	if len(logger.infos) != 2 {
		t.Fatalf("logged %v, want one line per moved file", logger.infos)
	}
}

func TestMigrateMovesAnAbsoluteSymlinkAsALink(t *testing.T) {
	home := tempHome(t)
	target := filepath.Join(t.TempDir(), "dotfiles-cmdban.yaml")
	writeFile(t, target, "boards: []\n", 0o644)
	if err := os.Symlink(target, filepath.Join(home, ".cmdban.yaml")); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyFiles(&recordingLogger{}); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, Path(ConfigFile), target)
	if got := readFile(t, target); got != "boards: []\n" {
		t.Fatalf("target changed: %q", got)
	}
}

func TestMigrateRewritesARelativeSymlinkSoItStillResolves(t *testing.T) {
	home := tempHome(t)
	if err := os.MkdirAll(filepath.Join(home, "dotfiles"), 0o755); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(home, "dotfiles", "pats.yaml")
	writeFile(t, target, "pats: []\n", 0o600)
	if err := os.Symlink(filepath.Join("dotfiles", "pats.yaml"), filepath.Join(home, ".cmdban-pats.yaml")); err != nil {
		t.Fatal(err)
	}

	if err := MigrateLegacyFiles(&recordingLogger{}); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, Path(PATsFile), target)
	if got := readFile(t, Path(PATsFile)); got != "pats: []\n" {
		t.Fatalf("pats.yaml through the link = %q", got)
	}
}

func TestMigrateMovesADanglingSymlinkAsIsAndLogsIt(t *testing.T) {
	home := tempHome(t)
	missing := filepath.Join(home, "gone", "comment-reads.yaml")
	if err := os.Symlink(missing, filepath.Join(home, ".cmdban-comment-reads.yaml")); err != nil {
		t.Fatal(err)
	}
	logger := &recordingLogger{}

	if err := MigrateLegacyFiles(logger); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, Path(CommentReadsFile), missing)
	if len(logger.errors) != 1 || !strings.Contains(logger.errors[0], "dangling") {
		t.Fatalf("errors = %v, want the dangling link reported", logger.errors)
	}
}

func TestMigrateNeverOverwritesAnExistingDestination(t *testing.T) {
	home := tempHome(t)
	writeFile(t, filepath.Join(home, ".cmdban.yaml"), "old\n", 0o644)
	if err := os.MkdirAll(Dir(), DirPerms); err != nil {
		t.Fatal(err)
	}
	writeFile(t, Path(ConfigFile), "new\n", 0o644)
	logger := &recordingLogger{}

	if err := MigrateLegacyFiles(logger); err != nil {
		t.Fatal(err)
	}

	if got := readFile(t, Path(ConfigFile)); got != "new\n" {
		t.Fatalf("config.yaml = %q, want it untouched", got)
	}
	if got := readFile(t, filepath.Join(home, ".cmdban.yaml")); got != "old\n" {
		t.Fatalf("old config = %q, want it left alone", got)
	}
	if len(logger.errors) != 1 {
		t.Fatalf("errors = %v, want the skip logged", logger.errors)
	}
}

func TestMigrateIntoASymlinkedDirectoryKeepsTheLink(t *testing.T) {
	home := tempHome(t)
	realDir := t.TempDir()
	if err := os.Symlink(realDir, filepath.Join(home, dirName)); err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(home, ".cmdban.yaml"), "boards: []\n", 0o644)

	if err := MigrateLegacyFiles(&recordingLogger{}); err != nil {
		t.Fatal(err)
	}

	assertSymlinkTo(t, filepath.Join(home, dirName), realDir)
	if got := readFile(t, filepath.Join(realDir, ConfigFile)); got != "boards: []\n" {
		t.Fatalf("config in the real directory = %q", got)
	}
}
