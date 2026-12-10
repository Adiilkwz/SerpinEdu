-- Courses and their structure (module: course). Limits and allowed values follow the
-- API contract (backend/api/openapi.yaml). A draft course may have empty fields; they are
-- required only from the moment the course is submitted for moderation (FR-AUT-07).

CREATE TABLE courses (
    id                uuid          PRIMARY KEY DEFAULT gen_random_uuid(),
    author_id         uuid          NOT NULL REFERENCES users (id),
    -- A category that contains courses cannot be deleted (FR-ADM-04).
    category_id       uuid          NOT NULL REFERENCES categories (id),
    title             varchar(150)  NOT NULL CHECK (title <> ''),
    description       varchar(5000),
    level             text          CHECK (level IN ('beginner', 'intermediate', 'advanced')),
    language          text          CHECK (language IN ('en', 'ru')),
    target_audience   varchar(100)  CHECK (target_audience <> ''),
    cover_object_key  text,
    price_cents       integer       CHECK (price_cents >= 0),
    currency          text          CHECK (currency = 'USD'),
    status            text          NOT NULL DEFAULT 'draft'
                                    CHECK (status IN ('draft', 'pending_review', 'published', 'rejected')),
    preview_lesson_id uuid,
    hidden_at         timestamptz,
    published_at      timestamptz,
    created_at        timestamptz   NOT NULL DEFAULT now(),
    updated_at        timestamptz   NOT NULL DEFAULT now(),

    -- A price is always stored together with its currency; 0 means a free course.
    CONSTRAINT courses_price_currency_check CHECK ((price_cents IS NULL) = (currency IS NULL)),
    -- A course in moderation or in the catalog has all the fields of FR-AUT-02.
    CONSTRAINT courses_complete_check CHECK (status IN ('draft', 'rejected')
                                        OR (description IS NOT NULL AND level IS NOT NULL AND language IS NOT NULL
                                            AND target_audience IS NOT NULL AND cover_object_key IS NOT NULL
                                            AND price_cents IS NOT NULL)),
    CONSTRAINT courses_published_at_check CHECK (status <> 'published' OR published_at IS NOT NULL)
);

CREATE INDEX courses_author_id_idx ON courses (author_id);
CREATE INDEX courses_category_id_idx ON courses (category_id);
CREATE INDEX courses_status_idx ON courses (status);

-- Positions are unique within a course. The check is DEFERRABLE, so the author can
-- reorder modules in one transaction even if two modules swap places (FR-AUT-03).
CREATE TABLE course_modules (
    id        uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    course_id uuid         NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    title     varchar(150) NOT NULL CHECK (title <> ''),
    position  integer      NOT NULL CHECK (position >= 1),
    UNIQUE (course_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

CREATE TABLE lessons (
    id           uuid           PRIMARY KEY DEFAULT gen_random_uuid(),
    module_id    uuid           NOT NULL REFERENCES course_modules (id) ON DELETE CASCADE,
    title        varchar(150)   NOT NULL CHECK (title <> ''),
    type         text           NOT NULL CHECK (type IN ('video', 'text', 'test')),
    position     integer        NOT NULL CHECK (position >= 1),
    -- A YouTube or Vimeo link (FR-AUT-04, ADR-0004); the API checks the site.
    video_url    varchar(500),
    -- Markdown without images.
    text_content varchar(50000),
    created_at   timestamptz    NOT NULL DEFAULT now(),
    updated_at   timestamptz    NOT NULL DEFAULT now(),

    -- A video lesson has only a link, a text lesson only text, a test lesson neither
    -- (its questions are in the tables of the quiz module).
    CONSTRAINT lessons_video_url_check CHECK ((type = 'video') = (video_url IS NOT NULL)),
    CONSTRAINT lessons_text_content_check CHECK ((type = 'text') = (text_content IS NOT NULL)),
    UNIQUE (module_id, position) DEFERRABLE INITIALLY IMMEDIATE
);

-- One preview lesson per course (FR-AUT-06): marking another lesson replaces the value.
-- The API checks that the lesson belongs to the same course.
ALTER TABLE courses
    ADD CONSTRAINT courses_preview_lesson_id_fkey
    FOREIGN KEY (preview_lesson_id) REFERENCES lessons (id) ON DELETE SET NULL;

-- Files attached to a lesson; the file itself is in the object storage (ADR-0005).
CREATE TABLE attachments (
    id         uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    lesson_id  uuid         NOT NULL REFERENCES lessons (id) ON DELETE CASCADE,
    file_name  varchar(255) NOT NULL CHECK (file_name <> ''),
    object_key text         NOT NULL UNIQUE,
    size_bytes bigint       NOT NULL CHECK (size_bytes > 0),
    created_at timestamptz  NOT NULL DEFAULT now()
);

CREATE INDEX attachments_lesson_id_idx ON attachments (lesson_id);