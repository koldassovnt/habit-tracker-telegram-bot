package inputs

import (
	"errors"
	"strings"
	"testing"

	"github.com/koldassovnt/habit-tracker-telegram-bot/db"
)

func TestNormalizeNote(t *testing.T) {
	tests := []struct {
		name    string
		in      string
		want    string
		wantErr error
	}{
		{"trims", "  5 km, felt good \n", "5 km, felt good", nil},
		{"empty", "", "", errNoteEmpty},
		{"only spaces", " \n\t ", "", errNoteEmpty},
		{"at limit", strings.Repeat("a", maxNoteLength), strings.Repeat("a", maxNoteLength), nil},
		{"over limit", strings.Repeat("a", maxNoteLength+1), strings.Repeat("a", maxNoteLength+1), errNoteTooLong},
		// The limit counts characters, not bytes: 500 Cyrillic letters are 1000 bytes.
		{"multibyte at limit", strings.Repeat("ж", maxNoteLength), strings.Repeat("ж", maxNoteLength), nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := normalizeNote(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("note = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFormatStatusNotes(t *testing.T) {
	rows := []db.StatusRow{
		{CategoryName: "Health", HabitName: "Running", Count: 2, Notes: []string{"5 km", "evening\nwalk  slow"}},
		{CategoryName: "Health", HabitName: "Stretching", Count: 1},
		{CategoryName: "Mind", HabitName: "Reading", Count: 0},
	}

	want := "Today's status:\n" +
		"\nHealth\n" +
		"✅ Running ×2\n" +
		"    📝 5 km\n" +
		"    📝 evening walk slow\n" +
		"✅ Stretching ×1\n" +
		"\nMind\n" +
		"❌ Reading\n"

	if got := formatStatus("Today's status:", rows); got != want {
		t.Errorf("formatStatus() =\n%s\nwant\n%s", got, want)
	}
}
