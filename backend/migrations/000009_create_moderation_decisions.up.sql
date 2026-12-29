-- Decisions of administrators on courses submitted for moderation (module: moderation).
-- Every decision is kept, so the history of a course can be reviewed; the author sees the
-- comment of the latest decision (AuthorCourse.moderation_comment in the API contract).

CREATE TABLE moderation_decisions (
    id               uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    -- Without ON DELETE CASCADE: the history of a course is not removed with it.
    course_id        uuid          NOT NULL REFERENCES courses (id),
    administrator_id uuid          NOT NULL REFERENCES users (id),
    decision         text          NOT NULL CHECK (decision IN ('approved', 'rejected')),
    -- The length limit follows the API contract (ModerationRequest.comment).
    comment          varchar(2000) CHECK (comment <> ''),
    decided_at       timestamptz   NOT NULL DEFAULT now(),

    -- A rejected course always has a comment for the author (FR-ADM-01).
    CONSTRAINT moderation_decisions_rejected_comment_check CHECK (decision <> 'rejected' OR comment IS NOT NULL)
);

-- The latest decision on a course (the comment shown to the author).
CREATE INDEX moderation_decisions_course_id_decided_at_idx
    ON moderation_decisions (course_id, decided_at DESC);
