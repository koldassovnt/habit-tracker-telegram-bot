-- Archived categories and habits are hidden but kept, and can be restored.
-- Archiving a category leaves its habits' own archived_at untouched: they are
-- hidden through the category, so restoring it brings back exactly what was there.
ALTER TABLE categories ADD COLUMN archived_at TIMESTAMP WITHOUT TIME ZONE;
ALTER TABLE habits     ADD COLUMN archived_at TIMESTAMP WITHOUT TIME ZONE;
