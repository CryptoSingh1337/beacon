CREATE TABLE IF NOT EXISTS oauth_clients
(
    id                         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    key                        VARCHAR(22)  NOT NULL,
    name                       VARCHAR(255) NOT NULL,
    redirect_uris              JSONB        NOT NULL,
    token_endpoint_auth_method VARCHAR(255) NOT NULL,
    secret_hash                VARCHAR(64),
    created_at                 TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT oauth_clients_key_key UNIQUE (key)
);

CREATE TABLE IF NOT EXISTS oauth_codes
(
    id              BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    code_hash       VARCHAR(64)   NOT NULL,
    oauth_client_id BIGINT        NOT NULL REFERENCES oauth_clients (id),
    user_id         BIGINT        NOT NULL REFERENCES users (id),
    redirect_uri    VARCHAR(2048) NOT NULL,
    code_challenge  VARCHAR(43)   NOT NULL,
    expires_at      TIMESTAMPTZ   NOT NULL,
    used_at         TIMESTAMPTZ,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now(),
    CONSTRAINT oauth_codes_code_hash_key UNIQUE (code_hash)
);

CREATE TABLE IF NOT EXISTS oauth_grants
(
    id                       BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id                  BIGINT        NOT NULL REFERENCES users (id),
    oauth_client_id          BIGINT        NOT NULL REFERENCES oauth_clients (id),
    redirect_uri             VARCHAR(2048) NOT NULL,
    access_token_hash        VARCHAR(64)   NOT NULL,
    access_token_expires_at  TIMESTAMPTZ   NOT NULL,
    refresh_token_hash       VARCHAR(64)   NOT NULL,
    refresh_token_expires_at TIMESTAMPTZ   NOT NULL,
    last_used_at             TIMESTAMPTZ,
    is_deleted               BOOLEAN       NOT NULL DEFAULT FALSE,
    created_at               TIMESTAMPTZ   NOT NULL DEFAULT now(),
    updated_at               TIMESTAMPTZ,
    CONSTRAINT oauth_grants_access_token_hash_key UNIQUE (access_token_hash),
    CONSTRAINT oauth_grants_refresh_token_hash_key UNIQUE (refresh_token_hash)
);

CREATE INDEX IF NOT EXISTS oauth_grants_user_id_idx ON oauth_grants (user_id);

CREATE OR REPLACE TRIGGER update_oauth_grants_updated_at
    BEFORE UPDATE
    ON oauth_grants
    FOR EACH ROW
    WHEN (OLD.last_used_at IS NOT DISTINCT FROM NEW.last_used_at)
EXECUTE FUNCTION update_updated_at_column();
