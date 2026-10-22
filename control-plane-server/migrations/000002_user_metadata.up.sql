CREATE TABLE IF NOT EXISTS user_metadata
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT       NOT NULL REFERENCES users (id),
    key        VARCHAR(255) NOT NULL,
    value      TEXT         NOT NULL,
    is_deleted BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS user_metadata_user_id_key_key ON user_metadata (user_id, key) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_user_metadata_updated_at
    BEFORE UPDATE
    ON user_metadata
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
