-- When the admin added the person. Persons from before this column count as
-- added with their session.
ALTER TABLE person ADD COLUMN added_at INTEGER NOT NULL DEFAULT 0;

UPDATE person SET added_at = (SELECT created_at FROM session WHERE session.id = person.session_id);
