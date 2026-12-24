// Shared file: keep in sync with cmdban/internal/pat/selection.go.

package pat

import (
	"errors"
	"slices"
)

var (
	ErrNoActive           = errors.New("no active PAT set")
	ErrNoPrimary          = errors.New("no primary PAT set")
	ErrNoneSelected       = errors.New("must select at least one PAT")
	ErrLastSelected       = errors.New("cannot deselect the last PAT")
	ErrPrimaryNotSelected = errors.New("the primary PAT must be selected")
)

// SetActive makes key the single active entry.
func (s *Store) SetActive(key string) error {
	if s.index(key) < 0 {
		return &NotFoundError{Key: key}
	}
	s.Active = key
	return nil
}

func (s *Store) ActiveEntry() (Entry, error) {
	if s.Active == "" {
		return Entry{}, ErrNoActive
	}
	entry, ok := s.Entry(s.Active)
	if !ok {
		return Entry{}, &NotFoundError{Key: s.Active}
	}
	return entry, nil
}

func (s *Store) IsSelected(key string) bool {
	return slices.Contains(s.Selected, key)
}

func (s *Store) IsPrimary(key string) bool {
	return s.Primary != "" && s.Primary == key
}

// SelectedEntries are the selected entries in the order they were selected; keys without an
// entry are skipped.
func (s *Store) SelectedEntries() []Entry {
	selected := make([]Entry, 0, len(s.Selected))
	for _, key := range s.Selected {
		if entry, ok := s.Entry(key); ok {
			selected = append(selected, entry)
		}
	}
	return selected
}

func (s *Store) PrimaryEntry() (Entry, error) {
	if s.Primary == "" {
		return Entry{}, ErrNoPrimary
	}
	entry, ok := s.Entry(s.Primary)
	if !ok {
		return Entry{}, &NotFoundError{Key: s.Primary}
	}
	return entry, nil
}

// SetSelected replaces the selection; primary must be one of keys.
func (s *Store) SetSelected(keys []string, primary string) error {
	if len(keys) == 0 {
		return ErrNoneSelected
	}
	for _, key := range keys {
		if s.index(key) < 0 {
			return &NotFoundError{Key: key}
		}
	}
	if !slices.Contains(keys, primary) {
		return ErrPrimaryNotSelected
	}
	s.Selected = slices.Clone(keys)
	s.Primary = primary
	return nil
}

// ToggleSelected selects or deselects key. The first selected entry becomes primary, a
// deselected primary passes to the first remaining one, and the last selection can't be removed.
func (s *Store) ToggleSelected(key string) error {
	if s.index(key) < 0 {
		return &NotFoundError{Key: key}
	}
	if !s.IsSelected(key) {
		s.Selected = append(s.Selected, key)
		if len(s.Selected) == 1 {
			s.Primary = key
		}
		return nil
	}
	if len(s.Selected) == 1 {
		return ErrLastSelected
	}
	s.Selected = removeKey(s.Selected, key)
	if s.Primary == key {
		s.Primary = s.Selected[0]
	}
	return nil
}

// SetPrimary makes a selected entry the primary one.
func (s *Store) SetPrimary(key string) error {
	if !s.IsSelected(key) {
		return ErrPrimaryNotSelected
	}
	s.Primary = key
	return nil
}

func removeKey(keys []string, key string) []string {
	return slices.DeleteFunc(slices.Clone(keys), func(k string) bool { return k == key })
}
