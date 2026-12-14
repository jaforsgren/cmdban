package azuredevops

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func TestDedupeIntsRemovesDuplicatesPreservingOrder(t *testing.T) {
	got := dedupeInts([]int{1, 2, 2, 3, 1, 4})
	want := []int{1, 2, 3, 4}

	if !reflect.DeepEqual(got, want) {
		t.Fatalf("dedupeInts() = %v, want %v", got, want)
	}
}

func TestDedupeIntsEmpty(t *testing.T) {
	got := dedupeInts(nil)
	if len(got) != 0 {
		t.Fatalf("dedupeInts(nil) = %v, want empty", got)
	}
}

func TestBaseURLEscapesSpecialCharacters(t *testing.T) {
	c := NewClient("R&D Org", "Proj#1", "Team?A", "pat")

	got := c.baseURL()
	want := "https://dev.azure.com/R&D%20Org/Proj%231"
	if got != want {
		t.Fatalf("baseURL() = %q, want %q", got, want)
	}
}

func TestTeamURLEscapesSpecialCharacters(t *testing.T) {
	c := NewClient("R&D Org", "Proj#1", "Team?A", "pat")

	got := c.teamURL()
	want := "https://dev.azure.com/R&D%20Org/Proj%231/Team%3FA"
	if got != want {
		t.Fatalf("teamURL() = %q, want %q", got, want)
	}
}

// TestBaseURLEscapesStayValidWhenParsed guards against the actual bug: a #
// or ? in an org/project name must not be interpreted as a fragment/query
// delimiter once escaped and parsed by net/http.
func TestBaseURLEscapesStayValidWhenParsed(t *testing.T) {
	c := NewClient("org", "Proj#1?A", "team", "pat")

	parsed, err := url.Parse(c.baseURL() + "/_apis/wit/wiql?api-version=7.0")
	if err != nil {
		t.Fatalf("url.Parse() error = %v", err)
	}
	if parsed.Path != "/org/Proj#1?A/_apis/wit/wiql" {
		t.Fatalf("parsed.Path = %q, want the full escaped path preserved", parsed.Path)
	}
	if parsed.RawQuery != "api-version=7.0" {
		t.Fatalf("parsed.RawQuery = %q, want only the real query string", parsed.RawQuery)
	}
}

func TestClientGetDecodesSuccessResponse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("Accept"); got != "application/json" {
			t.Errorf("Accept header = %q, want application/json", got)
		}
		w.Write([]byte(`{"count":1,"value":[{"id":"1","name":"Team A"}]}`))
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	var resp TeamListResponse
	if err := c.get(srv.URL, &resp); err != nil {
		t.Fatalf("get() error = %v", err)
	}
	if len(resp.Value) != 1 || resp.Value[0].Name != "Team A" {
		t.Fatalf("resp = %+v, want one team named Team A", resp)
	}
}

func TestClientGetReturnsErrorOnHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"not found"}`))
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	var resp TeamListResponse
	err := c.get(srv.URL, &resp)
	if err == nil {
		t.Fatal("get() error = nil, want an error for a 404 response")
	}

	msg := err.Error()
	if !strings.Contains(msg, "GET") {
		t.Errorf("error %q does not contain the HTTP method", msg)
	}
	if !strings.Contains(msg, srv.URL) {
		t.Errorf("error %q does not contain the request URL", msg)
	}
	if !strings.Contains(msg, "404") {
		t.Errorf("error %q does not contain the status code", msg)
	}
}

func TestClientPatchJSONSkipsDecodeWhenOutIsNil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPatch {
			t.Errorf("method = %q, want PATCH", r.Method)
		}
		if got := r.Header.Get("Content-Type"); got != "application/json-patch+json" {
			t.Errorf("Content-Type header = %q, want application/json-patch+json", got)
		}
		w.Write([]byte("not valid json, but out is nil so this must not be parsed"))
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	ops := []PatchOperation{{Op: "add", Path: "/fields/System.Title", Value: "x"}}
	if err := c.patchJSON(srv.URL, "application/json-patch+json", ops, nil); err != nil {
		t.Fatalf("patchJSON() error = %v", err)
	}
}

func TestCommentListResponseUnmarshal(t *testing.T) {
	raw := `{
		"count": 1,
		"comments": [
			{
				"id": 7,
				"text": "<p>Looks good</p>",
				"createdBy": {"displayName": "Jane Doe", "id": "abc-123"},
				"createdDate": "2026-08-11T10:00:00Z"
			}
		]
	}`

	var resp CommentListResponse
	if err := json.Unmarshal([]byte(raw), &resp); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	want := CommentListResponse{
		Count: 1,
		Comments: []Comment{
			{
				ID:          7,
				Text:        "<p>Looks good</p>",
				CreatedBy:   IdentityRef{DisplayName: "Jane Doe", ID: "abc-123"},
				CreatedDate: "2026-08-11T10:00:00Z",
			},
		},
	}
	if !reflect.DeepEqual(resp, want) {
		t.Fatalf("resp = %+v, want %+v", resp, want)
	}
}

func TestAddCommentURLRequestsMarkdownFormat(t *testing.T) {
	c := NewClient("org", "proj", "team", "pat")

	got := c.addCommentURL(42)
	want := "https://dev.azure.com/org/proj/_apis/wit/workItems/42/comments?format=markdown&api-version=" + commentsAPIVersion
	if got != want {
		t.Fatalf("addCommentURL() = %q, want %q", got, want)
	}
}

func TestClientPostSendsAddCommentPayload(t *testing.T) {
	var body map[string]string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decoding body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	if err := c.post(srv.URL, addCommentRequest{Text: "**done**"}, nil); err != nil {
		t.Fatalf("post() error = %v", err)
	}
	if body["text"] != "**done**" {
		t.Fatalf("payload text = %q, want %q", body["text"], "**done**")
	}
}

func TestProjectRelativePathPrefixesProject(t *testing.T) {
	got := projectRelativePath("common", `\Sejfa Internal\Continuous`)

	if want := `common\Sejfa Internal\Continuous`; got != want {
		t.Fatalf("projectRelativePath() = %q, want %q", got, want)
	}
}

func TestTeamDefaultsAndConnectionDataUnmarshal(t *testing.T) {
	var settings TeamSettings
	if err := json.Unmarshal([]byte(`{"defaultIteration":{"name":"Continuous","path":"\\Team\\Continuous"}}`), &settings); err != nil {
		t.Fatalf("unmarshal TeamSettings: %v", err)
	}
	if settings.DefaultIteration.Path != `\Team\Continuous` {
		t.Fatalf("DefaultIteration.Path = %q", settings.DefaultIteration.Path)
	}

	var data ConnectionData
	raw := `{"authenticatedUser":{"properties":{"Account":{"$type":"System.String","$value":"me@example.com"}}}}`
	if err := json.Unmarshal([]byte(raw), &data); err != nil {
		t.Fatalf("unmarshal ConnectionData: %v", err)
	}
	if got := data.AuthenticatedUser.Properties.Account.Value; got != "me@example.com" {
		t.Fatalf("account = %q, want %q", got, "me@example.com")
	}
}

func TestNewWorkItemPatchOperationsAssignAndPlace(t *testing.T) {
	ops := NewWorkItem{
		Type:          "User Story",
		Title:         "New story",
		IterationPath: `proj\Continuous`,
		AreaPath:      `proj\Team`,
		AssignedTo:    "me@example.com",
		Placement:     Placement{State: "New", ColumnField: "WEF_X_Kanban.Column", Column: "ToDo"},
	}.patchOperations()

	got := map[string]any{}
	for _, op := range ops {
		got[op.Path] = op.Value
	}
	want := map[string]any{
		"/fields/System.Title":         "New story",
		"/fields/System.IterationPath": `proj\Continuous`,
		"/fields/System.AreaPath":      `proj\Team`,
		"/fields/System.AssignedTo":    "me@example.com",
		"/fields/System.State":         "New",
		"/fields/WEF_X_Kanban.Column":  "ToDo",
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("patchOperations() = %v, want %v", got, want)
	}
}

func TestAssignedToMeWhereClause(t *testing.T) {
	if got, want := assignedToMeWhereClause("proj", ""), "[System.TeamProject] = 'proj' AND [System.AssignedTo] = @Me"; got != want {
		t.Fatalf("mine only = %q, want %q", got, want)
	}

	got := assignedToMeWhereClause("proj", `proj\Team`)
	want := `[System.TeamProject] = 'proj' AND ([System.AssignedTo] = @Me OR ([System.AssignedTo] = '' AND [System.AreaPath] UNDER 'proj\\Team'))`
	if got != want {
		t.Fatalf("with unassigned = %q, want %q", got, want)
	}
}

func TestWorkItemFieldsUnmarshalCapturesKanbanColumns(t *testing.T) {
	data := []byte(`{"System.Id":7,"System.BoardColumn":"In Progress","WEF_A_Kanban.Column":"Review","WEF_A_Kanban.Column.Done":false,"WEF_B_Kanban.Column":"In Progress"}`)

	var fields WorkItemFields
	if err := json.Unmarshal(data, &fields); err != nil {
		t.Fatalf("Unmarshal() error = %v", err)
	}

	if fields.ID != 7 || fields.BoardColumn != "In Progress" {
		t.Fatalf("standard fields = %+v, want ID 7 and BoardColumn %q", fields, "In Progress")
	}
	want := map[string]string{"WEF_A_Kanban.Column": "Review", "WEF_B_Kanban.Column": "In Progress"}
	if len(fields.KanbanColumns) != len(want) {
		t.Fatalf("KanbanColumns = %v, want %v", fields.KanbanColumns, want)
	}
	for name, column := range want {
		if fields.KanbanColumns[name] != column {
			t.Fatalf("KanbanColumns[%q] = %q, want %q", name, fields.KanbanColumns[name], column)
		}
	}
}

func TestWorkItemFieldsBoardColumnFallsBackToSystemBoardColumn(t *testing.T) {
	fields := WorkItemFields{BoardColumn: "In Progress"}

	if got := fields.boardColumn(testColumnField); got != "In Progress" {
		t.Fatalf("boardColumn() = %q, want %q", got, "In Progress")
	}
}

func TestWorkItemFieldListAppendsExtraFields(t *testing.T) {
	if got := workItemFieldList(nil); got != workItemFields {
		t.Fatalf("workItemFieldList(nil) = %q, want the standard fields", got)
	}

	want := workItemFields + "," + testColumnField
	if got := workItemFieldList([]string{testColumnField}); got != want {
		t.Fatalf("workItemFieldList() = %q, want %q", got, want)
	}
}

func TestParseTagsTrimsAndDropsEmptyEntries(t *testing.T) {
	got := parseTags(" api ;otel;; ")

	if want := []string{"api", "otel"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("parseTags() = %v, want %v", got, want)
	}
}

func TestFormatTagsRoundTripsThroughParseTags(t *testing.T) {
	tags := []string{"api", "two words"}

	if got := parseTags(formatTags(tags)); !reflect.DeepEqual(got, tags) {
		t.Fatalf("parseTags(formatTags()) = %v, want %v", got, tags)
	}
}

func TestHasTagIgnoresCase(t *testing.T) {
	if !HasTag([]string{"API"}, "api") {
		t.Fatal("HasTag() = false, want true for a case-only difference")
	}
	if HasTag([]string{"api"}, "apis") {
		t.Fatal("HasTag() = true, want false for a different tag")
	}
}

const noCurrentIterationBody = `{"$id":"1","innerException":null,"message":"No current iteration was found. No iteration contains today's date.","typeName":"Microsoft.Azure.Boards.Agile.Common.Exceptions.CurrentIterationDoesNotExistException, Microsoft.Azure.Boards.Agile.Common","typeKey":"CurrentIterationDoesNotExistException","errorCode":0,"eventId":3000}`

func TestCurrentIterationPathFallsBackToPastWhenNoCurrentIteration(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Query().Get("$timeframe") {
		case "current":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(noCurrentIterationBody))
		case "":
			w.Write([]byte(`{"count":3,"value":[
				{"name":"S2","path":"proj\\S2","attributes":{"startDate":"2026-11-01T00:00:00Z","timeFrame":"past"}},
				{"name":"S3","path":"proj\\S3","attributes":{"startDate":"2026-12-01T00:00:00Z","timeFrame":"future"}},
				{"name":"S1","path":"proj\\S1","attributes":{"startDate":"2026-10-01T00:00:00Z","timeFrame":"past"}}]}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
			w.Write([]byte(`{"message":"timeframe","typeKey":"InvalidTeamSettingsIterationException"}`))
		}
	}))
	defer srv.Close()

	got, err := testClient(srv.URL).CurrentIterationPath()
	if err != nil {
		t.Fatalf("CurrentIterationPath() error = %v", err)
	}
	if got != `proj\S2` {
		t.Fatalf("CurrentIterationPath() = %q, want the latest past iteration", got)
	}
}

func TestCurrentIterationPathReturnsOtherNotFoundErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		w.Write([]byte(`{"message":"The team does not exist."}`))
	}))
	defer srv.Close()

	if _, err := testClient(srv.URL).CurrentIterationPath(); err == nil {
		t.Fatal("CurrentIterationPath() error = nil, want the 404 to propagate")
	}
}

func TestLatestPastIterationIgnoresFutureIterations(t *testing.T) {
	iterations := []Iteration{
		{Path: "future", Attributes: IterationAttrs{StartDate: "2026-12-01T00:00:00Z", TimeFrame: "future"}},
	}

	if _, ok := latestPastIteration(iterations); ok {
		t.Fatal("latestPastIteration() ok = true, want false when no iteration is past")
	}
}

func TestCurrentIterationPathFallsBackToTeamDefaultWhenTeamHasNoSprints(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/teamsettings"):
			w.Write([]byte(`{"defaultIteration":{"name":"Continuous","path":"\\Continuous"}}`))
		case r.URL.Query().Get("$timeframe") == "current":
			w.WriteHeader(http.StatusNotFound)
			w.Write([]byte(noCurrentIterationBody))
		default:
			w.Write([]byte(`{"count":0,"value":[]}`))
		}
	}))
	defer srv.Close()

	got, err := testClient(srv.URL).CurrentIterationPath()
	if err != nil {
		t.Fatalf("CurrentIterationPath() error = %v", err)
	}
	if got != `proj\Continuous` {
		t.Fatalf("CurrentIterationPath() = %q, want the team default iteration", got)
	}
}

func TestFetchOrgUsersFollowsContinuationTokens(t *testing.T) {
	var requests []*url.URL
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests = append(requests, r.URL)
		if r.URL.Query().Get("continuationToken") == "" {
			fmt.Fprint(w, `{"items":[
				{"id":"11111111-aaaa","user":{"displayName":"Jane Doe","principalName":"jane@contoso.com"}},
				{"id":"33333333-cccc","user":{"displayName":"No Account"}}
			],"continuationToken":"page 2"}`)
			return
		}
		fmt.Fprint(w, `{"items":[{"id":"22222222-bbbb","user":{"displayName":"John Smith","principalName":"john@contoso.com"}}]}`)
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	c.entitlementsHost = srv.URL
	users, err := c.FetchOrgUsers()
	if err != nil {
		t.Fatalf("FetchOrgUsers() error = %v", err)
	}

	want := []IdentityRef{
		{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"},
		{ID: "22222222-bbbb", DisplayName: "John Smith", UniqueName: "john@contoso.com"},
	}
	if !reflect.DeepEqual(users, want) {
		t.Errorf("FetchOrgUsers() = %+v, want %+v", users, want)
	}
	if len(requests) != 2 || requests[0].Path != "/org/_apis/userentitlements" || requests[1].Query().Get("continuationToken") != "page 2" {
		t.Errorf("requests = %v, want the first page then the continuation", requests)
	}
}

func TestFetchWorkItemPeopleCombinesTeamEditorsAndCommenters(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/teams/team/members"):
			fmt.Fprint(w, `{"value":[
				{"identity":{"id":"group-1","displayName":"[TEAM FOUNDATION]\\Team","uniqueName":"vstfs:///Framework/Team","isContainer":true}},
				{"identity":{"id":"11111111-aaaa","displayName":"Jane Doe","uniqueName":"jane@contoso.com"}}
			]}`)
		case strings.HasSuffix(r.URL.Path, "/workitems/42/updates"):
			fmt.Fprint(w, `{"value":[
				{"revisedBy":{"id":"22222222-bbbb","displayName":"John Smith","uniqueName":"john@contoso.com"}},
				{"revisedBy":{"id":"11111111-aaaa","displayName":"Jane Doe","uniqueName":"jane@contoso.com"}}
			]}`)
		case strings.HasSuffix(r.URL.Path, "/workItems/42/comments"):
			fmt.Fprint(w, `{"comments":[
				{"text":"hi","createdBy":{"id":"33333333-cccc","displayName":"Ada Lovelace","uniqueName":"ada@contoso.com"}},
				{"text":"bot","createdBy":{"id":"44444444-dddd","displayName":"Build Service"}}
			]}`)
		default:
			t.Errorf("unexpected request %s", r.URL)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := NewClient("org", "proj", "team", "pat")
	c.host = srv.URL
	people, err := c.FetchWorkItemPeople(42)
	if err != nil {
		t.Fatalf("FetchWorkItemPeople() error = %v", err)
	}

	want := []IdentityRef{
		{ID: "11111111-aaaa", DisplayName: "Jane Doe", UniqueName: "jane@contoso.com"},
		{ID: "22222222-bbbb", DisplayName: "John Smith", UniqueName: "john@contoso.com"},
		{ID: "33333333-cccc", DisplayName: "Ada Lovelace", UniqueName: "ada@contoso.com"},
	}
	if !reflect.DeepEqual(people, want) {
		t.Errorf("FetchWorkItemPeople() = %+v, want %+v", people, want)
	}
}
