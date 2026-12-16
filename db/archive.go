package db

import "context"

// An archived category or habit has archived_at set. Every query for active
// rows filters on archived_at IS NULL, for the habit and for its category, so
// archiving hides it from tracking, status, reminders and reports while its
// logs and reminder are kept. Archiving a category does not touch its habits'
// own archived_at: they are hidden through the category, and restoring it
// brings back exactly the habits that were active before.

// ArchiveCategory archives one of the user's active categories and returns its name.
func (s *Store) ArchiveCategory(ctx context.Context, userID, categoryID int64) (name string, err error) {
	err = s.pool.QueryRow(ctx, `
		UPDATE categories SET archived_at = now(), modified_at = now()
		WHERE id = $1 AND user_id = $2 AND actual = true AND archived_at IS NULL
		RETURNING name
	`, categoryID, userID).Scan(&name)
	if isNoRows(err) {
		return "", ErrNotFound
	}
	return name, err
}

// UnarchiveCategory restores one of the user's archived categories and returns
// its name. It does not check the category limit; the caller does.
func (s *Store) UnarchiveCategory(ctx context.Context, userID, categoryID int64) (name string, err error) {
	err = s.pool.QueryRow(ctx, `
		UPDATE categories SET archived_at = NULL, modified_at = now()
		WHERE id = $1 AND user_id = $2 AND actual = true AND archived_at IS NOT NULL
		RETURNING name
	`, categoryID, userID).Scan(&name)
	if isNoRows(err) {
		return "", ErrNotFound
	}
	return name, err
}

func (s *Store) ListArchivedCategories(ctx context.Context, userID int64) ([]Category, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, user_id FROM categories
		WHERE user_id = $1 AND actual = true AND archived_at IS NOT NULL
		ORDER BY name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.ID, &c.Name, &c.UserID); err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, rows.Err()
}

// ArchiveHabit archives one of the user's active habits and returns its name.
func (s *Store) ArchiveHabit(ctx context.Context, userID, habitID int64) (name string, err error) {
	err = s.pool.QueryRow(ctx, `
		UPDATE habits h SET archived_at = now(), modified_at = now()
		FROM categories c
		WHERE h.id = $1 AND h.category_id = c.id AND c.user_id = $2
		  AND h.actual = true AND c.actual = true AND h.archived_at IS NULL AND c.archived_at IS NULL
		RETURNING h.name
	`, habitID, userID).Scan(&name)
	if isNoRows(err) {
		return "", ErrNotFound
	}
	return name, err
}

// GetArchivedHabit returns one of the user's archived habits whose category is
// active, the only ones that can be restored on their own.
func (s *Store) GetArchivedHabit(ctx context.Context, userID, habitID int64) (Habit, error) {
	var h Habit
	err := s.pool.QueryRow(ctx, `
		SELECT h.id, h.category_id, h.name
		FROM habits h
		JOIN categories c ON c.id = h.category_id
		WHERE h.id = $1 AND c.user_id = $2
		  AND h.actual = true AND c.actual = true AND h.archived_at IS NOT NULL AND c.archived_at IS NULL
	`, habitID, userID).Scan(&h.ID, &h.CategoryID, &h.Name)
	if err != nil {
		if isNoRows(err) {
			return Habit{}, ErrNotFound
		}
		return Habit{}, err
	}
	return h, nil
}

// UnarchiveHabit restores one of the user's archived habits whose category is
// active. It does not check the habit limit; the caller does.
func (s *Store) UnarchiveHabit(ctx context.Context, userID, habitID int64) error {
	ct, err := s.pool.Exec(ctx, `
		UPDATE habits h SET archived_at = NULL, modified_at = now()
		FROM categories c
		WHERE h.id = $1 AND h.category_id = c.id AND c.user_id = $2
		  AND h.actual = true AND c.actual = true AND h.archived_at IS NOT NULL AND c.archived_at IS NULL
	`, habitID, userID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListArchivedHabits returns the user's archived habits whose category is
// active, ordered by category then habit name. Habits hidden only because
// their category is archived are not listed: they come back with the category.
func (s *Store) ListArchivedHabits(ctx context.Context, userID int64) ([]ArchivedHabit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT h.id, h.category_id, h.name, c.name
		FROM habits h
		JOIN categories c ON c.id = h.category_id
		WHERE c.user_id = $1
		  AND h.actual = true AND c.actual = true AND h.archived_at IS NOT NULL AND c.archived_at IS NULL
		ORDER BY c.name, h.name
	`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ArchivedHabit
	for rows.Next() {
		var a ArchivedHabit
		if err := rows.Scan(&a.Habit.ID, &a.Habit.CategoryID, &a.Habit.Name, &a.CategoryName); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
