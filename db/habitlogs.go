package db

import (
	"context"
	"time"
)

func (s *Store) TrackHabit(ctx context.Context, userID, habitID int64) (TrackedLog, error) {
	return s.TrackHabitOn(ctx, userID, habitID, time.Now())
}

// TrackHabitOn adds a log for the given day and returns it with the habit's
// resulting count for that day. A habit may be tracked any number of times per day.
func (s *Store) TrackHabitOn(ctx context.Context, userID, habitID int64, day time.Time) (TrackedLog, error) {
	habit, err := s.GetHabit(ctx, userID, habitID)
	if err != nil {
		return TrackedLog{}, err
	}

	t := TrackedLog{HabitName: habit.Name}
	if err := s.pool.QueryRow(ctx, `
		INSERT INTO habit_logs (habit_id, tracked_at) VALUES ($1, $2::date) RETURNING id
	`, habitID, day).Scan(&t.ID); err != nil {
		return TrackedLog{}, err
	}

	t.DayCount, err = s.countLogsOn(ctx, habitID, day)
	return t, err
}

// SetLogNote sets the note on one of the user's logs, replacing any earlier
// note, and returns the log's habit name. It reports ErrNotFound when the log
// no longer exists (e.g. it was untracked) or belongs to someone else.
func (s *Store) SetLogNote(ctx context.Context, userID, logID int64, note string) (habitName string, err error) {
	err = s.pool.QueryRow(ctx, `
		UPDATE habit_logs hl SET note = $1
		FROM habits h
		JOIN categories c ON c.id = h.category_id
		WHERE hl.id = $2 AND h.id = hl.habit_id AND c.user_id = $3
		  AND h.actual = true AND c.actual = true AND h.archived_at IS NULL AND c.archived_at IS NULL
		RETURNING h.name
	`, note, logID, userID).Scan(&habitName)
	if isNoRows(err) {
		return "", ErrNotFound
	}
	return habitName, err
}

// UntrackHabitOn removes the most recent single log for the given day and
// returns the habit's remaining count for that day. It reports ErrNoLog when
// the habit has nothing tracked on that day.
func (s *Store) UntrackHabitOn(ctx context.Context, userID, habitID int64, day time.Time) (habitName string, dayCount int, err error) {
	habit, err := s.GetHabit(ctx, userID, habitID)
	if err != nil {
		return "", 0, err
	}

	ct, err := s.pool.Exec(ctx, `
		DELETE FROM habit_logs
		WHERE id = (
			SELECT id FROM habit_logs
			WHERE habit_id = $1 AND tracked_at = $2::date
			ORDER BY id DESC
			LIMIT 1
		)
	`, habitID, day)
	if err != nil {
		return "", 0, err
	}
	if ct.RowsAffected() == 0 {
		return habit.Name, 0, ErrNoLog
	}

	dayCount, err = s.countLogsOn(ctx, habitID, day)
	return habit.Name, dayCount, err
}

func (s *Store) countLogsOn(ctx context.Context, habitID int64, day time.Time) (count int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FROM habit_logs WHERE habit_id = $1 AND tracked_at = $2::date
	`, habitID, day).Scan(&count)
	return count, err
}

// DayStatus returns every active habit of the user with its count and notes
// for the given day.
func (s *Store) DayStatus(ctx context.Context, userID int64, day time.Time) ([]StatusRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.name, h.name, COUNT(hl.id),
		       COALESCE(array_agg(hl.note ORDER BY hl.id) FILTER (WHERE hl.note IS NOT NULL), '{}')
		FROM habits h
		JOIN categories c ON c.id = h.category_id
		LEFT JOIN habit_logs hl ON hl.habit_id = h.id AND hl.tracked_at = $2::date
		WHERE c.user_id = $1 AND h.actual = true AND c.actual = true AND h.archived_at IS NULL AND c.archived_at IS NULL
		GROUP BY c.id, h.id, c.name, h.name
		ORDER BY c.name, h.name
	`, userID, day.Format(time.DateOnly))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var statuses []StatusRow
	for rows.Next() {
		var r StatusRow
		if err := rows.Scan(&r.CategoryName, &r.HabitName, &r.Count, &r.Notes); err != nil {
			return nil, err
		}
		statuses = append(statuses, r)
	}
	return statuses, rows.Err()
}

func (s *Store) PeriodStatus(ctx context.Context, userID int64, from, to time.Time) ([]PeriodLogRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT c.name, h.name, gs.day::date, COUNT(hl.id)
		FROM habits h
		JOIN categories c ON c.id = h.category_id
		CROSS JOIN generate_series($2::date, $3::date, interval '1 day') AS gs(day)
		LEFT JOIN habit_logs hl ON hl.habit_id = h.id AND hl.tracked_at = gs.day::date
		WHERE c.user_id = $1 AND h.actual = true AND c.actual = true AND h.archived_at IS NULL AND c.archived_at IS NULL
		GROUP BY c.id, h.id, c.name, h.name, gs.day
		ORDER BY c.name, h.name, gs.day
	`, userID, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []PeriodLogRow
	for rows.Next() {
		var r PeriodLogRow
		if err := rows.Scan(&r.CategoryName, &r.HabitName, &r.Date, &r.Count); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
