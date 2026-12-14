package mentioncache

import (
	"time"

	"cmdban/internal/azuredevops"
)

// Store keeps the people comments can mention, per Azure DevOps team, so
// opening the comment editor doesn't fetch the team every time.
type Store struct {
	// Teams maps a team key (see TeamKey) to its cached members.
	Teams    map[string]Entry `yaml:"teams"`
	filePath string
}

type Entry struct {
	FetchedAt time.Time                 `yaml:"fetched_at"`
	Users     []azuredevops.IdentityRef `yaml:"users"`
}
