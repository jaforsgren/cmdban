package azuredevops

import (
	"cmp"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jaforsgren/cmdban/internal/adoclient"
	"github.com/jaforsgren/cmdban/internal/config"
)

const (
	pullRequestArtifactPrefix = "vstfs:///Git/PullRequestId/"
	relationArtifactLink      = "ArtifactLink"
	pullRequestRefParts       = 3 // project, repository, pull request ID

	// pipelineQueueSlack widens the build search window so a pipeline queued
	// the instant the PR completed isn't missed by clock skew.
	pipelineQueueSlack = time.Minute
	pipelineSearchTop  = 100

	// myPullRequestsPerProject bounds each project's query; the picker shows
	// the most recent across all projects.
	myPullRequestsPerProject = 20
	myPullRequestsShown      = 30
	pullRequestLinkName      = "Pull Request"
)

// LinkablePullRequest is one of the user's PRs offered for linking.
type LinkablePullRequest struct {
	Ref        PullRequestRef
	Title      string
	Status     string
	Repository string
}

// PullRequestRef locates a pull request linked from a work item. The project
// is the PR's own project, which can differ from the board's.
type PullRequestRef struct {
	ProjectID    string
	RepositoryID string
	ID           int
}

// PullRequestSummary is what the task side pane shows for a linked PR.
type PullRequestSummary struct {
	ID           int
	Title        string
	Description  string
	Status       string
	IsDraft      bool
	URL          string
	Approvals    int
	Rejections   int
	CommentCount int
	Pipelines    []PipelineRun
}

// MissingClosedDateError is a completed PR whose closed date ADO left out,
// without which its merge commit's builds can't be searched.
type MissingClosedDateError struct {
	PullRequestID int
}

func (e *MissingClosedDateError) Error() string {
	return fmt.Sprintf("PR %d has no closed date", e.PullRequestID)
}

// PullRequestLink is a linked PR's repository and web page.
type PullRequestLink struct {
	Repository string
	URL        string
}

// PipelineRun is a build of a PR's merge commit.
type PipelineRun struct {
	Name   string
	Number string
	Status string
	Result string
	URL    string
}

// parsePullRequestRefs extracts the PR links from a work item's relations.
// The link encodes project/repository/ID with an escaped slash whose case
// varies between links.
func parsePullRequestRefs(relations []WorkItemRelation) []PullRequestRef {
	var refs []PullRequestRef
	for _, rel := range relations {
		if rel.Rel != relationArtifactLink || !strings.HasPrefix(rel.URL, pullRequestArtifactPrefix) {
			continue
		}
		decoded, err := url.PathUnescape(strings.TrimPrefix(rel.URL, pullRequestArtifactPrefix))
		if err != nil {
			continue
		}
		parts := strings.Split(decoded, "/")
		if len(parts) != pullRequestRefParts {
			continue
		}
		id, err := strconv.Atoi(parts[2])
		if err != nil {
			continue
		}
		refs = append(refs, PullRequestRef{ProjectID: parts[0], RepositoryID: parts[1], ID: id})
	}
	return refs
}

func pipelineRunsForCommit(builds []Build, commitID string) []PipelineRun {
	var runs []PipelineRun
	for _, b := range builds {
		if b.SourceVersion != commitID {
			continue
		}
		runs = append(runs, PipelineRun{
			Name:   b.Definition.Name,
			Number: b.BuildNumber,
			Status: b.Status,
			Result: b.Result,
			URL:    b.Links.Web.Href,
		})
	}
	return runs
}

// pullRequestArtifactURL builds the vstfs link ADO uses to tie a PR to a
// work item; the inverse of parsePullRequestRefs.
func pullRequestArtifactURL(ref PullRequestRef) string {
	return fmt.Sprintf("%s%s%%2F%s%%2F%d", pullRequestArtifactPrefix, ref.ProjectID, ref.RepositoryID, ref.ID)
}

// linkablePullRequests drops PRs already linked and keeps the newest first.
func linkablePullRequests(prs []adoclient.PullRequest, linked []PullRequestRef) []LinkablePullRequest {
	isLinked := make(map[int]bool, len(linked))
	for _, ref := range linked {
		isLinked[ref.ID] = true
	}
	slices.SortFunc(prs, func(a, b adoclient.PullRequest) int { return cmp.Compare(b.PullRequestID, a.PullRequestID) })

	var linkable []LinkablePullRequest
	for _, pr := range prs {
		if isLinked[pr.PullRequestID] {
			continue
		}
		linkable = append(linkable, LinkablePullRequest{
			Ref:        PullRequestRef{ProjectID: pr.Repository.Project.ID, RepositoryID: pr.Repository.ID, ID: pr.PullRequestID},
			Title:      pr.Title,
			Status:     pr.Status,
			Repository: pr.Repository.Name,
		})
	}
	return linkable[:min(len(linkable), myPullRequestsShown)]
}

func (c *Client) FetchWorkItemRelations(workItemID int) ([]WorkItemRelation, error) {
	itemURL := fmt.Sprintf("%s/_apis/wit/workitems/%d?$expand=relations&api-version=%s", c.baseURL(), workItemID, apiVersion)
	var item WorkItemWithRelations
	if err := c.get(itemURL, &item); err != nil {
		return nil, err
	}
	return item.Relations, nil
}

func (c *Client) FetchPullRequest(ref PullRequestRef) (adoclient.PullRequest, error) {
	return c.ado.GetPullRequest(requestContext(), ref.ProjectID, ref.RepositoryID, ref.ID)
}

func (c *Client) FetchPullRequestThreads(ref PullRequestRef) ([]adoclient.Thread, error) {
	return c.ado.ListThreads(requestContext(), ref.ProjectID, ref.RepositoryID, ref.ID)
}

// FetchMergeCommitBuilds lists the builds of a completed PR's merge commit:
// builds of the repository's target branch queued since the PR closed,
// narrowed to the merge commit.
func (c *Client) FetchMergeCommitBuilds(ref PullRequestRef, pr adoclient.PullRequest) ([]PipelineRun, error) {
	if pr.ClosedDate.IsZero() {
		return nil, &MissingClosedDateError{PullRequestID: pr.PullRequestID}
	}
	query := url.Values{
		"repositoryId":   {ref.RepositoryID},
		"repositoryType": {"TfsGit"},
		"branchName":     {pr.TargetRefName},
		"minTime":        {pr.ClosedDate.Add(-pipelineQueueSlack).UTC().Format(time.RFC3339)},
		"queryOrder":     {"queueTimeAscending"},
		"$top":           {strconv.Itoa(pipelineSearchTop)},
		"api-version":    {apiVersion},
	}
	buildsURL := fmt.Sprintf("%s/_apis/build/builds?%s", c.ado.ProjectURL(ref.ProjectID), query.Encode())
	var resp BuildListResponse
	if err := c.get(buildsURL, &resp); err != nil {
		return nil, err
	}
	return pipelineRunsForCommit(resp.Value, pr.LastMergeCommit.CommitID), nil
}

func (c *Client) pullRequestSummary(ref PullRequestRef) (PullRequestSummary, error) {
	pr, err := c.FetchPullRequest(ref)
	if err != nil {
		return PullRequestSummary{}, fmt.Errorf("fetching PR %d: %w", ref.ID, err)
	}
	threads, err := c.FetchPullRequestThreads(ref)
	if err != nil {
		return PullRequestSummary{}, fmt.Errorf("fetching PR %d threads: %w", ref.ID, err)
	}
	approvals, rejections := adoclient.CountVotes(pr.Reviewers)
	summary := PullRequestSummary{
		ID:           pr.PullRequestID,
		Title:        pr.Title,
		Description:  pr.Description,
		Status:       pr.Status,
		IsDraft:      pr.IsDraft,
		URL:          pr.WebURL(),
		Approvals:    approvals,
		Rejections:   rejections,
		CommentCount: adoclient.CountHumanComments(threads),
	}
	if pr.Status == adoclient.PullRequestStatusCompleted && pr.LastMergeCommit.CommitID != "" {
		summary.Pipelines, err = c.FetchMergeCommitBuilds(ref, pr)
		if err != nil {
			return PullRequestSummary{}, fmt.Errorf("fetching PR %d pipelines: %w", ref.ID, err)
		}
	}
	return summary, nil
}

// fetchPullRequestsCreatedBy lists a creator's PRs in every project of the
// org, since a board's work items can link PRs from other projects.
func (c *Client) fetchPullRequestsCreatedBy(creatorID string) ([]adoclient.PullRequest, error) {
	projects, err := c.ado.ListProjects(requestContext())
	if err != nil {
		return nil, fmt.Errorf("fetching projects: %w", err)
	}
	search := adoclient.PullRequestSearch{CreatorID: creatorID, Status: adoclient.PullRequestStatusAll, Top: myPullRequestsPerProject}
	var all []adoclient.PullRequest
	for _, project := range projects {
		prs, err := c.ado.ListPullRequests(requestContext(), project.Name, search)
		if err != nil {
			return nil, fmt.Errorf("listing pull requests in %q: %w", project.Name, err)
		}
		all = append(all, prs...)
	}
	return all, nil
}

func (c *Client) addPullRequestLink(workItemID int, ref PullRequestRef) error {
	itemURL := fmt.Sprintf("%s/_apis/wit/workitems/%d?api-version=%s", c.baseURL(), workItemID, apiVersion)
	ops := []PatchOperation{{
		Op:   "add",
		Path: "/relations/-",
		Value: RelationPatchValue{
			Rel:        relationArtifactLink,
			URL:        pullRequestArtifactURL(ref),
			Attributes: map[string]string{"name": pullRequestLinkName},
		},
	}}
	return c.patchJSON(itemURL, "application/json-patch+json", ops, nil)
}

// FetchMyLinkablePullRequests lists the PAT owner's own PRs, newest first,
// leaving out those already linked to the work item.
func FetchMyLinkablePullRequests(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int) ([]LinkablePullRequest, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	user, err := client.ado.AuthenticatedUser(requestContext())
	if err != nil {
		return nil, fmt.Errorf("resolving current user: %w", err)
	}
	prs, err := client.fetchPullRequestsCreatedBy(user.ID)
	if err != nil {
		return nil, err
	}
	relations, err := client.FetchWorkItemRelations(workItemID)
	if err != nil {
		return nil, fmt.Errorf("fetching work item %d links: %w", workItemID, err)
	}
	return linkablePullRequests(prs, parsePullRequestRefs(relations)), nil
}

// LinkPullRequest links a pull request to a work item.
func LinkPullRequest(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int, ref PullRequestRef) error {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	if err := client.addPullRequestLink(workItemID, ref); err != nil {
		return fmt.Errorf("linking PR %d to work item %d: %w", ref.ID, workItemID, err)
	}
	return nil
}

// FetchLinkedPullRequests returns a summary of every PR linked to the work
// item, including pipeline runs of the merge commit for completed PRs.
func FetchLinkedPullRequests(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int) ([]PullRequestSummary, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	refs, err := client.linkedPullRequestRefs(workItemID)
	if err != nil {
		return nil, err
	}
	summaries := make([]PullRequestSummary, 0, len(refs))
	for _, ref := range refs {
		summary, err := client.pullRequestSummary(ref)
		if err != nil {
			return nil, err
		}
		summaries = append(summaries, summary)
	}
	return summaries, nil
}

// FetchLinkedPullRequestLinks returns the repository and web page of every
// PR linked to the work item, without the side pane's reviews and pipelines.
func FetchLinkedPullRequestLinks(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int) ([]PullRequestLink, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	refs, err := client.linkedPullRequestRefs(workItemID)
	if err != nil {
		return nil, err
	}
	links := make([]PullRequestLink, 0, len(refs))
	for _, ref := range refs {
		pr, err := client.FetchPullRequest(ref)
		if err != nil {
			return nil, fmt.Errorf("fetching PR %d: %w", ref.ID, err)
		}
		links = append(links, PullRequestLink{Repository: pr.Repository.Name, URL: pr.WebURL()})
	}
	return links, nil
}

func (c *Client) linkedPullRequestRefs(workItemID int) ([]PullRequestRef, error) {
	relations, err := c.FetchWorkItemRelations(workItemID)
	if err != nil {
		return nil, fmt.Errorf("fetching work item %d links: %w", workItemID, err)
	}
	return parsePullRequestRefs(relations), nil
}
