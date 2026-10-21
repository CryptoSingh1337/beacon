CREATE TABLE IF NOT EXISTS projects
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT       NOT NULL REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS environments
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id  BIGINT       NOT NULL REFERENCES projects (id),
    key         VARCHAR(64)  NOT NULL,
    name        VARCHAR(255) NOT NULL,
    description TEXT,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by  BIGINT       NOT NULL REFERENCES users (id),
    updated_by  BIGINT REFERENCES users (id),
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS environments_project_id_key_key ON environments (project_id, key) WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS roles
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS roles_name_key ON roles (name) WHERE NOT is_deleted;

CREATE TABLE IF NOT EXISTS permissions
(
    id          BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        VARCHAR(255) NOT NULL,
    description TEXT         NOT NULL,
    is_deleted  BOOLEAN      NOT NULL DEFAULT FALSE,
    created_at  TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS permissions_name_key ON permissions (name) WHERE NOT is_deleted;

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

CREATE OR REPLACE TRIGGER update_projects_updated_at
    BEFORE UPDATE
    ON projects
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_environments_updated_at
    BEFORE UPDATE
    ON environments
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_roles_updated_at
    BEFORE UPDATE
    ON roles
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_permissions_updated_at
    BEFORE UPDATE
    ON permissions
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_role_permissions_updated_at
    BEFORE UPDATE
    ON role_permissions
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_user_subject_roles_updated_at
    BEFORE UPDATE
    ON user_subject_roles
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

CREATE OR REPLACE TRIGGER update_user_permission_overrides_updated_at
    BEFORE UPDATE
    ON user_permission_overrides
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO roles (name, description)
VALUES ('OWNER', 'Full control of the project, including deleting it'),
       ('EDITOR', 'Creates and edits environments'),
       ('VIEWER', 'Reads the project and its environments');

INSERT INTO permissions (name, description)
VALUES ('project:read', 'Read the project and its environments'),
       ('project:update', 'Rename the project or change its description'),
       ('project:delete', 'Delete the project'),
       ('environment:create', 'Create environments in the project'),
       ('environment:update', 'Rename an environment or change its description'),
       ('environment:delete', 'Delete an environment');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM (VALUES ('OWNER', 'project:read'),
             ('OWNER', 'project:update'),
             ('OWNER', 'project:delete'),
             ('OWNER', 'environment:create'),
             ('OWNER', 'environment:update'),
             ('OWNER', 'environment:delete'),
             ('EDITOR', 'project:read'),
             ('EDITOR', 'environment:create'),
             ('EDITOR', 'environment:update'),
             ('VIEWER', 'project:read')) AS grants (role, permission)
         JOIN roles r ON r.name = grants.role
         JOIN permissions p ON p.name = grants.permission;
