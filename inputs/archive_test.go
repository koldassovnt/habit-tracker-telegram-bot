package inputs

import (
	"testing"

	"github.com/koldassovnt/habit-tracker-telegram-bot/db"
)

func TestArchivedHabitKeyboard(t *testing.T) {
	kb := archivedHabitKeyboard([]db.ArchivedHabit{
		{Habit: db.Habit{ID: 7, CategoryID: 1, Name: "Running"}, CategoryName: "Health"},
		{Habit: db.Habit{ID: 9223372036854775807, CategoryID: 2, Name: "Reading"}, CategoryName: "Mind"},
	})

	want := []struct{ text, data string }{
		{"Health · Running", "habit:unarchive:7"},
		{"Mind · Reading", "habit:unarchive:9223372036854775807"},
	}
	if len(kb.InlineKeyboard) != len(want) {
		t.Fatalf("got %d rows, want %d", len(kb.InlineKeyboard), len(want))
	}
	for i, w := range want {
		row := kb.InlineKeyboard[i]
		if len(row) != 1 {
			t.Fatalf("row %d has %d buttons, want 1", i, len(row))
		}
		if row[0].Text != w.text || row[0].CallbackData == nil || *row[0].CallbackData != w.data {
			t.Errorf("row %d = %q / %v, want %q / %q", i, row[0].Text, row[0].CallbackData, w.text, w.data)
		}
		// Telegram rejects callback data over 64 bytes.
		if len(*row[0].CallbackData) > 64 {
			t.Errorf("row %d callback data is %d bytes, over Telegram's 64", i, len(*row[0].CallbackData))
		}
	}
}
