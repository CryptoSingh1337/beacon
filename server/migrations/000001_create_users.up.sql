CREATE TABLE users (
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                TEXT        NOT NULL,
    email               TEXT        NOT NULL,
    password            TEXT,
    image               TEXT        NOT NULL DEFAULT '',
    email_verified_at   TIMESTAMPTZ,
    password_changed_at TIMESTAMPTZ,
    locked_until        TIMESTAMPTZ,
    is_deleted          BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ
);

CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE NOT is_deleted;
