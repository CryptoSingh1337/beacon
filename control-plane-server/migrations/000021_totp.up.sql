CREATE TABLE IF NOT EXISTS user_totp
(
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id        BIGINT      NOT NULL REFERENCES users (id),
    secret         TEXT        NOT NULL,
    enabled_at     TIMESTAMPTZ,
    last_used_step BIGINT      NOT NULL DEFAULT 0,
    is_deleted     BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS user_totp_user_id_key ON user_totp (user_id) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_user_totp_updated_at
    BEFORE UPDATE
    ON user_totp
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE TABLE IF NOT EXISTS user_recovery_codes
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES users (id),
    code_hash  VARCHAR(64) NOT NULL,
    used_at    TIMESTAMPTZ,
    is_deleted BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS user_recovery_codes_user_id_idx ON user_recovery_codes (user_id) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_user_recovery_codes_updated_at
    BEFORE UPDATE
    ON user_recovery_codes
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
