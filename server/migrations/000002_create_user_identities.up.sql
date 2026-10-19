CREATE TABLE user_identities (
    id               BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id          BIGINT      NOT NULL REFERENCES users (id),
    provider         SMALLINT    NOT NULL,
    provider_subject TEXT        NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at       TIMESTAMPTZ,
    CONSTRAINT user_identities_provider_subject_key UNIQUE (provider, provider_subject)
);

CREATE INDEX user_identities_user_id_idx ON user_identities (user_id);
