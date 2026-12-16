package inputs

import (
	"fmt"
	"strings"

	"github.com/koldassovnt/habit-tracker-telegram-bot/db"
)

func formatStatus(title string, rows []db.StatusRow) string {
	var b strings.Builder
	b.WriteString(title + "\n")

	currentCategory := ""
	for _, r := range rows {
		if r.CategoryName != currentCategory {
			currentCategory = r.CategoryName
			fmt.Fprintf(&b, "\n%s\n", currentCategory)
		}
		if r.Count == 0 {
			fmt.Fprintf(&b, "❌ %s\n", r.HabitName)
		} else {
			fmt.Fprintf(&b, "✅ %s ×%d\n", r.HabitName, r.Count)
		}
		for _, note := range r.Notes {
			// One line per note, so a multi-line note can't break the layout.
			fmt.Fprintf(&b, "    📝 %s\n", strings.Join(strings.Fields(note), " "))
		}
	}

	return b.String()
}
