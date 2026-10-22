DROP TABLE IF EXISTS invitations;
DELETE FROM user_permission_overrides WHERE permission_id IN (SELECT id FROM permissions WHERE name = 'member:invite');
DELETE FROM role_permissions WHERE permission_id IN (SELECT id FROM permissions WHERE name = 'member:invite');
DELETE FROM permissions WHERE name = 'member:invite';
