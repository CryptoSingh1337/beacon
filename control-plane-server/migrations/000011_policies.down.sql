CREATE TABLE IF NOT EXISTS user_subject_roles
(
    id           BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id      BIGINT       NOT NULL REFERENCES users (id),
    role_id      BIGINT       NOT NULL REFERENCES roles (id),
    subject_id   BIGINT       NOT NULL,
    subject_type VARCHAR(255) NOT NULL,
    is_deleted   BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by   BIGINT       NOT NULL REFERENCES users (id),
    updated_by   BIGINT REFERENCES users (id),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at   TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS user_subject_roles_user_id_subject_key ON user_subject_roles (user_id, subject_type, subject_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS user_subject_roles_subject_idx ON user_subject_roles (subject_type, subject_id);

CREATE OR REPLACE TRIGGER update_user_subject_roles_updated_at
    BEFORE UPDATE
    ON user_subject_roles
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO user_subject_roles (user_id, role_id, subject_id, subject_type, created_by, updated_by, created_at, updated_at)
SELECT pm.user_id,
       COALESCE((SELECT r.id
                 FROM member_roles mr
                          JOIN roles r ON r.id = mr.role_id
                 WHERE mr.member_id = pm.id
                   AND NOT mr.is_deleted
                   AND NOT r.is_deleted
                   AND r.project_id IS NULL
                 ORDER BY array_position(ARRAY ['OWNER', 'EDITOR', 'VIEWER']::VARCHAR[], r.name)
                 LIMIT 1),
                (SELECT id FROM roles WHERE name = 'VIEWER' AND project_id IS NULL)),
       pm.project_id,
       'PROJECT',
       pm.created_by,
       pm.updated_by,
       pm.created_at,
       pm.updated_at
FROM project_members pm
WHERE NOT pm.is_deleted;

UPDATE invitations
SET role_id = (SELECT id FROM roles WHERE name = 'VIEWER' AND project_id IS NULL)
WHERE role_id IN (SELECT id FROM roles WHERE project_id IS NOT NULL);

DROP TABLE IF EXISTS member_roles;
DROP TABLE IF EXISTS project_members;
DROP TABLE IF EXISTS role_policies;
DROP TABLE IF EXISTS policies;

DELETE FROM roles WHERE project_id IS NOT NULL;

DROP INDEX IF EXISTS roles_project_id_name_key;
ALTER TABLE roles
    DROP COLUMN project_id,
    DROP COLUMN created_by,
    DROP COLUMN updated_by,
    ALTER COLUMN description SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS roles_name_key ON roles (name) WHERE NOT is_deleted;

UPDATE actions SET is_deleted = FALSE WHERE name = 'member:update';

ALTER INDEX api_key_scopes_api_key_id_action_id_key RENAME TO api_key_scopes_api_key_id_permission_id_key;
ALTER TABLE api_key_scopes RENAME CONSTRAINT api_key_scopes_action_id_fkey TO api_key_scopes_permission_id_fkey;
ALTER TABLE api_key_scopes RENAME COLUMN action_id TO permission_id;

ALTER TRIGGER update_actions_updated_at ON actions RENAME TO update_permissions_updated_at;
ALTER INDEX actions_name_key RENAME TO permissions_name_key;
ALTER SEQUENCE actions_id_seq RENAME TO permissions_id_seq;
ALTER TABLE actions RENAME CONSTRAINT actions_pkey TO permissions_pkey;
ALTER TABLE actions RENAME TO permissions;

CREATE TABLE IF NOT EXISTS role_permissions
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role_id       BIGINT      NOT NULL REFERENCES roles (id),
    permission_id BIGINT      NOT NULL REFERENCES permissions (id),
    is_deleted    BOOLEAN     NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS role_permissions_role_id_permission_id_key ON role_permissions (role_id, permission_id) WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS user_permission_overrides
(
    id            BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id       BIGINT       NOT NULL REFERENCES users (id),
    permission_id BIGINT       NOT NULL REFERENCES permissions (id),
    effect        VARCHAR(255) NOT NULL,
    subject_type  VARCHAR(255) NOT NULL,
    subject_id    BIGINT       NOT NULL,
    is_deleted    BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by    BIGINT       NOT NULL REFERENCES users (id),
    updated_by    BIGINT REFERENCES users (id),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at    TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS user_permission_overrides_user_id_subject_permission_id_key ON user_permission_overrides (user_id, subject_type, subject_id, permission_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS user_permission_overrides_subject_idx ON user_permission_overrides (subject_type, subject_id);

CREATE OR REPLACE TRIGGER update_role_permissions_updated_at
    BEFORE UPDATE
    ON role_permissions
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_user_permission_overrides_updated_at
    BEFORE UPDATE
    ON user_permission_overrides
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
         CROSS JOIN permissions p
WHERE r.name = 'OWNER'
  AND NOT p.is_deleted;

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM (VALUES ('EDITOR', 'project:read'),
             ('EDITOR', 'environment:create'),
             ('EDITOR', 'environment:update'),
             ('EDITOR', 'environment:read'),
             ('EDITOR', 'flag:create'),
             ('EDITOR', 'flag:update'),
             ('VIEWER', 'project:read'),
             ('VIEWER', 'environment:read')) AS grants (role, permission)
         JOIN roles r ON r.name = grants.role
         JOIN permissions p ON p.name = grants.permission;
