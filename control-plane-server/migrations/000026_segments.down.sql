UPDATE roles
SET description = 'Creates and edits environments, flags, context attributes and rollout strategies'
WHERE name = 'EDITOR'
  AND project_id IS NULL;

UPDATE policies
SET description = 'Read the project, create and edit its environments, create and edit flags, and manage its context attributes and rollout strategies',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update", "attribute:manage", "rollout_strategy:manage"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

DELETE FROM api_key_scopes WHERE action_id IN (SELECT id FROM actions WHERE name = 'segment:manage');
DELETE FROM actions WHERE name = 'segment:manage';

DROP TABLE IF EXISTS segments;
