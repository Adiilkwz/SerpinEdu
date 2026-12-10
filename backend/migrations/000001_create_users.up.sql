-- Users and roles (module: user). ER diagram: diagrams/src/er.puml.
-- Rows of roles are added by the seed migration.

CREATE TABLE roles (
    code text PRIMARY KEY
);

CREATE TABLE users (
    id                 uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    name               varchar(100) NOT NULL CHECK (name <> ''),
    email              varchar(254) NOT NULL,
    password_hash      text         NOT NULL,
    role               text         NOT NULL DEFAULT 'student' REFERENCES roles (code),
    email_confirmed_at timestamptz,
    interface_language text         NOT NULL CHECK (interface_language IN ('en', 'ru')),
    time_zone          text         NOT NULL,
    created_at         timestamptz  NOT NULL DEFAULT now(),
    updated_at         timestamptz  NOT NULL DEFAULT now()
);

-- One account per email, regardless of letter case (FR-ACC-01).
CREATE UNIQUE INDEX users_email_key ON users (lower(email));

CREATE TABLE author_applications (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id    uuid        NOT NULL REFERENCES users (id),
    status     text        NOT NULL DEFAULT 'pending'
                           CHECK (status IN ('pending', 'approved', 'rejected')),
    decided_by uuid        REFERENCES users (id),
    decided_at timestamptz,
    created_at timestamptz NOT NULL DEFAULT now(),
    -- A pending application has no decision; a decided one has both fields.
    CHECK ((status = 'pending') = (decided_by IS NULL AND decided_at IS NULL))
);

-- A user has at most one pending application at a time.
CREATE UNIQUE INDEX author_applications_one_pending_key
    ON author_applications (user_id) WHERE status = 'pending';
