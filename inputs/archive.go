package inputs

import (
	"context"
	"errors"
	"fmt"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/koldassovnt/habit-tracker-telegram-bot/db"
)

// Archived categories and habits don't count toward the limits, so restoring
// one is refused when it would go over them.

func handleCategoryArchiveList(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID int64) {
	cats, err := store.ListCategories(ctx, userID)
	if err != nil {
		sendErr(bot, chatID)
		return
	}
	if len(cats) == 0 {
		send(bot, tgbotapi.NewMessage(chatID, "You have no active categories to archive."))
		return
	}
	msg := tgbotapi.NewMessage(chatID, "Choose a category to archive:")
	msg.ReplyMarkup = categoryPickKeyboard(cats, "category:archive:")
	send(bot, msg)
}

func handleCategoryArchivePick(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, categoryID int64) {
	name, err := store.ArchiveCategory(ctx, userID, categoryID)
	if err != nil {
		sendCategoryErr(bot, chatID, err)
		return
	}
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf(
		"📦 Category %q archived. Its habits, history and reminders are hidden until you restore it with /managecategory.", name)))
}

func handleCategoryRestoreList(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID int64) {
	cats, err := store.ListArchivedCategories(ctx, userID)
	if err != nil {
		sendErr(bot, chatID)
		return
	}
	if len(cats) == 0 {
		send(bot, tgbotapi.NewMessage(chatID, "You have no archived categories."))
		return
	}
	msg := tgbotapi.NewMessage(chatID, "Choose a category to restore:")
	msg.ReplyMarkup = categoryPickKeyboard(cats, "category:unarchive:")
	send(bot, msg)
}

func handleCategoryRestorePick(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, categoryID int64) {
	count, err := store.CountCategories(ctx, userID)
	if err != nil {
		sendErr(bot, chatID)
		return
	}
	if count >= maxCategoriesPerUser {
		send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf(
			"You already have the maximum of %d categories. Archive or delete one before restoring this one.", maxCategoriesPerUser)))
		return
	}

	name, err := store.UnarchiveCategory(ctx, userID, categoryID)
	if err != nil {
		sendCategoryErr(bot, chatID, err)
		return
	}
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf("♻️ Category %q restored, with its habits.", name)))
}

func handleHabitArchiveCategoryList(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID int64) {
	sendCategoryPicker(ctx, bot, store, chatID, userID, "habit:archivecat:", "Which category is the habit in?")
}

func handleHabitArchiveListForCategory(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, categoryID int64) {
	listHabitsForDayFlow(ctx, bot, store, chatID, userID, categoryID, "habit:archive:", "Choose a habit to archive:")
}

func handleHabitArchivePick(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, habitID int64) {
	name, err := store.ArchiveHabit(ctx, userID, habitID)
	if err != nil {
		sendHabitErr(bot, chatID, err)
		return
	}
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf(
		"📦 Habit %q archived. Its history and reminder are kept and come back when you restore it with /managehabit.", name)))
}

func handleHabitRestoreList(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID int64) {
	habits, err := store.ListArchivedHabits(ctx, userID)
	if err != nil {
		sendErr(bot, chatID)
		return
	}
	if len(habits) == 0 {
		send(bot, tgbotapi.NewMessage(chatID,
			"You have no archived habits. Habits in an archived category come back when you restore the category with /managecategory."))
		return
	}
	msg := tgbotapi.NewMessage(chatID, "Choose a habit to restore:")
	msg.ReplyMarkup = archivedHabitKeyboard(habits)
	send(bot, msg)
}

func handleHabitRestorePick(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, habitID int64) {
	habit, err := store.GetArchivedHabit(ctx, userID, habitID)
	if err != nil {
		sendHabitErr(bot, chatID, err)
		return
	}
	count, err := store.CountHabits(ctx, habit.CategoryID)
	if err != nil {
		sendErr(bot, chatID)
		return
	}
	if count >= maxHabitsPerCategory {
		send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf(
			"Its category already has the maximum of %d habits. Archive or delete one there before restoring %q.", maxHabitsPerCategory, habit.Name)))
		return
	}

	if err := store.UnarchiveHabit(ctx, userID, habitID); err != nil {
		sendHabitErr(bot, chatID, err)
		return
	}
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf("♻️ Habit %q restored.", habit.Name)))
}

func sendCategoryErr(bot *tgbotapi.BotAPI, chatID int64, err error) {
	if errors.Is(err, db.ErrNotFound) {
		send(bot, tgbotapi.NewMessage(chatID, "Category not found."))
		return
	}
	sendErr(bot, chatID)
}
