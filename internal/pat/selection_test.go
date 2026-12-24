// Shared file: keep in sync with cmdban/internal/pat/selection_test.go.

package pat

import (
	"errors"
	"reflect"
	"testing"
)

func selectionStore() *Store {
	store := New("", writeFile)
	for _, id := range []string{"a", "b", "c"} {
		store.Upsert(Entry{ID: id, Name: "name-" + id})
	}
	return store
}

func TestToggleSelectedMakesTheFirstPrimaryAndHandsItOn(t *testing.T) {
	store := selectionStore()
	for _, key := range []string{"a", "b"} {
		if err := store.ToggleSelected(key); err != nil {
			t.Fatal(err)
		}
	}
	if store.Primary != "a" || !reflect.DeepEqual(store.Selected, []string{"a", "b"}) {
		t.Fatalf("store = %+v", store)
	}
	if err := store.ToggleSelected("a"); err != nil {
		t.Fatal(err)
	}
	if store.Primary != "b" || store.IsSelected("a") {
		t.Errorf("store = %+v, want b primary", store)
	}
	if err := store.ToggleSelected("b"); !errors.Is(err, ErrLastSelected) {
		t.Errorf("err = %v, want ErrLastSelected", err)
	}
	var notFound *NotFoundError
	if err := store.ToggleSelected("zzz"); !errors.As(err, &notFound) {
		t.Errorf("err = %v, want NotFoundError", err)
	}
}

func TestSetSelectedValidates(t *testing.T) {
	store := selectionStore()
	if err := store.SetSelected(nil, "a"); !errors.Is(err, ErrNoneSelected) {
		t.Errorf("err = %v", err)
	}
	if err := store.SetSelected([]string{"a"}, "b"); !errors.Is(err, ErrPrimaryNotSelected) {
		t.Errorf("err = %v", err)
	}
	var notFound *NotFoundError
	if err := store.SetSelected([]string{"zzz"}, "zzz"); !errors.As(err, &notFound) {
		t.Errorf("err = %v", err)
	}
	if err := store.SetSelected([]string{"c", "a"}, "a"); err != nil {
		t.Fatal(err)
	}
	selected := store.SelectedEntries()
	if len(selected) != 2 || selected[0].ID != "c" || !store.IsPrimary("a") || store.IsPrimary("c") {
		t.Errorf("selected = %+v, primary = %q", selected, store.Primary)
	}
}

func TestSetPrimaryNeedsASelectedEntry(t *testing.T) {
	store := selectionStore()
	if err := store.SetPrimary("a"); !errors.Is(err, ErrPrimaryNotSelected) {
		t.Errorf("err = %v", err)
	}
	store.Selected = []string{"a", "b"}
	if err := store.SetPrimary("b"); err != nil || store.Primary != "b" {
		t.Errorf("primary = %q, err = %v", store.Primary, err)
	}
}

func TestActiveAndPrimaryEntries(t *testing.T) {
	store := selectionStore()
	if _, err := store.ActiveEntry(); !errors.Is(err, ErrNoActive) {
		t.Errorf("err = %v", err)
	}
	if _, err := store.PrimaryEntry(); !errors.Is(err, ErrNoPrimary) {
		t.Errorf("err = %v", err)
	}
	if err := store.SetActive("b"); err != nil {
		t.Fatal(err)
	}
	if entry, err := store.ActiveEntry(); err != nil || entry.ID != "b" {
		t.Errorf("active = %+v, err = %v", entry, err)
	}
	var notFound *NotFoundError
	if err := store.SetActive("zzz"); !errors.As(err, &notFound) {
		t.Errorf("err = %v", err)
	}
	store.Primary = "gone"
	if _, err := store.PrimaryEntry(); !errors.As(err, &notFound) {
		t.Errorf("err = %v, want NotFoundError for a dangling primary", err)
	}
}
