ALTER TABLE permissions RENAME TO actions;
ALTER TABLE actions RENAME CONSTRAINT permissions_pkey TO actions_pkey;
ALTER SEQUENCE permissions_id_seq RENAME TO actions_id_seq;
ALTER INDEX permissions_name_key RENAME TO actions_name_key;
ALTER TRIGGER update_permissions_updated_at ON actions RENAME TO update_actions_updated_at;

ALTER TABLE api_key_scopes RENAME COLUMN permission_id TO action_id;
ALTER TABLE api_key_scopes RENAME CONSTRAINT api_key_scopes_permission_id_fkey TO api_key_scopes_action_id_fkey;
ALTER INDEX api_key_scopes_api_key_id_permission_id_key RENAME TO api_key_scopes_api_key_id_action_id_key;

UPDATE actions SET is_deleted = TRUE WHERE name = 'member:update';

ALTER TABLE roles
    ADD COLUMN project_id BIGINT REFERENCES projects (id),
    ADD COLUMN created_by BIGINT REFERENCES users (id),
    ADD COLUMN updated_by BIGINT REFERENCES users (id),
    ALTER COLUMN description DROP NOT NULL;

DROP INDEX IF EXISTS roles_name_key;
CREATE UNIQUE INDEX IF NOT EXISTS roles_project_id_name_key ON roles (project_id, lower(name)) NULLS NOT DISTINCT WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS policies
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  BIGINT REFERENCES projects (id),
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    document    JSONB        NOT NULL,
    version     INTEGER      NOT NULL DEFAULT 1,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS policies_project_id_name_key ON policies (project_id, lower(name)) NULLS NOT DISTINCT WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS role_policies
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    role_id    BIGINT      NOT NULL REFERENCES roles (id),
    policy_id  BIGINT      NOT NULL REFERENCES policies (id),
    is_deleted BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by BIGINT REFERENCES users (id),
    updated_by BIGINT REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS role_policies_role_id_policy_id_key ON role_policies (role_id, policy_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS role_policies_policy_id_idx ON role_policies (policy_id);

CREATE TABLE IF NOT EXISTS project_members
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT      NOT NULL REFERENCES projects (id),
    user_id    BIGINT      NOT NULL REFERENCES users (id),
    policy     JSONB,
    is_deleted BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by BIGINT      NOT NULL REFERENCES users (id),
    updated_by BIGINT REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS project_members_project_id_user_id_key ON project_members (project_id, user_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS project_members_user_id_idx ON project_members (user_id);

CREATE TABLE IF NOT EXISTS member_roles
(
    id         BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    member_id  BIGINT      NOT NULL REFERENCES project_members (id),
    role_id    BIGINT      NOT NULL REFERENCES roles (id),
    is_deleted BOOLEAN     NOT NULL DEFAULT FALSE,
    created_by BIGINT      NOT NULL REFERENCES users (id),
    updated_by BIGINT REFERENCES users (id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS member_roles_member_id_role_id_key ON member_roles (member_id, role_id) WHERE NOT is_deleted;
CREATE INDEX IF NOT EXISTS member_roles_role_id_idx ON member_roles (role_id);

CREATE OR REPLACE TRIGGER update_policies_updated_at
    BEFORE UPDATE
    ON policies
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_role_policies_updated_at
    BEFORE UPDATE
    ON role_policies
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_project_members_updated_at
    BEFORE UPDATE
    ON project_members
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_member_roles_updated_at
    BEFORE UPDATE
    ON member_roles
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO policies (name, description, document)
VALUES ('Full access', 'Every action on every resource',
        '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["*"], "resources": ["*"]}]}'),
       ('Editor access', 'Read the project, create and edit its environments, and create and edit flags',
        '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update", "flag:create", "flag:update"], "resources": ["project/*"]}]}'),
       ('Viewer access', 'Read the project, its environments and flags',
        '{"schema": "v1", "statements": [{"effect": "ALLOW", "actions": ["project:read", "environment:read"], "resources": ["project/*"]}]}');

INSERT INTO role_policies (role_id, policy_id)
SELECT r.id, p.id
FROM (VALUES ('OWNER', 'Full access'),
             ('EDITOR', 'Editor access'),
             ('VIEWER', 'Viewer access')) AS grants (role, policy)
         JOIN roles r ON r.name = grants.role AND r.project_id IS NULL
         JOIN policies p ON p.name = grants.policy AND p.project_id IS NULL;

INSERT INTO project_members (project_id, user_id, created_by, updated_by, created_at, updated_at)
SELECT subject_id, user_id, created_by, updated_by, created_at, updated_at
FROM user_subject_roles
WHERE subject_type = 'PROJECT'
  AND NOT is_deleted;

INSERT INTO member_roles (member_id, role_id, created_by, created_at)
SELECT pm.id, usr.role_id, usr.created_by, usr.created_at
FROM user_subject_roles usr
         JOIN project_members pm ON pm.project_id = usr.subject_id AND pm.user_id = usr.user_id
WHERE usr.subject_type = 'PROJECT'
  AND NOT usr.is_deleted;

DROP TABLE IF EXISTS user_permission_overrides;
DROP TABLE IF EXISTS user_subject_roles;
DROP TABLE IF EXISTS role_permissions;
