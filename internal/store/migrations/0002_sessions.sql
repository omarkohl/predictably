-- Codes stay here after their session is deleted, so a code is never reused.
CREATE TABLE session_code (
    code TEXT PRIMARY KEY
) STRICT;

CREATE TABLE session (
    id INTEGER PRIMARY KEY,
    code TEXT NOT NULL UNIQUE REFERENCES session_code (code),
    title TEXT NOT NULL,
    state TEXT NOT NULL CHECK (state IN ('draft', 'open', 'ended', 'revealed')),
    created_at INTEGER NOT NULL
) STRICT;

CREATE TABLE question (
    id INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL REFERENCES session (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    title TEXT NOT NULL,
    description TEXT NOT NULL
) STRICT;

CREATE INDEX question_session ON question (session_id, position);

CREATE TABLE question_option (
    id INTEGER PRIMARY KEY,
    question_id INTEGER NOT NULL REFERENCES question (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    label TEXT NOT NULL
) STRICT;

CREATE INDEX question_option_question ON question_option (question_id, position);

CREATE TABLE person (
    id INTEGER PRIMARY KEY,
    session_id INTEGER NOT NULL REFERENCES session (id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    name TEXT NOT NULL
) STRICT;

CREATE INDEX person_session ON person (session_id, position);
