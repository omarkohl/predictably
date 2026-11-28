-- The SHA-256 of the device cookie that chose this name; empty while free.
ALTER TABLE person ADD COLUMN device TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX person_device ON person (session_id, device) WHERE device <> '';
