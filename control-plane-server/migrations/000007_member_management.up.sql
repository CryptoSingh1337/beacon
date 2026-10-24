INSERT INTO permissions (name, description)
VALUES ('member:update', 'Change members'' roles and permission overrides'),
       ('member:remove', 'Remove members from the project');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
         JOIN permissions p ON p.name IN ('member:update', 'member:remove')
WHERE r.name = 'OWNER';
