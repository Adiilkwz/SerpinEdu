-- Background jobs (component: platform/queue, ADR-0006). A module writes a job in the same
-- transaction as its own data; the worker runs it. The payload must not contain secrets,
-- for example tokens or passwords.
CREATE TABLE jobs (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    type         text        NOT NULL CHECK (type <> ''),
    payload      jsonb       NOT NULL,
    status       text        NOT NULL DEFAULT 'pending'
                             CHECK (status IN ('pending', 'running', 'done', 'failed')),
    attempts     smallint    NOT NULL DEFAULT 0 CHECK (attempts >= 0),
    max_attempts smallint    NOT NULL DEFAULT 5 CHECK (max_attempts > 0),
    run_at       timestamptz NOT NULL DEFAULT now(),
    last_error   text,
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX jobs_status_run_at_idx ON jobs (status, run_at);
