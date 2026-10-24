DROP TABLE IF EXISTS api_key_scopes;
DROP TABLE IF EXISTS api_keys;
DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('api_key:read', 'api_key:create', 'api_key:revoke'));
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('api_key:read', 'api_key:create', 'api_key:revoke'));
DELETE FROM permissions WHERE name IN ('api_key:read', 'api_key:create', 'api_key:revoke');
