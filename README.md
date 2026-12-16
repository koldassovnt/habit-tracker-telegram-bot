# Habit tracker telegram bot for personal usage

## Tech stack
* Go as a main programming language
* PostgreSQL as a database
* Telegram bot as a client

## Features
* Personal telegram bot
* Track a habit as many times a day as you want — each tracking is counted, not just done/not-done
* A category for each habit
* Automatic text report sent every Monday and on the 1st of each month, with a per-day breakdown per habit for the week/month that just ended
* Optional note on each tracked entry, shown in the day's status
* Tracked habits status check per day
* Archive a habit or a whole category to hide it without losing its history, and restore it later

## Bot interaction

### Menu Commands
* /managecategory - add, edit, delete, archive, restore category
* /managehabit - add, edit, delete, archive, restore habit
* /trackhabit - track a habit
* /todaystatus - get a status of tracked habits for today as a text
* /help - show available commands

### Menu Buttons
* Add category/habit — bot asks for a name, next message you send creates it
* Edit category/habit — pick which one from a list, then send the new name
* Delete category/habit — pick which one from a list, deleted immediately (no confirmation step). Deleting a category also removes its habits.
* Archive category/habit — pick which one from a list; it disappears from tracking, status, reports and reminders, but its history and reminder are kept. Archiving a category hides all its habits.
* Restore category/habit — pick from the archived ones to bring it back as it was. Archived items don't count toward the limits, so restoring is refused if you're already at the maximum.
* Track habit — pick a category, then pick a habit, tracked instantly (can be tapped multiple times per day)
* Add note — under each "Tracked" reply; tap it and send the note as your next message (up to 500 characters)

## Limitations
- Maximum 5 categories
- Maximum 10 habits in one category
- Weekly/monthly report schedule and "today" day boundary use the server's local timezone — there's no per-user timezone setting

## Running the bot

* [LOCAL_RUN.md](LOCAL_RUN.md) — run without Docker (Go + a local/dockerized Postgres)
* [DOCKER.md](DOCKER.md) — build and run the full stack with Docker Compose