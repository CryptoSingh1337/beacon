CREATE TABLE IF NOT EXISTS flags
(
    id                BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    environment_id    BIGINT       NOT NULL REFERENCES environments (id),
    key               VARCHAR(64)  NOT NULL,
    name              VARCHAR(255) NOT NULL,
    description       TEXT,
    type              VARCHAR(255) NOT NULL,
    enabled           BOOLEAN      NOT NULL DEFAULT FALSE,
    expression        TEXT,
    value             TEXT         NOT NULL,
    starts_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    ends_at           TIMESTAMPTZ,
    last_evaluated_at TIMESTAMPTZ,
    version           INTEGER      NOT NULL DEFAULT 1,
    is_deleted        BOOLEAN      NOT NULL DEFAULT FALSE,
    created_by        BIGINT       NOT NULL REFERENCES users (id),
    updated_by        BIGINT REFERENCES users (id),
    created_at        TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at        TIMESTAMPTZ
);

CREATE UNIQUE INDEX IF NOT EXISTS flags_environment_id_key_key ON flags (environment_id, key) WHERE NOT is_deleted;

CREATE OR REPLACE TRIGGER update_flags_updated_at
    BEFORE UPDATE
    ON flags
    FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();

INSERT INTO permissions (name, description)
VALUES ('environment:read', 'Read an environment''s flags'),
       ('flag:create', 'Create flags in an environment'),
       ('flag:update', 'Change a flag in an environment'),
       ('flag:delete', 'Delete flags from an environment');

INSERT INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM (VALUES ('OWNER', 'environment:read'),
             ('OWNER', 'flag:create'),
             ('OWNER', 'flag:update'),
             ('OWNER', 'flag:delete'),
             ('EDITOR', 'environment:read'),
             ('EDITOR', 'flag:create'),
             ('EDITOR', 'flag:update'),
             ('VIEWER', 'environment:read')) AS grants (role, permission)
         JOIN roles r ON r.name = grants.role
         JOIN permissions p ON p.name = grants.permission;

UPDATE user_permission_overrides
SET is_deleted = TRUE
WHERE subject_type = 'ENVIRONMENT'
  AND NOT is_deleted
  AND permission_id IN (SELECT id FROM permissions WHERE name IN ('environment:update', 'environment:delete'));

UPDATE roles SET description = 'Creates and edits environments and flags' WHERE name = 'EDITOR';
UPDATE roles SET description = 'Reads the project, its environments and flags' WHERE name = 'VIEWER';
