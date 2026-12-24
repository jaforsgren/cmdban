// Shared file: keep in sync with cmdban/internal/adoclient/threads_test.go.

package adoclient

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestListThreadsDecodesCommentsAndAnchors(t *testing.T) {
	c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/org/proj/_apis/git/repositories/repo/pullrequests/5/threads" {
			t.Errorf("path = %q", r.URL.Path)
		}
		fmt.Fprint(w, `{"value":[
			{"id":1,"status":"fixed","threadContext":{"filePath":"/src/a.go","rightFileStart":{"line":3,"offset":1}},
			 "comments":[{"id":10,"content":"hi","commentType":"text","author":{"id":"u1","displayName":"Jane"},"publishedDate":"2026-01-01T00:00:00Z"}]},
			{"id":2,"status":"active","threadContext":{"filePath":"/gone.go","leftFileStart":{"line":8,"offset":1}},"comments":[]},
			{"id":3,"status":"pending","comments":[{"id":30,"content":"Jane voted 10","commentType":"system"}]}
		]}`)
	})
	threads, err := c.ListThreads(context.Background(), "proj", "repo", 5)
	if err != nil || len(threads) != 3 {
		t.Fatalf("threads = %+v, err = %v", threads, err)
	}
	if got := threads[0].Anchor(); got != (Anchor{FilePath: "src/a.go", Line: 3, Side: FileSideRight}) {
		t.Errorf("anchor = %+v", got)
	}
	if got := threads[1].Anchor(); got != (Anchor{FilePath: "gone.go", Line: 8, Side: FileSideLeft}) {
		t.Errorf("anchor = %+v", got)
	}
	if got := threads[2].Anchor(); got != (Anchor{}) {
		t.Errorf("anchor = %+v, want none", got)
	}
	if !threads[0].IsResolved() || threads[1].IsResolved() || threads[2].IsResolved() {
		t.Error("only fixed, won't fix, closed and by design threads are resolved")
	}
	if threads[0].Comments[0].Author.DisplayName != "Jane" || !threads[2].Comments[0].IsSystem() {
		t.Errorf("comments = %+v", threads)
	}
}

func TestCreateThreadAnchorsLineComments(t *testing.T) {
	tests := []struct {
		name   string
		anchor Anchor
		want   *ThreadContext
	}{
		{"pull request comment", Anchor{}, nil},
		{"new line", Anchor{FilePath: "src/a.go", Line: 4, Side: FileSideRight},
			&ThreadContext{FilePath: "/src/a.go", RightFileStart: &Position{4, 1}, RightFileEnd: &Position{4, 1}}},
		{"deleted line", Anchor{FilePath: "/src/a.go", Line: 2, Side: FileSideLeft},
			&ThreadContext{FilePath: "/src/a.go", LeftFileStart: &Position{2, 1}, LeftFileEnd: &Position{2, 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got newThread
			c := testServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost {
					t.Errorf("method = %s", r.Method)
				}
				json.NewDecoder(r.Body).Decode(&got)
				fmt.Fprint(w, `{"id":9}`)
			})
			created, err := c.CreateThread(context.Background(), "proj", "repo", 5, "looks good", tt.anchor)
			if err != nil || created.ID != 9 {
				t.Fatalf("created = %+v, err = %v", created, err)
			}
			if len(got.Comments) != 1 || got.Comments[0] != (newComment{Content: "looks good", CommentType: CommentTypeText}) {
				t.Errorf("comments = %+v", got.Comments)
			}
			gotJSON, _ := json.Marshal(got.ThreadContext)
			wantJSON, _ := json.Marshal(tt.want)
			if string(gotJSON) != string(wantJSON) {
				t.Errorf("context = %s, want %s", gotJSON, wantJSON)
			}
		})
	}
}

func TestCountHumanCommentsSkipsSystemAndDeleted(t *testing.T) {
	threads := []Thread{
		{Comments: []Comment{{CommentType: CommentTypeText}, {CommentType: CommentTypeSystem}, {CommentType: CommentTypeText, IsDeleted: true}}},
		{IsDeleted: true, Comments: []Comment{{CommentType: CommentTypeText}}},
		{Comments: []Comment{{CommentType: CommentTypeText}}},
	}
	if got := CountHumanComments(threads); got != 2 {
		t.Errorf("CountHumanComments = %d, want 2", got)
	}
}
