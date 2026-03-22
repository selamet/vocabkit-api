CREATE TABLE categories (
    id         UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name       TEXT NOT NULL,
    icon       TEXT NOT NULL,
    deck_count INT  NOT NULL DEFAULT 0
);
