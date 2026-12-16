package inputs

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/koldassovnt/habit-tracker-telegram-bot/db"
)

// maxNoteLength is the most characters a note on a tracked habit may have.
const maxNoteLength = 500

var (
	errNoteEmpty   = errors.New("note is empty")
	errNoteTooLong = errors.New("note is too long")
)

// handleNoteAddPick starts the note flow for one log: the next text message
// from the chat becomes its note.
func handleNoteAddPick(bot *tgbotapi.BotAPI, chatID, logID int64) {
	setSession(chatID, session{flow: flowAddNote, logID: logID})
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf("Send me the note (up to %d characters):", maxNoteLength)))
}

func finishAddNote(ctx context.Context, bot *tgbotapi.BotAPI, store *db.Store, chatID, userID, logID int64, text string) {
	note, err := normalizeNote(text)
	if err != nil {
		reply := "The note can't be empty."
		if errors.Is(err, errNoteTooLong) {
			reply = fmt.Sprintf("The note is too long (%d characters, the limit is %d).", utf8.RuneCountInString(note), maxNoteLength)
		}
		send(bot, tgbotapi.NewMessage(chatID, reply+" Tap 📝 Add note to try again."))
		return
	}

	habitName, err := store.SetLogNote(ctx, userID, logID, note)
	if err != nil {
		if errors.Is(err, db.ErrNotFound) {
			send(bot, tgbotapi.NewMessage(chatID, "That tracked entry no longer exists, so the note wasn't saved."))
			return
		}
		sendErr(bot, chatID)
		return
	}
	send(bot, tgbotapi.NewMessage(chatID, fmt.Sprintf("📝 Note saved for %q.", habitName)))
}

// normalizeNote trims the note and checks it is neither empty nor longer than
// maxNoteLength characters. On errNoteTooLong it still returns the trimmed note.
func normalizeNote(text string) (string, error) {
	note := strings.TrimSpace(text)
	if note == "" {
		return "", errNoteEmpty
	}
	if utf8.RuneCountInString(note) > maxNoteLength {
		return note, errNoteTooLong
	}
	return note, nil
}
