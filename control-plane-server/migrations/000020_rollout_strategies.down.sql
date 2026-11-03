UPDATE roles
SET description = 'Creates and edits environments, flags and context attributes'
WHERE name = 'EDITOR'
  AND project_id IS NULL;

UPDATE policies
SET description = 'Read the project, create and edit its environments, create and edit flags, and manage its context attributes',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update", "attribute:manage"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

DELETE FROM api_key_scopes WHERE action_id IN (SELECT id FROM actions WHERE name = 'rollout_strategy:manage');
DELETE FROM actions WHERE name = 'rollout_strategy:manage';

UPDATE flag_versions SET snapshot = snapshot - 'rollout' WHERE snapshot ? 'rollout';

ALTER TABLE flags
    DROP COLUMN IF EXISTS rollout;

DROP TABLE IF EXISTS rollout_strategies;
