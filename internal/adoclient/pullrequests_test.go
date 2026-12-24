// Shared file: keep in sync with cmdban/internal/adoclient/pullrequests_test.go.

package adoclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"
)

func TestListPullRequestsReadsEveryPageWhenTopIsZero(t *testing.T) {
	var skips []string
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/proj/_apis/git/repositories/repo-1/pullrequests" {
			t.Errorf("path = %q", r.URL.Path)
		}
		query := r.URL.Query()
		if query.Get("searchCriteria.status") != PullRequestStatusActive || query.Get("$top") != strconv.Itoa(pullRequestPageSize) {
			t.Errorf("query = %v", query)
		}
		skips = append(skips, query.Get("$skip"))
		count := pullRequestPageSize
		if query.Get("$skip") != "" {
			count = 1
		}
		prs := make([]PullRequest, count)
		for i := range prs {
			prs[i].PullRequestID = len(skips)*1000 + i
		}
		json.NewEncoder(w).Encode(valueList[PullRequest]{Value: prs})
	})

	prs, err := c.ListPullRequests(context.Background(), "proj", PullRequestSearch{RepositoryID: "repo-1", Status: PullRequestStatusActive})
	if err != nil {
		t.Fatal(err)
	}
	if len(prs) != pullRequestPageSize+1 || len(skips) != 2 || skips[0] != "" || skips[1] != strconv.Itoa(pullRequestPageSize) {
		t.Errorf("got %d PRs over skips %v, want two pages", len(prs), skips)
	}
}

func TestListPullRequestsWithTopReadsOnePageOfTheProject(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path != "/org/proj/_apis/git/pullrequests" || query.Get("$top") != "20" || query.Get("searchCriteria.creatorId") != "me" || query.Has("$skip") {
			t.Errorf("request = %s?%s", r.URL.Path, r.URL.RawQuery)
		}
		fmt.Fprint(w, `{"value":[{"pullRequestId":7}]}`)
	})
	prs, err := c.ListPullRequests(context.Background(), "proj", PullRequestSearch{CreatorID: "me", Top: 20})
	if err != nil || len(prs) != 1 || prs[0].PullRequestID != 7 {
		t.Fatalf("prs = %+v, err = %v", prs, err)
	}
}

func TestGetPullRequestDecodesTheFieldsBothAppsUse(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/pr-project/_apis/git/repositories/repo-1/pullrequests/42" {
			t.Errorf("path = %q", r.URL.Path)
		}
		fmt.Fprint(w, `{
			"pullRequestId": 42, "title": "T", "status": "completed", "mergeStatus": "succeeded", "isDraft": true,
			"sourceRefName": "refs/heads/feature", "targetRefName": "refs/heads/main",
			"creationDate": "2026-01-02T03:04:05.123Z", "closedDate": "0001-01-01T00:00:00",
			"createdBy": {"id": "u1", "displayName": "Jane", "uniqueName": "jane@contoso.com", "imageUrl": "http://img"},
			"repository": {"id": "repo-1", "name": "Repo", "webUrl": "https://dev.azure.com/org/proj/_git/Repo", "project": {"id": "p1", "name": "Proj"}},
			"reviewers": [{"id": "u2", "displayName": "John", "vote": 10, "isRequired": true}],
			"lastMergeCommit": {"commitId": "abc"}, "lastMergeSourceCommit": {"commitId": "src"}
		}`)
	})
	pr, err := c.GetPullRequest(context.Background(), "pr-project", "repo-1", 42)
	if err != nil {
		t.Fatal(err)
	}
	if pr.CreatedBy.ImageURL != "http://img" || pr.Repository.Project.Name != "Proj" || pr.Reviewers[0].ID != "u2" || !pr.Reviewers[0].IsRequired {
		t.Errorf("pr = %+v", pr)
	}
	if !pr.CreationDate.Equal(time.Date(2026, 1, 2, 3, 4, 5, 123e6, time.UTC)) || !pr.ClosedDate.IsZero() {
		t.Errorf("dates = %v / %v", pr.CreationDate, pr.ClosedDate)
	}
	if pr.WebURL() != "https://dev.azure.com/org/proj/_git/Repo/pullrequest/42" || pr.LastMergeSourceCommit.CommitID != "src" {
		t.Errorf("web URL = %q", pr.WebURL())
	}
}

func TestWebURLIsEmptyWithoutARepositoryWebURL(t *testing.T) {
	if got := (PullRequest{PullRequestID: 1}).WebURL(); got != "" {
		t.Errorf("WebURL = %q", got)
	}
}

func TestCountVotes(t *testing.T) {
	reviewers := []Reviewer{{Vote: VoteApproved}, {Vote: VoteApprovedWithSuggestions}, {Vote: VoteNone}, {Vote: VoteWaitingForAuthor}, {Vote: VoteRejected}}
	if approvals, rejections := CountVotes(reviewers); approvals != 2 || rejections != 1 {
		t.Errorf("CountVotes = %d, %d; want 2, 1", approvals, rejections)
	}
}

func TestUpdatePullRequestSendsOnlyTheSetFields(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		json.NewDecoder(r.Body).Decode(&body)
		if r.Method != http.MethodPatch || len(body) != 1 || body["isDraft"] != false {
			t.Errorf("%s body = %v, want only isDraft=false", r.Method, body)
		}
	})
	isDraft := false
	if err := c.UpdatePullRequest(context.Background(), "proj", "repo", 1, PullRequestUpdate{IsDraft: &isDraft}); err != nil {
		t.Fatal(err)
	}
}

func TestSetReviewerVotePutsTheVote(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		var body reviewerVote
		json.NewDecoder(r.Body).Decode(&body)
		if r.Method != http.MethodPut || r.URL.Path != "/org/proj/_apis/git/repositories/repo/pullrequests/3/reviewers/me" || body.Vote != VoteRejected {
			t.Errorf("request = %s %s %+v", r.Method, r.URL.Path, body)
		}
	})
	if err := c.SetReviewerVote(context.Background(), "proj", "repo", 3, "me", VoteRejected); err != nil {
		t.Fatal(err)
	}
}

func TestCreatePullRequestPostsTheNewPullRequest(t *testing.T) {
	want := NewPullRequest{SourceRefName: "refs/heads/feature", TargetRefName: "refs/heads/main", Title: "T", Description: "D", IsDraft: true}
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		var got NewPullRequest
		json.NewDecoder(r.Body).Decode(&got)
		if r.Method != http.MethodPost || r.URL.Path != "/org/proj/_apis/git/repositories/repo/pullrequests" || got != want {
			t.Errorf("request = %s %s %+v", r.Method, r.URL.Path, got)
		}
		fmt.Fprint(w, `{"pullRequestId":12,"isDraft":true}`)
	})
	created, err := c.CreatePullRequest(context.Background(), "proj", "repo", want)
	if err != nil || created.PullRequestID != 12 || !created.IsDraft {
		t.Fatalf("created = %+v, err = %v", created, err)
	}
}
