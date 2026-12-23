package mentioncache

import (
	"github.com/jaforsgren/cmdban/internal/appdir"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/jaforsgren/cmdban/internal/azuredevops"
)

var (
	testUsers = []azuredevops.IdentityRef{{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"}}
	testOrg   = "org"
	testNow   = time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)
)

func TestFreshReturnsUsersWithinTTL(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), appdir.MentionUsersFile))
	store.Put(testOrg, testUsers, testNow)

	if users, ok := store.Fresh(testOrg, testNow.Add(TTL)); !ok || !reflect.DeepEqual(users, testUsers) {
		t.Errorf("Fresh() = %v, %v; want cached users", users, ok)
	}
	if _, ok := store.Fresh(testOrg, testNow.Add(TTL+time.Second)); ok {
		t.Error("Fresh() should expire entries older than TTL")
	}
	if _, ok := store.Fresh("other-org", testNow); ok {
		t.Error("Fresh() should miss for an uncached organization")
	}
}

func TestSaveAndLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), appdir.MentionUsersFile)
	store := New(path)
	store.Put(testOrg, testUsers, testNow)
	if err := store.Save(); err != nil {
		t.Fatalf("Save() error = %v", err)
	}

	loaded, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if users, ok := loaded.Fresh(testOrg, testNow); !ok || !reflect.DeepEqual(users, testUsers) {
		t.Errorf("loaded Fresh() = %v, %v; want %v", users, ok, testUsers)
	}
}

func TestLoadMissingFileYieldsEmptyStore(t *testing.T) {
	store, err := Load(filepath.Join(t.TempDir(), "missing.yaml"))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(store.Orgs) != 0 {
		t.Errorf("Teams = %v, want empty", store.Orgs)
	}
}

func TestUsersIgnoresTTL(t *testing.T) {
	store := New(filepath.Join(t.TempDir(), appdir.MentionUsersFile))
	store.Put(testOrg, testUsers, testNow.Add(-2*TTL))

	if users := store.Users(testOrg); !reflect.DeepEqual(users, testUsers) {
		t.Errorf("Users() = %v, want %v", users, testUsers)
	}
	if users := store.Users("other-org"); users != nil {
		t.Errorf("Users() = %v, want nil for an uncached organization", users)
	}
}
