package version

import "testing"

func TestStringIncludesEveryField(t *testing.T) {
	Version, GitCommit, BuildDate = "1.2.3", "abc123", "2026-01-01"
	t.Cleanup(func() { Version, GitCommit, BuildDate = "dev", "none", "unknown" })

	if got, want := String(), "1.2.3 (commit abc123, built 2026-01-01)"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
