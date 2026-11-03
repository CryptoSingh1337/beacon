CREATE TABLE IF NOT EXISTS rollout_strategies
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  BIGINT       NOT NULL REFERENCES projects (id),
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    type        VARCHAR(255) NOT NULL,
    config      JSONB        NOT NULL,
    version     INTEGER      NOT NULL DEFAULT 1,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT       NOT NULL REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS rollout_strategies_project_id_name_key ON rollout_strategies (project_id, lower(name)) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_rollout_strategies_updated_at
    BEFORE UPDATE
    ON rollout_strategies
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

ALTER TABLE flags
    ADD COLUMN IF NOT EXISTS rollout JSONB;

INSERT INTO actions (name, description)
VALUES ('rollout_strategy:manage', 'Add, edit and remove the project''s rollout strategies');

UPDATE policies
SET description = 'Read the project, create and edit its environments, create and edit flags, and manage its context attributes and rollout strategies',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update", "attribute:manage", "rollout_strategy:manage"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

UPDATE roles
SET description = 'Creates and edits environments, flags, context attributes and rollout strategies'
WHERE name = 'EDITOR'
  AND project_id IS NULL;
