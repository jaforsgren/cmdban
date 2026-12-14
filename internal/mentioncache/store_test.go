package mentioncache

import (
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"cmdban/internal/azuredevops"
)

var (
	testUsers   = []azuredevops.IdentityRef{{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"}}
	testTeamKey = TeamKey("org", "proj", "team")
	testNow     = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
)

func TestFreshReturnsUsersWithinTTL(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), storeFileName))
	store.Put(testTeamKey, testUsers, testNow)

	if users, ok := store.Fresh(testTeamKey, testNow.Add(TTL)); !ok || !reflect.DeepEqual(users, testUsers) {
		t.Errorf("Fresh() = %v, %v; want cached users", users, ok)
	}
	if _, ok := store.Fresh(testTeamKey, testNow.Add(TTL+time.Second)); ok {
		t.Error("Fresh() should expire entries older than TTL")
	}
	if _, ok := store.Fresh(TeamKey("org", "proj", "other"), testNow); ok {
		t.Error("Fresh() should miss for an uncached team")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), storeFileName)
	store := New(path)
	store.Put(testTeamKey, testUsers, testNow)
	if err := store.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if users, ok := loaded.Fresh(testTeamKey, testNow); !ok || !reflect.DeepEqual(users, testUsers) {
		t.Errorf("loaded Fresh() = %v, %v; want %v", users, ok, testUsers)
	}
}

func TestLoadMissingFileYieldsEmptyStore(t *testing.T) {
	store, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(store.Teams) != 0 {
		t.Errorf("Teams = %v, want empty", store.Teams)
	}
}

func TestUsersIgnoresTTL(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), storeFileName))
	store.Put(testTeamKey, testUsers, testNow.Add(-2*TTL))

	if users := store.Users(testTeamKey); !reflect.DeepEqual(users, testUsers) {
		t.Errorf("Users() = %v, want %v", users, testUsers)
	}
	if users := store.Users(TeamKey("org", "proj", "other")); users != nil {
		t.Errorf("Users() = %v, want nil for an uncached team", users)
	}
}
