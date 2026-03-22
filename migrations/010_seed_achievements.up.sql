INSERT INTO achievements (title, description, icon, tier, xp_reward, condition_type, condition_value) VALUES
    ('First Steps',        'Complete your first study session',          '🎯', 'bronze',   50,   'sessions_completed', 1),
    ('Word Collector',     'Learn 50 cards',                             '📚', 'bronze',   100,  'cards_learned',      50),
    ('On a Roll',          'Maintain a 3-day study streak',              '🔥', 'bronze',   150,  'streak_days',        3),
    ('Dedicated Learner',  'Complete 10 study sessions',                 '⭐', 'silver',   250,  'sessions_completed', 10),
    ('Vocabulary Builder', 'Learn 200 cards',                            '🏆', 'silver',   300,  'cards_learned',      200),
    ('Week Warrior',       'Maintain a 7-day study streak',              '💪', 'silver',   400,  'streak_days',        7),
    ('Knowledge Seeker',   'Complete 50 study sessions',                 '🎓', 'gold',     600,  'sessions_completed', 50),
    ('Word Master',        'Learn 1000 cards',                           '🌟', 'gold',     800,  'cards_learned',      1000),
    ('Streak Legend',      'Maintain a 30-day study streak',             '🔮', 'gold',     1000, 'streak_days',        30),
    ('Platinum Scholar',   'Reach 10000 total XP points',                '💎', 'platinum', 2000, 'points',             10000);
