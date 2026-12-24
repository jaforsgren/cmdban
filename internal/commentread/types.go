package commentread

import "github.com/jaforsgren/cmdban/internal/seen"

// Store remembers, per Azure DevOps work item, how many comments the user
// has seen, so cards can flag comments added since. The counts live in the
// shared seen store (seen.json).
type Store struct {
	seen *seen.Store
}

// legacyReads is comment-reads.yaml, where the counts lived before seen.json,
// keyed like orgWorkItemID, without the seen kind.
type legacyReads struct {
	Seen map[string]int `yaml:"seen"`
}
