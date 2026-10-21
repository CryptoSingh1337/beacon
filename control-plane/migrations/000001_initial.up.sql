CREATE TABLE IF NOT EXISTS users
(
    id                  BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name                VARCHAR(255) NOT NULL,
    email               VARCHAR(255) NOT NULL,
    password            VARCHAR(255),
    image               TEXT         NOT NULL DEFAULT '',
    email_verified_at   TIMESTAMPTZ,
    password_changed_at TIMESTAMPTZ,
    locked_until        TIMESTAMPTZ,
    is_deleted          BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at          TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS users_email_key ON users (lower(email)) WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS user_identities
(
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id          BIGINT                NOT NULL REFERENCES users (id),
    provider         VARCHAR(255)          NOT NULL,
    provider_subject VARCHAR(255)          NOT NULL,
    created_at       TIMESTAMPTZ           NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ,
    CONSTRAINT user_identities_provider_subject_key UNIQUE (provider, provider_subject)
);

CREATE INDEX IF NOT EXISTS user_identities_user_id_idx ON user_identities (user_id);
