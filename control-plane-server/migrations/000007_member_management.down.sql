DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('member:update', 'member:remove'));
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE name IN ('member:update', 'member:remove'));
DELETE FROM permissions WHERE name IN ('member:update', 'member:remove');
