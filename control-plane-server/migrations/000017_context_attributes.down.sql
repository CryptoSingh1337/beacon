DROP TABLE IF EXISTS context_attributes;

UPDATE roles
SET description = 'Creates and edits environments and flags'
WHERE name = 'EDITOR'
  AND project_id IS NULL;

UPDATE policies
SET description = 'Read the project, create and edit its environments, and create and edit flags',
    document    = '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update"], "resources": ["project/*"]}]}'
WHERE name = 'Editor access'
  AND project_id IS NULL;

DELETE FROM api_key_scopes WHERE action_id IN (SELECT id FROM actions WHERE name = 'attribute:manage');
DELETE FROM actions WHERE name = 'attribute:manage';
