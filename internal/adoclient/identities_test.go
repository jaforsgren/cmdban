// Shared file: keep in sync with cmdban/internal/adoclient/identities_test.go.

package adoclient

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestAuthenticatedUserReadsConnectionData(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/_apis/connectionData" {
			t.Errorf("path = %q", r.URL.Path)
		}
		fmt.Fprint(w, `{"authenticatedUser":{"id":"u1","properties":{"Account":{"$value":"jane@contoso.com"}}}}`)
	})
	user, err := c.AuthenticatedUser(context.Background())
	if err != nil || user != (AuthenticatedUser{ID: "u1", AccountName: "jane@contoso.com"}) {
		t.Fatalf("user = %+v, err = %v", user, err)
	}
}

func TestAuthenticatedUserWithoutAnIDFails(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"authenticatedUser":{}}`)
	})
	if _, err := c.AuthenticatedUser(context.Background()); !errors.Is(err, ErrNoAuthenticatedUser) {
		t.Fatalf("err = %v, want ErrNoAuthenticatedUser", err)
	}
}

func TestListOrgUsersFollowsBodyContinuationTokens(t *testing.T) {
	var requests []*url.URL
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL)
		if r.URL.Query().Get("continuationToken") == "" {
			fmt.Fprint(w, `{"items":[
				{"id":"11111111-aaaa","user":{"displayName":"Jane Doe","principalName":"jane@contoso.com"}},
				{"id":"33333333-cccc","user":{"displayName":"No Account"}}
			],"continuationToken":"page 2"}`)
			return
		}
		fmt.Fprint(w, `{"items":[{"id":"22222222-bbbb","user":{"displayName":"John Smith","principalName":"john@contoso.com"}}]}`)
	})

	users, err := c.ListOrgUsers(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := []IdentityRef{
		{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"},
		{ID: "22222222-bbbb", DisplayName: "John Smith", UniqueName: "john@contoso.com"},
	}
	if !reflect.DeepEqual(users, want) {
		t.Errorf("users = %+v, want %+v", users, want)
	}
	if len(requests) != 2 || requests[0].Path != "/org/_apis/userentitlements" || requests[1].Query().Get("continuationToken") != "page 2" {
		t.Errorf("requests = %v, want the first page then the continuation", requests)
	}
}

func TestListTeamMembersKeepsGroups(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/_apis/projects/proj/teams/team/members" {
			t.Errorf("path = %q", r.URL.Path)
		}
		fmt.Fprint(w, `{"value":[{"identity":{"id":"g","isContainer":true}},{"identity":{"id":"u","uniqueName":"u@x"}}]}`)
	})
	members, err := c.ListTeamMembers(context.Background(), "proj", "team")
	if err != nil || len(members) != 2 || !members[0].IsContainer {
		t.Fatalf("members = %+v, err = %v", members, err)
	}
}

func TestResolveIdentitiesPrefersTheCustomDisplayName(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/_apis/identities" || r.URL.Query().Get("identityIds") != "a,b" {
			t.Errorf("request = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		fmt.Fprint(w, `{"value":[
			{"id":"a","providerDisplayName":"Jane Doe","properties":{"Account":{"$value":"jane@contoso.com"}}},
			{"id":"b","providerDisplayName":"John","customDisplayName":"Johnny"}
		]}`)
	})
	refs, err := c.ResolveIdentities(context.Background(), []string{"a", "b"})
	want := []IdentityRef{{ID: "a", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"}, {ID: "b", DisplayName: "Johnny"}}
	if err != nil || !reflect.DeepEqual(refs, want) {
		t.Fatalf("refs = %+v, err = %v", refs, err)
	}
}

func TestResolveIdentitiesWithoutIDsSendsNothing(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		t.Error("nothing should be sent")
	})
	if refs, err := c.ResolveIdentities(context.Background(), nil); refs != nil || err != nil {
		t.Fatalf("refs = %v, err = %v", refs, err)
	}
}

func TestMentionablePeopleDropsGroupsUnnamedAndRepeats(t *testing.T) {
	people := MentionablePeople([]IdentityRef{
		{ID: "g", UniqueName: "vstfs:///team", IsContainer: true},
		{ID: "1", UniqueName: "jane@contoso.com"},
		{ID: "2"},
		{ID: "1", UniqueName: "jane@contoso.com"},
		{ID: "3", UniqueName: "john@contoso.com"},
	})
	var ids []string
	for _, p := range people {
		ids = append(ids, p.ID)
	}
	if strings.Join(ids, ",") != "1,3" {
		t.Errorf("ids = %v, want 1,3", ids)
	}
}

func TestListProjectsFollowsContinuationHeaders(t *testing.T) {
	var tokens []string
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/_apis/projects" {
			t.Errorf("path = %q", r.URL.Path)
		}
		token := r.URL.Query().Get("continuationToken")
		tokens = append(tokens, token)
		if token == "" {
			w.Header().Set("x-ms-continuationtoken", "next page")
			fmt.Fprint(w, `{"value":[{"id":"1","name":"A"}]}`)
			return
		}
		fmt.Fprint(w, `{"value":[{"id":"2","name":"B"}]}`)
	})
	projects, err := c.ListProjects(context.Background())
	if err != nil || len(projects) != 2 || projects[1].Name != "B" {
		t.Fatalf("projects = %+v, err = %v", projects, err)
	}
	if len(tokens) != 2 || tokens[1] != "next page" {
		t.Errorf("tokens = %q", tokens)
	}
}
