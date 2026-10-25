DROP TABLE IF EXISTS flags;
DELETE FROM api_key_scopes WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('environment:read', 'flag:create', 'flag:update', 'flag:delete'));
DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('environment:read', 'flag:create', 'flag:update', 'flag:delete'));
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('environment:read', 'flag:create', 'flag:update', 'flag:delete'));
DELETE FROM permissions WHERE name IN ('environment:read', 'flag:create', 'flag:update', 'flag:delete');
UPDATE roles SET description = 'Creates and edits environments' WHERE name = 'EDITOR';
UPDATE roles SET description = 'Reads the project and its environments' WHERE name = 'VIEWER';
