CREATE TABLE IF NOT EXISTS user_api_keys
(
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      BIGINT       NOT NULL REFERENCES users (id),
    name         VARCHAR(255) NOT NULL,
    key_hash     VARCHAR(64)  NOT NULL,
    key_prefix   VARCHAR(10)  NOT NULL,
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    is_deleted   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ,
    CONSTRAINT user_api_keys_key_hash_key UNIQUE (key_hash)
);

CREATE INDEX IF NOT EXISTS user_api_keys_user_id_idx ON user_api_keys (user_id);

CREATE OR REPLACE TRIGGER update_user_api_keys_updated_at
    BEFORE UPDATE
    ON user_api_keys
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
