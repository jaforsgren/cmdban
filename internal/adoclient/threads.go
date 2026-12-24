// Shared file: keep in sync with cmdban/internal/adoclient/threads.go.

package adoclient

import (
	"context"
	"fmt"
	"strings"
)

// Thread statuses.
const (
	ThreadStatusActive   = "active"
	ThreadStatusPending  = "pending"
	ThreadStatusFixed    = "fixed"
	ThreadStatusWontFix  = "wontFix"
	ThreadStatusClosed   = "closed"
	ThreadStatusByDesign = "byDesign"
)

// Comment types: text is written by a person, system by Azure DevOps (votes, pushes, status
// changes).
const (
	CommentTypeText   = "text"
	CommentTypeSystem = "system"
)

const (
	// threadPathPrefix starts every thread file path: Azure DevOps wants paths from the
	// repository root with a leading slash.
	threadPathPrefix = "/"
	// firstColumn is the offset of a whole-line comment; columns count from 1.
	firstColumn = 1
)

// FileSide is the version of a file a line comment counts its line in: the new (right) one, or
// the old (left) one for deleted lines.
type FileSide string

const (
	FileSideNone  FileSide = ""
	FileSideRight FileSide = "right"
	FileSideLeft  FileSide = "left"
)

var resolvedThreadStatuses = map[string]bool{
	ThreadStatusFixed:    true,
	ThreadStatusWontFix:  true,
	ThreadStatusClosed:   true,
	ThreadStatusByDesign: true,
}

type Position struct {
	Line   int `json:"line"`
	Offset int `json:"offset"`
}

type ThreadContext struct {
	FilePath       string    `json:"filePath"`
	RightFileStart *Position `json:"rightFileStart,omitempty"`
	RightFileEnd   *Position `json:"rightFileEnd,omitempty"`
	LeftFileStart  *Position `json:"leftFileStart,omitempty"`
	LeftFileEnd    *Position `json:"leftFileEnd,omitempty"`
}

type Comment struct {
	ID              int         `json:"id"`
	ParentCommentID int         `json:"parentCommentId"`
	Content         string      `json:"content"`
	CommentType     string      `json:"commentType"`
	Author          IdentityRef `json:"author"`
	PublishedDate   Time        `json:"publishedDate"`
	LastUpdatedDate Time        `json:"lastUpdatedDate"`
	IsDeleted       bool        `json:"isDeleted"`
}

func (c Comment) IsSystem() bool {
	return c.CommentType == CommentTypeSystem
}

type Thread struct {
	ID              int            `json:"id"`
	Status          string         `json:"status"`
	IsDeleted       bool           `json:"isDeleted"`
	Comments        []Comment      `json:"comments"`
	ThreadContext   *ThreadContext `json:"threadContext"`
	PublishedDate   Time           `json:"publishedDate"`
	LastUpdatedDate Time           `json:"lastUpdatedDate"`
}

// IsResolved reports whether Azure DevOps shows the thread as resolved; active and pending
// threads still need attention.
func (t Thread) IsResolved() bool {
	return resolvedThreadStatuses[t.Status]
}

// Anchor is where a thread sits: a path without the leading slash, the line and the side it
// counts in. A thread on the whole pull request has an empty path.
type Anchor struct {
	FilePath string
	Line     int
	Side     FileSide
}

func (t Thread) Anchor() Anchor {
	if t.ThreadContext == nil || t.ThreadContext.FilePath == "" {
		return Anchor{}
	}
	context := t.ThreadContext
	path := strings.TrimPrefix(context.FilePath, threadPathPrefix)
	switch {
	case context.RightFileStart != nil:
		return Anchor{FilePath: path, Line: context.RightFileStart.Line, Side: FileSideRight}
	case context.LeftFileStart != nil:
		return Anchor{FilePath: path, Line: context.LeftFileStart.Line, Side: FileSideLeft}
	}
	return Anchor{FilePath: path}
}

// threadContext anchors a new thread to a line, or returns nil for a pull request comment.
func (a Anchor) threadContext() *ThreadContext {
	if a.FilePath == "" || a.Line <= 0 {
		return nil
	}
	path := threadPathPrefix + strings.TrimPrefix(a.FilePath, threadPathPrefix)
	start := &Position{Line: a.Line, Offset: firstColumn}
	end := &Position{Line: a.Line, Offset: firstColumn}
	if a.Side == FileSideLeft {
		return &ThreadContext{FilePath: path, LeftFileStart: start, LeftFileEnd: end}
	}
	return &ThreadContext{FilePath: path, RightFileStart: start, RightFileEnd: end}
}

// CountHumanComments counts the comments people wrote across threads, skipping system messages
// and deletions.
func CountHumanComments(threads []Thread) int {
	count := 0
	for _, thread := range threads {
		if thread.IsDeleted {
			continue
		}
		for _, comment := range thread.Comments {
			if !comment.IsSystem() && !comment.IsDeleted {
				count++
			}
		}
	}
	return count
}

func (c *Client) threadsURL(project, repositoryID string, pullRequestID int) string {
	return fmt.Sprintf("%s/threads?api-version=%s", c.pullRequestURL(project, repositoryID, pullRequestID), APIVersion)
}

func (c *Client) ListThreads(ctx context.Context, project, repositoryID string, pullRequestID int) ([]Thread, error) {
	var page valueList[Thread]
	err := c.Get(ctx, c.threadsURL(project, repositoryID, pullRequestID), &page)
	return page.Value, err
}

type newComment struct {
	Content     string `json:"content"`
	CommentType string `json:"commentType"`
}

type newThread struct {
	Comments      []newComment   `json:"comments"`
	ThreadContext *ThreadContext `json:"threadContext,omitempty"`
}

// CreateThread posts content as a new thread, on a line when anchor names a file and a line and
// on the whole pull request otherwise.
func (c *Client) CreateThread(ctx context.Context, project, repositoryID string, pullRequestID int, content string, anchor Anchor) (Thread, error) {
	payload := newThread{
		Comments:      []newComment{{Content: content, CommentType: CommentTypeText}},
		ThreadContext: anchor.threadContext(),
	}
	var created Thread
	err := c.Post(ctx, c.threadsURL(project, repositoryID, pullRequestID), payload, &created)
	return created, err
}
