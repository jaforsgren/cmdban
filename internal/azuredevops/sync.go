package azuredevops

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/jaforsgren/cmdban/internal/adoclient"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/task"
)

func stateForLane(cfg *config.AzureDevOpsConfig, lane task.Status) string {
	if state, ok := cfg.ColumnMap[string(lane)]; ok {
		return state
	}
	return string(lane)
}

func laneForState(cfg *config.AzureDevOpsConfig, state string) task.Status {
	for lane, s := range cfg.ColumnMap {
		if strings.EqualFold(s, state) {
			return task.Status(lane)
		}
	}
	return task.StatusBacklog
}

// laneForBoardColumn resolves a work item's lane from its column on the
// configured board, which is where moves write it. Items not on the configured board (other teams' boards, or types the board
// doesn't carry) fall back to the first column whose state mapping matches,
// then to the board's first column so they never vanish from the view.
//
// The column is trusted only while it agrees with the item's state: ADO stops
// updating a board's column field once the item leaves that team's area, so
// e.g. a since-closed bug can still report "ToDo".
func laneForBoardColumn(cfg *config.AzureDevOpsConfig, f WorkItemFields) task.Status {
	for _, bc := range cfg.BoardColumns {
		if strings.EqualFold(bc.Column, f.boardColumn(cfg.BoardColumnField)) && columnAllowsState(bc, f) {
			return task.Status(bc.Lane)
		}
	}
	for _, bc := range cfg.BoardColumns {
		if strings.EqualFold(bc.States[f.WorkItemType], f.State) {
			return task.Status(bc.Lane)
		}
	}
	return task.Status(cfg.BoardColumns[0].Lane)
}

// columnAllowsState reports whether f's state is the one the column maps
// f's type to. Types the column has no mapping for can't be checked, so
// their column is accepted as-is.
func columnAllowsState(bc config.BoardColumnMapping, f WorkItemFields) bool {
	state, mapped := bc.States[f.WorkItemType]
	return !mapped || strings.EqualFold(state, f.State)
}

// laneForStateLane resolves a work item's lane on a board toggled to state
// lanes. States the board doesn't map (e.g. a Task's "Done") fall back to
// the first lane.
func laneForStateLane(cfg *config.AzureDevOpsConfig, state string) task.Status {
	stateLanes := cfg.StateLanes()
	lane := config.LaneSlug(state)
	for _, sl := range stateLanes {
		if sl.Lane == lane {
			return task.Status(sl.Lane)
		}
	}
	return task.Status(stateLanes[0].Lane)
}

func laneForWorkItem(cfg *config.AzureDevOpsConfig, f WorkItemFields) task.Status {
	switch {
	case cfg.ShowsStateLanes():
		return laneForStateLane(cfg, f.State)
	case cfg.UsesBoardColumns():
		return laneForBoardColumn(cfg, f)
	default:
		return laneForState(cfg, f.State)
	}
}

// placementForLane returns the field values that move a work item of the
// given type into lane. Board-column lanes need both the column and the
// state ADO maps that column to, otherwise ADO snaps the item back to the
// column matching its current state.
func placementForLane(cfg *config.AzureDevOpsConfig, lane task.Status, workItemType string) (Placement, error) {
	if !cfg.UsesBoardColumns() {
		return Placement{State: stateForLane(cfg, lane)}, nil
	}
	if cfg.ShowsStateLanes() {
		return stateLanePlacement(cfg, lane)
	}
	for _, bc := range cfg.BoardColumns {
		if bc.Lane != string(lane) {
			continue
		}
		state, ok := bc.States[workItemType]
		if !ok {
			return Placement{}, fmt.Errorf("work item type %q is not on board %q", workItemType, cfg.BoardLevel)
		}
		return Placement{State: state, ColumnField: cfg.BoardColumnField, Column: bc.Column}, nil
	}
	return Placement{}, fmt.Errorf("lane %q has no board column mapping", lane)
}

// stateLanePlacement sets only the state; ADO then drops the item into the
// first Kanban column mapped to that state.
func stateLanePlacement(cfg *config.AzureDevOpsConfig, lane task.Status) (Placement, error) {
	for _, sl := range cfg.StateLanes() {
		if sl.Lane == string(lane) {
			return Placement{State: sl.State}, nil
		}
	}
	return Placement{}, fmt.Errorf("lane %q has no state mapping", lane)
}

// resolveIterationPath converts a stored iteration value to the full ADO path
// required by WIQL. It handles three forms:
//   - "@CurrentIteration" → resolved via the team settings API
//   - "Project\Path\Name"  → already a full path, used as-is
//   - "Name"               → bare name, looked up from all team iterations
func resolveIterationPath(client *Client, stored string) (string, error) {
	if stored == "@CurrentIteration" {
		return client.CurrentIterationPath()
	}
	if strings.Contains(stored, `\`) {
		return stored, nil
	}
	// Bare name: find the matching iteration to get its full path.
	iterations, err := client.ListIterations()
	if err != nil {
		return "", fmt.Errorf("listing iterations: %w", err)
	}
	for _, it := range iterations {
		if strings.EqualFold(it.Name, stored) {
			return it.Path, nil
		}
	}
	return "", fmt.Errorf("iteration %q not found in team iterations", stored)
}

// resolveBacklogID looks up the backlog ID matching the configured backlog
// level name (e.g. "Epics"), since the workItems endpoint takes an ID, not
// the display name shown in the URL.
func resolveBacklogID(client *Client, backlogLevel string) (string, error) {
	backlogs, err := client.ListBacklogs()
	if err != nil {
		return "", fmt.Errorf("listing backlogs: %w", err)
	}
	for _, b := range backlogs {
		if strings.EqualFold(b.Name, backlogLevel) {
			return b.ID, nil
		}
	}
	return "", fmt.Errorf("backlog level %q not found for team", backlogLevel)
}

// fetchBacklogIDsWithDescendants returns every work item at the given
// backlog level plus all of its descendants (children, grandchildren, ...),
// so an "Epics" board also surfaces the Features and Stories beneath them.
// The descendant walk is a single recursive WIQL tree query rather than
// fetching level by level.
func fetchBacklogIDsWithDescendants(client *Client, backlogID string) ([]int, error) {
	roots, err := client.FetchBacklogWorkItemIDs(backlogID)
	if err != nil {
		return nil, err
	}
	return client.FetchDescendantIDs(roots)
}

// SyncDiagnostics reports what a FetchBoardTasks call actually did, so
// callers can explain an empty result instead of failing silently.
type SyncDiagnostics struct {
	Source        string
	IterationPath string
	FetchedCount  int
	ReturnedCount int
}

func FetchBoardTasks(adoCfg *config.AzureDevOpsConfig, pat string) ([]*task.Task, SyncDiagnostics, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	extraFields := boardFetchFields(adoCfg)

	var (
		items         []WorkItem
		iterationPath string
		source        string
		err           error
	)

	switch {
	case adoCfg.AssignedToMe:
		// Assigned-to-me boards skip iteration/backlog scoping entirely —
		// fetch everything in the project assigned to the PAT's identity,
		// mirroring "give me my work items" rather than walking a hierarchy.
		var unassignedAreaPath string
		source = "assigned-to-me"
		if adoCfg.IncludeUnassigned {
			unassignedAreaPath, err = client.TeamDefaultAreaPath()
			if err != nil {
				return nil, SyncDiagnostics{}, fmt.Errorf("resolving team area path: %w", err)
			}
			source = "assigned-to-me+unassigned"
		}
		items, err = client.FetchAssignedToMeWorkItems(unassignedAreaPath, extraFields...)
		if err != nil {
			return nil, SyncDiagnostics{}, fmt.Errorf("fetching assigned work items: %w", err)
		}

	case adoCfg.BacklogLevel != "":
		// Backlog levels list every item at that level regardless of
		// iteration — teams that only use backlogs may have no sprint
		// iterations configured at all, so iteration resolution is skipped.
		var backlogID string
		backlogID, err = resolveBacklogID(client, adoCfg.BacklogLevel)
		if err != nil {
			return nil, SyncDiagnostics{}, err
		}
		var ids []int
		ids, err = fetchBacklogIDsWithDescendants(client, backlogID)
		if err != nil {
			return nil, SyncDiagnostics{}, fmt.Errorf("fetching backlog work items: %w", err)
		}
		items, err = client.FetchWorkItemsByIDs(ids, extraFields...)
		if err != nil {
			return nil, SyncDiagnostics{}, fmt.Errorf("fetching work item details: %w", err)
		}
		source = "backlog:" + adoCfg.BacklogLevel

	default:
		iterationPath, err = resolveIterationPath(client, adoCfg.Iteration)
		if err != nil {
			return nil, SyncDiagnostics{}, fmt.Errorf("resolving iteration: %w", err)
		}
		items, err = client.FetchWorkItems(iterationPath, extraFields...)
		if err != nil {
			return nil, SyncDiagnostics{}, fmt.Errorf("fetching work items: %w", err)
		}
		source = "iteration"
	}

	tasks := make([]*task.Task, 0, len(items))
	for _, item := range withoutHiddenItems(items) {
		tasks = append(tasks, workItemToTask(item, adoCfg))
	}

	filtered := filterForBoardMode(tasks, adoCfg.BacklogLevel, adoCfg.AssignedToMe)
	diag := SyncDiagnostics{
		Source:        source,
		IterationPath: iterationPath,
		FetchedCount:  len(items),
		ReturnedCount: len(filtered),
	}
	return filtered, diag, nil
}

// boardFetchFields are the fields fetched beyond the standard set: the
// configured board's column field, so lanes follow that board rather than
// the board of whichever team owns each item's area path.
func boardFetchFields(adoCfg *config.AzureDevOpsConfig) []string {
	if !adoCfg.UsesBoardColumns() {
		return nil
	}
	return []string{adoCfg.BoardColumnField}
}

// Work items taken out of scope or finished map to no board column, so they
// would otherwise land in the first lane.
const (
	workItemStateRemoved   = "Removed"
	workItemStateCompleted = "Completed"
)

var hiddenWorkItemStates = []string{workItemStateRemoved, workItemStateCompleted}

func withoutHiddenItems(items []WorkItem) []WorkItem {
	kept := make([]WorkItem, 0, len(items))
	for _, item := range items {
		if !isHiddenState(item.Fields.State) {
			kept = append(kept, item)
		}
	}
	return kept
}

func isHiddenState(state string) bool {
	for _, hidden := range hiddenWorkItemStates {
		if strings.EqualFold(state, hidden) {
			return true
		}
	}
	return false
}

// filterForBoardMode applies the Feature/Story collapsing filter for sprint
// (iteration-based) boards only. Backlog-cascade and assigned-to-me boards
// deliberately surface a mixed hierarchy (Epics, Features, Stories, Tasks,
// ...), so that collapsing — built for sprint boards — doesn't apply there.
func filterForBoardMode(tasks []*task.Task, backlogLevel string, assignedToMe bool) []*task.Task {
	if backlogLevel != "" || assignedToMe {
		return tasks
	}
	return filterFeaturesAndStories(tasks)
}

const (
	WorkItemTypeUserStory = "User Story"
	WorkItemTypeBug       = "Bug"
	workItemTypeFeature   = "Feature"
)

// filterFeaturesAndStories keeps only User Story and Feature work items,
// collapsing a Feature down to its child User Stories when at least one is
// present in the set; a childless Feature is kept on its own. Boards that
// don't carry any Story/Feature items at all (e.g. an Epics-only backlog)
// are left untouched — the filter only applies to sprint-style boards where
// stories/features are the unit of work.
func filterFeaturesAndStories(tasks []*task.Task) []*task.Task {
	featuresWithStories := make(map[int]bool)
	hasStoryOrFeature := false
	for _, t := range tasks {
		if t.ADOWorkItemType == WorkItemTypeUserStory || t.ADOWorkItemType == workItemTypeFeature {
			hasStoryOrFeature = true
		}
		if t.ADOWorkItemType == WorkItemTypeUserStory && t.ADOParentID != 0 {
			featuresWithStories[t.ADOParentID] = true
		}
	}
	if !hasStoryOrFeature {
		return tasks
	}

	filtered := make([]*task.Task, 0, len(tasks))
	for _, t := range tasks {
		switch t.ADOWorkItemType {
		case WorkItemTypeUserStory:
			filtered = append(filtered, t)
		case workItemTypeFeature:
			if !featuresWithStories[t.ADOItemID] {
				filtered = append(filtered, t)
			}
		}
	}
	return filtered
}

func workItemToTask(item WorkItem, cfg *config.AzureDevOpsConfig) *task.Task {
	f := item.Fields
	lane := laneForWorkItem(cfg, f)
	desc := adoclient.HTMLToMarkdown(f.Description)
	reproSteps := adoclient.HTMLToMarkdown(f.ReproSteps)

	var assignee string
	if f.AssignedTo != nil {
		assignee = f.AssignedTo.DisplayName
	}

	var author string
	if f.CreatedBy != nil {
		author = f.CreatedBy.DisplayName
	}

	createdAt, _ := time.Parse(time.RFC3339, f.CreatedDate)
	updatedAt, _ := time.Parse(time.RFC3339, f.ChangedDate)

	adoTags := parseTags(f.Tags)
	var tags []string
	tags = append(tags, f.WorkItemType)
	if assignee != "" {
		tags = append(tags, assignee)
	}
	tags = append(tags, adoTags...)

	workItemTask := &task.Task{
		ID:              fmt.Sprintf("ado-%d", f.ID),
		Title:           f.Title,
		Description:     desc,
		ReproSteps:      reproSteps,
		Status:          lane,
		Tags:            tags,
		ADOTags:         adoTags,
		FilePath:        "",
		ADOItemID:       f.ID,
		ADOParentID:     f.Parent,
		ADOWorkItemType: f.WorkItemType,
		ADOCommentCount: f.CommentCount,
		ADOAuthor:       author,
		CreatedAt:       createdAt,
		UpdatedAt:       updatedAt,
	}
	workItemTask.RefreshCheckboxCounts()
	return workItemTask
}

const assignedToMeBoardFilter = "System.AssignedTo=%40me"

// BoardWebURL is the board's page in the ADO web UI: the team's Kanban board
// for the configured board level, filtered to @me on assigned-to-me boards.
func BoardWebURL(adoCfg *config.AzureDevOpsConfig) string {
	boardURL := fmt.Sprintf("https://dev.azure.com/%s/%s/_boards/board/t/%s",
		url.PathEscape(adoCfg.Org), url.PathEscape(adoCfg.Project), url.PathEscape(adoCfg.Team))
	if adoCfg.BoardLevel != "" {
		boardURL += "/" + url.PathEscape(adoCfg.BoardLevel)
	}
	if adoCfg.AssignedToMe {
		boardURL += "?" + assignedToMeBoardFilter
	}
	return boardURL
}

// FetchComments returns a work item's comments, wrapping the client's
// Client construction the same way every other read/write helper in this
// file does, so callers never construct a Client directly.
func FetchComments(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int) ([]Comment, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	comments, err := client.FetchComments(workItemID)
	if err != nil {
		return nil, fmt.Errorf("fetching comments for work item %d: %w", workItemID, err)
	}
	return comments, nil
}

// AddComment posts a markdown comment to a work item.
func AddComment(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int, text string) error {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	if err := client.AddComment(workItemID, text); err != nil {
		return fmt.Errorf("adding comment to work item %d: %w", workItemID, err)
	}
	return nil
}

// FetchOrgUsers returns everyone in the board's organization. Listing them
// needs a PAT with the Member Entitlement Management (Read) scope.
func FetchOrgUsers(adoCfg *config.AzureDevOpsConfig, pat string) ([]adoclient.IdentityRef, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	users, err := client.FetchOrgUsers()
	if err != nil {
		return nil, fmt.Errorf("fetching users of organization %q (needs the PAT scope Member Entitlement Management: Read): %w", adoCfg.Org, err)
	}
	return users, nil
}

// FetchWorkItemPeople returns the board team's direct members and everyone
// who edited or commented on the work item.
func FetchWorkItemPeople(adoCfg *config.AzureDevOpsConfig, pat string, workItemID int) ([]adoclient.IdentityRef, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	people, err := client.FetchWorkItemPeople(workItemID)
	if err != nil {
		return nil, fmt.Errorf("fetching people around work item %d: %w", workItemID, err)
	}
	return people, nil
}

func PushStateChange(adoCfg *config.AzureDevOpsConfig, pat string, t *task.Task, newLane task.Status) error {
	if t.ADOItemID == 0 {
		return fmt.Errorf("task %q has no ADO item ID", t.ID)
	}
	placement, err := placementForLane(adoCfg, newLane, t.ADOWorkItemType)
	if err != nil {
		return fmt.Errorf("placing work item %d: %w", t.ADOItemID, err)
	}
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	if err := client.UpdateWorkItemPlacement(t.ADOItemID, placement); err != nil {
		return fmt.Errorf("updating work item %d placement: %w", t.ADOItemID, err)
	}
	return nil
}

func UpdateRemoteTitle(adoCfg *config.AzureDevOpsConfig, pat string, t *task.Task, title string) error {
	if t.ADOItemID == 0 {
		return fmt.Errorf("task %q has no ADO item ID", t.ID)
	}
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	if err := client.UpdateWorkItemTitle(t.ADOItemID, title); err != nil {
		return fmt.Errorf("updating work item %d title: %w", t.ADOItemID, err)
	}
	return nil
}

// AddRemoteTag adds tag to the work item's System.Tags, keeping the tags it
// already has in ADO. A tag already present (in any letter case) is left as is.
func AddRemoteTag(adoCfg *config.AzureDevOpsConfig, pat string, t *task.Task, tag string) error {
	if t.ADOItemID == 0 {
		return fmt.Errorf("task %q has no ADO item ID", t.ID)
	}
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	current, err := client.FetchWorkItemTags(t.ADOItemID)
	if err != nil {
		return fmt.Errorf("reading work item %d tags: %w", t.ADOItemID, err)
	}
	if HasTag(current, tag) {
		return nil
	}
	if err := client.UpdateWorkItemTags(t.ADOItemID, append(current, tag)); err != nil {
		return fmt.Errorf("updating work item %d tags: %w", t.ADOItemID, err)
	}
	return nil
}

// UpdateRemoteTitleAndDescription pushes an edited title and markdown
// description back to the work item, converting the description to the HTML
// ADO stores (the inverse of adoclient.HTMLToMarkdown on the read side).
func UpdateRemoteTitleAndDescription(adoCfg *config.AzureDevOpsConfig, pat string, t *task.Task, title, description string) error {
	if t.ADOItemID == 0 {
		return fmt.Errorf("task %q has no ADO item ID", t.ID)
	}
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)
	if err := client.UpdateWorkItemTitleAndDescription(t.ADOItemID, title, adoclient.MarkdownToHTML(description)); err != nil {
		return fmt.Errorf("updating work item %d title and description: %w", t.ADOItemID, err)
	}
	return nil
}

// DefaultWorkItemType is the type created by a plain new task, User Story
// unless the board configures another.
func DefaultWorkItemType(adoCfg *config.AzureDevOpsConfig) string {
	if adoCfg.DefaultWorkItemType == "" {
		return WorkItemTypeUserStory
	}
	return adoCfg.DefaultWorkItemType
}

// newWorkItemIterationPath uses the board's configured iteration, or the
// team's default iteration for boards scoped by backlog or assignee.
func newWorkItemIterationPath(client *Client, adoCfg *config.AzureDevOpsConfig) (string, error) {
	if adoCfg.Iteration == "" {
		return client.TeamDefaultIterationPath()
	}
	return resolveIterationPath(client, adoCfg.Iteration)
}

// CreateRemoteTask creates a work item in lane, assigned to the PAT owner
// and placed in the team's area so it shows up on the team board.
func CreateRemoteTask(adoCfg *config.AzureDevOpsConfig, pat, title, workItemType string, lane task.Status) (*task.Task, error) {
	client := NewClient(adoCfg.Org, adoCfg.Project, adoCfg.Team, pat)

	iterationPath, err := newWorkItemIterationPath(client, adoCfg)
	if err != nil {
		return nil, fmt.Errorf("resolving iteration: %w", err)
	}
	areaPath, err := client.TeamDefaultAreaPath()
	if err != nil {
		return nil, fmt.Errorf("resolving team area path: %w", err)
	}
	assignee, err := client.CurrentUserUniqueName()
	if err != nil {
		return nil, fmt.Errorf("resolving current user: %w", err)
	}

	placement, err := placementForLane(adoCfg, lane, workItemType)
	if err != nil {
		return nil, err
	}

	item, err := client.CreateWorkItem(NewWorkItem{
		Type:          workItemType,
		Title:         title,
		IterationPath: iterationPath,
		AreaPath:      areaPath,
		AssignedTo:    assignee,
		Placement:     placement,
	})
	if err != nil {
		return nil, fmt.Errorf("creating work item: %w", err)
	}
	return workItemToTask(*item, adoCfg), nil
}
