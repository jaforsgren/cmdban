// Shared file: keep in sync with cmdban/internal/adoclient/identities.go.

package adoclient

import (
	"context"
	"fmt"
	"net/url"
	"strings"
)

// IdentityRef is a person or group as Azure DevOps refers to them in work items, pull requests
// and comments.
type IdentityRef struct {
	DisplayName string `json:"displayName"`
	ID          string `json:"id"`
	UniqueName  string `json:"uniqueName,omitempty"`
	ImageURL    string `json:"imageUrl,omitempty"`
	// IsContainer marks a group, which can't be mentioned as a person.
	IsContainer bool `json:"isContainer,omitempty"`
}

// AuthenticatedUser is the owner of the client's token. AccountName is the uniqueName work item
// fields such as System.AssignedTo accept.
type AuthenticatedUser struct {
	ID          string
	AccountName string
}

type connectionData struct {
	AuthenticatedUser struct {
		ID         string `json:"id"`
		Properties struct {
			Account struct {
				Value string `json:"$value"`
			} `json:"Account"`
		} `json:"properties"`
	} `json:"authenticatedUser"`
}

// AuthenticatedUser resolves the token's owner; it fails with ErrNoAuthenticatedUser when Azure
// DevOps answers without one.
func (c *Client) AuthenticatedUser(ctx context.Context) (AuthenticatedUser, error) {
	var data connectionData
	if err := c.Get(ctx, c.OrgURL()+"/_apis/connectionData", &data); err != nil {
		return AuthenticatedUser{}, err
	}
	if data.AuthenticatedUser.ID == "" {
		return AuthenticatedUser{}, ErrNoAuthenticatedUser
	}
	return AuthenticatedUser{
		ID:          data.AuthenticatedUser.ID,
		AccountName: data.AuthenticatedUser.Properties.Account.Value,
	}, nil
}

// userEntitlementsAPIVersion is the first version of the user entitlements endpoint that pages
// with a continuation token.
const userEntitlementsAPIVersion = "7.1"

type graphUser struct {
	DisplayName   string `json:"displayName"`
	PrincipalName string `json:"principalName"`
}

type userEntitlement struct {
	ID   string    `json:"id"`
	User graphUser `json:"user"`
}

type userEntitlementList struct {
	Items             []userEntitlement `json:"items"`
	ContinuationToken string            `json:"continuationToken"`
}

func (c *Client) userEntitlementsURL(continuationToken string) string {
	entitlementsURL := fmt.Sprintf("%s/%s/_apis/userentitlements?api-version=%s", c.entitlementsHost, url.PathEscape(c.org), userEntitlementsAPIVersion)
	return withContinuationToken(entitlementsURL, continuationToken)
}

// ListOrgUsers returns everyone with access to the organization, the people a comment can
// mention. Users without an account name are left out. The endpoint pages with a continuation
// token in the response body rather than in a header.
func (c *Client) ListOrgUsers(ctx context.Context) ([]IdentityRef, error) {
	var users []IdentityRef
	continuationToken := ""
	for {
		var page userEntitlementList
		if err := c.Get(ctx, c.userEntitlementsURL(continuationToken), &page); err != nil {
			return nil, err
		}
		for _, entitlement := range page.Items {
			if entitlement.ID != "" && entitlement.User.PrincipalName != "" {
				users = append(users, IdentityRef{
					ID:          entitlement.ID,
					DisplayName: entitlement.User.DisplayName,
					UniqueName:  entitlement.User.PrincipalName,
				})
			}
		}
		if page.ContinuationToken == "" {
			return users, nil
		}
		continuationToken = page.ContinuationToken
	}
}

// teamMembersPageSize covers a whole team in one request; the endpoint's default page is 100
// members.
const teamMembersPageSize = 1000

type teamMember struct {
	Identity IdentityRef `json:"identity"`
}

// ListTeamMembers returns a team's direct members, groups included.
func (c *Client) ListTeamMembers(ctx context.Context, project, team string) ([]IdentityRef, error) {
	membersURL := fmt.Sprintf(
		"%s/_apis/projects/%s/teams/%s/members?$top=%d&api-version=%s",
		c.OrgURL(), url.PathEscape(project), url.PathEscape(team), teamMembersPageSize, APIVersion,
	)
	var page valueList[teamMember]
	if err := c.Get(ctx, membersURL, &page); err != nil {
		return nil, err
	}
	members := make([]IdentityRef, len(page.Value))
	for i, member := range page.Value {
		members[i] = member.Identity
	}
	return members, nil
}

type identity struct {
	ID                  string `json:"id"`
	ProviderDisplayName string `json:"providerDisplayName"`
	CustomDisplayName   string `json:"customDisplayName"`
	IsContainer         bool   `json:"isContainer"`
	Properties          struct {
		Account struct {
			Value string `json:"$value"`
		} `json:"Account"`
	} `json:"properties"`
}

func (i identity) ref() IdentityRef {
	displayName := i.CustomDisplayName
	if displayName == "" {
		displayName = i.ProviderDisplayName
	}
	return IdentityRef{ID: i.ID, DisplayName: displayName, UniqueName: i.Properties.Account.Value, IsContainer: i.IsContainer}
}

// identityIDSeparator joins the identityIds query value.
const identityIDSeparator = ","

// ResolveIdentities looks up identities by ID, such as the IDs @<id> mentions carry, without
// needing the organization's user list.
func (c *Client) ResolveIdentities(ctx context.Context, ids []string) ([]IdentityRef, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	identitiesURL := fmt.Sprintf(
		"%s/%s/_apis/identities?identityIds=%s&api-version=%s",
		c.identitiesHost, url.PathEscape(c.org), url.QueryEscape(strings.Join(ids, identityIDSeparator)), APIVersion,
	)
	var page valueList[identity]
	if err := c.Get(ctx, identitiesURL, &page); err != nil {
		return nil, err
	}
	refs := make([]IdentityRef, 0, len(page.Value))
	for _, found := range page.Value {
		refs = append(refs, found.ref())
	}
	return refs, nil
}

// MentionablePeople drops groups, identities without an account name and repeats, keeping the
// first occurrence's order.
func MentionablePeople(identities []IdentityRef) []IdentityRef {
	seen := make(map[string]bool, len(identities))
	var people []IdentityRef
	for _, identity := range identities {
		if identity.IsContainer || identity.ID == "" || identity.UniqueName == "" || seen[identity.ID] {
			continue
		}
		seen[identity.ID] = true
		people = append(people, identity)
	}
	return people
}
