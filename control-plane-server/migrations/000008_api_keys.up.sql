CREATE TABLE IF NOT EXISTS api_keys
(
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id   BIGINT       NOT NULL REFERENCES projects (id),
    name         VARCHAR(255) NOT NULL,
    key_hash     VARCHAR(64)  NOT NULL,
    key_prefix   VARCHAR(8)   NOT NULL,
    last_used_at TIMESTAMPTZ,
    expires_at   TIMESTAMPTZ,
    is_deleted   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by   BIGINT       NOT NULL REFERENCES users (id),
    updated_by   BIGINT REFERENCES users (id),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ,
    CONSTRAINT api_keys_key_hash_key UNIQUE (key_hash)
);

CREATE INDEX IF NOT EXISTS api_keys_project_id_idx ON api_keys (project_id);

CREATE TABLE IF NOT EXISTS api_key_scopes
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    api_key_id    BIGINT      NOT NULL REFERENCES api_keys (id),
    permission_id BIGINT      NOT NULL REFERENCES permissions (id),
    is_deleted    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by    BIGINT      NOT NULL REFERENCES users (id),
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE UNIQUE INDEX IF NOT EXISTS api_key_scopes_api_key_id_permission_id_key ON api_key_scopes (api_key_id, permission_id) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_api_keys_updated_at
    BEFORE UPDATE
    ON api_keys
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO permissions (name, description)
VALUES ('api_key:read', 'Read the project''s API keys'),
       ('api_key:create', 'Create the project''s API keys'),
       ('api_key:revoke', 'Revoke the project''s API keys');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
         JOIN permissions p ON p.name IN ('api_key:read', 'api_key:create', 'api_key:revoke')
WHERE r.name = 'OWNER';
