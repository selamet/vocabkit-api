CREATE TABLE achievements (
    id               UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title            TEXT NOT NULL,
    description      TEXT NOT NULL,
    icon             TEXT NOT NULL,
    tier             TEXT NOT NULL CHECK (tier IN ('bronze', 'silver', 'gold', 'platinum')),
    xp_reward        INT  NOT NULL DEFAULT 0,
    condition_type   TEXT NOT NULL,
    condition_value  INT  NOT NULL
);
