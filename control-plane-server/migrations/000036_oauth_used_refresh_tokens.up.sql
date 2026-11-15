CREATE TABLE IF NOT EXISTS oauth_used_refresh_tokens
(
    id                 BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    oauth_grant_id     BIGINT      NOT NULL REFERENCES oauth_grants (id),
    refresh_token_hash VARCHAR(64) NOT NULL,
    created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT oauth_used_refresh_tokens_refresh_token_hash_key UNIQUE (refresh_token_hash)
);
