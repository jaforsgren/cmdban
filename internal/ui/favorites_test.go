package ui

import (
	"testing"

	"github.com/jaforsgren/cmdban/internal/task"
)

func TestFavoriteKeySavesTheCardAsMarked(t *testing.T) {
	m, tasks := newVisualModel(t, "one", "two")

	updated, cmd := m.Update(keyMsgFor(keyFavorite))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("f returned no save command")
	}
	cmd()

	parsed, err := task.ParseMarkdownFile(m.selectedTask().FilePath)
	if err != nil {
		t.Fatalf("ParseMarkdownFile: %v", err)
	}
	if !parsed.Marked {
		t.Error("f did not save the card as @marked")
	}
	if tasks[1].Marked {
		t.Error("f marked a card that wasn't selected")
	}
}

func TestFavoritesOnlyKeyHidesOtherCardsUntilEsc(t *testing.T) {
	m, tasks := newVisualModel(t, "one", "two", "three")
	tasks[1].Marked = true
	lane := m.board.Tasks[m.board.Lanes[0]]

	m = pressKey(t, m, keyFavoritesOnly)
	if visible := m.filterTasks(lane); len(visible) != 1 || visible[0] != tasks[1] {
		t.Fatalf("visible cards = %v, want only the favorite", visible)
	}
	if !m.hasActiveFilter() {
		t.Error("favorites only does not count as an active filter")
	}

	m = pressKey(t, m, keyBack)
	if visible := m.filterTasks(lane); len(visible) != len(tasks) {
		t.Fatalf("visible cards after esc = %d, want all %d", len(visible), len(tasks))
	}
}

func TestFavoritesOnlyKeyTogglesBack(t *testing.T) {
	m, tasks := newVisualModel(t, "one", "two")
	tasks[0].Marked = true

	m = pressKey(t, m, keyFavoritesOnly)
	m = pressKey(t, m, keyFavoritesOnly)
	if m.favoritesOnly {
		t.Error("a second F did not show every card again")
	}
}

func TestFavoriteKeysAreNotOfferedOnADOBoards(t *testing.T) {
	m := adoTestModel(t, adoTestConfig())

	for _, sc := range m.contextualShortcuts() {
		if sc.key == keyFavorite || sc.key == keyFavoritesOnly {
			t.Errorf("ADO board offers %q", sc.key)
		}
	}
}
