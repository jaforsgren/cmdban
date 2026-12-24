package mentioncache

import (
	"time"

	"github.com/jaforsgren/cmdban/internal/adoclient"
)

// Store keeps the people comments can mention, per Azure DevOps
// organization, so opening the comment editor doesn't fetch them every time.
type Store struct {
	// Orgs maps an organization name to its cached users.
	Orgs     map[string]Entry `yaml:"orgs"`
	filePath string
}

type Entry struct {
	FetchedAt time.Time               `yaml:"fetched_at"`
	Users     []adoclient.IdentityRef `yaml:"users"`
}
