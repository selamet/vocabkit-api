CREATE TABLE decks (
    id              UUID           PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id       UUID           NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title           TEXT           NOT NULL,
    description     TEXT           NOT NULL DEFAULT '',
    emoji           TEXT           NOT NULL DEFAULT '📚',
    cover_color     TEXT           NOT NULL DEFAULT '#4f46e5',
    visibility      TEXT           NOT NULL DEFAULT 'private'
                                   CHECK (visibility IN ('public', 'private')),
    category_id     UUID           REFERENCES categories(id) ON DELETE SET NULL,
    language        TEXT           NOT NULL DEFAULT '',
    target_language TEXT           NOT NULL DEFAULT '',
    tags            TEXT[]         NOT NULL DEFAULT '{}',
    card_count      INT            NOT NULL DEFAULT 0,
    study_count     INT            NOT NULL DEFAULT 0,
    rating          NUMERIC(3,2)   NOT NULL DEFAULT 0,
    rating_count    INT            NOT NULL DEFAULT 0,
    created_at      TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ    NOT NULL DEFAULT now()
);
