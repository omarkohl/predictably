-- The personal PIN that moves a name to another device. Clear text, because
-- the admin reads it out to a participant who forgot it; empty while free.
ALTER TABLE person ADD COLUMN pin TEXT NOT NULL DEFAULT '';
