-- The personal code that moves a name to another phone. Clear text, because
-- the admin reads it out to a participant who forgot it; empty while free.
ALTER TABLE person ADD COLUMN code TEXT NOT NULL DEFAULT '';
