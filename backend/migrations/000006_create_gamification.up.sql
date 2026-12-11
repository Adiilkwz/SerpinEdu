-- Gamification (module: gamification): XP, levels, streaks, achievements and the
-- settings of the weekly leaderboard. XP values, level thresholds and achievement rules
-- are rows, not constants in code (NFR-MNT-04); they are added by the seed migration.

-- XP for each type of learning activity (FR-GAM-01).
CREATE TABLE xp_rules (
    activity_type text    PRIMARY KEY CHECK (activity_type <> ''),
    xp            integer NOT NULL CHECK (xp >= 0)
);

-- Total XP needed for each level (FR-GAM-03); level 1 starts at 0 XP.
CREATE TABLE level_thresholds (
    level  integer PRIMARY KEY CHECK (level >= 1),
    min_xp integer NOT NULL UNIQUE CHECK (min_xp >= 0),
    CONSTRAINT level_thresholds_first_level_check CHECK (level <> 1 OR min_xp = 0)
);

-- Every XP award with its source and time (FR-GAM-02, FR-GAM-13). The unique key makes
-- a second award for the same source impossible (NFR-REL-02). source_id points to a
-- lesson, a test or a course and has no foreign key; the module checks it.
CREATE TABLE xp_awards (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id  uuid        NOT NULL REFERENCES users (id),
    source_type text        NOT NULL CHECK (source_type IN ('lesson', 'test', 'course')),
    source_id   uuid        NOT NULL,
    xp          integer     NOT NULL CHECK (xp >= 0),
    awarded_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (student_id, source_type, source_id)
);

-- The weekly leaderboard sums XP awarded since Monday 00:00 (FR-GAM-10).
CREATE INDEX xp_awards_awarded_at_idx ON xp_awards (awarded_at);

-- Current state of a student: total XP, level and streak (FR-GAM-03 – FR-GAM-05).
-- last_active_date is a calendar date in the student's own time zone (FR-GAM-04).
-- gamification_hidden marks the control group of the user study (FR-ADM-07).
CREATE TABLE student_stats (
    student_id          uuid        PRIMARY KEY REFERENCES users (id),
    total_xp            integer     NOT NULL DEFAULT 0 CHECK (total_xp >= 0),
    level               integer     NOT NULL DEFAULT 1 CHECK (level >= 1),
    current_streak      integer     NOT NULL DEFAULT 0 CHECK (current_streak >= 0),
    longest_streak      integer     NOT NULL DEFAULT 0,
    last_active_date    date,
    gamification_hidden boolean     NOT NULL DEFAULT false,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT student_stats_longest_streak_check CHECK (longest_streak >= current_streak)
);

-- The all-time leaderboard ranks students by total XP (FR-GAM-11).
CREATE INDEX student_stats_total_xp_idx ON student_stats (total_xp DESC);

-- Achievements are rules: an event that triggers the check and a condition in JSON
-- (FR-GAM-06). They are created by the administrator and shown to all students, so the
-- texts are stored in English and Russian; a deactivated achievement is no longer awarded
-- (FR-ADM-06).
CREATE TABLE achievements (
    id             uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    code           varchar(50) NOT NULL UNIQUE CHECK (code ~ '^[a-z0-9_]{1,50}$'),
    name_en        text        NOT NULL CHECK (name_en <> ''),
    name_ru        text        NOT NULL CHECK (name_ru <> ''),
    description_en text        NOT NULL CHECK (description_en <> ''),
    description_ru text        NOT NULL CHECK (description_ru <> ''),
    event_type     text        NOT NULL CHECK (event_type <> ''),
    condition      jsonb       NOT NULL CHECK (jsonb_typeof(condition) = 'object'),
    is_active      boolean     NOT NULL DEFAULT true,
    created_at     timestamptz NOT NULL DEFAULT now()
);

-- Each achievement is awarded to a student at most once (FR-GAM-07) with its date (FR-GAM-09).
CREATE TABLE student_achievements (
    student_id     uuid        NOT NULL REFERENCES users (id),
    achievement_id uuid        NOT NULL REFERENCES achievements (id),
    earned_at      timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (student_id, achievement_id)
);

-- Time zone of the weekly leaderboard with its history: a new value applies only to the
-- weeks that start after the change (FR-ADM-05). created_by is empty for the first value.
CREATE TABLE gamification_settings (
    id                    uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    leaderboard_time_zone text        NOT NULL CHECK (leaderboard_time_zone <> ''),
    valid_from            timestamptz NOT NULL UNIQUE,
    created_by            uuid        REFERENCES users (id)
);