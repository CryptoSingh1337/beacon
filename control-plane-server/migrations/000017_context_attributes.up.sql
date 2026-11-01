CREATE TABLE IF NOT EXISTS context_attributes
(
    id             BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id     BIGINT       NOT NULL REFERENCES projects (id),
    path           VARCHAR(255) NOT NULL,
    type           VARCHAR(255) NOT NULL,
    description    TEXT,
    allowed_values JSONB,
    identifier     BOOLEAN      NOT NULL DEFAULT FALSE,
    version        INTEGER      NOT NULL DEFAULT 1,
    is_deleted     BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by     BIGINT       NOT NULL REFERENCES users (id),
    updated_by     BIGINT REFERENCES users (id),
    created_at     TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at     TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS context_attributes_project_id_path_key ON context_attributes (project_id, path) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_context_attributes_updated_at
    BEFORE UPDATE
    ON context_attributes
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO actions (name, description)
VALUES ('attribute:manage', 'Add, edit and remove the project''s context attributes');

UPDATE policies
SET description = 'Read the project, create and edit its environments, create and edit flags, and manage its context attributes',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update", "attribute:manage"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

UPDATE roles
SET description = 'Creates and edits environments, flags and context attributes'
WHERE name = 'EDITOR'
  AND project_id IS NULL;
