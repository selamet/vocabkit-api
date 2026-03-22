CREATE TABLE cards (
    id             UUID         PRIMARY KEY DEFAULT gen_random_uuid(),
    deck_id        UUID         NOT NULL REFERENCES decks(id) ON DELETE CASCADE,
    front          TEXT         NOT NULL,
    back           TEXT         NOT NULL,
    hint           TEXT         NOT NULL DEFAULT '',
    position       INT          NOT NULL DEFAULT 0,
    mastery_level  INT          NOT NULL DEFAULT 0 CHECK (mastery_level BETWEEN 0 AND 5),
    next_review_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    ease_factor    NUMERIC(4,2) NOT NULL DEFAULT 2.50,
    interval_days  INT          NOT NULL DEFAULT 0,
    review_count   INT          NOT NULL DEFAULT 0,
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ  NOT NULL DEFAULT now()
);
