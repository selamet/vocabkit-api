CREATE TABLE study_sessions (
    id             UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id        UUID        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    deck_id        UUID        NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    deck_title     TEXT        NOT NULL,
    mode           TEXT        NOT NULL CHECK (mode IN ('flashcards', 'quiz', 'match', 'write')),
    correct_count  INT         NOT NULL DEFAULT 0,
    wrong_count    INT         NOT NULL DEFAULT 0,
    skipped_count  INT         NOT NULL DEFAULT 0,
    duration       INT         NOT NULL DEFAULT 0,
    xp_earned      INT         NOT NULL DEFAULT 0,
    completed_at   TIMESTAMPTZ NOT NULL DEFAULT now()
);
