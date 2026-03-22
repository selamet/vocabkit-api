CREATE TABLE users (
    id               UUID        PRIMARY KEY DEFAULT gen_random_uuid(),
    email            TEXT        UNIQUE NOT NULL,
    name             TEXT        NOT NULL,
    password_hash    TEXT        NOT NULL,
    avatar           TEXT        NOT NULL DEFAULT '',
    bio              TEXT        NOT NULL DEFAULT '',
    level            TEXT        NOT NULL DEFAULT 'beginner',
    level_progress   INT         NOT NULL DEFAULT 0,
    points           INT         NOT NULL DEFAULT 0,
    streak           INT         NOT NULL DEFAULT 0,
    cards_learned    INT         NOT NULL DEFAULT 0,
    deck_count       INT         NOT NULL DEFAULT 0,
    last_study_at    TIMESTAMPTZ,
    joined_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);
