-- 0 while the answers are a draft; otherwise when they were locked (Unix nanoseconds).
ALTER TABLE person ADD COLUMN answers_locked_at INTEGER NOT NULL DEFAULT 0;

CREATE TABLE answer (
    person_id INTEGER NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    question_id INTEGER NOT NULL REFERENCES question (id) ON DELETE CASCADE,
    option_id INTEGER NOT NULL REFERENCES question_option (id) ON DELETE CASCADE,
    PRIMARY KEY (person_id, question_id)
) STRICT;
