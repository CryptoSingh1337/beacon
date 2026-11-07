CREATE TABLE IF NOT EXISTS segments
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  BIGINT       NOT NULL REFERENCES projects (id),
    key         VARCHAR(64)  NOT NULL,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    expression  TEXT         NOT NULL,
    version     INTEGER      NOT NULL DEFAULT 1,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT       NOT NULL REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS segments_project_id_key_key ON segments (project_id, key) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_segments_updated_at
    BEFORE UPDATE
    ON segments
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO actions (name, description)
VALUES ('segment:manage', 'Add, edit and remove the project''s segments');

UPDATE policies
SET description = 'Read the project, create and edit its environments, create and edit flags, and manage its context attributes, rollout strategies and segments',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update", "attribute:manage", "rollout_strategy:manage", "segment:manage"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

UPDATE roles
SET description = 'Creates and edits environments, flags, context attributes, rollout strategies and segments'
WHERE name = 'EDITOR'
  AND project_id IS NULL;
