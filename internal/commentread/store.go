package commentread

import (
	"fmt"

	"github.com/jaforsgren/cmdban/internal/appdir"
	"github.com/jaforsgren/cmdban/internal/seen"
)

// seenKind namespaces the comment counts among the seen store's items.
const seenKind = "work-item-comments"

func DefaultStorePath() string {
	return appdir.Path(appdir.SeenFile)
}

func New(path string) *Store {
	return &Store{seen: seen.New(path)}
}

// Load reads the store at path; a missing file yields an empty store.
func Load(path string) (*Store, error) {
	store, err := seen.Load(path)
	if err != nil {
		return nil, err
	}
	return &Store{seen: store}, nil
}

func (s *Store) Save() error {
	return s.seen.Save()
}

// Observe records a synced work item's comment count. An item seen for the
// first time counts as read, so existing comments aren't all flagged as new;
// a count that dropped (deleted comments) lowers the seen count so the next
// new comment still shows as unread. It reports whether the store changed.
func (s *Store) Observe(org string, workItemID, commentCount int) bool {
	key := workItemKey(org, workItemID)
	if mark, known := s.seen.Get(key); known && commentCount >= mark.Count {
		return false
	}
	return s.seen.Set(key, seen.Mark{Count: commentCount})
}

// MarkRead records that the user has seen commentCount comments on the work
// item. It reports whether the store changed.
func (s *Store) MarkRead(org string, workItemID, commentCount int) bool {
	return s.seen.Set(workItemKey(org, workItemID), seen.Mark{Count: commentCount})
}

func (s *Store) HasUnread(org string, workItemID, commentCount int) bool {
	mark, known := s.seen.Get(workItemKey(org, workItemID))
	return known && commentCount > mark.Count
}

func workItemKey(org string, workItemID int) string {
	return seen.Key(seenKind, orgWorkItemID(org, workItemID))
}

// orgWorkItemID includes the org since work item IDs are only unique within
// one Azure DevOps organization.
func orgWorkItemID(org string, id int) string {
	return fmt.Sprintf("%s/%d", org, id)
}
