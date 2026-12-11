-- Course categories (module: catalog). Categories are created by the administrator
-- (FR-ADM-04) and shown to all users, so the name is stored in English and Russian.

CREATE TABLE categories (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug       varchar(50) NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9-]{1,50}$'),
    name_en    text        NOT NULL CHECK (name_en <> ''),
    name_ru    text        NOT NULL CHECK (name_ru <> ''),
    created_at timestamptz NOT NULL DEFAULT now()
);
