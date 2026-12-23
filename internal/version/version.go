// Package version holds the build metadata injected by the Makefile's ldflags.
package version

var (
	Version   = "dev"
	GitCommit = "none"
	BuildDate = "unknown"
)

// String is the one-line description printed by --version.
func String() string {
	return Version + " (commit " + GitCommit + ", built " + BuildDate + ")"
}
