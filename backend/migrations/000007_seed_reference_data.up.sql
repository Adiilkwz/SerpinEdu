-- Reference data the system needs to work: roles, XP for learning activities, level
-- thresholds and the first time zone of the weekly leaderboard. The values are rows, so
-- they can be changed without changing the code (NFR-MNT-04).

INSERT INTO roles (code) VALUES
    ('student'),
    ('author'),
    ('administrator');

-- FR-GAM-01: lesson completed — 10 XP, test passed — 20 XP, course completed — 200 XP.
INSERT INTO xp_rules (activity_type, xp) VALUES
    ('lesson_completed', 10),
    ('test_passed', 20),
    ('course_completed', 200);

-- FR-GAM-03: level n is reached at 50 · n · (n − 1) XP. Levels 1–20: 0, 100, 300, … 19,000 XP.
INSERT INTO level_thresholds (level, min_xp)
SELECT n, 50 * n * (n - 1)
FROM generate_series(1, 20) AS n;

-- FR-GAM-10: the weekly leaderboard starts on Monday 00:00 in this time zone; the
-- administrator can change it later (FR-ADM-05).
INSERT INTO gamification_settings (leaderboard_time_zone, valid_from) VALUES
    ('Asia/Almaty', now());