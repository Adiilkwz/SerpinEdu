-- Enrolment in courses (module: enrollment) and learning progress (module: learning).

-- A student is enrolled in a course at most once (FR-LRN-01, FR-LRN-02).
CREATE TABLE enrollments (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id uuid        NOT NULL REFERENCES users (id),
    course_id  uuid        NOT NULL REFERENCES courses (id),
    created_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (student_id, course_id)
);

-- Number of students of a course (course page, popular courses).
CREATE INDEX enrollments_course_id_idx ON enrollments (course_id);

-- A lesson is completed by a student at most once (FR-LRN-05). Completing the same lesson
-- again does not create a second row, so XP cannot be awarded twice (NFR-REL-02).
-- Without ON DELETE CASCADE: a lesson that students have completed cannot be deleted.
CREATE TABLE lesson_completions (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id   uuid        NOT NULL REFERENCES users (id),
    lesson_id    uuid        NOT NULL REFERENCES lessons (id),
    completed_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (student_id, lesson_id)
);

CREATE INDEX lesson_completions_lesson_id_idx ON lesson_completions (lesson_id);

-- A course is completed by a student at most once (FR-LRN-08).
CREATE TABLE course_completions (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    student_id   uuid        NOT NULL REFERENCES users (id),
    course_id    uuid        NOT NULL REFERENCES courses (id),
    completed_at timestamptz NOT NULL DEFAULT now(),
    UNIQUE (student_id, course_id)
);