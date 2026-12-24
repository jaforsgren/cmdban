// Shared file: keep in sync with cmdban/internal/adoclient/pullrequests.go.

package adoclient

import (
	"context"
	"fmt"
	"net/url"
	"strconv"
)

// Pull request statuses, as stored on a pull request and as search criteria.
const (
	PullRequestStatusActive    = "active"
	PullRequestStatusCompleted = "completed"
	PullRequestStatusAbandoned = "abandoned"
	// PullRequestStatusAll is search-only: pull requests in every status.
	PullRequestStatusAll = "all"
)

// Merge statuses of a pull request's trial merge.
const (
	MergeStatusSucceeded = "succeeded"
	MergeStatusConflicts = "conflicts"
	MergeStatusQueued    = "queued"
)

// Reviewer votes.
const (
	VoteApproved                = 10
	VoteApprovedWithSuggestions = 5
	VoteNone                    = 0
	VoteWaitingForAuthor        = -5
	VoteRejected                = -10
)

// pullRequestPageSize is the page read when a search asks for every matching pull request.
const pullRequestPageSize = 100

type ProjectRef struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Repository struct {
	ID      string     `json:"id"`
	Name    string     `json:"name"`
	WebURL  string     `json:"webUrl"`
	Project ProjectRef `json:"project"`
}

type CommitRef struct {
	CommitID string `json:"commitId"`
}

type Reviewer struct {
	IdentityRef
	Vote       int  `json:"vote"`
	IsRequired bool `json:"isRequired"`
}

type PullRequest struct {
	PullRequestID         int         `json:"pullRequestId"`
	Title                 string      `json:"title"`
	Description           string      `json:"description"`
	Status                string      `json:"status"`
	MergeStatus           string      `json:"mergeStatus"`
	IsDraft               bool        `json:"isDraft"`
	SourceRefName         string      `json:"sourceRefName"`
	TargetRefName         string      `json:"targetRefName"`
	CreationDate          Time        `json:"creationDate"`
	ClosedDate            Time        `json:"closedDate"`
	CreatedBy             IdentityRef `json:"createdBy"`
	Repository            Repository  `json:"repository"`
	Reviewers             []Reviewer  `json:"reviewers"`
	LastMergeCommit       CommitRef   `json:"lastMergeCommit"`
	LastMergeSourceCommit CommitRef   `json:"lastMergeSourceCommit"`
	LastMergeTargetCommit CommitRef   `json:"lastMergeTargetCommit"`
}

// WebURL is the pull request's page in the browser, or "" when the response carries no
// repository web URL.
func (pr PullRequest) WebURL() string {
	if pr.Repository.WebURL == "" {
		return ""
	}
	return fmt.Sprintf("%s/pullrequest/%d", pr.Repository.WebURL, pr.PullRequestID)
}

// CountVotes counts approvals (with or without suggestions) and rejections.
func CountVotes(reviewers []Reviewer) (approvals, rejections int) {
	for _, r := range reviewers {
		switch r.Vote {
		case VoteApproved, VoteApprovedWithSuggestions:
			approvals++
		case VoteRejected:
			rejections++
		}
	}
	return approvals, rejections
}

// PullRequestSearch narrows ListPullRequests. An empty RepositoryID searches the whole project,
// an empty Status means active pull requests, and a zero Top reads every match.
type PullRequestSearch struct {
	RepositoryID string
	Status       string
	CreatorID    string
	Top          int
}

func (c *Client) pullRequestsURL(project string, search PullRequestSearch, top, skip int) string {
	query := url.Values{
		"$top":        {strconv.Itoa(top)},
		"api-version": {APIVersion},
	}
	if skip > 0 {
		query.Set("$skip", strconv.Itoa(skip))
	}
	if search.Status != "" {
		query.Set("searchCriteria.status", search.Status)
	}
	if search.CreatorID != "" {
		query.Set("searchCriteria.creatorId", search.CreatorID)
	}
	if search.RepositoryID == "" {
		return fmt.Sprintf("%s/_apis/git/pullrequests?%s", c.ProjectURL(project), query.Encode())
	}
	return fmt.Sprintf("%s/_apis/git/repositories/%s/pullrequests?%s", c.ProjectURL(project), url.PathEscape(search.RepositoryID), query.Encode())
}

// ListPullRequests returns the matching pull requests, newest first. The endpoint pages with
// $top/$skip rather than a continuation token.
func (c *Client) ListPullRequests(ctx context.Context, project string, search PullRequestSearch) ([]PullRequest, error) {
	if search.Top > 0 {
		var page valueList[PullRequest]
		if err := c.Get(ctx, c.pullRequestsURL(project, search, search.Top, 0), &page); err != nil {
			return nil, err
		}
		return page.Value, nil
	}

	var all []PullRequest
	for skip := 0; ; skip += pullRequestPageSize {
		var page valueList[PullRequest]
		if err := c.Get(ctx, c.pullRequestsURL(project, search, pullRequestPageSize, skip), &page); err != nil {
			return nil, err
		}
		all = append(all, page.Value...)
		if len(page.Value) < pullRequestPageSize {
			return all, nil
		}
	}
}

// pullRequestURL locates a pull request; project is the pull request's own project, which can
// differ from the project it is looked at from.
func (c *Client) pullRequestURL(project, repositoryID string, pullRequestID int) string {
	return fmt.Sprintf("%s/_apis/git/repositories/%s/pullrequests/%d", c.ProjectURL(project), url.PathEscape(repositoryID), pullRequestID)
}

func (c *Client) GetPullRequest(ctx context.Context, project, repositoryID string, pullRequestID int) (PullRequest, error) {
	var pr PullRequest
	err := c.Get(ctx, fmt.Sprintf("%s?api-version=%s", c.pullRequestURL(project, repositoryID, pullRequestID), APIVersion), &pr)
	return pr, err
}

// PullRequestUpdate changes only the fields that are set.
type PullRequestUpdate struct {
	Description *string `json:"description,omitempty"`
	IsDraft     *bool   `json:"isDraft,omitempty"`
}

func (c *Client) UpdatePullRequest(ctx context.Context, project, repositoryID string, pullRequestID int, update PullRequestUpdate) error {
	updateURL := fmt.Sprintf("%s?api-version=%s", c.pullRequestURL(project, repositoryID, pullRequestID), APIVersion)
	return c.Patch(ctx, updateURL, ContentTypeJSON, update, nil)
}

type reviewerVote struct {
	Vote int `json:"vote"`
}

// SetReviewerVote casts reviewerID's vote, adding them as a reviewer when they aren't one yet.
func (c *Client) SetReviewerVote(ctx context.Context, project, repositoryID string, pullRequestID int, reviewerID string, vote int) error {
	reviewerURL := fmt.Sprintf("%s/reviewers/%s?api-version=%s", c.pullRequestURL(project, repositoryID, pullRequestID), url.PathEscape(reviewerID), APIVersion)
	return c.Put(ctx, reviewerURL, reviewerVote{Vote: vote}, nil)
}

// NewPullRequest is what CreatePullRequest opens; the ref names are full refs such as
// refs/heads/main.
type NewPullRequest struct {
	SourceRefName string `json:"sourceRefName"`
	TargetRefName string `json:"targetRefName"`
	Title         string `json:"title"`
	Description   string `json:"description"`
	IsDraft       bool   `json:"isDraft"`
}

func (c *Client) CreatePullRequest(ctx context.Context, project, repositoryID string, pr NewPullRequest) (PullRequest, error) {
	createURL := fmt.Sprintf("%s/_apis/git/repositories/%s/pullrequests?api-version=%s", c.ProjectURL(project), url.PathEscape(repositoryID), APIVersion)
	var created PullRequest
	err := c.Post(ctx, createURL, pr, &created)
	return created, err
}
