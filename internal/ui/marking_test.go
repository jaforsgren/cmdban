package ui

import (
	"testing"

	"github.com/jaforsgren/cmdban/internal/task"
)

func TestMarkKeySavesTheCardAsMarked(t *testing.T) {
	m, _ := newVisualModel(t, "one", "two")

	updated, cmd := m.Update(keyMsgFor(keyMark))
	m = updated.(Model)
	if cmd == nil {
		t.Fatal("m returned no save command")
	}
	cmd()

	parsed, err := task.ParseMarkdownFile(m.selectedTask().FilePath)
	if err != nil {
		t.Fatalf("ParseMarkdownFile: %v", err)
	}
	if !parsed.Marked {
		t.Error("m did not save the card as @marked")
	}
}

func TestFavoriteKeysDoNotMarkBoardCards(t *testing.T) {
	m, tasks := newVisualModel(t, "one", "two")

	m = pressKey(t, m, keyFavorite)
	m = pressKey(t, m, keyFavoritesOnly)

	for _, card := range tasks {
		if card.Marked {
			t.Errorf("%q was marked by a favourite key", card.Title)
		}
	}
	if visible := m.filterTasks(m.board.Tasks[m.board.Lanes[0]]); len(visible) != len(tasks) {
		t.Errorf("visible cards = %d, want all %d", len(visible), len(tasks))
	}
}
