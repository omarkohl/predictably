-- Random bytes that fix this person's order of persons to predict.
ALTER TABLE person ADD COLUMN order_seed BLOB NOT NULL DEFAULT x'';
ALTER TABLE person ADD COLUMN predictions_locked_at INTEGER NOT NULL DEFAULT 0;

-- Only the probabilities the predictor set; the rest is split evenly.
CREATE TABLE prediction (
    predictor_id INTEGER NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    target_id INTEGER NOT NULL REFERENCES person (id) ON DELETE CASCADE,
    question_id INTEGER NOT NULL REFERENCES question (id) ON DELETE CASCADE,
    option_id INTEGER NOT NULL REFERENCES question_option (id) ON DELETE CASCADE,
    probability TEXT NOT NULL,
    PRIMARY KEY (predictor_id, target_id, question_id, option_id)
) STRICT;

CREATE INDEX prediction_target ON prediction (target_id);
